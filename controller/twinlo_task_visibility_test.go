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

func TestTwinloTaskLogHidesDashScopeIdsFromCustomers(t *testing.T) {
	task := &model.Task{
		TaskID: "task_ours",
		Status: model.TaskStatusSuccess,
		Data:   json.RawMessage(`{"output":{"task_id":"task_upstream","vendor_task_id":"02285b3d","task_status":"SUCCEEDED"},"request_id":"688744ee","usage":{"output_video_duration":2}}`),
	}

	userView := tasksToDto([]*model.Task{task}, false, common.RoleCommonUser)[0]
	text := string(userView.Data)
	require.Contains(t, text, `"task_id":"task_ours"`)
	require.NotContains(t, text, "task_upstream")
	require.NotContains(t, text, "02285b3d")
	require.NotContains(t, text, "688744ee")
	require.Contains(t, text, "output_video_duration")

	adminView := tasksToDto([]*model.Task{task}, false, common.RoleAdminUser)[0]
	require.Contains(t, string(adminView.Data), "task_upstream")
}
