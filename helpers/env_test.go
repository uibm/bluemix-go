package helpers

import (
	"os"
	"testing"
)

func TestEnvFallBack(t *testing.T) {
	// Set up test environment variables
	os.Setenv("TEST_ENV_VAR_1", "value1")
	os.Setenv("TEST_ENV_VAR_2", "value2")
	defer os.Unsetenv("TEST_ENV_VAR_1")
	defer os.Unsetenv("TEST_ENV_VAR_2")

	tests := []struct {
		name         string
		envs         []string
		defaultValue string
		expected     string
	}{
		{
			name:         "first env var exists",
			envs:         []string{"TEST_ENV_VAR_1", "TEST_ENV_VAR_2"},
			defaultValue: "default",
			expected:     "value1",
		},
		{
			name:         "second env var exists",
			envs:         []string{"NONEXISTENT_VAR", "TEST_ENV_VAR_2"},
			defaultValue: "default",
			expected:     "value2",
		},
		{
			name:         "no env vars exist",
			envs:         []string{"NONEXISTENT_VAR_1", "NONEXISTENT_VAR_2"},
			defaultValue: "default",
			expected:     "default",
		},
		{
			name:         "empty envs list",
			envs:         []string{},
			defaultValue: "default",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EnvFallBack(tt.envs, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("EnvFallBack() = %q, want %q", result, tt.expected)
			}
		})
	}
}
