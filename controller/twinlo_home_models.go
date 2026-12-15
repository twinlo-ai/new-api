package controller

// Twinlo: the models the home page lists. The home page is public while the
// model square may need sign-in, so this returns only what is safe to show
// anyone: the listed models' names, vendors, icons and kinds, without prices.

import (
	"net/http"
	"sort"
	"strings"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

type twinloHomeModel struct {
	Name   string `json:"name"`
	Vendor string `json:"-"` // sorts the list; the home page does not show it
	Icon   string `json:"icon,omitempty"`
	Kind   string `json:"kind"` // video, image or text
}

var twinloHomeKindOrder = map[string]int{"video": 0, "text": 1, "image": 2}

// twinloHomeKind sorts a model by how it bills: task plugins bill video with
// a reference video or duration fact and images otherwise; the rest is text.
// Right after a restart the plugins may not have loaded yet, so a price that
// reads video facts also counts as video.
func twinloHomeKind(pricing model.Pricing) string {
	if strings.Contains(pricing.BillingExpr, `u("video_input")`) || strings.Contains(pricing.BillingExpr, `u("duration")`) {
		return "video"
	}
	if len(pricing.BillingUsageSchema) == 0 {
		return "text"
	}
	for _, fact := range []string{"video_input", "duration", "seconds"} {
		if _, ok := pricing.BillingUsageSchema[fact]; ok {
			return "video"
		}
	}
	return "image"
}

// GetTwinloHomeModels lists the models anyone may use, for the home page.
func GetTwinloHomeModels(c *gin.Context) {
	pricing := filterPricingByUsableGroups(model.GetPricing(), service.GetUserUsableGroups(""))
	vendors := map[int]model.PricingVendor{}
	for _, vendor := range model.GetVendors() {
		vendors[vendor.ID] = vendor
	}
	models := make([]twinloHomeModel, 0, len(pricing))
	for _, item := range pricing {
		entry := twinloHomeModel{Name: item.ModelName, Icon: item.Icon, Kind: twinloHomeKind(item)}
		if vendor, ok := vendors[item.VendorID]; ok {
			entry.Vendor = vendor.Name
			if entry.Icon == "" {
				entry.Icon = vendor.Icon
			}
		}
		models = append(models, entry)
	}
	// By kind, then newest version first within a vendor.
	sort.Slice(models, func(i, j int) bool {
		a, b := models[i], models[j]
		if a.Kind != b.Kind {
			return twinloHomeKindOrder[a.Kind] < twinloHomeKindOrder[b.Kind]
		}
		if a.Vendor != b.Vendor {
			return a.Vendor < b.Vendor
		}
		return a.Name > b.Name
	})
	c.JSON(http.StatusOK, gin.H{"success": true, "data": models})
}
