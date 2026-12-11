package models

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

func TestGPT63AstraPresentInEmbeddedCodexCatalogs(t *testing.T) {
	plans := []struct {
		name   string
		models []*registry.ModelInfo
	}{
		{"codex-team", registry.GetCodexTeamModels()},
		{"codex-plus", registry.GetCodexPlusModels()},
		{"codex-pro", registry.GetCodexProModels()},
	}
	for _, plan := range plans {
		t.Run(plan.name, func(t *testing.T) {
			var found *registry.ModelInfo
			for _, m := range plan.models {
				if m != nil && m.ID == "gpt-6.3-astra" {
					found = m
					break
				}
			}
			if found == nil {
				t.Fatalf("%s missing gpt-6.3-astra", plan.name)
			}
			if found.ContextLength != 272000 || found.MaxCompletionTokens != 128000 {
				t.Fatalf("%s gpt-6.3-astra limits = (%d, %d), want (272000, 128000)", plan.name, found.ContextLength, found.MaxCompletionTokens)
			}
		})
	}
}

func TestGPT63AstraPersistentReasoningLevelGatedByClientVersion(t *testing.T) {
	available := []map[string]any{{"id": "gpt-6.3-astra", "owned_by": "openai"}}

	hasEffort := func(t *testing.T, clientVersion, wantEffort string) bool {
		t.Helper()
		resp := BuildResponseForClient(available, nil, false, clientVersion)
		modelsSlice, ok := resp["models"].([]map[string]any)
		if !ok || len(modelsSlice) != 1 {
			t.Fatalf("BuildResponse(%q) models = %#v, want 1 model", clientVersion, resp["models"])
		}
		entry := modelsSlice[0]
		if slug := stringModelValue(entry, "slug"); slug != "gpt-6.3-astra" {
			t.Fatalf("slug = %q, want gpt-6.3-astra", slug)
		}
		rawLevels, ok := entry["supported_reasoning_levels"].([]any)
		if !ok {
			t.Fatalf("supported_reasoning_levels = %#v, want []any", entry["supported_reasoning_levels"])
		}
		for _, item := range rawLevels {
			if m, okMap := item.(map[string]any); okMap && stringModelValue(m, "effort") == wantEffort {
				return true
			}
		}
		return false
	}

	if !hasEffort(t, "0.177.0", "persistent") {
		t.Fatal("client 0.177.0 should advertise persistent reasoning effort for gpt-6.3-astra")
	}
	if !hasEffort(t, "", "persistent") {
		t.Fatal("empty client version should preserve persistent reasoning effort for gpt-6.3-astra")
	}
	if hasEffort(t, "0.176.9", "persistent") {
		t.Fatal("client 0.176.9 should not advertise persistent reasoning effort")
	}
	if !hasEffort(t, "0.176.9", "ultra") {
		t.Fatal("client 0.176.9 should still advertise ultra reasoning effort")
	}
	if hasEffort(t, "0.143.9", "persistent") || hasEffort(t, "0.143.9", "ultra") {
		t.Fatal("legacy client 0.143.9 should not advertise persistent or ultra reasoning effort")
	}
}
