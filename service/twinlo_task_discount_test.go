package service

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/require"
)

// Settlement and refund logs name the account discount their group ratio
// includes, as the submit log does.
func TestTwinloTaskBillingOtherNamesUserDiscount(t *testing.T) {
	task := &model.Task{}
	task.PrivateData.BillingContext = &model.TaskBillingContext{GroupRatio: 0.8, UserDiscount: 0.8}
	require.Contains(t, taskBillingOther(task).JSONString(), `"user_discount":0.8`)

	task.PrivateData.BillingContext = &model.TaskBillingContext{GroupRatio: 1, UserDiscount: 1}
	require.NotContains(t, taskBillingOther(task).JSONString(), "user_discount")
}
