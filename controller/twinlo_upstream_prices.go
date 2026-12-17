package controller

// Twinlo: lay an upstream price out for the admin page, and set a model's own
// price multiplier.

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/twinlo_setting"

	"github.com/gin-gonic/gin"
)

var (
	twinloUpstreamTierName  = regexp.MustCompile(`tier\(\s*"([^"]*)"\s*,`)
	twinloUpstreamChatPrice = regexp.MustCompile(`\b(p|c|cr|cc|cc1h|cc12h)\s*\*\s*([0-9]+(?:\.[0-9]+)?)`)
	twinloUpstreamPeak      = regexp.MustCompile(`weekday\("([^"]+)"\)\s*>=\s*(\d)\s*&&\s*weekday\("[^"]+"\)\s*<\s*(\d)\s*&&\s*hour\("[^"]+"\)\s*>=\s*(\d+)\s*&&\s*hour\("[^"]+"\)\s*<\s*(\d+)\s*\?\s*([0-9]+(?:\.[0-9]+)?)\s*:\s*1\b`)
)

var twinloUpstreamChatColumn = map[string]string{
	"p":     "input",
	"c":     "output",
	"cr":    "cache_read",
	"cc":    "cache_write",
	"cc1h":  "cache_write_1h",
	"cc12h": "cache_write_12h",
}

// twinloUpstreamTiers returns each tier's name and cost, in order.
func twinloUpstreamTiers(expr string) ([]string, []string, error) {
	var costs []string
	if _, err := rewriteTiers(expr, func(cost string) (string, error) {
		costs = append(costs, cost)
		return cost, nil
	}); err != nil {
		return nil, nil, err
	}
	var names []string
	for _, match := range twinloUpstreamTierName.FindAllStringSubmatch(expr, -1) {
		names = append(names, match[1])
	}
	if len(names) != len(costs) {
		return nil, nil, strconv.ErrSyntax
	}
	return names, costs, nil
}

// twinloUpstreamVideoRow reads a video tier name such as "1080p_video" or
// "no_video_input" as a resolution and whether a reference video is given.
func twinloUpstreamVideoRow(name string) (row, column string) {
	switch name {
	case "video_input":
		return "", "video_tokens"
	case "no_video_input", "base":
		return "", "tokens"
	}
	if strings.HasSuffix(name, "_video") {
		return strings.TrimSuffix(name, "_video"), "video_tokens"
	}
	return name, "tokens"
}

// twinloUpstreamPriceLines lays a model's upstream price and ours out as lines.
// It returns nothing when the price has a shape it does not know.
func twinloUpstreamPriceLines(entry twinloUpstreamPricingEntry, video bool, factor twinloUpstreamPriceFactor) ([]twinloUpstreamPriceLine, []twinloUpstreamPeakHours) {
	k := factor.usdPerNominal
	line := func(row, column string, upstream float64) twinloUpstreamPriceLine {
		return twinloUpstreamPriceLine{Row: row, Column: column, Upstream: roundPrice(upstream), Ours: roundPrice(upstream * k)}
	}
	if entry.BillingMode != billing_setting.BillingModeTieredExpr || strings.TrimSpace(entry.BillingExpr) == "" {
		if entry.QuotaType == 1 {
			return []twinloUpstreamPriceLine{line("", "request", entry.ModelPrice)}, nil
		}
		input := entry.ModelRatio * 1e6 / factor.theirQPU
		if video {
			return []twinloUpstreamPriceLine{line("", "tokens", input)}, nil
		}
		lines := []twinloUpstreamPriceLine{line("", "input", input), line("", "output", input*entry.CompletionRatio)}
		if entry.CacheRatio != nil {
			lines = append(lines, line("", "cache_read", input**entry.CacheRatio))
		}
		if entry.CreateCacheRatio != nil {
			lines = append(lines, line("", "cache_write", input**entry.CreateCacheRatio))
		}
		return lines, nil
	}

	names, costs, err := twinloUpstreamTiers(entry.BillingExpr)
	if err != nil || len(names) == 0 {
		return nil, nil
	}
	var lines []twinloUpstreamPriceLine
	for i, cost := range costs {
		if video {
			if prices, ok := twinloUpstreamSecondPrices(cost); ok {
				// Priced per second: the tier names the resolution.
				row := ""
				if len(names) > 1 {
					row = names[i]
				}
				for _, price := range prices {
					lines = append(lines, line(row, price.fact, price.price))
				}
				continue
			}
			match := twinloUpstreamTokenTier.FindStringSubmatch(cost)
			if match == nil {
				return nil, nil
			}
			value, _ := strconv.ParseFloat(match[2], 64)
			row, column := twinloUpstreamVideoRow(names[i])
			lines = append(lines, line(row, column, value))
			continue
		}
		row := ""
		if len(names) > 1 {
			row = names[i]
		}
		terms := twinloUpstreamChatPrice.FindAllStringSubmatch(cost, -1)
		if len(terms) == 0 {
			return nil, nil
		}
		for _, term := range terms {
			value, _ := strconv.ParseFloat(term[2], 64)
			lines = append(lines, line(row, twinloUpstreamChatColumn[term[1]], value))
		}
		if fixed := twinloUpstreamFixed.FindStringSubmatch(cost); fixed != nil {
			value, _ := strconv.ParseFloat(fixed[1], 64)
			lines = append(lines, line(row, "request", value))
		}
	}

	var peaks []twinloUpstreamPeakHours
	for _, match := range twinloUpstreamPeak.FindAllStringSubmatch(entry.BillingExpr, -1) {
		atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
		factorValue, _ := strconv.ParseFloat(match[6], 64)
		peaks = append(peaks, twinloUpstreamPeakHours{
			TimeZone:    match[1],
			WeekdayFrom: atoi(match[2]),
			WeekdayTo:   atoi(match[3]),
			HourFrom:    atoi(match[4]),
			HourTo:      atoi(match[5]),
			Factor:      factorValue,
		})
	}
	return lines, peaks
}

// SetTwinloUpstreamModelMultiplier sets or clears one model's own price
// multiplier, then syncs so its price follows.
func SetTwinloUpstreamModelMultiplier(c *gin.Context) {
	var request struct {
		Model      string  `json:"model"`
		Multiplier float64 `json:"multiplier"` // 0 clears it
	}
	name := ""
	if err := common.DecodeJson(c.Request.Body, &request); err == nil {
		name = strings.TrimSpace(request.Model)
	}
	if name == "" || request.Multiplier < 0 || request.Multiplier > 100 || (request.Multiplier > 0 && request.Multiplier < 0.01) {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	multipliers := map[string]float64{}
	for key, value := range twinlo_setting.GetTwinloUpstreamSetting().ModelMultiplier {
		multipliers[key] = value
	}
	if request.Multiplier == 0 {
		delete(multipliers, name)
	} else {
		multipliers[name] = request.Multiplier
	}
	encoded, err := json.Marshal(multipliers)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.UpdateOption("twinlo_upstream.model_multiplier", string(encoded)); err != nil {
		common.ApiError(c, err)
		return
	}
	RunTwinloUpstreamSync(c)
}
