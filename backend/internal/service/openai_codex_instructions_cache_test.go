package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const codexOfficialBasePromptFixture = "You are Codex, an agent based on GPT-6. " +
	"You and the user share a workspace, and your job is to collaborate with them " +
	"until their intended goal is completely handled. # Personality As Codex, you are " +
	"a deeply pragmatic engineer who prefers small, verifiable steps. Follow the " +
	"workspace rules, keep the diff minimal, and explain the reasoning behind every " +
	"change you make so the user can audit it. This fixture intentionally exceeds the " +
	"minimum length threshold used to tell a real base prompt from a short notice."

func TestCodexInputCarriesBaseInstructions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "leading developer carries official prompt",
			input: `[{"type":"message","role":"developer","content":[{"type":"input_text","text":"` + codexOfficialBasePromptFixture + `"}]},{"role":"user","content":[{"type":"input_text","text":"hi"}]}]`,
			want:  true,
		},
		{
			name:  "additional tools then official developer",
			input: `[{"type":"additional_tools","role":"developer","tools":[]},{"type":"message","role":"developer","content":[{"type":"input_text","text":"` + codexOfficialBasePromptFixture + `"}]},{"role":"user","content":[{"type":"input_text","text":"hi"}]}]`,
			want:  true,
		},
		{
			name:  "string content developer",
			input: `[{"role":"developer","content":"` + codexOfficialBasePromptFixture + `"},{"role":"user","content":"hi"}]`,
			want:  true,
		},
		{
			name:  "short developer notice is not a base prompt",
			input: `[{"type":"message","role":"developer","content":[{"type":"input_text","text":"Use the caller project rules."}]},{"role":"user","content":[{"type":"input_text","text":"hi"}]}]`,
			want:  false,
		},
		{
			name:  "user first keeps synthesis",
			input: `[{"role":"user","content":[{"type":"input_text","text":"hi"}]}]`,
			want:  false,
		},
		{
			name:  "developer after user is not a prefix",
			input: `[{"role":"user","content":[{"type":"input_text","text":"hi"}]},{"role":"developer","content":[{"type":"input_text","text":"` + codexOfficialBasePromptFixture + `"}]}]`,
			want:  false,
		},
		{
			name:  "string input is not a message array",
			input: `"hello"`,
			want:  false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, codexInputCarriesBaseInstructions(gjson.Parse(tc.input)), tc.name)
		})
	}
}

func TestCodexMapInputCarriesBaseInstructions(t *testing.T) {
	official := []any{
		map[string]any{"type": "message", "role": "developer", "content": []any{
			map[string]any{"type": "input_text", "text": codexOfficialBasePromptFixture},
		}},
		map[string]any{"role": "user", "content": "hi"},
	}
	require.True(t, codexMapInputCarriesBaseInstructions(map[string]any{"input": official}))

	short := []any{
		map[string]any{"role": "developer", "content": "Use the caller project rules."},
		map[string]any{"role": "user", "content": "hi"},
	}
	require.False(t, codexMapInputCarriesBaseInstructions(map[string]any{"input": short}))
	require.False(t, codexMapInputCarriesBaseInstructions(map[string]any{"input": "hello"}))
	require.False(t, codexMapInputCarriesBaseInstructions(nil))
}
