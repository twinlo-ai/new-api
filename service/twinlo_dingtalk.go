package service

// Twinlo: notices to a DingTalk group robot, a notification method only
// administrators may pick. The robot's "signing" security setting is
// supported: the secret (SEC...) signs every message.

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
)

// TwinloDingtalkWebhookPrefix is the only address a DingTalk notice goes to.
const TwinloDingtalkWebhookPrefix = "https://oapi.dingtalk.com/robot/send?access_token="

var (
	twinloDingtalkLink  = regexp.MustCompile(`(?is)<a\s[^>]*href=["']([^"']+)["'][^>]*>(.*?)</a>`)
	twinloDingtalkBreak = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>|</li>|</h[1-6]>`)
	twinloDingtalkTag   = regexp.MustCompile(`<[^>]+>`)
)

// TwinloDingtalkSettingError checks a robot address and signing secret as an
// administrator saves them; "" when they are fine.
func TwinloDingtalkSettingError(webhook, secret string) string {
	webhook, secret = strings.TrimSpace(webhook), strings.TrimSpace(secret)
	if !strings.HasPrefix(webhook, TwinloDingtalkWebhookPrefix) || len(webhook) == len(TwinloDingtalkWebhookPrefix) {
		return "钉钉机器人地址必须以 " + TwinloDingtalkWebhookPrefix + " 开头 / DingTalk robot URL must start with " + TwinloDingtalkWebhookPrefix
	}
	if _, err := url.ParseRequestURI(webhook); err != nil {
		return "钉钉机器人地址格式不对 / Invalid DingTalk robot URL"
	}
	if secret != "" && !strings.HasPrefix(secret, "SEC") {
		return "钉钉加签密钥应以 SEC 开头 / DingTalk signing secret must start with SEC"
	}
	return ""
}

// twinloDingtalkText turns a notice body, which may be the HTML written for
// email, into DingTalk markdown.
func twinloDingtalkText(content string) string {
	text := twinloDingtalkLink.ReplaceAllString(content, "[$2]($1)")
	text = twinloDingtalkBreak.ReplaceAllString(text, "\n")
	text = twinloDingtalkTag.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	text = strings.ReplaceAll(text, "\r", "")
	// DingTalk markdown breaks a line only at a blank line.
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n\n")
}

// twinloDingtalkSignedURL adds DingTalk's timestamp and signature.
func twinloDingtalkSignedURL(webhook, secret string, now time.Time) string {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return webhook
	}
	stamp := strconv.FormatInt(now.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stamp + "\n" + secret))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return webhook + "&timestamp=" + stamp + "&sign=" + url.QueryEscape(sign)
}

func sendTwinloDingtalkNotify(webhook, secret string, data dto.Notify) error {
	if msg := TwinloDingtalkSettingError(webhook, secret); msg != "" {
		return fmt.Errorf("dingtalk: %s", msg)
	}
	content := data.Content
	for _, value := range data.Values {
		content = strings.Replace(content, dto.ContentValueParam, fmt.Sprintf("%v", value), 1)
	}
	title := data.Title
	body, err := common.Marshal(map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  "### " + title + "\n\n" + twinloDingtalkText(content),
		},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, twinloDingtalkSignedURL(strings.TrimSpace(webhook), secret, time.Now()), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("dingtalk: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var answer struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if resp.StatusCode != http.StatusOK || common.Unmarshal(raw, &answer) != nil || answer.ErrCode != 0 {
		return fmt.Errorf("dingtalk: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}
