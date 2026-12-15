package service

import (
	"fmt"
	"testing"

	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/assert"
)

// Twinlo: callers see what the plugin threw, not the plugin's name, version
// or source location.
func TestTaskErrorWrapperShowsOnlyPluginHookMessage(t *testing.T) {
	err := fmt.Errorf("build submit: %w", &pluginruntime.HookError{Hook: "buildSubmitRequest", Message: "resolution must be one of 480p, 720p"})
	taskErr := TaskErrorWrapper(err, "invalid_request", 400)
	assert.Equal(t, "resolution must be one of 480p, 720p", taskErr.Message)
}
