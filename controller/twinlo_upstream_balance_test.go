package controller

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTwinloUpstreamBalanceAlertDue(t *testing.T) {
	const day = 24 * 60 * 60
	cases := []struct {
		name                string
		threshold, balance  float64
		alertedAt, now      int64
		wantNotify, wantRst bool
	}{
		{"off", 0, 1, 0, 1000, false, false},
		{"enough", 200, 300, 0, 1000, false, false},
		{"recovered", 200, 300, 900, 1000, false, true},
		{"first low", 200, 100, 0, 1000, true, false},
		{"low again same day", 200, 90, 1000, 1000 + day - 1, false, false},
		{"low next day", 200, 90, 1000, 1000 + day, true, false},
	}
	for _, tc := range cases {
		notify, reset := twinloBalanceAlertDue(tc.threshold, tc.balance, tc.alertedAt, tc.now)
		require.Equal(t, tc.wantNotify, notify, tc.name)
		require.Equal(t, tc.wantRst, reset, tc.name)
	}
}
