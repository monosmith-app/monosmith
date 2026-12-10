package settingssource

import (
	"sort"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/languagenames"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/settingsview"
	"github.com/monosmith-app/monosmith/apps/smith/features/workspace"
	"github.com/monosmith-app/monosmith/libs/words/words"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// registryNone is the registry value that releases a package by its tag only.
const registryNone = "none"

// withProjectChoices gives the project settings whose values come from the
// workspace (stack, registry, language) their fixed set of values, each
// explained, so the Settings tab offers a choice instead of a text box. A
// setting with no value to offer keeps its text box.
//
// Parameters: settings are the project's settings; p is the project, with the
// workspace's stacks; cfg is the loaded smith.toml; languages are the enabled
// language plugins.
// Returns: settings, with Choices filled where a set of values is known.
func withProjectChoices(settings []settingsview.Setting, p settingsview.ProjectRef, cfg workspace.Config, languages []string) []settingsview.Setting {
	for i, st := range settings {
		var choices []settingsview.Option
		switch st.Name {
		case "stack":
			choices = stackOptions(p.Stacks, p.Language)
		case "registry":
			choices = registryOptions(cfg.Registries)
		case "language":
			choices = languageOptions(languages)
		default:
			continue
		}
		for j := range choices {
			choices[j].Default = st.Default != "" && choices[j].Value == st.Default
		}
		settings[i].Choices = choices
	}
	return settings
}

// stackOptions are the stacks of the project's language, by name; a stack
// that cannot be used says why.
func stackOptions(stacks []settingsview.StackChoice, language string) []settingsview.Option {
	var out []settingsview.Option
	for _, s := range stacks {
		if language != "" && s.Language != language {
			continue
		}
		about := s.Description
		if s.Problem != "" {
			about = words.Say("settingssource.choice.stack.unusable", "description", about, "problem", s.Problem)
		}
		out = append(out, settingsview.Option{Value: s.Name, Description: strings.TrimSpace(about)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Value < out[j].Value })
	return out
}

// registryOptions are "none", "github-release" and each [registries] entry,
// with the places it publishes to.
func registryOptions(registries map[string]workspace.RegistryConfig) []settingsview.Option {
	out := []settingsview.Option{
		{Value: registryNone, Description: words.Say("settingssource.choice.registry.none")},
		{Value: protocol.RegistryGitHubRelease, Description: words.Say("settingssource.choice.registry.github")},
	}
	names := make([]string, 0, len(registries))
	for name := range registries {
		if name != registryNone && name != protocol.RegistryGitHubRelease {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		r := registries[name]
		var where []string
		for _, url := range []string{r.NPM, r.PyPI, r.NuGet, r.Maven} {
			if url != "" {
				where = append(where, url)
			}
		}
		out = append(out, settingsview.Option{Value: name, Description: words.Say("settingssource.choice.registry.entry", "name", name, "where", strings.Join(where, ", "))})
	}
	return out
}

// languageOptions are the enabled language plugins, each with what it builds.
func languageOptions(languages []string) []settingsview.Option {
	var out []settingsview.Option
	for _, l := range languagenames.Order(languages) {
		out = append(out, settingsview.Option{Value: l, Description: languagenames.Describe(l)})
	}
	return out
}
