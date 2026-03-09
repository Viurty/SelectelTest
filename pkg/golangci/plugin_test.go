package golangci_test

import (
	"slices"
	"testing"

	"github.com/Viurty/SelectelTest/pkg/analyzer"
	_ "github.com/Viurty/SelectelTest/pkg/golangci"
	"github.com/golangci/plugin-module-register/register"
)

func TestPluginIsRegistered(t *testing.T) {
	newPlugin, err := register.GetPlugin("loglint")
	if err != nil {
		t.Fatalf("plugin not registered: %v", err)
	}

	p, err := newPlugin(nil)
	if err != nil {
		t.Fatalf("cannot create plugin: %v", err)
	}

	analyzers, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatalf("cannot build analyzers: %v", err)
	}
	if len(analyzers) != 1 {
		t.Fatalf("expected exactly 1 analyzer, got %d", len(analyzers))
	}
	if analyzers[0].Name != "loglint" {
		t.Fatalf("unexpected analyzer name: %s", analyzers[0].Name)
	}

	if p.GetLoadMode() != register.LoadModeTypesInfo {
		t.Fatalf("unexpected load mode: %s", p.GetLoadMode())
	}
}

func TestPluginSettingsSensitiveKeywords(t *testing.T) {
	t.Cleanup(func() {
		analyzer.SetSensitiveKeywords(nil)
	})

	newPlugin, err := register.GetPlugin("loglint")
	if err != nil {
		t.Fatalf("plugin not registered: %v", err)
	}

	_, err = newPlugin(map[string]any{
		"sensitive-keywords": []any{"secret_token", "customer_pin"},
	})
	if err != nil {
		t.Fatalf("cannot decode plugin settings: %v", err)
	}

	got := analyzer.GetSensitiveKeywords()
	if !slices.Contains(got, "secret_token") || !slices.Contains(got, "customer_pin") {
		t.Fatalf("expected custom sensitive keywords to be applied, got: %v", got)
	}
}
