package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatUserAgentForDisplay_Codex(t *testing.T) {
	tests := []struct {
		ua       string
		referer  string
		expected string
	}{
		{
			ua:       "codex_exec/0.140.0 (Ubuntu 24.4.0...)",
			expected: "Codex CLI 0.140.0",
		},
		{
			ua:       "codex-cli/0.1.2",
			expected: "Codex CLI 0.1.2",
		},
		{
			ua:       "codex/1.2.3",
			expected: "Codex CLI 1.2.3",
		},
		{
			ua:       "openai-codex/2.0.0",
			expected: "Codex CLI 2.0.0",
		},
		{
			ua:       "codex",
			expected: "Codex CLI",
		},
	}

	for _, tt := range tests {
		actual := FormatUserAgentForDisplay(tt.ua, tt.referer)
		assert.Equal(t, tt.expected, actual)
	}
}
