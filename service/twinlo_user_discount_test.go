package service

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Twinlo: per-account discount.
func TestUserDiscountDefaultsAndUpdates(t *testing.T) {
	truncate(t)
	const userID = 42
	seedUser(t, userID, 10_000)

	assert.Equal(t, 1.0, model.GetUserDiscount(userID), "a new account pays full price")

	require.NoError(t, model.SetUserDiscount(userID, 0.8))
	assert.Equal(t, 0.8, model.GetUserDiscount(userID))

	assert.Error(t, model.SetUserDiscount(userID, 0))
	assert.Error(t, model.SetUserDiscount(userID, 11))
	assert.Equal(t, 0.8, model.GetUserDiscount(userID), "a rejected value keeps the old one")
}

func TestConsumeLogRecordsUserDiscount(t *testing.T) {
	truncate(t)
	const userID, channelID = 43, 43
	seedUser(t, userID, 10_000)
	seedChannel(t, channelID)
	require.NoError(t, model.SetUserDiscount(userID, 0.85))

	task := makeTask(userID, channelID, 100, 0, BillingSourceWallet, 0)
	info := &relaycommon.RelayInfo{
		UserId:          userID,
		OriginModelName: "doubao-seedance-2-5-260628",
		UsingGroup:      "default",
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelId: channelID},
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{Action: "text_to_video"},
		PriceData: types.PriceData{
			ModelPrice:     0.02,
			Quota:          100,
			GroupRatioInfo: types.GroupRatioInfo{GroupRatio: 0.85},
		},
	}
	log := callLogTaskConsumption(t, info, task)

	var other map[string]any
	require.NoError(t, common.UnmarshalJsonStr(log.Other, &other))
	assert.Equal(t, 0.85, other["user_discount"])
}
