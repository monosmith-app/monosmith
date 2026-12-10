package settingssource

import (
	"slices"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/settingsview"
	"github.com/monosmith-app/monosmith/apps/smith/features/workspace"
)

func values(options []settingsview.Option) []string {
	var out []string
	for _, o := range options {
		out = append(out, o.Value)
	}
	return out
}

func TestTheStackSettingOffersTheStacksOfTheProjectsLanguage(t *testing.T) {
	p := settingsview.ProjectRef{Language: "node", Stacks: []settingsview.StackChoice{
		{Name: "node-vitest", Language: "node", Description: "Vitest"},
		{Name: "go", Language: "go"},
		{Name: "node-jest", Language: "node", Description: "Jest"},
		{Name: "broken", Language: "node", Description: "Broken", Problem: "plugin x is not loaded"},
	}}
	got := withProjectChoices([]settingsview.Setting{{Name: "stack", Type: "string"}}, p, workspace.Config{}, nil)
	if want := []string{"broken", "node-jest", "node-vitest"}; !slices.Equal(values(got[0].Choices), want) {
		t.Fatalf("stack choices = %v, want %v", values(got[0].Choices), want)
	}
	if got[0].Choices[1].Description != "Jest" {
		t.Errorf("node-jest is described as %q, want its description", got[0].Choices[1].Description)
	}
	if !strings.Contains(got[0].Choices[0].Description, "plugin x is not loaded") {
		t.Errorf("an unusable stack says %q, want why it cannot be used", got[0].Choices[0].Description)
	}
}

func TestTheStackSettingStaysTypedWhileNoStackIsKnown(t *testing.T) {
	got := withProjectChoices([]settingsview.Setting{{Name: "stack", Type: "string"}}, settingsview.ProjectRef{Language: "node"}, workspace.Config{}, nil)
	if len(got[0].Choices) != 0 {
		t.Fatalf("stack choices = %v, want none so the value is typed", values(got[0].Choices))
	}
}

func TestTheRegistrySettingOffersNoneGitHubReleaseAndEachRegistry(t *testing.T) {
	cfg := workspace.Config{Registries: map[string]workspace.RegistryConfig{
		"public-npm": {NPM: "https://registry.npmjs.org/"},
		"feed":       {NPM: "https://f/npm/", NuGet: "https://f/index.json"},
	}}
	got := withProjectChoices([]settingsview.Setting{{Name: "registry", Type: "string"}}, settingsview.ProjectRef{}, cfg, nil)
	if want := []string{"none", "github-release", "feed", "public-npm"}; !slices.Equal(values(got[0].Choices), want) {
		t.Fatalf("registry choices = %v, want %v", values(got[0].Choices), want)
	}
	if d := got[0].Choices[2].Description; !strings.Contains(d, "https://f/npm/") || !strings.Contains(d, "https://f/index.json") {
		t.Errorf("feed is described as %q, want the places it publishes to", d)
	}
}

func TestTheLanguageSettingOffersTheEnabledLanguagePlugins(t *testing.T) {
	got := withProjectChoices([]settingsview.Setting{{Name: "language", Type: "string"}}, settingsview.ProjectRef{}, workspace.Config{}, []string{"rust", "go"})
	if want := []string{"go", "rust"}; !slices.Equal(values(got[0].Choices), want) {
		t.Fatalf("language choices = %v, want %v", values(got[0].Choices), want)
	}
	if got[0].Choices[0].Description == "" {
		t.Error("go has no description")
	}
}

func TestOtherSettingsKeepTheirTextBox(t *testing.T) {
	got := withProjectChoices([]settingsview.Setting{{Name: "tag_prefix", Type: "string"}}, settingsview.ProjectRef{}, workspace.Config{}, []string{"go"})
	if len(got[0].Choices) != 0 {
		t.Fatalf("tag_prefix choices = %v, want none", values(got[0].Choices))
	}
}
