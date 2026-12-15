package twinlo_setting

import (
	"net"
	"os"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

// TwinloAdminSetting limits where administrators may work from.
// DB keys: twinlo_admin.<json field>.
type TwinloAdminSetting struct {
	// IPs and CIDR ranges administrators may sign in and call admin APIs
	// from, separated by commas, spaces or new lines. Empty allows any.
	IPAllowlist string `json:"ip_allowlist"`
}

var twinloAdminSetting = TwinloAdminSetting{}

func init() {
	config.GlobalConfig.Register("twinlo_admin", &twinloAdminSetting)
}

// AdminIPAllowlistOffEnv turns the allowlist off from the server, for when
// an administrator is locked out.
const AdminIPAllowlistOffEnv = "TWINLO_ADMIN_IP_ALLOWLIST_OFF"

// ParseAdminIPAllowlist splits an allowlist and reports entries that are not
// an IP or a CIDR range.
func ParseAdminIPAllowlist(value string) (entries []string, invalid []string) {
	for _, entry := range strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ' ' || r == '\t' || r == '，'
	}) {
		if net.ParseIP(entry) == nil {
			if _, _, err := net.ParseCIDR(entry); err != nil {
				invalid = append(invalid, entry)
				continue
			}
		}
		entries = append(entries, entry)
	}
	return entries, invalid
}

// AdminIPAllowedBy says whether ip is allowed by an allowlist value.
func AdminIPAllowedBy(value string, ip string) bool {
	entries, _ := ParseAdminIPAllowlist(value)
	if len(entries) == 0 {
		return true
	}
	parsed := net.ParseIP(strings.TrimSpace(ip))
	return parsed != nil && common.IsIpInCIDRList(parsed, entries)
}

// AdminIPAllowed says whether an administrator may work from ip now.
func AdminIPAllowed(ip string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(AdminIPAllowlistOffEnv))) {
	case "1", "true", "yes":
		return true
	}
	return AdminIPAllowedBy(twinloAdminSetting.IPAllowlist, ip)
}
