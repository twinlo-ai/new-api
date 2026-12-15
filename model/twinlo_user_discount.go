package model

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// Twinlo: a per-account discount, set by admins, that scales every price the
// account pays (0.8 means 20% off), and per-model discounts that replace it
// for the models they name. They are read from the users table with a short
// in-process cache rather than the shared user cache, so no profile or
// settings update can reset them.

const userDiscountCacheTTL = 60 * time.Second

type userDiscountEntry struct {
	value     float64
	models    map[string]float64
	expiresAt time.Time
}

var userDiscountCache sync.Map // user id -> userDiscountEntry

// NormalizeUserDiscount treats unset or invalid values as no discount.
func NormalizeUserDiscount(discount float64) float64 {
	if discount <= 0 || math.IsNaN(discount) || math.IsInf(discount, 0) {
		return 1
	}
	return discount
}

// ValidateUserDiscount accepts 0.01 to 10 (above 1 is a surcharge).
func ValidateUserDiscount(discount float64) error {
	if math.IsNaN(discount) || discount < 0.01 || discount > 10 {
		return fmt.Errorf("discount must be between 0.01 and 10")
	}
	return nil
}

// loadUserDiscounts returns the account discount and its per-model ones.
func loadUserDiscounts(userId int) userDiscountEntry {
	if userId <= 0 || DB == nil {
		return userDiscountEntry{value: 1}
	}
	if cached, ok := userDiscountCache.Load(userId); ok {
		entry := cached.(userDiscountEntry)
		if time.Now().Before(entry.expiresAt) {
			return entry
		}
	}
	var row struct {
		Discount       float64
		ModelDiscounts map[string]float64 `gorm:"serializer:json"`
	}
	if err := DB.Model(&User{}).Where("id = ?", userId).Select("discount", "model_discounts").Scan(&row).Error; err != nil {
		return userDiscountEntry{value: 1}
	}
	entry := userDiscountEntry{
		value:     NormalizeUserDiscount(row.Discount),
		models:    row.ModelDiscounts,
		expiresAt: time.Now().Add(userDiscountCacheTTL),
	}
	userDiscountCache.Store(userId, entry)
	return entry
}

// GetUserDiscount returns the account's discount, 1 when none is set.
func GetUserDiscount(userId int) float64 {
	return loadUserDiscounts(userId).value
}

// GetUserModelDiscount returns the discount the account pays on a model: its
// own discount for that model if one is set, else the account discount.
func GetUserModelDiscount(userId int, modelName string) float64 {
	entry := loadUserDiscounts(userId)
	if discount, ok := entry.models[modelName]; ok && discount > 0 {
		return discount
	}
	return entry.value
}

// GetUserModelDiscounts returns the account's per-model discounts.
func GetUserModelDiscounts(userId int) map[string]float64 {
	return loadUserDiscounts(userId).models
}

// ValidateUserModelDiscounts checks per-model discounts the same way as the
// account discount; model names must not be empty.
func ValidateUserModelDiscounts(discounts map[string]float64) error {
	for name, discount := range discounts {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("model name must not be empty")
		}
		if err := ValidateUserDiscount(discount); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// ForgetUserDiscounts drops an account's cached discounts, for an account
// whose discounts were just written another way (such as on creation).
func ForgetUserDiscounts(userId int) {
	userDiscountCache.Delete(userId)
}

// SetUserModelDiscounts replaces the account's per-model discounts.
func SetUserModelDiscounts(userId int, discounts map[string]float64) error {
	if err := ValidateUserModelDiscounts(discounts); err != nil {
		return err
	}
	if discounts == nil {
		discounts = map[string]float64{}
	}
	if err := DB.Model(&User{}).Where("id = ?", userId).Select("model_discounts").
		Updates(&User{ModelDiscounts: discounts}).Error; err != nil {
		return err
	}
	userDiscountCache.Delete(userId)
	return nil
}

// SetUserDiscount stores a validated discount and drops the cached value.
func SetUserDiscount(userId int, discount float64) error {
	if err := ValidateUserDiscount(discount); err != nil {
		return err
	}
	if err := DB.Model(&User{}).Where("id = ?", userId).Update("discount", discount).Error; err != nil {
		return err
	}
	userDiscountCache.Delete(userId)
	return nil
}
