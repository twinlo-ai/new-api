package model

// Twinlo: the model square lists the endpoints a task model really answers
// on (the plugin's own routes and the OpenAI-format protocols it claims), so
// a customer is not shown the chat endpoint for a video model.

import (
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/pkg/jsplugin"
)

type PricingTaskEndpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	// Kind: "submit" creates a task, "query" reads one back.
	Kind string `json:"kind"`
	// Format: "native" for the plugin's own wire format, else the host
	// protocol name, such as openai_video.
	Format string `json:"format"`
}

// twinloTaskProtocols are the host protocols listed for a task model; the
// others (openai_responses) are chat forms, not a way to make the media.
var twinloTaskProtocols = []string{"openai_video", jsplugin.ProtocolOpenAIImage}

func twinloTaskEndpoints(meta jsplugin.Meta, model string) []PricingTaskEndpoint {
	var endpoints []PricingTaskEndpoint
	routes := make([]jsplugin.Route, 0, len(meta.Routes))
	for _, route := range meta.Routes {
		if route.Type != jsplugin.RouteTypeSubmit && route.Type != jsplugin.RouteTypeQuery {
			continue
		}
		if len(route.Models) > 0 && !slices.Contains(route.Models, model) {
			continue
		}
		routes = append(routes, route)
	}
	for _, route := range routes {
		if twinloRouteAlias(route, routes) {
			continue
		}
		endpoints = append(endpoints, PricingTaskEndpoint{
			Method: strings.ToUpper(route.Method), Path: route.Path,
			Kind: string(route.Type), Format: "native",
		})
	}
	for _, claim := range meta.Protocols {
		if !slices.Contains(twinloTaskProtocols, claim.Name) {
			continue
		}
		if len(claim.Models) > 0 && !slices.Contains(claim.Models, model) {
			continue
		}
		definition, ok := jsplugin.HostProtocol(claim.Name)
		if !ok {
			continue
		}
		for _, operation := range definition.Operations {
			kind := "query"
			if operation.ModelField != "" {
				kind = "submit"
			} else if operation.Name != "retrieve" {
				continue
			}
			endpoints = append(endpoints, PricingTaskEndpoint{
				Method: operation.Methods[0], Path: operation.Path,
				Kind: kind, Format: claim.Name,
			})
		}
	}
	return endpoints
}

// twinloRouteAlias reports a route that only repeats another one under an
// extra path prefix (/ali/api/v1/... beside /api/v1/...).
func twinloRouteAlias(route jsplugin.Route, routes []jsplugin.Route) bool {
	for _, other := range routes {
		if other.Path != route.Path && strings.EqualFold(other.Method, route.Method) &&
			other.Type == route.Type && strings.HasSuffix(route.Path, other.Path) {
			return true
		}
	}
	return false
}
