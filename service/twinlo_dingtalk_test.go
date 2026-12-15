package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTwinloDingtalkSettingError(t *testing.T) {
	assert.Empty(t, TwinloDingtalkSettingError(TwinloDingtalkWebhookPrefix+"abc", "SECxyz"))
	assert.Empty(t, TwinloDingtalkSettingError(TwinloDingtalkWebhookPrefix+"abc", ""))
	assert.NotEmpty(t, TwinloDingtalkSettingError("https://example.com/robot/send?access_token=abc", ""))
	assert.NotEmpty(t, TwinloDingtalkSettingError(TwinloDingtalkWebhookPrefix, ""))
	assert.NotEmpty(t, TwinloDingtalkSettingError(TwinloDingtalkWebhookPrefix+"abc", "xyz"))
}

func TestTwinloDingtalkText(t *testing.T) {
	got := twinloDingtalkText(`<p>余额不足 &amp; 请充值</p><br/>点击 <a href="https://x.example/wallet">充值</a>`)
	assert.Equal(t, "余额不足 & 请充值\n\n点击 [充值](https://x.example/wallet)", got)
	assert.Equal(t, "第一行\n\n第二行", twinloDingtalkText("第一行\n第二行"))
}

func TestTwinloDingtalkSignedURL(t *testing.T) {
	now := time.UnixMilli(1797300000123)
	got := twinloDingtalkSignedURL(TwinloDingtalkWebhookPrefix+"abc", "SECxyz", now)
	require.True(t, strings.HasPrefix(got, TwinloDingtalkWebhookPrefix+"abc&timestamp=1797300000123&sign="))
	sign, err := url.QueryUnescape(strings.SplitN(got, "&sign=", 2)[1])
	require.NoError(t, err)
	mac := hmac.New(sha256.New, []byte("SECxyz"))
	mac.Write([]byte("1797300000123\nSECxyz"))
	assert.Equal(t, base64.StdEncoding.EncodeToString(mac.Sum(nil)), sign)
	assert.Equal(t, TwinloDingtalkWebhookPrefix+"abc", twinloDingtalkSignedURL(TwinloDingtalkWebhookPrefix+"abc", "", now))
}
