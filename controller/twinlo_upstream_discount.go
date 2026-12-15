package controller

// Twinlo: read the discount upstream gives our account. Upstream is a new-api
// deployment, where a discount is the ratio of the group our key bills in.
// Our API key cannot see that, so this reads it with our account's system
// access token.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/setting/twinlo_setting"
)

// twinloUpstreamAccountGet calls upstream as our account.
func twinloUpstreamAccountGet(baseURL, path string, userId int, accessToken string, out any) error {
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("New-Api-User", strconv.Itoa(userId))
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return err
	}
	var envelope struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("GET %s: HTTP %d", path, resp.StatusCode)
	}
	if !envelope.Success {
		if envelope.Message == "" {
			envelope.Message = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return fmt.Errorf("GET %s: %s", path, envelope.Message)
	}
	return json.Unmarshal(envelope.Data, out)
}

// twinloUpstreamKeyGroups returns the groups our API key bills in, matching
// the key by name; none means it bills in the account's own groups.
func twinloUpstreamKeyGroups(baseURL, key string, userId int, accessToken string) ([]string, error) {
	body, err := twinloUpstreamHTTPGet(baseURL+"/api/usage/token/", key)
	if err != nil {
		return nil, err
	}
	var usage struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &usage); err != nil || usage.Data.Name == "" {
		return nil, errors.New("cannot read our key's name")
	}
	var raw json.RawMessage
	if err := twinloUpstreamAccountGet(baseURL, "/api/token/?p=1&page_size=100", userId, accessToken, &raw); err != nil {
		return nil, err
	}
	type token struct {
		Name  string `json:"name"`
		Group string `json:"group"`
	}
	var tokens []token
	if err := json.Unmarshal(raw, &tokens); err != nil {
		var page struct {
			Items []token `json:"items"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, errors.New("cannot read our keys")
		}
		tokens = page.Items
	}
	found := map[string]bool{}
	for _, item := range tokens {
		if item.Name == usage.Data.Name {
			found[item.Group] = true
		}
	}
	if len(found) > 1 {
		return nil, fmt.Errorf("several keys are named %q with different groups", usage.Data.Name)
	}
	for group := range found {
		return splitTwinloUpstreamGroups(group), nil
	}
	return nil, nil
}

func splitTwinloUpstreamGroups(value string) []string {
	var groups []string
	for _, group := range strings.Split(value, ",") {
		if group = strings.TrimSpace(group); group != "" {
			groups = append(groups, group)
		}
	}
	return groups
}

// twinloUpstreamDiscounts is what upstream discounts our key.
type twinloUpstreamDiscounts struct {
	userId    int
	keyGroups []string
	ratios    map[string]float64 // group -> ratio; absent when not fixed
	// Our account's balance and spending, in upstream quota units.
	quota, usedQuota float64
	hasBalance       bool
}

// groupModel reads the model a per-model group is for. Upstream names such
// groups <user id>_<model>_<grade>, e.g. 42_doubao-seedance-2-0-fast_A.
func (d twinloUpstreamDiscounts) groupModel(group string) string {
	prefix := strconv.Itoa(d.userId) + "_"
	if !strings.HasPrefix(group, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(group, prefix)
	if i := strings.LastIndex(rest, "_"); i > 0 {
		return rest[:i]
	}
	return rest
}

// forModel picks the group a model bills in and its ratio: the per-model
// group with the longest model name that is the model or a dated version of
// it, or the key's only group. A zero ratio means it is not known.
func (d twinloUpstreamDiscounts) forModel(name string) (string, float64) {
	best, bestModel := "", ""
	for _, group := range d.keyGroups {
		model := d.groupModel(group)
		if model == "" || len(model) <= len(bestModel) {
			continue
		}
		if name == model || strings.HasPrefix(name, model+"-") {
			best, bestModel = group, model
		}
	}
	if best == "" && len(d.keyGroups) == 1 && d.groupModel(d.keyGroups[0]) == "" {
		best = d.keyGroups[0]
	}
	if best == "" {
		return "", 0
	}
	return best, d.ratios[best]
}

// readTwinloUpstreamDiscounts reads the groups our key bills in and their
// ratios. Without an access token it reads nothing.
func readTwinloUpstreamDiscounts(baseURL, key string, cfg *twinlo_setting.TwinloUpstreamSetting) (*twinloUpstreamDiscounts, string) {
	accessToken := strings.TrimSpace(cfg.AccessTokenSecret)
	if accessToken == "" || cfg.UpstreamUserId <= 0 {
		return nil, ""
	}
	discounts := &twinloUpstreamDiscounts{userId: cfg.UpstreamUserId, ratios: map[string]float64{}}
	var self struct {
		Group     string   `json:"group"`
		Quota     *float64 `json:"quota"`
		UsedQuota *float64 `json:"used_quota"`
	}
	if err := twinloUpstreamAccountGet(baseURL, "/api/user/self", cfg.UpstreamUserId, accessToken, &self); err != nil {
		return nil, err.Error()
	}
	if self.Quota != nil {
		discounts.quota, discounts.hasBalance = *self.Quota, true
		if self.UsedQuota != nil {
			discounts.usedQuota = *self.UsedQuota
		}
	}
	keyGroups, err := twinloUpstreamKeyGroups(baseURL, key, cfg.UpstreamUserId, accessToken)
	if err != nil {
		return nil, err.Error()
	}
	if len(keyGroups) == 0 {
		keyGroups = splitTwinloUpstreamGroups(self.Group)
	}
	discounts.keyGroups = keyGroups
	var groups map[string]struct {
		Ratio any `json:"ratio"`
	}
	if err := twinloUpstreamAccountGet(baseURL, "/api/user/self/groups", cfg.UpstreamUserId, accessToken, &groups); err != nil {
		return nil, err.Error()
	}
	for name, entry := range groups {
		if ratio, ok := entry.Ratio.(float64); ok && ratio > 0 {
			discounts.ratios[name] = ratio
		}
	}
	return discounts, ""
}
