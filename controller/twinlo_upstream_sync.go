package controller

// Twinlo: sync the models and prices upstream offers our token.
//
// upstream is a new-api deployment billed in CNY (quota_per_unit 1,000,000,
// shown in yuan at rate 1), while we bill in USD. Each run reads the models
// our token may use (/v1/models with the channel key) and the list prices
// (/api/pricing), converts the prices to USD at the configured rate and price
// multiplier, writes them to our pricing options, and keeps the upstream
// channels' model lists to the models an admin has listed. New models wait as
// "pending" until an admin lists them.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/twinlo_setting"

	"github.com/gin-gonic/gin"
)

const (
	twinloUpstreamStatusListed  = "listed"
	twinloUpstreamStatusPending = "pending"
	twinloUpstreamStatusHidden  = "hidden"
	twinloUpstreamMaxRuns       = 20
)

var twinloUpstreamSyncMutex sync.Mutex

type twinloUpstreamPricingEntry struct {
	ModelName       string  `json:"model_name"`
	QuotaType       int     `json:"quota_type"`
	ModelRatio      float64 `json:"model_ratio"`
	CompletionRatio float64 `json:"completion_ratio"`
	ModelPrice      float64 `json:"model_price"`
	BillingMode     string  `json:"billing_mode"`
	BillingExpr     string  `json:"billing_expr"`
	// Cache hit and cache write prices as ratios of the input price; absent
	// when upstream sets none (then cached tokens cost the input price).
	CacheRatio       *float64 `json:"cache_ratio"`
	CreateCacheRatio *float64 `json:"create_cache_ratio"`
}

// twinloUpstreamModel is one model of a run, as the admin page shows it.
type twinloUpstreamModel struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"` // "chat" or "video"
	Status      string `json:"status"`
	Available   bool   `json:"available"`         // our token may use it now
	Supported   bool   `json:"supported"`         // a channel of ours can serve it
	UpstreamFmt string `json:"upstream_price"`    // upstream list price, as upstream states it
	OurFmt      string `json:"our_price"`         // our converted price
	Problem     string `json:"problem,omitempty"` // why it cannot be priced or served
	Changed     bool   `json:"changed,omitempty"` // price changed in this run
	InChannel   bool   `json:"in_channel"`        // offered by its channel now
	ChannelId   int    `json:"channel_id,omitempty"`
	// Multiplier is the one applied to this model; OwnMultiplier says it is
	// set for the model rather than taken from the page-wide one.
	Multiplier    float64 `json:"multiplier,omitempty"`
	OwnMultiplier bool    `json:"own_multiplier,omitempty"`
	// Prices lays the price out for people; empty when it cannot be read.
	Prices []twinloUpstreamPriceLine `json:"prices,omitempty"`
	// PeakHours are time windows that multiply a chat price.
	PeakHours []twinloUpstreamPeakHours `json:"peak_hours,omitempty"`
	// The upstream group this model bills in for us and its ratio, i.e. the
	// discount upstream gives us on it (0 when not known).
	UpstreamGroup    string  `json:"upstream_group,omitempty"`
	UpstreamDiscount float64 `json:"upstream_discount,omitempty"`
}

// twinloUpstreamPriceLine is one price of a model: Row names the case (a
// tier, or a resolution for video) and Column the kind of usage it charges.
// Prices are per 1M tokens, or per request for the "request" column.
type twinloUpstreamPriceLine struct {
	Row      string  `json:"row"`
	Column   string  `json:"column"` // input, output, cache_read, cache_write, tokens, video_tokens, request
	Upstream float64 `json:"upstream"`
	Ours     float64 `json:"ours"`
}

// twinloUpstreamPeakHours multiplies a price on some weekdays and hours.
type twinloUpstreamPeakHours struct {
	TimeZone    string  `json:"time_zone"`
	WeekdayFrom int     `json:"weekday_from"` // inclusive, 0 = Sunday
	WeekdayTo   int     `json:"weekday_to"`   // exclusive
	HourFrom    int     `json:"hour_from"`    // inclusive
	HourTo      int     `json:"hour_to"`      // exclusive
	Factor      float64 `json:"factor"`
}

type twinloUpstreamRun struct {
	Time    int64                 `json:"time"`
	Trigger string                `json:"trigger"` // "auto" or "manual"
	Ok      bool                  `json:"ok"`
	Error   string                `json:"error,omitempty"`
	Changes []string              `json:"changes"`
	Models  []twinloUpstreamModel `json:"models,omitempty"`
	// UpstreamCurrency is what upstream prices are stated in (CNY or USD).
	UpstreamCurrency string `json:"upstream_currency,omitempty"`
	// DiscountsRead says the discounts upstream gives us were read (see each
	// model's UpstreamDiscount); DiscountError says why they were not.
	DiscountsRead bool   `json:"discounts_read,omitempty"`
	DiscountError string `json:"discount_error,omitempty"`
	// Our upstream account's balance and spending, in UpstreamCurrency; read
	// with the access token.
	UpstreamBalance *float64 `json:"upstream_balance,omitempty"`
	UpstreamUsed    *float64 `json:"upstream_used,omitempty"`
}

