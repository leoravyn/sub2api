package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTokexOpenAICodexHeaderAllowlists(t *testing.T) {
	required := []string{
		"session_id",
		"session-id",
		"thread_id",
		"thread-id",
		"x-client-request-id",
		"originator",
		"user-agent",
		"x-codex-turn-state",
	}
	for _, h := range required {
		require.True(t, openaiAllowedHeaders[h], "openaiAllowedHeaders missing %s", h)
		require.True(t, isOpenAIPassthroughAllowedRequestHeader(h, false), "passthrough allowlist missing %s", h)
	}
	require.False(t, isOpenAIPassthroughAllowedRequestHeader("authorization", false))
	require.False(t, isOpenAIPassthroughAllowedRequestHeader("x-unrelated-noise", false))
}
