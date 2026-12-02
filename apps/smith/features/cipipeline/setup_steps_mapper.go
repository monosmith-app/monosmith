package cipipeline

import (
	"fmt"
	"strings"
)

// GitHubSetup is how every job smith writes starts, as GitHub Actions steps
// (at a job's steps indentation): checkout with full history, the
// toolchains, smith at the version that wrote it, and smith ci setup.
func GitHubSetup(m Model) string {
	var b strings.Builder
	b.WriteString(`      - uses: actions/checkout@v7
        with:
          fetch-depth: 0
`)
	b.WriteString(githubSiblingCheckouts(m))
	for _, t := range m.Toolchains {
		b.WriteString(githubSetup(t))
	}
	b.WriteString(githubInstallSmith(m, false))
	b.WriteString(githubSiblingPreBuilds(m))
	b.WriteString("      - name: Setup\n        run: smith ci setup\n")
	return b.String()
}

// AzureSetup is the same start as Azure Pipelines steps (at the top level's
// indentation).
func AzureSetup(m Model) string {
	var b strings.Builder
	b.WriteString(`  - checkout: self
    fetchDepth: '0'
`)
	for _, t := range m.Toolchains {
		b.WriteString(azureSetup(t))
	}
	b.WriteString(azureInstallSmith(m, "  "))
	b.WriteString("  - bash: smith ci setup\n    displayName: Setup\n")
	return b.String()
}

// githubInstallSmith is the GitHub Actions step that installs smith (see
// SmithInstallFor). bash makes the script step portable to the Windows
// runners of the native job; the registry step is always bash.
func githubInstallSmith(m Model, bash bool) string {
	return githubInstallSmithOnly(m, bash) + githubActionsCacheStep(m)
}

// githubActionsCacheStep hands smith the address and token of the GitHub
// Actions cache service when the remote cache is gha://. GitHub gives them to
// actions only, not to run steps, so a script action exports them to the
// steps after it.
func githubActionsCacheStep(m Model) string {
	if !m.GitHubActionsCache {
		return ""
	}
	return `      - name: Give smith the GitHub Actions cache
        uses: actions/github-script@v9
        with:
          script: |
            core.exportVariable('ACTIONS_RESULTS_URL', process.env.ACTIONS_RESULTS_URL)
            core.exportVariable('ACTIONS_RUNTIME_TOKEN', process.env.ACTIONS_RUNTIME_TOKEN)
`
}

// githubInstallSmithOnly is the install step alone.
func githubInstallSmithOnly(m Model, bash bool) string {
	i := SmithInstallFor(m)
	if !i.Script {
		command := i.HostedCommand()
		if dir := i.HostedPathDir(); dir != "" {
			command += "\necho \"" + dir + "\" >> \"$GITHUB_PATH\"\nexport PATH=\"" + dir + ":$PATH\""
		}
		command += "\nsmith --version"
		// The launcher asks GitHub's API for the newest smith when none is
		// pinned: anonymously, shared runners hit its rate limit (403).
		return githubLauncherCache(i) + "      - name: Install smith\n        shell: bash\n        env:\n          GITHUB_TOKEN: ${{ github.token }}\n        run: " + runValue("        ", command)
	}
	shell := ""
	if bash {
		shell = "        shell: bash\n"
	}
	return fmt.Sprintf(`      - name: Install smith
%s        run: sh %s "$SMITH_VERSION"
        env:
          SMITH_VERSION: %s
          GITHUB_TOKEN: ${{ github.token }}
`, shell, InstallScriptPath, m.SmithVersion)
}

// azureInstallSmith is the Azure Pipelines step that installs smith, at the
// given indentation of its "- bash:" line.
func azureInstallSmith(m Model, indent string) string {
	i := SmithInstallFor(m)
	if !i.Script {
		command := i.HostedCommand()
		if dir := i.HostedPathDir(); dir != "" {
			command += "\necho \"##vso[task.prependpath]" + dir + "\"\nexport PATH=\"" + dir + ":$PATH\""
		}
		command += "\nsmith --version"
		return indent + "- bash: " + runValue(indent+"  ", command) + indent + "  displayName: Install smith\n"
	}
	return fmt.Sprintf("%s- bash: sh %s \"%s\"\n%s  displayName: Install smith\n", indent, InstallScriptPath, m.SmithVersion, indent)
}

// githubLauncherCache keeps the smith a registry launcher downloads for a
// pinned version (~/.smith/versions, ADR 0101) between runs, so a run does not
// fetch the same archive again. Nothing is cached for an unpinned install,
// whose newest smith changes, nor for the install script.
func githubLauncherCache(i SmithInstall) string {
	if i.Script || i.pin == "" {
		return ""
	}
	return "      - name: Cache the smith the launcher downloads\n" +
		"        uses: actions/cache@v4\n" +
		"        with:\n" +
		"          path: ~/.smith/versions\n" +
		"          key: smith-versions-${{ runner.os }}-${{ runner.arch }}-" + i.pin + "\n"
}
