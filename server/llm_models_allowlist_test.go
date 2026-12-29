package server

import (
	"reflect"
	"testing"

	"github.com/Autumn-27/artex/agent"
)

// With ARTEX_LLM_ALLOWED_MODELS set, the model list is the allowlist, without
// asking the provider: Bedrock's OpenAI endpoint has no /models at all.
func TestLLMModelsReturnsAllowlist(t *testing.T) {
	t.Setenv(agent.AllowedModelsEnv, "us.moonshotai.kimi-k3.1, moonshotai.kimi-k2.5")
	s := &Server{}
	resp := postJSON(t, s.pgListModels, "/api/llm/models", map[string]any{
		"provider": "openai", "base_url": "http://127.0.0.1:1/v1", "api_key": "sk-test",
	})
	want := []any{"us.moonshotai.kimi-k3.1", "moonshotai.kimi-k2.5"}
	if resp["ok"] != true || !reflect.DeepEqual(resp["models"], want) {
		t.Fatalf("models = %v, want ok with %v", resp, want)
	}
}
