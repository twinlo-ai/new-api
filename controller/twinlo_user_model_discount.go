package controller

// Twinlo: show an account its own per-model discounts in the model square.
// The group ratios sent with the pricing already include the account
// discount, so a model with its own discount is scaled by the difference.

import (
	"regexp"
	"strconv"

	"github.com/QuantumNous/new-api/model"
)

var (
	twinloScaleTerm  = regexp.MustCompile(`(\b(?:p|c|cr|cc|cc1h|cc12h|img|img_cr|img_o|ai|ao|len)\s*\*\s*|u\("[A-Za-z0-9_]+"\)\s*\*\s*)([0-9]+(?:\.[0-9]+)?)`)
	twinloScaleFixed = regexp.MustCompile(`fixed\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)`)
)

// scaleTwinloBillingExpr multiplies the price coefficients of an expression,
// leaving its conditions and time multipliers alone.
func scaleTwinloBillingExpr(expr string, factor float64) string {
	format := func(value float64) string {
		return strconv.FormatFloat(roundPrice(value), 'f', -1, 64)
	}
	expr = twinloScaleTerm.ReplaceAllStringFunc(expr, func(term string) string {
		parts := twinloScaleTerm.FindStringSubmatch(term)
		value, _ := strconv.ParseFloat(parts[2], 64)
		return parts[1] + format(value*factor)
	})
	return twinloScaleFixed.ReplaceAllStringFunc(expr, func(term string) string {
		parts := twinloScaleFixed.FindStringSubmatch(term)
		value, _ := strconv.ParseFloat(parts[1], 64)
		return "fixed(" + format(value*factor) + ")"
	})
}

// applyTwinloModelDiscounts scales the models the account has its own
// discount on. pricing must be the caller's copy; shared slices inside it are
// copied before they change.
func applyTwinloModelDiscounts(pricing []model.Pricing, accountDiscount float64, discounts map[string]float64) {
	if len(discounts) == 0 || accountDiscount <= 0 {
		return
	}
	for i := range pricing {
		own, ok := discounts[pricing[i].ModelName]
		if !ok || own <= 0 || own == accountDiscount {
			continue
		}
		factor := own / accountDiscount
		item := &pricing[i]
		item.ModelRatio *= factor
		item.ModelPrice *= factor
		if item.BillingExpr != "" {
			item.BillingExpr = scaleTwinloBillingExpr(item.BillingExpr, factor)
		}
		if len(item.BillingPluginVariants) > 0 {
			variants := make([]model.PricingPluginVariant, len(item.BillingPluginVariants))
			copy(variants, item.BillingPluginVariants)
			for j := range variants {
				if variants[j].BillingExpr != "" {
					variants[j].BillingExpr = scaleTwinloBillingExpr(variants[j].BillingExpr, factor)
				}
			}
			item.BillingPluginVariants = variants
		}
	}
}
