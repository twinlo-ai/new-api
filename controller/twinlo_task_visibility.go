package controller

// Twinlo: what a customer sees of a task in the console's task log. The task
// data is the upstream's own reply, which names the upstream's task id and
// carries our transfer marker; customers see our task id instead and no
// internal fields. Administrators still see it whole.

import (
	"encoding/json"
)

// twinloTaskDataHidden are fields of the upstream reply customers do not see.
var twinloTaskDataHidden = []string{"vendor_task_id", "twinlo_oss", "request_id"}

func twinloUserTaskData(raw json.RawMessage, taskID string) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return raw
	}
	for _, key := range twinloTaskDataHidden {
		delete(data, key)
	}
	if _, ok := data["id"]; ok {
		data["id"] = taskID
	}
	// DashScope (Wan) replies keep the task ids under "output".
	if output, ok := data["output"].(map[string]any); ok {
		delete(output, "vendor_task_id")
		if _, ok := output["task_id"]; ok {
			output["task_id"] = taskID
		}
	}
	out, err := json.Marshal(data)
	if err != nil {
		return raw
	}
	return out
}
