package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTwinloUpstreamLogsReplaceWindowAndGroup(t *testing.T) {
	require.NoError(t, DB.AutoMigrate(&TwinloUpstreamLog{}))
	t.Cleanup(func() { DB.Where("1 = 1").Delete(&TwinloUpstreamLog{}) })
	row := func(at int64, day, model, token string, logType int, quota int64) TwinloUpstreamLog {
		return TwinloUpstreamLog{CreatedAt: at, Day: day, ModelName: model, TokenName: token, Type: logType, Quota: quota, Amount: float64(quota) / 1e6}
	}
	require.NoError(t, ReplaceTwinloUpstreamLogs(0, 300, []TwinloUpstreamLog{
		row(100, "2026-12-16", "happywan", "a", 2, 400000),
		row(200, "2026-12-17", "happywan", "a", 2, 600000),
		row(250, "2026-12-17", "happywan", "a", 6, 100000),
		row(290, "2026-12-17", "qwen", "b", 2, 50000),
	}))
	// A later run fetches [200, 400] again: the rows in it are replaced, the
	// one before it stays, and nothing is counted twice.
	require.NoError(t, ReplaceTwinloUpstreamLogs(200, 400, []TwinloUpstreamLog{
		row(200, "2026-12-17", "happywan", "a", 2, 600000),
		row(250, "2026-12-17", "happywan", "a", 6, 100000),
		row(290, "2026-12-17", "qwen", "b", 2, 50000),
		row(390, "2026-12-17", "qwen", "b", 2, 50000),
	}))
	latest, err := LatestTwinloUpstreamLogTime()
	require.NoError(t, err)
	require.Equal(t, int64(390), latest)

	rows, err := TwinloUpstreamBill("2026-12-17", "2026-12-17")
	require.NoError(t, err)
	require.Equal(t, []TwinloUpstreamBillRow{
		{Day: "2026-12-17", ModelName: "happywan", TokenName: "a", Type: 2, Count: 1, Quota: 600000, Amount: 0.6},
		{Day: "2026-12-17", ModelName: "happywan", TokenName: "a", Type: 6, Count: 1, Quota: 100000, Amount: 0.1},
		{Day: "2026-12-17", ModelName: "qwen", TokenName: "b", Type: 2, Count: 2, Quota: 100000, Amount: 0.1},
	}, rows)

	logs, total, err := ListTwinloUpstreamLogs(TwinloUpstreamLogFilter{FromDay: "2026-12-16", ToDay: "2026-12-17", Model: "happywan", PageSize: 2})
	require.NoError(t, err)
	require.Equal(t, int64(3), total)
	require.Len(t, logs, 2)
	require.Equal(t, int64(250), logs[0].CreatedAt)
}
