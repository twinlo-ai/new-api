// Package twinlo_setting holds Twinlo-only settings.
package twinlo_setting

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/setting/config"
)

// TwinloUpstreamSetting drives the upstream model and price sync.
// DB keys: twinlo_upstream.<json field>.
type TwinloUpstreamSetting struct {
	Enabled        bool `json:"enabled"`
	ChatChannelId  int  `json:"chat_channel_id"`  // upstream channel serving chat models
	VideoChannelId int  `json:"video_channel_id"` // task plugin channel serving video models
	// More task plugin channels, comma-separated, each serving the video
	// models its plugin declares (e.g. one per vendor API).
	MoreVideoChannelIds string  `json:"more_video_channel_ids"`
	UsdRate             float64 `json:"usd_rate"`         // CNY per USD
	PriceMultiplier     float64 `json:"price_multiplier"` // applied on top of the upstream list price
	IntervalMinutes     int     `json:"interval_minutes"`
	// Per model: "listed" (offered to customers), "pending" (synced, not
	// offered yet) or "hidden" (never offered).
	ModelStatus map[string]string `json:"model_status"`
	// Per model: a price multiplier used instead of PriceMultiplier.
	ModelMultiplier map[string]float64 `json:"model_multiplier"`
	// Our account on upstream, to read the discount upstream gives us: its
	// user id and system access token. The key ends in "secret" so the
	// options API never returns it.
	UpstreamUserId    int    `json:"upstream_user_id"`
	AccessTokenSecret string `json:"access_token_secret"`
	// Notify administrators when our upstream balance falls below this
	// (in upstream's currency; 0 turns it off). BalanceAlertedAt is when the
	// last notice went out, so a low balance is reported once a day.
	BalanceAlert     float64 `json:"balance_alert"`
	BalanceAlertedAt int64   `json:"balance_alerted_at"`
	// JSON: the most recent runs, newest first.
	Runs string `json:"runs"`
	// The upstream bill (our account's logs on upstream): when it was last
	// copied, and why the last copy failed ("" when it worked).
	BillSyncedAt int64  `json:"bill_synced_at"`
	BillError    string `json:"bill_error"`
}

var twinloUpstreamSetting = TwinloUpstreamSetting{
	UsdRate:         7.2,
	PriceMultiplier: 1,
	IntervalMinutes: 60,
	ModelStatus:     map[string]string{},
	ModelMultiplier: map[string]float64{},
	Runs:            "[]",
}

func init() {
	config.GlobalConfig.Register("twinlo_upstream", &twinloUpstreamSetting)
}

// GetTwinloUpstreamSetting returns the live setting; callers must not mutate it.
func GetTwinloUpstreamSetting() *TwinloUpstreamSetting {
	return &twinloUpstreamSetting
}

// VideoChannelIds lists the video channels: VideoChannelId first, then the
// others, without duplicates or invalid ids.
func (s *TwinloUpstreamSetting) VideoChannelIds() []int {
	var ids []int
	seen := map[int]bool{}
	add := func(id int) {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	add(s.VideoChannelId)
	for _, part := range strings.Split(s.MoreVideoChannelIds, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
			add(id)
		}
	}
	return ids
}
