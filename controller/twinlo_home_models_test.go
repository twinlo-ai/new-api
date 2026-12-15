package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/require"
)

func TestTwinloHomeKind(t *testing.T) {
	require.Equal(t, "text", twinloHomeKind(model.Pricing{ModelName: "qwen-3.8-max"}))
	require.Equal(t, "video", twinloHomeKind(model.Pricing{BillingUsageSchema: map[string]jsplugin.UsageFieldSchema{
		"resolution": {}, "tokens": {}, "video_input": {},
	}}))
	require.Equal(t, "video", twinloHomeKind(model.Pricing{
		BillingExpr: `u("video_input") == "video" ? tier("a", u("tokens") * 3 / 1000000) : tier("b", u("tokens") * 5 / 1000000)`,
	}))
	require.Equal(t, "image", twinloHomeKind(model.Pricing{BillingUsageSchema: map[string]jsplugin.UsageFieldSchema{
		"images": {},
	}}))
}
