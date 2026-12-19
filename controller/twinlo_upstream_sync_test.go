package controller

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/twinlo_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// upstream bills in yuan; 7.2 yuan per dollar, no markup.
var testTwinloUpstreamFactor = twinloUpstreamPriceFactor{usdPerNominal: 1 / 7.2, theirQPU: 1_000_000}

func TestConvertTwinloUpstreamSeedanceExpr(t *testing.T) {
	upstream := `param("_billing.resolution") == "1080p" && param("_billing.has_video_input") == true ? tier("1080p_video", p * 46 + c * 46) : param("_billing.resolution") == "1080p" ? tier("1080p", p * 77 + c * 77) : param("_billing.has_video_input") == true ? tier("480p_720p_video", p * 42 + c * 42) : tier("480p_720p", p * 70 + c * 70)`
	got, err := convertTwinloUpstreamExpr(upstream, true, testTwinloUpstreamFactor)
	require.NoError(t, err)
	assert.Equal(t,
		`u("resolution") == "1080p" && u("video_input") == "video" ? tier("1080p_video", u("tokens") * 6.388889 / 1000000) : u("resolution") == "1080p" ? tier("1080p", u("tokens") * 10.694444 / 1000000) : u("video_input") == "video" ? tier("480p_720p_video", u("tokens") * 5.833333 / 1000000) : tier("480p_720p", u("tokens") * 9.722222 / 1000000)`,
		got)
	_, err = billingexpr.CompileFromCache(got)
	require.NoError(t, err)
	schema := map[string]jsplugin.UsageFieldSchema{"tokens": {}, "resolution": {}, "video_input": {}}
	assert.True(t, billing_setting.TaskExprCompatible(got, schema))
}

func TestConvertTwinloUpstreamChatExprKeepsTimeMultipliers(t *testing.T) {
	upstream := `(tier("off_peak", p * 1 + c * 4 + cr * 0.02)) * (hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12 ? 2 : 1)`
	got, err := convertTwinloUpstreamExpr(upstream, false, testTwinloUpstreamFactor)
	require.NoError(t, err)
	assert.Equal(t, `(tier("off_peak", p * 0.138889 + c * 0.555556 + cr * 0.002778)) * (hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12 ? 2 : 1)`, got)
	_, err = billingexpr.CompileFromCache(got)
	require.NoError(t, err)
}

func TestConvertTwinloUpstreamRatioPrice(t *testing.T) {
	ours, err := convertTwinloUpstreamPrice(twinloUpstreamPricingEntry{ModelName: "qwen-3.8-max", ModelRatio: 12, CompletionRatio: 3}, false, testTwinloUpstreamFactor)
	require.NoError(t, err)
	assert.Equal(t, billing_setting.BillingModeRatio, ours.mode)
	// 12 yuan per 1M input tokens = $1.666667, our ratio 1 = $2 per 1M
	assert.InDelta(t, 0.833333333, ours.ratio, 1e-6)
	assert.Equal(t, 3.0, ours.completionRatio)
}

func TestConvertTwinloUpstreamRejectsUnknownVideoTier(t *testing.T) {
	_, err := convertTwinloUpstreamExpr(`tier("x", p * 1 + c * 2 + cr * 3)`, true, testTwinloUpstreamFactor)
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "unsupported video tier"))
}

func TestConvertTwinloUpstreamPerSecondExpr(t *testing.T) {
	upstream := "param(\"resolution\") == \"480P\"\n? tier(\"480P\", per_input_second(0.27) + per_output_second(0.45))\n: tier(\"720P\", p * 0 + c * 0 + per_second(0.9))"
	got, err := convertTwinloUpstreamExpr(upstream, true, testTwinloUpstreamFactor)
	require.NoError(t, err)
	assert.Equal(t, "u(\"resolution\") == \"480P\"\n? tier(\"480P\", u(\"input_seconds\") * 0.0375 + u(\"output_seconds\") * 0.0625)\n: tier(\"720P\", u(\"seconds\") * 0.125)", got)
	_, err = billingexpr.CompileFromCache(got)
	require.NoError(t, err)
	schema := map[string]jsplugin.UsageFieldSchema{"input_seconds": {}, "output_seconds": {}, "seconds": {}, "resolution": {}}
	assert.True(t, billing_setting.TaskExprCompatible(got, schema))
	unknown, err := billingexpr.TwinloUnknownNames(got)
	require.NoError(t, err)
	assert.Empty(t, unknown)
	assert.True(t, twinloUpstreamPricedPerSecond(upstream))

	_, err = convertTwinloUpstreamExpr(`tier("x", per_input_second(0.3) + p * 2)`, true, testTwinloUpstreamFactor)
	require.Error(t, err)
}