// twinloUpstreamPriceFactor turns an upstream nominal amount into our USD amount.
type twinloUpstreamPriceFactor struct {
	usdPerNominal float64 // includes the price multiplier
	theirQPU      float64
	currency      string  // what upstream states prices in
	perUnit       float64 // upstream money per quota unit, in currency
}

// withMultiplier returns the factor for one model's multiplier.
func (f twinloUpstreamPriceFactor) withMultiplier(multiplier float64) twinloUpstreamPriceFactor {
	f.usdPerNominal *= multiplier
	return f
}

// twinloUpstreamMultiplier picks the multiplier for a model.
func twinloUpstreamMultiplier(cfg *twinlo_setting.TwinloUpstreamSetting, name string) (float64, bool) {
	if value := cfg.ModelMultiplier[name]; value > 0 {
		return value, true
	}
	if cfg.PriceMultiplier > 0 {
		return cfg.PriceMultiplier, false
	}
	return 1, false
}

func twinloUpstreamHTTPGet(url, key string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", strings.SplitN(url, "?", 2)[0], resp.StatusCode)
	}
	return body, nil
}

func twinloUpstreamChannelKey(channel *model.Channel) string {
	return strings.TrimSpace(strings.Split(channel.Key, "\n")[0])
}

// twinloUpstreamFactor reads upstream's quota unit and display currency.
func twinloUpstreamFactor(baseURL string, cfg *twinlo_setting.TwinloUpstreamSetting) (twinloUpstreamPriceFactor, error) {
	body, err := twinloUpstreamHTTPGet(baseURL+"/api/status", "")
	if err != nil {
		return twinloUpstreamPriceFactor{}, err
	}
	var status struct {
		Data struct {
			QuotaPerUnit     float64 `json:"quota_per_unit"`
			QuotaDisplayType string  `json:"quota_display_type"`
			UsdExchangeRate  float64 `json:"usd_exchange_rate"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &status); err != nil {
		return twinloUpstreamPriceFactor{}, fmt.Errorf("upstream status: %w", err)
	}
	qpu := status.Data.QuotaPerUnit
	if qpu <= 0 {
		qpu = 500000
	}
	usdPerNominal := 1.0
	perUnit := 1.0
	currency := "USD"
	if strings.EqualFold(status.Data.QuotaDisplayType, "CNY") {
		currency = "CNY"
		rate := cfg.UsdRate
		if rate <= 0 {
			return twinloUpstreamPriceFactor{}, errors.New("usd_rate must be set when upstream bills in CNY")
		}
		yuanPerNominal := status.Data.UsdExchangeRate
		if yuanPerNominal <= 0 {
			yuanPerNominal = 1
		}
		usdPerNominal = yuanPerNominal / rate
		perUnit = yuanPerNominal
	}
	// The multiplier is applied per model, see twinloUpstreamMultiplier.
	return twinloUpstreamPriceFactor{usdPerNominal: usdPerNominal, theirQPU: qpu, currency: currency, perUnit: perUnit}, nil
}

func roundPrice(value float64) float64 {
	if value == 0 {
		return 0
	}
	// six significant decimals are plenty for $ per 1M tokens
	return math.Round(value*1e6) / 1e6
}

func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

var (
	twinloUpstreamParamVideoTrue  = regexp.MustCompile(`param\("_billing\.has_video_input"\)\s*==\s*true`)
	twinloUpstreamParamVideoFalse = regexp.MustCompile(`param\("_billing\.has_video_input"\)\s*==\s*false`)
	twinloUpstreamParamBilling    = regexp.MustCompile(`param\("_billing\.([A-Za-z0-9_]+)"\)`)
	twinloUpstreamTokenTier       = regexp.MustCompile(`^\s*p\s*\*\s*([0-9.]+)\s*\+\s*c\s*\*\s*([0-9.]+)\s*$`)
	twinloUpstreamChatTerm        = regexp.MustCompile(`\b(p|c|cr|cc|cc1h|cc12h|img|img_cr|img_o|ai|ao|len)(\s*\*\s*)([0-9]+(?:\.[0-9]+)?)`)
	twinloUpstreamFixed           = regexp.MustCompile(`fixed\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)`)
	twinloUpstreamParamPlain      = regexp.MustCompile(`param\("([A-Za-z0-9_]+)"\)`)
	twinloUpstreamSecondTerm      = regexp.MustCompile(`^(per_second|per_input_second|per_output_second)\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)$`)
	twinloUpstreamZeroTerm        = regexp.MustCompile(`^(p|c)\s*\*\s*0+(?:\.0+)?$`)
)

// twinloUpstreamSecondFact names the usage fact, and the price column, each
// per-second price function of upstream reads.
var twinloUpstreamSecondFact = map[string]string{
	"per_second":        "seconds",
	"per_input_second":  "input_seconds",
	"per_output_second": "output_seconds",
}

type twinloUpstreamSecondPrice struct {
	fact  string
	price float64 // upstream money per second
}

// twinloUpstreamSecondPrices reads a tier cost priced per second of video,
// such as "per_input_second(0.3) + per_output_second(0.3)" or
// "p * 0 + c * 0 + per_second(0.9)". ok is false for any other shape.
func twinloUpstreamSecondPrices(cost string) (prices []twinloUpstreamSecondPrice, ok bool) {
	for _, term := range strings.Split(cost, "+") {
		term = strings.TrimSpace(term)
		if twinloUpstreamZeroTerm.MatchString(term) {
			continue
		}
		match := twinloUpstreamSecondTerm.FindStringSubmatch(term)
		if match == nil {
			return nil, false
		}
		value, _ := strconv.ParseFloat(match[2], 64)
		prices = append(prices, twinloUpstreamSecondPrice{fact: twinloUpstreamSecondFact[match[1]], price: value})
	}
	return prices, len(prices) > 0
}

// twinloUpstreamPricedPerSecond says upstream prices the model per second of video.
func twinloUpstreamPricedPerSecond(expr string) bool {
	return strings.Contains(expr, "per_second(") || strings.Contains(expr, "per_input_second(") || strings.Contains(expr, "per_output_second(")
}

// rewriteTiers replaces the cost argument of every tier("name", cost) call.
func rewriteTiers(expr string, rewrite func(cost string) (string, error)) (string, error) {
	var out strings.Builder
	i := 0
	for i < len(expr) {
		if expr[i] == '"' {
			end := strings.IndexByte(expr[i+1:], '"')
			if end < 0 {
				return "", errors.New("unterminated string")
			}
			out.WriteString(expr[i : i+end+2])
			i += end + 2
			continue
		}
		if strings.HasPrefix(expr[i:], "tier(") && (i == 0 || !isIdentByte(expr[i-1])) {
			start := i + len("tier(")
			nameEnd := strings.IndexByte(expr[start:], ',')
			if nameEnd < 0 {
				return "", errors.New("tier without cost")
			}
			name := expr[start : start+nameEnd]
			costStart := start + nameEnd + 1
			depth, j, inString := 0, costStart, false
			for ; j < len(expr); j++ {
				ch := expr[j]
				if ch == '"' {
					inString = !inString
				}
				if inString {
					continue
				}
				if ch == '(' {
					depth++
				} else if ch == ')' {
					if depth == 0 {
						break
					}
					depth--
				}
			}
			if j >= len(expr) {
				return "", errors.New("unbalanced tier")
			}
			cost, err := rewrite(expr[costStart:j])
			if err != nil {
				return "", err
			}
			out.WriteString("tier(" + strings.TrimSpace(name) + ", " + cost + ")")
			i = j + 1
			continue
		}
		out.WriteByte(expr[i])
		i++
	}
	return out.String(), nil
}

func isIdentByte(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// convertTwinloUpstreamExpr turns an upstream tiered expression into ours. Video
// expressions read upstream request params and prompt/completion tokens; our
// task plugin bills from usage facts, so they become u() reads of the total
// tokens with an explicit per-million division.
func convertTwinloUpstreamExpr(expr string, video bool, factor twinloUpstreamPriceFactor) (string, error) {
	k := factor.usdPerNominal
	if video {
		expr = twinloUpstreamParamVideoTrue.ReplaceAllString(expr, `u("video_input") == "video"`)
		expr = twinloUpstreamParamVideoFalse.ReplaceAllString(expr, `u("video_input") != "video"`)
		expr = twinloUpstreamParamBilling.ReplaceAllString(expr, `u("$1")`)
		// Request parameters such as resolution are usage facts of the plugin.
		expr = twinloUpstreamParamPlain.ReplaceAllString(expr, `u("$1")`)
		return rewriteTiers(expr, func(cost string) (string, error) {
			if match := twinloUpstreamTokenTier.FindStringSubmatch(cost); match != nil {
				perMillion, _ := strconv.ParseFloat(match[2], 64)
				return `u("tokens") * ` + formatNumber(roundPrice(perMillion*k)) + ` / 1000000`, nil
			}
			if prices, ok := twinloUpstreamSecondPrices(cost); ok {
				terms := make([]string, 0, len(prices))
				for _, price := range prices {
					terms = append(terms, `u("`+price.fact+`") * `+formatNumber(roundPrice(price.price*k)))
				}
				return strings.Join(terms, " + "), nil
			}
			return "", fmt.Errorf("unsupported video tier cost %q", strings.TrimSpace(cost))
		})
	}
	return rewriteTiers(expr, func(cost string) (string, error) {
		scaled := twinloUpstreamChatTerm.ReplaceAllStringFunc(cost, func(term string) string {
			parts := twinloUpstreamChatTerm.FindStringSubmatch(term)
			value, _ := strconv.ParseFloat(parts[3], 64)
			return parts[1] + parts[2] + formatNumber(roundPrice(value*k))
		})
		scaled = twinloUpstreamFixed.ReplaceAllStringFunc(scaled, func(term string) string {
			parts := twinloUpstreamFixed.FindStringSubmatch(term)
			value, _ := strconv.ParseFloat(parts[1], 64)
			return "fixed(" + formatNumber(roundPrice(value*k)) + ")"
		})
		return strings.TrimSpace(scaled), nil
	})
}

// twinloUpstreamOurPrice is the pricing to write for one model.
type twinloUpstreamOurPrice struct {
	mode            string // ratio, tiered_expr or price
	expr            string
	ratio           float64
	completionRatio float64
	price           float64
	// Ratio mode: upstream's cache prices, nil when it sets none.
	cacheRatio       *float64
	createCacheRatio *float64
}

func (p twinloUpstreamOurPrice) describe() string {
	switch p.mode {
	case billing_setting.BillingModeTieredExpr:
		return p.expr
	case "price":
		return fmt.Sprintf("$%s / request", formatNumber(p.price))
	default:
		text := fmt.Sprintf("model ratio %s, completion ratio %s", formatNumber(p.ratio), formatNumber(p.completionRatio))
		if p.cacheRatio != nil {
			text += ", cache ratio " + formatNumber(*p.cacheRatio)
		}
		if p.createCacheRatio != nil {
			text += ", cache write ratio " + formatNumber(*p.createCacheRatio)
		}
		return text + fmt.Sprintf(" ($%s / 1M input tokens)", formatNumber(roundPrice(p.ratio*1e6/common.QuotaPerUnit)))
	}
}

func describeTwinloUpstreamEntry(entry twinloUpstreamPricingEntry) string {
	if entry.BillingMode == billing_setting.BillingModeTieredExpr && entry.BillingExpr != "" {
		return entry.BillingExpr
	}
	if entry.QuotaType == 1 {
		return fmt.Sprintf("model price %s", formatNumber(entry.ModelPrice))
	}
	text := fmt.Sprintf("model ratio %s, completion ratio %s", formatNumber(entry.ModelRatio), formatNumber(entry.CompletionRatio))
	if entry.CacheRatio != nil {
		text += ", cache ratio " + formatNumber(*entry.CacheRatio)
	}
	if entry.CreateCacheRatio != nil {
		text += ", cache write ratio " + formatNumber(*entry.CreateCacheRatio)
	}
	return text
}

func convertTwinloUpstreamPrice(entry twinloUpstreamPricingEntry, video bool, factor twinloUpstreamPriceFactor) (twinloUpstreamOurPrice, error) {
	if entry.BillingMode == billing_setting.BillingModeTieredExpr && strings.TrimSpace(entry.BillingExpr) != "" {
		expr, err := convertTwinloUpstreamExpr(entry.BillingExpr, video, factor)
		if err != nil {
			return twinloUpstreamOurPrice{}, err
		}
		return twinloUpstreamOurPrice{mode: billing_setting.BillingModeTieredExpr, expr: expr}, nil
	}
	if entry.QuotaType == 1 {
		return twinloUpstreamOurPrice{mode: "price", price: roundPrice(entry.ModelPrice * factor.usdPerNominal)}, nil
	}
	// money per 1M tokens in upstream nominal units
	perMillion := entry.ModelRatio * 1e6 / factor.theirQPU
	if video {
		return twinloUpstreamOurPrice{
			mode: billing_setting.BillingModeTieredExpr,
			expr: `tier("base", u("tokens") * ` + formatNumber(roundPrice(perMillion*factor.usdPerNominal)) + ` / 1000000)`,
		}, nil
	}
	ratio := perMillion * factor.usdPerNominal * common.QuotaPerUnit / 1e6
	return twinloUpstreamOurPrice{
		mode:             billing_setting.BillingModeRatio,
		ratio:            math.Round(ratio*1e9) / 1e9,
		completionRatio:  entry.CompletionRatio,
		cacheRatio:       entry.CacheRatio,
		createCacheRatio: entry.CreateCacheRatio,
	}, nil
}

// optionJSONMap reads a JSON map option as it is stored.
func optionJSONMap[T any](key string) map[string]T {
	common.OptionMapRWMutex.RLock()
	raw := common.OptionMap[key]
	common.OptionMapRWMutex.RUnlock()
	out := map[string]T{}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

func twinloUpstreamVideoPlugin(channel *model.Channel) *jsplugin.LoadedPlugin {
	if channel == nil || channel.Type != constant.ChannelTypeTaskPlugin {
		return nil
	}
	plugin, ok := jsplugin.DefaultRegistry.GetIgnoringMasterSwitch(channel.GetSetting().TaskPluginKey)
	if !ok {
		return nil
	}
	return plugin
}

func loadTwinloUpstreamChannel(id int) *model.Channel {
	if id <= 0 {
		return nil
	}
	channel, err := model.GetChannelById(id, true)
	if err != nil {
		return nil
	}
	return channel
}

func setChannelModels(channel *model.Channel, models []string) (bool, error) {
	origin := normalizeModelNames(channel.GetModels())
	next := normalizeModelNames(models)
	if slices.Equal(origin, next) {
		return false, nil
	}
	channel.Models = strings.Join(next, ",")
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).Update("models", channel.Models).Error; err != nil {
		return false, err
	}
	if err := channel.UpdateAbilities(nil); err != nil {
		return true, err
	}
	model.BumpSyncTopic(model.SyncTopicChannels)
	return true, nil
}

// runTwinloUpstreamSync performs one sync and records it.
func runTwinloUpstreamSync(trigger string) (*twinloUpstreamRun, error) {
	twinloUpstreamSyncMutex.Lock()
	defer twinloUpstreamSyncMutex.Unlock()
	run := &twinloUpstreamRun{Time: common.GetTimestamp(), Trigger: trigger, Changes: []string{}}
	err := doTwinloUpstreamSync(run)
	run.Ok = err == nil
	if err != nil {
		run.Error = err.Error()
	}
	recordTwinloUpstreamRun(run)
	return run, err
}

func doTwinloUpstreamSync(run *twinloUpstreamRun) error {
	cfg := twinlo_setting.GetTwinloUpstreamSetting()
	chatChannel := loadTwinloUpstreamChannel(cfg.ChatChannelId)
	var videoChannels []*model.Channel
	for _, id := range cfg.VideoChannelIds() {
		if channel := loadTwinloUpstreamChannel(id); channel != nil {
			videoChannels = append(videoChannels, channel)
		}
	}
	source := chatChannel
	if source == nil && len(videoChannels) > 0 {
		source = videoChannels[0]
	}
	if source == nil {
		return errors.New("set an upstream chat or video channel first")
	}
	baseURL := strings.TrimRight(source.GetBaseURL(), "/")
	key := twinloUpstreamChannelKey(source)
	if baseURL == "" || key == "" {
		return errors.New("the upstream channel has no base URL or key")
	}

	baseFactor, err := twinloUpstreamFactor(baseURL, cfg)
	if err != nil {
		return err
	}
	run.UpstreamCurrency = baseFactor.currency
	discounts, discountError := readTwinloUpstreamDiscounts(baseURL, key, cfg)
	run.DiscountsRead, run.DiscountError = discounts != nil, discountError
	if discounts != nil && discounts.hasBalance {
		balance := roundPrice(discounts.quota / baseFactor.theirQPU * baseFactor.perUnit)
		used := roundPrice(discounts.usedQuota / baseFactor.theirQPU * baseFactor.perUnit)
		run.UpstreamBalance, run.UpstreamUsed = &balance, &used
		checkTwinloUpstreamBalance(cfg, balance, baseFactor.currency)
	}
	modelsBody, err := twinloUpstreamHTTPGet(baseURL+"/v1/models", key)
	if err != nil {
		return err
	}
	available, err := parseOpenAIModelIDs(modelsBody)
	if err != nil {
		return fmt.Errorf("upstream models: %w", err)
	}
	pricingBody, err := twinloUpstreamHTTPGet(baseURL+"/api/pricing", "")
	if err != nil {
		return err
	}
	var pricing struct {
		Data []twinloUpstreamPricingEntry `json:"data"`
	}
	if err := json.Unmarshal(pricingBody, &pricing); err != nil {
		return fmt.Errorf("upstream pricing: %w", err)
	}
	prices := make(map[string]twinloUpstreamPricingEntry, len(pricing.Data))
	for _, entry := range pricing.Data {
		prices[entry.ModelName] = entry
	}

	// Each video model goes to the first video channel whose plugin serves it.
	videoServer := map[string]int{} // model -> index into videoChannels
	videoSchemas := make([]map[string]jsplugin.UsageFieldSchema, len(videoChannels))
	for i, channel := range videoChannels {
		plugin := twinloUpstreamVideoPlugin(channel)
		if plugin == nil {
			continue
		}
		videoSchemas[i] = plugin.Meta.UsageSchema
		for _, name := range plugin.Meta.Models {
			if _, taken := videoServer[name]; !taken {
				videoServer[name] = i
			}
		}
	}
	firstVideoChannelId := 0
	if len(videoChannels) > 0 {
		firstVideoChannelId = videoChannels[0].Id
	}

	status := map[string]string{}
	for name, value := range cfg.ModelStatus {
		status[name] = value
	}
	chatOffered := map[string]bool{}
	if chatChannel != nil {
		for _, name := range chatChannel.GetModels() {
			chatOffered[name] = true
		}
	}
	videoOffered := map[string]bool{}
	for _, channel := range videoChannels {
		for _, name := range channel.GetModels() {
			videoOffered[name] = true
		}
	}

	modelRatio := optionJSONMap[float64]("ModelRatio")
	completionRatio := optionJSONMap[float64]("CompletionRatio")
	modelPrice := optionJSONMap[float64]("ModelPrice")
	cacheRatio := optionJSONMap[float64]("CacheRatio")
	createCacheRatio := optionJSONMap[float64]("CreateCacheRatio")
	billingMode := optionJSONMap[string]("billing_setting." + billing_setting.BillingModeField)
	billingExpr := optionJSONMap[string]("billing_setting." + billing_setting.BillingExprField)
	priceChanged := false

	availableSet := map[string]bool{}
	var chatListed, videoListed []string
	videoListedBy := make([][]string, len(videoChannels))
	for _, name := range available {
		availableSet[name] = true
		entry, priced := prices[name]
		server, served := videoServer[name]
		video := served || strings.Contains(entry.BillingExpr, "_billing.") || strings.Contains(strings.ToLower(name), "seedance") ||
			twinloUpstreamPricedPerSecond(entry.BillingExpr)
		var videoSchema map[string]jsplugin.UsageFieldSchema
		if served {
			videoSchema = videoSchemas[server]
		}
		item := twinloUpstreamModel{Name: name, Kind: "chat", Available: true}
		multiplier, own := twinloUpstreamMultiplier(cfg, name)
		item.Multiplier, item.OwnMultiplier = multiplier, own
		factor := baseFactor.withMultiplier(multiplier)
		if discounts != nil {
			item.UpstreamGroup, item.UpstreamDiscount = discounts.forModel(name)
		}
		if video {
			item.Kind = "video"
			item.Supported = served
			item.ChannelId = firstVideoChannelId
			if served {
				item.ChannelId = videoChannels[server].Id
			}
			if !item.Supported {
				item.Problem = "the video plugin does not serve this model"
			}
		} else {
			item.Supported = chatChannel != nil
			item.ChannelId = cfg.ChatChannelId
			if !item.Supported {
				item.Problem = "no chat channel is set"
			}
		}
		// First sight: keep what the channel already offers, park the rest.
		if _, known := status[name]; !known {
			offered := (video && videoOffered[name]) || (!video && chatOffered[name])
			if offered {
				status[name] = twinloUpstreamStatusListed
			} else {
				status[name] = twinloUpstreamStatusPending
				run.Changes = append(run.Changes, "new model pending: "+name)
			}
		}
		item.Status = status[name]

		if !priced {
			item.Problem = "upstream lists no price for this model"
		} else {
			item.UpstreamFmt = describeTwinloUpstreamEntry(entry)
			item.Prices, item.PeakHours = twinloUpstreamPriceLines(entry, video, factor)
			ours, convErr := convertTwinloUpstreamPrice(entry, video, factor)
			if convErr == nil && ours.mode == billing_setting.BillingModeTieredExpr {
				if unknown, _ := billingexpr.TwinloUnknownNames(ours.expr); len(unknown) > 0 {
					// e.g. per-second video prices: written as is they would be
					// upstream's own amounts, and billing could not run them.
					convErr = fmt.Errorf("upstream prices with %s, which our billing does not support", strings.Join(unknown, ", "))
				} else if _, compileErr := billingexpr.CompileFromCache(ours.expr); compileErr != nil {
					convErr = compileErr
				} else if video && videoSchema != nil && !billing_setting.TaskExprCompatible(ours.expr, videoSchema) {
					convErr = errors.New("the converted price does not fit the video plugin's usage facts")
				}
			}
			if convErr != nil {
				item.Problem = "price not converted: " + convErr.Error()
			} else {
				item.OurFmt = ours.describe()
				if applyTwinloUpstreamPrice(name, ours, twinloUpstreamPriceMaps{modelRatio, completionRatio, modelPrice, cacheRatio, createCacheRatio, billingMode, billingExpr}) {
					item.Changed = true
					priceChanged = true
					run.Changes = append(run.Changes, "price updated: "+name)
				}
			}
		}

		if item.Status == twinloUpstreamStatusListed && item.Supported && item.Problem == "" {
			if video {
				videoListed = append(videoListed, name)
				videoListedBy[server] = append(videoListedBy[server], name)
			} else {
				chatListed = append(chatListed, name)
			}
		}
		run.Models = append(run.Models, item)
	}
	// Models we track that upstream no longer offers our token.
	for name, value := range status {
		if availableSet[name] {
			continue
		}
		run.Models = append(run.Models, twinloUpstreamModel{Name: name, Status: value, Problem: "upstream no longer offers this model to our token"})
		if chatOffered[name] || videoOffered[name] {
			run.Changes = append(run.Changes, "removed from channel, no longer offered upstream: "+name)
		}
	}
	sort.Slice(run.Models, func(i, j int) bool { return run.Models[i].Name < run.Models[j].Name })

	if priceChanged {
		values := map[string]string{}
		for key, value := range map[string]any{
			"ModelRatio":       modelRatio,
			"CompletionRatio":  completionRatio,
			"ModelPrice":       modelPrice,
			"CacheRatio":       cacheRatio,
			"CreateCacheRatio": createCacheRatio,
			"billing_setting." + billing_setting.BillingModeField: billingMode,
			"billing_setting." + billing_setting.BillingExprField: billingExpr,
		} {
			encoded, err := json.Marshal(value)
			if err != nil {
				return err
			}
			values[key] = string(encoded)
		}
		if err := model.UpdateOptionsBulk(values); err != nil {
			return fmt.Errorf("save prices: %w", err)
		}
	}
	if err := saveTwinloUpstreamStatus(status); err != nil {
		return err
	}

	pairs := []struct {
		channel *model.Channel
		models  []string
	}{{chatChannel, chatListed}}
	for i, channel := range videoChannels {
		pairs = append(pairs, struct {
			channel *model.Channel
			models  []string
		}{channel, videoListedBy[i]})
	}
	for _, pair := range pairs {
		if pair.channel == nil {
			continue
		}
		changed, err := setChannelModels(pair.channel, pair.models)
		if err != nil {
			return fmt.Errorf("update channel #%d models: %w", pair.channel.Id, err)
		}
		if changed {
			run.Changes = append(run.Changes, fmt.Sprintf("channel #%d now offers: %s", pair.channel.Id, strings.Join(normalizeModelNames(pair.models), ", ")))
		}
	}
	for i := range run.Models {
		item := &run.Models[i]
		if item.Kind == "video" {
			item.InChannel = slices.Contains(videoListed, item.Name)
		} else if item.Kind == "chat" {
			item.InChannel = slices.Contains(chatListed, item.Name)
		}
	}
	return nil
}

// applyTwinloUpstreamPrice writes one model's price into the option maps and
// reports whether anything changed.
// twinloUpstreamPriceMaps are the pricing options the sync writes, as maps.
type twinloUpstreamPriceMaps struct {
	modelRatio, completionRatio, modelPrice, cacheRatio, createCacheRatio map[string]float64
	billingMode, billingExpr                                              map[string]string
}

func applyTwinloUpstreamPrice(name string, ours twinloUpstreamOurPrice, maps twinloUpstreamPriceMaps) bool {
	modelRatio, completionRatio, modelPrice := maps.modelRatio, maps.completionRatio, maps.modelPrice
	billingMode, billingExpr := maps.billingMode, maps.billingExpr
	changed := false
	setString := func(m map[string]string, value string) {
		if m[name] != value {
			m[name] = value
			changed = true
		}
	}
	setFloat := func(m map[string]float64, value float64) {
		if old, ok := m[name]; !ok || math.Abs(old-value) > 1e-12 {
			m[name] = value
			changed = true
		}
	}
	drop := func(m map[string]float64) {
		if _, ok := m[name]; ok {
			delete(m, name)
			changed = true
		}
	}
	// Cache prices are ratios of a ratio-mode price; an expression prices
	// cached tokens itself.
	setCache := func(m map[string]float64, value *float64) {
		if value != nil && ours.mode == billing_setting.BillingModeRatio {
			setFloat(m, *value)
		} else {
			drop(m)
		}
	}
	setCache(maps.cacheRatio, ours.cacheRatio)
	setCache(maps.createCacheRatio, ours.createCacheRatio)
	switch ours.mode {
	case billing_setting.BillingModeTieredExpr:
		setString(billingMode, billing_setting.BillingModeTieredExpr)
		setString(billingExpr, ours.expr)
	case "price":
		if _, ok := billingExpr[name]; ok {
			delete(billingExpr, name)
			changed = true
		}
		setString(billingMode, billing_setting.BillingModeRatio)
		setFloat(modelPrice, ours.price)
	default:
		if _, ok := billingExpr[name]; ok {
			delete(billingExpr, name)
			changed = true
		}
		setString(billingMode, billing_setting.BillingModeRatio)
		drop(modelPrice)
		setFloat(modelRatio, ours.ratio)
		setFloat(completionRatio, ours.completionRatio)
	}
	return changed
}

func saveTwinloUpstreamStatus(status map[string]string) error {
	encoded, err := json.Marshal(status)
	if err != nil {
		return err
	}
	return model.UpdateOption("twinlo_upstream.model_status", string(encoded))
}

func recordTwinloUpstreamRun(run *twinloUpstreamRun) {
	var runs []twinloUpstreamRun
	_ = json.Unmarshal([]byte(twinlo_setting.GetTwinloUpstreamSetting().Runs), &runs)
	encoded, err := json.Marshal(appendTwinloUpstreamRun(runs, *run))
	if err != nil {
		return
	}
	if err := model.UpdateOption("twinlo_upstream.runs", string(encoded)); err != nil {
		common.SysError("twinlo upstream sync: save run: " + err.Error())
	}
}

// appendTwinloUpstreamRun puts run first. Only the newest successful run keeps
// its model table, so a failed sync (upstream unreachable) leaves the last good
// table on the page; that run is never trimmed off however many runs fail.
func appendTwinloUpstreamRun(runs []twinloUpstreamRun, run twinloUpstreamRun) []twinloUpstreamRun {
	runs = append([]twinloUpstreamRun{run}, runs...)
	good := -1
	for i := range runs {
		if good < 0 && runs[i].Ok {
			good = i
			continue
		}
		runs[i].Models = nil
	}
	if len(runs) > twinloUpstreamMaxRuns {
		if good >= twinloUpstreamMaxRuns {
			runs = append(runs[:twinloUpstreamMaxRuns-1], runs[good])
		} else {
			runs = runs[:twinloUpstreamMaxRuns]
		}
	}
	return runs
}

// twinloUpstreamSyncHandler runs the sync as a scheduled system task, so a
// database lease keeps two masters (as during a blue-green switch) from
// syncing at once, and each run is recorded with the other system tasks.
type twinloUpstreamSyncHandler struct{}

const twinloUpstreamSyncTaskType = "twinlo_upstream_sync"

func (twinloUpstreamSyncHandler) Type() string { return twinloUpstreamSyncTaskType }

func (twinloUpstreamSyncHandler) Enabled() bool {
	return twinlo_setting.GetTwinloUpstreamSetting().Enabled
}

func (twinloUpstreamSyncHandler) Interval() time.Duration {
	return time.Duration(max(twinlo_setting.GetTwinloUpstreamSetting().IntervalMinutes, 5)) * time.Minute
}

func (twinloUpstreamSyncHandler) NewPayload() any { return nil }

func (twinloUpstreamSyncHandler) Run(ctx context.Context, task *model.SystemTask, runnerID string) {
	run, err := runTwinloUpstreamSync("auto")
	status := model.SystemTaskStatusSucceeded
	if err != nil {
		status = model.SystemTaskStatusFailed
		common.SysError("twinlo upstream sync: " + err.Error())
	}
	changes := 0
	if run != nil {
		changes = len(run.Changes)
	}
	finishSystemTaskHandler(task, runnerID, status, map[string]int{"changes": changes}, err)
}

// RegisterTwinloSystemTasks adds Twinlo's scheduled jobs to the system task runner.
func RegisterTwinloSystemTasks() {
	service.RegisterSystemTaskHandler(twinloUpstreamSyncHandler{})
	registerTwinloUpstreamBillTask()
}

// GetTwinloUpstreamSync returns the settings, the newest model table and the runs.
func GetTwinloUpstreamSync(c *gin.Context) {
	cfg := twinlo_setting.GetTwinloUpstreamSetting()
	var runs []twinloUpstreamRun
	_ = json.Unmarshal([]byte(cfg.Runs), &runs)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"enabled":                cfg.Enabled,
			"chat_channel_id":        cfg.ChatChannelId,
			"video_channel_id":       cfg.VideoChannelId,
			"more_video_channel_ids": cfg.MoreVideoChannelIds,
			"usd_rate":               cfg.UsdRate,
			"price_multiplier":       cfg.PriceMultiplier,
			"interval_minutes":       cfg.IntervalMinutes,
			"upstream_user_id":       cfg.UpstreamUserId,
			"access_token_set":       strings.TrimSpace(cfg.AccessTokenSecret) != "",
			"balance_alert":          cfg.BalanceAlert,
			"runs":                   runs,
		},
	})
}

// RunTwinloUpstreamSync syncs now.
func RunTwinloUpstreamSync(c *gin.Context) {
	run, err := runTwinloUpstreamSync("manual")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error(), "data": run})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": run})
}

// SetTwinloUpstreamModelStatus lists, parks or hides one model, then syncs so the
// channels follow.
func SetTwinloUpstreamModelStatus(c *gin.Context) {
	var request struct {
		Model  string `json:"model"`
		Status string `json:"status"`
	}
	if err := common.DecodeJson(c.Request.Body, &request); err != nil || strings.TrimSpace(request.Model) == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	switch request.Status {
	case twinloUpstreamStatusListed, twinloUpstreamStatusPending, twinloUpstreamStatusHidden:
	default:
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	status := map[string]string{}
	for name, value := range twinlo_setting.GetTwinloUpstreamSetting().ModelStatus {
		status[name] = value
	}
	status[strings.TrimSpace(request.Model)] = request.Status
	if err := saveTwinloUpstreamStatus(status); err != nil {
		common.ApiError(c, err)
		return
	}
	RunTwinloUpstreamSync(c)
}
