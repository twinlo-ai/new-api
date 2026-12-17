package controller

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTwinloUpstreamBillRow(t *testing.T) {
	// Upstream bills in yuan at 1,000,000 quota a yuan.
	factor := twinloUpstreamPriceFactor{theirQPU: 1_000_000, perUnit: 1, currency: "CNY"}
	row := twinloBillRow(twinloUpstreamLogItem{
		CreatedAt: 1797350399, // 2026-12-15 23:59:59 Beijing time, 15:59:59 UTC
		Type:      2, ModelName: "happywan", TokenName: "test", Quota: 378000,
		Other: `{"task_id":"task_abc","group_ratio":0.63}`,
	}, factor)
	require.Equal(t, "2026-12-15", row.Day)
	require.Equal(t, 0.378, row.Amount)
	require.Equal(t, "task_abc", row.TaskId)
	require.Equal(t, "2026-12-16", twinloBillDay(1797350400))
}
