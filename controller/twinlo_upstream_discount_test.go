package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/setting/twinlo_setting"
	"github.com/stretchr/testify/require"
)

// fakeTwinloUpstream answers like upstream: our key "twinlo" is pinned to
// keyGroups, and groups prices them per model.
func fakeTwinloUpstream(t *testing.T, keyGroups string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/usage/token/" {
			require.Equal(t, "Bearer sk-ours", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"code":true,"data":{"name":"twinlo"}}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer access-1" || r.Header.Get("New-Api-User") != "7" {
			_, _ = w.Write([]byte(`{"success":false,"message":"Unauthorized"}`))
			return
		}
		switch r.URL.Path {
		case "/api/user/self":
			_, _ = w.Write([]byte(`{"success":true,"data":{"group":"vip","quota":5000000,"used_quota":1000000}}`))
		case "/api/token/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[{"name":"other","group":"default"},{"name":"twinlo","group":"` + keyGroups + `"}]}}`))
		case "/api/user/self/groups":
			_, _ = w.Write([]byte(`{"success":true,"data":{"default":{"ratio":1},"vip":{"ratio":0.8},` +
				`"7_doubao-seedance-2-0_A":{"ratio":0.64},"7_doubao-seedance-2-0-fast_A":{"ratio":0.3},` +
				`"7_deepseek-v4.1-flash-1017_B":{"ratio":0.33},"auto":{"ratio":"auto"}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

var testUpstreamAccount = &twinlo_setting.TwinloUpstreamSetting{UpstreamUserId: 7, AccessTokenSecret: "access-1"}

func TestTwinloUpstreamDiscountsPerModelGroup(t *testing.T) {
	server := fakeTwinloUpstream(t, "7_deepseek-v4.1-flash-1017_B,7_doubao-seedance-2-0_A,7_doubao-seedance-2-0-fast_A")
	defer server.Close()
	discounts, problem := readTwinloUpstreamDiscounts(server.URL, "sk-ours", testUpstreamAccount)
	require.Empty(t, problem)

	for name, want := range map[string]struct {
		group string
		ratio float64
	}{
		"doubao-seedance-2-0-260128":      {"7_doubao-seedance-2-0_A", 0.64},
		"doubao-seedance-2-0":             {"7_doubao-seedance-2-0_A", 0.64},
		"doubao-seedance-2-0-fast-260128": {"7_doubao-seedance-2-0-fast_A", 0.3},
		"deepseek-v4.1-flash-1017":        {"7_deepseek-v4.1-flash-1017_B", 0.33},
		"deepseek-v4.1-flash":             {"", 0},
		"qwen-3.8-max":                    {"", 0},
	} {
		group, ratio := discounts.forModel(name)
		require.Equal(t, want.group, group, name)
		require.Equal(t, want.ratio, ratio, name)
	}
}

func TestTwinloUpstreamDiscountsSingleGroup(t *testing.T) {
	server := fakeTwinloUpstream(t, "")
	defer server.Close()
	discounts, problem := readTwinloUpstreamDiscounts(server.URL, "sk-ours", testUpstreamAccount)
	require.Empty(t, problem)
	group, ratio := discounts.forModel("anything")
	require.Equal(t, "vip", group)
	require.Equal(t, 0.8, ratio)
	require.True(t, discounts.hasBalance)
	require.Equal(t, 5000000.0, discounts.quota)
	require.Equal(t, 1000000.0, discounts.usedQuota)
}

func TestTwinloUpstreamDiscountsReportBadToken(t *testing.T) {
	server := fakeTwinloUpstream(t, "")
	defer server.Close()
	discounts, problem := readTwinloUpstreamDiscounts(server.URL, "sk-ours",
		&twinlo_setting.TwinloUpstreamSetting{UpstreamUserId: 7, AccessTokenSecret: "wrong"})
	require.Nil(t, discounts)
	require.Contains(t, problem, "Unauthorized")
	require.NotContains(t, problem, "wrong")

	discounts, problem = readTwinloUpstreamDiscounts(server.URL, "sk-ours", &twinlo_setting.TwinloUpstreamSetting{})
	require.Nil(t, discounts)
	require.Empty(t, problem)
}
