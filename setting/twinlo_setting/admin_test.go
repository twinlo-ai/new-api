package twinlo_setting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminIPAllowlist(t *testing.T) {
	require.True(t, AdminIPAllowedBy("", "203.0.113.9"))
	list := "203.0.113.9, 10.0.0.0/8\n2001:db8::/32"
	require.True(t, AdminIPAllowedBy(list, "203.0.113.9"))
	require.True(t, AdminIPAllowedBy(list, "10.20.30.40"))
	require.True(t, AdminIPAllowedBy(list, "2001:db8::1"))
	require.False(t, AdminIPAllowedBy(list, "198.51.100.7"))
	require.False(t, AdminIPAllowedBy(list, "not-an-ip"))

	entries, invalid := ParseAdminIPAllowlist("1.2.3.4，bad, 5.6.7.0/24")
	require.Equal(t, []string{"1.2.3.4", "5.6.7.0/24"}, entries)
	require.Equal(t, []string{"bad"}, invalid)
}

func TestAdminIPAllowlistOffSwitch(t *testing.T) {
	twinloAdminSetting.IPAllowlist = "203.0.113.9"
	t.Cleanup(func() { twinloAdminSetting.IPAllowlist = "" })
	require.False(t, AdminIPAllowed("198.51.100.7"))
	t.Setenv(AdminIPAllowlistOffEnv, "1")
	require.True(t, AdminIPAllowed("198.51.100.7"))
}
