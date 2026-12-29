package agent

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// ARTEX_LLM_ALLOWED_MODELS bounds every provider ARTEX builds, whichever path
// configured it (env, a saved profile, the connection test), to the models an
// API key is provisioned for.
func TestNewProviderRefusesModelOutsideAllowlist(t *testing.T) {
	t.Setenv(AllowedModelsEnv, " us.moonshotai.kimi-k3.1 ,moonshotai.kimi-k2.5,, ")
	base := Config{Format: llm.FormatOpenAI, BaseURL: "https://gateway.example/v1", APIKey: "k"}

	for _, model := range []string{"us.moonshotai.kimi-k3.1", "moonshotai.kimi-k2.5"} {
		c := base
		c.Model = model
		if _, err := c.NewProvider(); err != nil {
			t.Fatalf("%s: NewProvider refused an allowed model: %v", model, err)
		}
	}
	for _, model := range []string{"gpt-4o", "", "moonshotai.kimi-k2.5 ", "US.MOONSHOTAI.KIMI-K3.1"} {
		c := base
		c.Model = model
		_, err := c.NewProvider()
		if err == nil || !strings.Contains(err.Error(), AllowedModelsEnv) {
			t.Fatalf("%q: NewProvider err=%v, want a refusal naming %s", model, err, AllowedModelsEnv)
		}
	}
}

func TestAllowedModelsUnsetAllowsAnyModel(t *testing.T) {
	t.Setenv(AllowedModelsEnv, "")
	if got := AllowedModels(); got != nil {
		t.Fatalf("AllowedModels() = %v, want nil", got)
	}
	c := Config{Format: llm.FormatOpenAI, BaseURL: "https://gateway.example/v1", APIKey: "k", Model: "gpt-4o"}
	if _, err := c.NewProvider(); err != nil {
		t.Fatalf("NewProvider without an allowlist: %v", err)
	}
}

func TestAllowedModelsParsesList(t *testing.T) {
	t.Setenv(AllowedModelsEnv, "a, b ,,a")
	if got, want := AllowedModels(), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("AllowedModels() = %v, want %v", got, want)
	}
}
