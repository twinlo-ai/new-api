package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Twinlo: an admin sets an account discount through the user update API.
// EditWithTx reloads the user from the database, so the requested discount
// must survive that reload.
func TestUpdateUserSavesAccountDiscount(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, authz.Init(db))
	user := model.User{
		Username: "discount-user", Password: "password", Role: common.RoleCommonUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1,
	}
	require.NoError(t, db.Create(&user).Error)

	update := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/user/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("id", 9999)
		c.Set("role", common.RoleRootUser)
		c.Set("username", "root-operator")
		c.Set(common.RequestIdKey, "discount-test-request")
		UpdateUser(c)
		return recorder
	}

	recorder := update(fmt.Sprintf(`{"id":%d,"username":"discount-user","group":"default","discount":0.8}`, user.Id))
	require.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Equal(t, 0.8, model.GetUserDiscount(user.Id))

	// Leaving the discount out keeps it.
	recorder = update(fmt.Sprintf(`{"id":%d,"username":"discount-user","group":"default"}`, user.Id))
	require.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Equal(t, 0.8, model.GetUserDiscount(user.Id))

	// An out-of-range discount is refused.
	recorder = update(fmt.Sprintf(`{"id":%d,"username":"discount-user","group":"default","discount":20}`, user.Id))
	assert.Contains(t, recorder.Body.String(), `"success":false`)
	assert.Equal(t, 0.8, model.GetUserDiscount(user.Id))
}

// Twinlo: creating an account can set its group, remark and discount, and
// returns the new account's id so its starting quota can be set.
func TestCreateUserSetsAccountDiscountAndGroup(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, authz.Init(db))

	create := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("id", 9999)
		c.Set("role", common.RoleRootUser)
		c.Set("username", "root-operator")
		c.Set(common.RequestIdKey, "create-discount-test-request")
		CreateUser(c)
		return recorder
	}

	recorder := create(`{"username":"new-customer","password":"password-123","role":1,"group":"default","remark":"trial","discount":0.75}`)
	require.Contains(t, recorder.Body.String(), `"success":true`)
	var created model.User
	require.NoError(t, db.Where("username = ?", "new-customer").First(&created).Error)
	assert.Contains(t, recorder.Body.String(), fmt.Sprintf(`"id":%d`, created.Id))
	assert.Equal(t, "default", created.Group)
	assert.Equal(t, "trial", created.Remark)
	assert.Equal(t, 0.75, model.GetUserDiscount(created.Id))

	// An unknown group or an out-of-range discount is refused.
	recorder = create(`{"username":"bad-group","password":"password-123","role":1,"group":"no-such-group"}`)
	assert.Contains(t, recorder.Body.String(), `"success":false`)
	recorder = create(`{"username":"bad-discount","password":"password-123","role":1,"discount":20}`)
	assert.Contains(t, recorder.Body.String(), `"success":false`)
}

// Twinlo: per-model discounts replace the account discount for their models.
func TestUpdateUserSavesModelAccountDiscounts(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, authz.Init(db))
	user := model.User{
		Username: "model-discount-user", Password: "password", Role: common.RoleCommonUser,
		Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1,
	}
	require.NoError(t, db.Create(&user).Error)

	update := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/user/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("id", 9999)
		c.Set("role", common.RoleRootUser)
		c.Set("username", "root-operator")
		c.Set(common.RequestIdKey, "model-discount-test-request")
		UpdateUser(c)
		return recorder
	}

	recorder := update(fmt.Sprintf(`{"id":%d,"username":"model-discount-user","group":"default","discount":0.9,"model_discounts":{"video-a":0.5}}`, user.Id))
	require.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Equal(t, 0.5, model.GetUserModelDiscount(user.Id, "video-a"))
	assert.Equal(t, 0.9, model.GetUserModelDiscount(user.Id, "text-b"))

	// Leaving them out keeps them; a bad value is refused.
	recorder = update(fmt.Sprintf(`{"id":%d,"username":"model-discount-user","group":"default"}`, user.Id))
	require.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Equal(t, 0.5, model.GetUserModelDiscount(user.Id, "video-a"))
	recorder = update(fmt.Sprintf(`{"id":%d,"username":"model-discount-user","group":"default","model_discounts":{"video-a":0}}`, user.Id))
	assert.Contains(t, recorder.Body.String(), `"success":false`)
	assert.Equal(t, 0.5, model.GetUserModelDiscount(user.Id, "video-a"))

	// An empty set clears them.
	recorder = update(fmt.Sprintf(`{"id":%d,"username":"model-discount-user","group":"default","model_discounts":{}}`, user.Id))
	require.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Equal(t, 0.9, model.GetUserModelDiscount(user.Id, "video-a"))
}

func TestApplyTwinloModelDiscountsScalesOnlyThoseModels(t *testing.T) {
	pricing := []model.Pricing{
		{ModelName: "video-a", BillingExpr: `u("video_input") == "video" ? tier("v", u("tokens") * 3 / 1000000) : tier("n", u("tokens") * 5 / 1000000)`},
		{ModelName: "chat-b", ModelRatio: 2, BillingExpr: `tier("base", p * 1 + c * 4 + cr * 0.02) * (hour("Asia/Shanghai") >= 9 ? 2 : 1)`},
		{ModelName: "chat-c", ModelRatio: 2},
	}
	// The account pays 0.8; video-a 0.4 and chat-b 1.6 of their own.
	applyTwinloModelDiscounts(pricing, 0.8, map[string]float64{"video-a": 0.4, "chat-b": 1.6})
	assert.Equal(t, `u("video_input") == "video" ? tier("v", u("tokens") * 1.5 / 1000000) : tier("n", u("tokens") * 2.5 / 1000000)`, pricing[0].BillingExpr)
	assert.Equal(t, `tier("base", p * 2 + c * 8 + cr * 0.04) * (hour("Asia/Shanghai") >= 9 ? 2 : 1)`, pricing[1].BillingExpr)
	assert.Equal(t, 4.0, pricing[1].ModelRatio)
	assert.Equal(t, 2.0, pricing[2].ModelRatio)
}
