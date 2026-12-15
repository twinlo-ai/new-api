package controller

import (
	"encoding/json"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/require"
)

func TestTwinloTaskLogHidesUpstreamIdsFromCustomers(t *testing.T) {
	task := &model.Task{
		TaskID: "task_ours",
		Status: model.TaskStatusSuccess,
		Data:   json.RawMessage(`{"id":"cgt-upstream","vendor_task_id":"cgt-vendor","twinlo_oss":true,"status":"succeeded","usage":{"total_tokens":40594}}`),
	}

	userView := tasksToDto([]*model.Task{task}, false, common.RoleCommonUser)[0]
	var data map[string]any
	require.NoError(t, json.Unmarshal(userView.Data, &data))
	require.Equal(t, "task_ours", data["id"])
	require.NotContains(t, data, "vendor_task_id")
	require.NotContains(t, data, "twinlo_oss")
	require.Equal(t, "succeeded", data["status"])
	require.NotContains(t, string(userView.Data), "cgt-")

	adminView := tasksToDto([]*model.Task{task}, false, common.RoleAdminUser)[0]
	require.Contains(t, string(adminView.Data), "cgt-upstream")
	require.Contains(t, string(adminView.Data), "twinlo_oss")
}