func TestTwinloUpstreamPriceLinesPerSecond(t *testing.T) {
	entry := twinloUpstreamPricingEntry{
		BillingMode: billing_setting.BillingModeTieredExpr,
		BillingExpr: `param("resolution") == "480P" ? tier("480P", per_input_second(0.27) + per_output_second(0.45)) : tier("720P", per_input_second(0.54) + per_output_second(0.9))`,
	}
	lines, _ := twinloUpstreamPriceLines(entry, true, testTwinloUpstreamFactor)
	require.Len(t, lines, 4)
	assert.Equal(t, twinloUpstreamPriceLine{Row: "480P", Column: "input_seconds", Upstream: 0.27, Ours: 0.0375}, lines[0])
	assert.Equal(t, twinloUpstreamPriceLine{Row: "720P", Column: "output_seconds", Upstream: 0.9, Ours: 0.125}, lines[3])
}

func TestTwinloUpstreamVideoChannelIds(t *testing.T) {
	cfg := twinlo_setting.TwinloUpstreamSetting{VideoChannelId: 3, MoreVideoChannelIds: " 4, 3,x,0, 5"}
	assert.Equal(t, []int{3, 4, 5}, cfg.VideoChannelIds())
	assert.Empty(t, (&twinlo_setting.TwinloUpstreamSetting{}).VideoChannelIds())
}

func TestTwinloUpstreamUnknownPriceFunctions(t *testing.T) {
	// upstream's per-second video price: it compiles, but billing cannot run it
	upstream := `param("resolution") == "480P" ? tier("480P", per_input_second(0.30) + per_output_second(0.30)) : tier("720P", per_input_second(0.60) + per_output_second(0.60))`
	unknown, err := billingexpr.TwinloUnknownNames(upstream)
	require.NoError(t, err)
	assert.Equal(t, []string{"per_input_second", "per_output_second"}, unknown)

	ours, err := convertTwinloUpstreamExpr(`(tier("off_peak", p * 1 + c * 4)) * (weekday("Asia/Shanghai") >= 1 ? 2 : 1)`, false, testTwinloUpstreamFactor)
	require.NoError(t, err)
	unknown, err = billingexpr.TwinloUnknownNames(ours)
	require.NoError(t, err)
	assert.Empty(t, unknown)
}

func TestApplyTwinloUpstreamPriceReportsChanges(t *testing.T) {
	ratio, completion, price := map[string]float64{}, map[string]float64{}, map[string]float64{}
	mode, expr := map[string]string{}, map[string]string{}
	ours := twinloUpstreamOurPrice{mode: billing_setting.BillingModeTieredExpr, expr: `tier("base", u("tokens") * 1 / 1000000)`}
	maps := twinloUpstreamPriceMaps{ratio, completion, price, map[string]float64{}, map[string]float64{}, mode, expr}
	assert.True(t, applyTwinloUpstreamPrice("m", ours, maps))
	assert.False(t, applyTwinloUpstreamPrice("m", ours, maps), "same price twice is no change")
	assert.Equal(t, billing_setting.BillingModeTieredExpr, mode["m"])
}

func TestTwinloUpstreamCachePrices(t *testing.T) {
	cache, create := 0.125, 1.25
	entry := twinloUpstreamPricingEntry{ModelName: "qwen-3.8-max", ModelRatio: 12, CompletionRatio: 3, CacheRatio: &cache, CreateCacheRatio: &create}
	ours, err := convertTwinloUpstreamPrice(entry, false, testTwinloUpstreamFactor)
	require.NoError(t, err)
	maps := twinloUpstreamPriceMaps{map[string]float64{}, map[string]float64{}, map[string]float64{}, map[string]float64{}, map[string]float64{}, map[string]string{}, map[string]string{}}
	require.True(t, applyTwinloUpstreamPrice("qwen-3.8-max", ours, maps))
	assert.Equal(t, 0.125, maps.cacheRatio["qwen-3.8-max"])
	assert.Equal(t, 1.25, maps.createCacheRatio["qwen-3.8-max"])

	// 12 yuan per 1M input: a cache hit is 1.5 yuan, a cache write 15.
	lines, _ := twinloUpstreamPriceLines(entry, false, testTwinloUpstreamFactor)
	require.Len(t, lines, 4)
	assert.Equal(t, twinloUpstreamPriceLine{Column: "cache_read", Upstream: 1.5, Ours: 0.208333}, lines[2])
	assert.Equal(t, twinloUpstreamPriceLine{Column: "cache_write", Upstream: 15, Ours: 2.083333}, lines[3])

	// Upstream drops its cache price: ours goes back to the default.
	entry.CacheRatio, entry.CreateCacheRatio = nil, nil
	ours, err = convertTwinloUpstreamPrice(entry, false, testTwinloUpstreamFactor)
	require.NoError(t, err)
	require.True(t, applyTwinloUpstreamPrice("qwen-3.8-max", ours, maps))
	assert.NotContains(t, maps.cacheRatio, "qwen-3.8-max")
	assert.NotContains(t, maps.createCacheRatio, "qwen-3.8-max")
}

