package controller

// Twinlo: warn administrators when our upstream balance runs low.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/twinlo_setting"
)

const twinloBalanceAlertEvery = 24 * 60 * 60

// twinloBalanceAlertDue says whether a balance should be reported now, and
// whether a past report should be forgotten because the balance recovered.
func twinloBalanceAlertDue(threshold, balance float64, alertedAt, now int64) (notify bool, reset bool) {
	if threshold <= 0 {
		return false, false
	}
	if balance >= threshold {
		return false, alertedAt != 0
	}
	return alertedAt == 0 || now-alertedAt >= twinloBalanceAlertEvery, false
}

// notifyTwinloBalance tells the administrators who receive channel notices
// (the root user unless they chose otherwise), by the way each of them set.
var notifyTwinloBalance = func(render func(lang string) (string, string)) {
	service.NotifyChannelWatchers(dto.NotifyTypeChannelUpdate, render)
}

func checkTwinloUpstreamBalance(cfg *twinlo_setting.TwinloUpstreamSetting, balance float64, currency string) {
	now := common.GetTimestamp()
	notify, reset := twinloBalanceAlertDue(cfg.BalanceAlert, balance, cfg.BalanceAlertedAt, now)
	if reset {
		_ = model.UpdateOption("twinlo_upstream.balance_alerted_at", "0")
		return
	}
	if !notify {
		return
	}
	symbol := "$"
	if currency == "CNY" {
		symbol = "¥"
	}
	amount := func(value float64) string { return symbol + strconv.FormatFloat(value, 'f', 2, 64) }
	notifyTwinloBalance(func(lang string) (string, string) {
		if strings.HasPrefix(strings.ToLower(lang), "zh") {
			return "上游余额不足", fmt.Sprintf("上游账号余额 %s，已低于预警线 %s，请尽快充值，避免客户调用失败。", amount(balance), amount(cfg.BalanceAlert))
		}
		return "Upstream balance is low", fmt.Sprintf("Our upstream balance is %s, below the alert line of %s. Top it up so customer calls keep working.", amount(balance), amount(cfg.BalanceAlert))
	})
	if err := model.UpdateOption("twinlo_upstream.balance_alerted_at", strconv.FormatInt(now, 10)); err != nil {
		common.SysError("twinlo upstream sync: save balance alert time: " + err.Error())
	}
}
