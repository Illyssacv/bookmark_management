package api

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name Config --filename config_mock.go --outpkg mocks
func TestLoadGenerateInstanceWhenENVEmpty(t *testing.T) {
	t.Setenv("INSTANCE_ID", "")
	cfg, err := Load()
	require.NoError(t, err)
	parsed, err := uuid.Parse(cfg.InstanceId)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(4), parsed.Version())
}
func TestLoadGenerateInstanceWhenENVNotEmpty(t *testing.T) {
	t.Setenv("INSTANCE_ID", "test-instance-id")
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "test-instance-id", cfg.InstanceId)
}