func TestTwinloUpstreamPriceLinesSeedance(t *testing.T) {
	entry := twinloUpstreamPricingEntry{
		BillingMode: "tiered_expr",
		BillingExpr: `param("_billing.resolution") == "1080p" && param("_billing.has_video_input") == true ? tier("1080p_video", p * 31 + c * 31) : param("_billing.resolution") == "1080p" ? tier("1080p", p * 51 + c * 51) : param("_billing.has_video_input") == true ? tier("480p_720p_video", p * 28 + c * 28) : tier("480p_720p", p * 46 + c * 46)`,
	}
	lines, peaks := twinloUpstreamPriceLines(entry, true, testTwinloUpstreamFactor.withMultiplier(1.5))
	require.Empty(t, peaks)
	require.Equal(t, []twinloUpstreamPriceLine{
		{Row: "1080p", Column: "video_tokens", Upstream: 31, Ours: 6.458333},
		{Row: "1080p", Column: "tokens", Upstream: 51, Ours: 10.625},
		{Row: "480p_720p", Column: "video_tokens", Upstream: 28, Ours: 5.833333},
		{Row: "480p_720p", Column: "tokens", Upstream: 46, Ours: 9.583333},
	}, lines)
}

func TestTwinloUpstreamPriceLinesChatPeakHours(t *testing.T) {
	entry := twinloUpstreamPricingEntry{
		BillingMode: "tiered_expr",
		BillingExpr: `(tier("off_peak", p * 1 + c * 4 + cr * 0.02)) * (weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") < 6 && hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12 ? 2 : 1)`,
	}
	lines, peaks := twinloUpstreamPriceLines(entry, false, testTwinloUpstreamFactor)
	require.Equal(t, []twinloUpstreamPriceLine{
		{Column: "input", Upstream: 1, Ours: 0.138889},
		{Column: "output", Upstream: 4, Ours: 0.555556},
		{Column: "cache_read", Upstream: 0.02, Ours: 0.002778},
	}, lines)
	require.Equal(t, []twinloUpstreamPeakHours{{TimeZone: "Asia/Shanghai", WeekdayFrom: 1, WeekdayTo: 6, HourFrom: 9, HourTo: 12, Factor: 2}}, peaks)
}

func TestTwinloUpstreamModelMultiplierWins(t *testing.T) {
	cfg := &twinlo_setting.TwinloUpstreamSetting{PriceMultiplier: 1.2, ModelMultiplier: map[string]float64{"a": 1.5}}
	value, own := twinloUpstreamMultiplier(cfg, "a")
	require.Equal(t, 1.5, value)
	require.True(t, own)
	value, own = twinloUpstreamMultiplier(cfg, "b")
	require.Equal(t, 1.2, value)
	require.False(t, own)
}

func TestAppendTwinloUpstreamRunKeepsLastGoodTable(t *testing.T) {
	table := []twinloUpstreamModel{{Name: "m"}}
	var runs []twinloUpstreamRun
	runs = appendTwinloUpstreamRun(runs, twinloUpstreamRun{Time: 1, Ok: true, Models: table})
	runs = appendTwinloUpstreamRun(runs, twinloUpstreamRun{Time: 2, Ok: true, Models: table})
	if runs[0].Models == nil || runs[1].Models != nil {
		t.Fatalf("only the newest good run keeps its table: %+v", runs)
	}
	// Many failures in a row: the good run stays, last, with its table.
	for i := 0; i < twinloUpstreamMaxRuns+5; i++ {
		runs = appendTwinloUpstreamRun(runs, twinloUpstreamRun{Time: int64(10 + i), Error: "dns"})
	}
	if len(runs) != twinloUpstreamMaxRuns {
		t.Fatalf("runs = %d", len(runs))
	}
	last := runs[len(runs)-1]
	if last.Time != 2 || len(last.Models) != 1 {
		t.Fatalf("last good run lost: %+v", last)
	}
	for _, run := range runs[:len(runs)-1] {
		if run.Ok || run.Models != nil {
			t.Fatalf("unexpected run %+v", run)
		}
	}
	// The next good run takes the table over.
	runs = appendTwinloUpstreamRun(runs, twinloUpstreamRun{Time: 99, Ok: true, Models: table})
	if runs[0].Models == nil || runs[len(runs)-1].Models != nil {
		t.Fatalf("new good run should own the table")
	}
}
