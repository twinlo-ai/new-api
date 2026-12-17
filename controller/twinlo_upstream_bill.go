package controller

// Twinlo: the upstream bill. Every few minutes the logs of our account on
// upstream (what upstream charges us, for every key of the account, also keys
// used outside this gateway) are copied here, so administrators can see what
// was spent by day, model and key.
//
// Upstream numbers its log rows by position, not by a stable id, so a run
// fetches a fixed time window again whole and replaces it: from a little
// before the newest stored log up to a few seconds ago.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/twinlo_setting"

	"github.com/gin-gonic/gin"
)

const (
	twinloBillOverlapSeconds = 600  // logs written late, e.g. a refund settling a task
	twinloBillSettleSeconds  = 5    // logs newer than this wait for the next run
	twinloBillPageSize       = 100  // upstream's largest page
	twinloBillMaxPages       = 5000 // half a million logs a run at most
)

// Beijing time has no daylight saving; a fixed zone needs no tz database.
var twinloBillZone = time.FixedZone("UTC+8", 8*3600)

var twinloBillMutex sync.Mutex

type twinloUpstreamLogItem struct {
	CreatedAt        int64  `json:"created_at"`
	Type             int    `json:"type"`
	ModelName        string `json:"model_name"`
	TokenName        string `json:"token_name"`
	Group            string `json:"group"`
	Quota            int64  `json:"quota"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	UseTime          int    `json:"use_time"`
	RequestId        string `json:"request_id"`
	Content          string `json:"content"`
	Other            string `json:"other"`
}

func twinloBillDay(ts int64) string {
	return time.Unix(ts, 0).In(twinloBillZone).Format("2006-01-02")
}

// twinloUpstreamBaseURL is the upstream address of the sync's channels.
func twinloUpstreamBaseURL(cfg *twinlo_setting.TwinloUpstreamSetting) (string, error) {
	source := loadTwinloUpstreamChannel(cfg.ChatChannelId)
	if source == nil {
		for _, id := range cfg.VideoChannelIds() {
			if source = loadTwinloUpstreamChannel(id); source != nil {
				break
			}
		}
	}
	if source == nil {
		return "", errors.New("set an upstream chat or video channel first")
	}
	baseURL := strings.TrimRight(source.GetBaseURL(), "/")
	if baseURL == "" {
		return "", errors.New("the upstream channel has no base URL")
	}
	return baseURL, nil
}

// runTwinloUpstreamBill copies the upstream logs of the window not yet
// settled here and returns how many it stored.
func runTwinloUpstreamBill() (int, error) {
	twinloBillMutex.Lock()
	defer twinloBillMutex.Unlock()
	stored, err := doTwinloUpstreamBill()
	message := ""
	if err != nil {
		message = err.Error()
	}
	_ = model.UpdateOption("twinlo_upstream.bill_error", message)
	if err == nil {
		_ = model.UpdateOption("twinlo_upstream.bill_synced_at", strconv.FormatInt(common.GetTimestamp(), 10))
	}
	return stored, err
}

func doTwinloUpstreamBill() (int, error) {
	cfg := twinlo_setting.GetTwinloUpstreamSetting()
	token := strings.TrimSpace(cfg.AccessTokenSecret)
	if cfg.UpstreamUserId <= 0 || token == "" {
		return 0, errors.New("set the upstream user id and access token first")
	}
	baseURL, err := twinloUpstreamBaseURL(cfg)
	if err != nil {
		return 0, err
	}
	factor, err := twinloUpstreamFactor(baseURL, cfg)
	if err != nil {
		return 0, err
	}
	latest, err := model.LatestTwinloUpstreamLogTime()
	if err != nil {
		return 0, err
	}
	from := int64(0)
	if latest > 0 {
		from = latest - twinloBillOverlapSeconds
	}
	to := common.GetTimestamp() - twinloBillSettleSeconds

	var rows []model.TwinloUpstreamLog
	total := -1
	for page := 1; page <= twinloBillMaxPages; page++ {
		query := url.Values{}
		query.Set("p", strconv.Itoa(page))
		query.Set("page_size", strconv.Itoa(twinloBillPageSize))
		query.Set("type", "0")
		query.Set("start_timestamp", strconv.FormatInt(from, 10))
		query.Set("end_timestamp", strconv.FormatInt(to, 10))
		var result struct {
			Total int                     `json:"total"`
			Items []twinloUpstreamLogItem `json:"items"`
		}
		if err := twinloUpstreamAccountGet(baseURL, "/api/log/self?"+query.Encode(), cfg.UpstreamUserId, token, &result); err != nil {
			return 0, err
		}
		if total < 0 {
			total = result.Total
		}
		for _, item := range result.Items {
			rows = append(rows, twinloBillRow(item, factor))
		}
		if len(result.Items) < twinloBillPageSize || len(rows) >= total {
			break
		}
	}
	// The window is closed at `to`, so its logs do not move while it is read;
	// a short read means a page went missing and nothing is replaced.
	if len(rows) != total {
		return 0, fmt.Errorf("upstream listed %d logs but %d were read", total, len(rows))
	}
	if err := model.ReplaceTwinloUpstreamLogs(from, to, rows); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func twinloBillRow(item twinloUpstreamLogItem, factor twinloUpstreamPriceFactor) model.TwinloUpstreamLog {
	var other struct {
		TaskId string `json:"task_id"`
	}
	_ = json.Unmarshal([]byte(item.Other), &other)
	content := item.Content
	if len(content) > 2000 {
		content = content[:2000]
	}
	return model.TwinloUpstreamLog{
		CreatedAt:        item.CreatedAt,
		Day:              twinloBillDay(item.CreatedAt),
		Type:             item.Type,
		ModelName:        item.ModelName,
		TokenName:        item.TokenName,
		GroupName:        item.Group,
		Quota:            item.Quota,
		Amount:           roundPrice(float64(item.Quota) / factor.theirQPU * factor.perUnit),
		PromptTokens:     item.PromptTokens,
		CompletionTokens: item.CompletionTokens,
		UseTime:          item.UseTime,
		RequestId:        item.RequestId,
		TaskId:           other.TaskId,
		Content:          content,
	}
}

// twinloBillRange reads start_day / end_day (YYYY-MM-DD), the last 30 days by
// default.
func twinloBillRange(c *gin.Context) (string, string) {
	today := time.Now().In(twinloBillZone)
	from, to := c.Query("start_day"), c.Query("end_day")
	if _, err := time.Parse("2006-01-02", to); err != nil {
		to = today.Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", from); err != nil {
		from = today.AddDate(0, 0, -29).Format("2006-01-02")
	}
	return from, to
}

// GetTwinloUpstreamBill returns the logs of a day range grouped by day,
// model, key and type, with the currency and the last copy's state.
func GetTwinloUpstreamBill(c *gin.Context) {
	from, to := twinloBillRange(c)
	rows, err := model.TwinloUpstreamBill(from, to)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	cfg := twinlo_setting.GetTwinloUpstreamSetting()
	currency := "CNY"
	var runs []twinloUpstreamRun
	if json.Unmarshal([]byte(cfg.Runs), &runs) == nil && len(runs) > 0 && runs[0].UpstreamCurrency != "" {
		currency = runs[0].UpstreamCurrency
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"start_day": from,
		"end_day":   to,
		"currency":  currency,
		"synced_at": cfg.BillSyncedAt,
		"error":     cfg.BillError,
		"rows":      rows,
	}})
}

// GetTwinloUpstreamBillLogs returns one page of logs, newest first.
func GetTwinloUpstreamBillLogs(c *gin.Context) {
	from, to := twinloBillRange(c)
	page, _ := strconv.Atoi(c.Query("p"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	logType, _ := strconv.Atoi(c.Query("type"))
	rows, total, err := model.ListTwinloUpstreamLogs(model.TwinloUpstreamLogFilter{
		FromDay: from, ToDay: to, Model: c.Query("model"), Token: c.Query("token"), Type: logType,
		Offset: (page - 1) * pageSize, PageSize: pageSize,
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"items": rows, "total": total, "page": page, "page_size": pageSize}})
}

// SyncTwinloUpstreamBill copies the new upstream logs now.
func SyncTwinloUpstreamBill(c *gin.Context) {
	stored, err := runTwinloUpstreamBill()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"stored": stored}})
}

// twinloUpstreamBillHandler copies the logs every 5 minutes on one master
// (the system task lease), once the upstream account is set.
type twinloUpstreamBillHandler struct{}

const twinloUpstreamBillTaskType = "twinlo_upstream_bill"

func (twinloUpstreamBillHandler) Type() string { return twinloUpstreamBillTaskType }

func (twinloUpstreamBillHandler) Enabled() bool {
	cfg := twinlo_setting.GetTwinloUpstreamSetting()
	return cfg.UpstreamUserId > 0 && strings.TrimSpace(cfg.AccessTokenSecret) != ""
}

func (twinloUpstreamBillHandler) Interval() time.Duration { return 5 * time.Minute }

func (twinloUpstreamBillHandler) NewPayload() any { return nil }

func (twinloUpstreamBillHandler) Run(ctx context.Context, task *model.SystemTask, runnerID string) {
	stored, err := runTwinloUpstreamBill()
	status := model.SystemTaskStatusSucceeded
	if err != nil {
		status = model.SystemTaskStatusFailed
		common.SysError("twinlo upstream bill: " + err.Error())
	}
	finishSystemTaskHandler(task, runnerID, status, map[string]int{"stored": stored}, err)
}

func registerTwinloUpstreamBillTask() {
	service.RegisterSystemTaskHandler(twinloUpstreamBillHandler{})
}
