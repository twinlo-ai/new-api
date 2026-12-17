package model

import (
	"testing"

	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/require"
)

func TestTwinloTaskEndpoints(t *testing.T) {
	meta := jsplugin.Meta{
		Routes: []jsplugin.Route{
			{Method: "POST", Path: "/ali/api/v1/video-synthesis", Type: jsplugin.RouteTypeSubmit},
			{Method: "POST", Path: "/api/v1/video-synthesis", Type: jsplugin.RouteTypeSubmit},
			{Method: "GET", Path: "/ali/api/v1/tasks/:task_id", Type: jsplugin.RouteTypeQuery},
			{Method: "GET", Path: "/api/v1/tasks/:task_id", Type: jsplugin.RouteTypeQuery},
			{Method: "POST", Path: "/api/v1/images", Type: jsplugin.RouteTypeSubmit, Models: []string{"image-model"}},
		},
		Protocols: []jsplugin.ProtocolClaim{
			{Name: "openai_responses"},
			{Name: "openai_video", Models: []string{"video-model"}},
			{Name: jsplugin.ProtocolOpenAIImage, Models: []string{"image-model"}},
		},
	}

	require.Equal(t, []PricingTaskEndpoint{
		{Method: "POST", Path: "/api/v1/video-synthesis", Kind: "submit", Format: "native"},
		{Method: "GET", Path: "/api/v1/tasks/:task_id", Kind: "query", Format: "native"},
		{Method: "POST", Path: "/v1/videos", Kind: "submit", Format: "openai_video"},
		{Method: "GET", Path: "/v1/videos/:task_id", Kind: "query", Format: "openai_video"},
	}, twinloTaskEndpoints(meta, "video-model"))

	image := twinloTaskEndpoints(meta, "image-model")
	require.Contains(t, image, PricingTaskEndpoint{Method: "POST", Path: "/api/v1/images", Kind: "submit", Format: "native"})
	require.Contains(t, image, PricingTaskEndpoint{Method: "POST", Path: "/v1/images/generations", Kind: "submit", Format: "openai_image"})
	require.Contains(t, image, PricingTaskEndpoint{Method: "POST", Path: "/v1/images/edits", Kind: "submit", Format: "openai_image"})
}
