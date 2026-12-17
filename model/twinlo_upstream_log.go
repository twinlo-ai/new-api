package model

// Twinlo: a copy of the upstream account's usage logs (what upstream charges
// us, every key of the account), kept so administrators can see the spending
// by day, model and key. It can always be fetched again from upstream, so it
// is left out of the frequent core backups.

import (
	"strings"

	"gorm.io/gorm"
)

type TwinloUpstreamLog struct {
	Id               int64   `json:"id" gorm:"primaryKey"`
	CreatedAt        int64   `json:"created_at" gorm:"index"`
	Day              string  `json:"day" gorm:"size:10;index"` // YYYY-MM-DD, Beijing time
	Type             int     `json:"type" gorm:"index"`
	ModelName        string  `json:"model_name" gorm:"size:191;index"`
	TokenName        string  `json:"token_name" gorm:"size:191;index"`
	GroupName        string  `json:"group" gorm:"size:191"`
	Quota            int64   `json:"quota"`
	Amount           float64 `json:"amount"` // in upstream's currency
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	UseTime          int     `json:"use_time"`
	RequestId        string  `json:"request_id" gorm:"size:96"`
	TaskId           string  `json:"task_id" gorm:"size:96"`
	Content          string  `json:"content" gorm:"type:text"`
}

func (TwinloUpstreamLog) TableName() string { return "twinlo_upstream_logs" }

// LatestTwinloUpstreamLogTime is the newest stored log's time, 0 when none.
func LatestTwinloUpstreamLogTime() (int64, error) {
	var latest int64
	err := DB.Model(&TwinloUpstreamLog{}).Select("COALESCE(MAX(created_at), 0)").Scan(&latest).Error
	return latest, err
}

// ReplaceTwinloUpstreamLogs swaps the stored logs of [from, to] for rows, in
// one transaction: upstream does not give its logs stable ids, so a window is
// fetched again whole and replaced.
func ReplaceTwinloUpstreamLogs(from, to int64, rows []TwinloUpstreamLog) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("created_at >= ? AND created_at <= ?", from, to).Delete(&TwinloUpstreamLog{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.CreateInBatches(rows, 200).Error
	})
}

// TwinloUpstreamBillRow is one group of logs: a day, model, key and type.
type TwinloUpstreamBillRow struct {
	Day       string  `json:"day"`
	ModelName string  `json:"model"`
	TokenName string  `json:"token"`
	Type      int     `json:"type"`
	Count     int64   `json:"count"`
	Quota     int64   `json:"quota"`
	Amount    float64 `json:"amount"`
}

// TwinloUpstreamBill groups the logs of [fromDay, toDay] by day, model, key
// and type.
func TwinloUpstreamBill(fromDay, toDay string) ([]TwinloUpstreamBillRow, error) {
	var rows []TwinloUpstreamBillRow
	err := DB.Model(&TwinloUpstreamLog{}).
		Select("day, model_name, token_name, type, COUNT(*) AS count, COALESCE(SUM(quota), 0) AS quota, COALESCE(SUM(amount), 0) AS amount").
		Where("day >= ? AND day <= ?", fromDay, toDay).
		Group("day, model_name, token_name, type").
		Order("day, model_name, token_name, type").
		Scan(&rows).Error
	return rows, err
}

// TwinloUpstreamLogFilter narrows the log list.
type TwinloUpstreamLogFilter struct {
	FromDay, ToDay   string
	Model, Token     string
	Type             int
	Offset, PageSize int
}

// ListTwinloUpstreamLogs returns one page of logs, newest first, and the total.
func ListTwinloUpstreamLogs(filter TwinloUpstreamLogFilter) ([]TwinloUpstreamLog, int64, error) {
	query := DB.Model(&TwinloUpstreamLog{}).Where("day >= ? AND day <= ?", filter.FromDay, filter.ToDay)
	if model := strings.TrimSpace(filter.Model); model != "" {
		query = query.Where("model_name = ?", model)
	}
	if token := strings.TrimSpace(filter.Token); token != "" {
		query = query.Where("token_name = ?", token)
	}
	if filter.Type > 0 {
		query = query.Where("type = ?", filter.Type)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []TwinloUpstreamLog
	err := query.Order("created_at DESC, id DESC").Offset(filter.Offset).Limit(filter.PageSize).Find(&rows).Error
	return rows, total, err
}
