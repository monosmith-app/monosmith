package cipipeline

import (
	"slices"
	"sort"

	"github.com/monosmith-app/monosmith/apps/smith/features/workspace"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// InstallScriptPath is where `smith ci generate` writes the smith installer
// inside the project; generated pipelines run that file with sh instead of
// fetching a script from a mutable branch on every run. Only workspaces
// with no Node, Python or .NET toolchain use it (see SmithInstallFor).
const InstallScriptPath = "tools/smith/install.sh"

// Model is a pipeline independent of any CI provider.
type Model struct {
	// SmithVersion is installed by the pipeline; "latest" when smith is a dev build.
	SmithVersion  string
	ReleaseBranch string
	// ChannelBranches are the branches of the release channels ([[release.channels]]),
	// which release prerelease versions of their own.
	ChannelBranches []string
	// Branches are the branches the GitHub and Azure pipelines trigger on
	// (push and pull request), from [ci] branches. Empty means the release
	// branch only.
	Branches   []string
	Toolchains []protocol.Toolchain
	// Authenticate are the steps that sign in to private registries, run
	// after the toolchains and before setup.
	Authenticate []protocol.Toolchain
	Credentials  []protocol.Credential
	// Stores are the package stores the ci job caches, sorted by name.
	Stores []protocol.PackageStore
	// Pack is true when a project has a package task: pushes to the release
	// branch then run smith ci pack and keep dist/drop as the "drop" artifact.
	Pack bool
	// Native is true when a project is tagged native: a job per OS then runs
	// smith ci native.
	Native bool
	// NativePublish is true when a native package is published from those
	// jobs, which then need the release credentials too.
	NativePublish bool
	// NativeRunners and NativeLinuxPackages configure that job.
	NativeRunners       []string
	NativeLinuxPackages []string
	// AssetPlatforms are the platforms an app's [release] build command runs
	// for, in releasetable.CommandPlatforms order: a job runs smith ci assets on
	// a runner of each.
	AssetPlatforms []string
	// Provenance is true when an app is published to npm: on GitHub the job
	// may then request an OIDC token, which npm provenance signs with.
	Provenance bool
	// Attest is true when a release attaches archives to a GitHub Release: on
	// GitHub the job then attests them (SLSA build provenance), which needs
	// id-token and attestations permissions.
	Attest bool
	// Deployments is true when the workspace publishes to a registry and
	// [release] github_deployments is not off: the GitHub job then asks for
	// deployments: write to record each registry as a deployment.
	Deployments bool
	// AttestOptional makes the attestation step continue on error, from [ci] attest.
	AttestOptional bool
	// GitHubActionsCache is true when the remote cache is the repository's
	// GitHub Actions cache (gha://): each GitHub job hands smith the job's
	// cache service address and token, which only actions see.
	GitHubActionsCache bool
	// ArtifactsOptional makes the artifact upload steps continue on error, from
	// [ci] artifacts = "optional".
	ArtifactsOptional bool
	// ArtifactRetentionDays is the retention-days of the artifact upload steps,
	// from [ci] artifact_retention_days; 0 leaves the repository's setting.
	ArtifactRetentionDays int
	// NativeOn is when the native job runs, from [ci] native_on: "release"
	// (empty), "main" or "always".
	NativeOn string
	// Triggers are the events that start a GitHub or Azure run, from [ci]
	// triggers: "push" and "pull_request". Empty means both.
	Triggers []string
	// Audit is when the audit step runs, from [ci] audit: "always" (empty),
	// "main" or "schedule".
	Audit string
	// PublishOn is where pack, the packed-apps upload, the attestation and the
	// assets job run, from [ci] publish_on: "release" (empty), the release
	// branch only, or "channels", the release branch and every channel branch.
	PublishOn string
	// AuditCron is the schedule of a "schedule" audit, in cron syntax.
	AuditCron string
	// Pub is true when an app is published to pub.dev: on GitHub the release
	// then starts the pub workflow (actions: write), which publishes it.
	Pub bool
	// ManualRelease is [ci] manual_release: the pipelines get a way to release
	// by hand a package no commit releases (see manual_release_*_mapper.go).
	ManualRelease bool
	// AzurePool and AzureVariableGroups are [ci] azure_pool and
	// azure_variable_groups, for the Azure Pipelines definition.
	AzurePool           string
	AzureVariableGroups []string
	// RubyGemsTrusted is true when gems are published with the workflow's
	// OIDC token: the release job then gets id-token permission and signs in
	// to RubyGems right before the release, and the key is not a secret.
	RubyGemsTrusted bool
	// NuGetTrusted is true when NuGet packages are published with the
	// workflow's OIDC token: the release job then gets id-token permission
	// and signs in to NuGet right before the release, which hands the
	// short-lived key to the release step, and NUGET_API_KEY is not a secret.
	NuGetTrusted bool
	// VSCEEntra is true when extensions are published with Microsoft Entra
	// ID: the release job gets id-token permission and signs in to Azure
	// right before the release, and the Marketplace token is not a secret.
	VSCEEntra bool
	// Permissions are the GitHub token permissions plugins asked for
	// ("packages: write"), sorted.
	Permissions []string
	// SiblingRepos are [[ci.sibling_repos]]: repositories the GitHub workflow
	// checks out beside the workspace.
	SiblingRepos []workspace.SiblingRepo
}

// DefaultNativeRunners build native projects on each OS.
var DefaultNativeRunners = []string{"ubuntu-latest", "windows-latest", "macos-latest"}

// Contributions are every plugin's CI needs for this workspace.
type Contributions struct {
	Toolchains   []protocol.Toolchain
	Authenticate []protocol.Toolchain
	Setup        []protocol.Step
	// SetupSections say which plugin gave which of the Setup steps, in order,
	// so smith ci setup can show one section per plugin. Their Steps add up to
	// len(Setup) when every step came from collect.
	SetupSections []SetupSection
	Audit         []protocol.Step
	Stores        []protocol.PackageStore
	// PostRelease are the steps smith ci release runs after the release.
	PostRelease []protocol.Step
	Credentials []protocol.Credential
	// Pack is true when a project has a package task.
	Pack bool
	// Native is true when a project is tagged native.
	Native              bool
	NativePublish       bool
	NativeRunners       []string
	NativeLinuxPackages []string
	// AssetPlatforms are the platforms a [release] build command runs for.
	AssetPlatforms []string
	// Provenance is true when an app is published to npm.
	Provenance bool
	// Attest is true when a release attaches archives to a GitHub Release.
	Attest bool
	// Deployments is true when the workspace publishes to a registry and
	// [release] github_deployments is not off: the GitHub job then needs
	// deployments: write to record each registry as a deployment.
	Deployments bool
	// Pub is true when an app is published to pub.dev.
	Pub bool
	// RubyGemsTrusted is true when [release] rubygems_trusted_publishing is set.
	RubyGemsTrusted bool
	// NuGetTrusted is true when [release] nuget_trusted_publishing is set.
	NuGetTrusted bool
	// VSCEEntra is true when [release] vsce_entra is set.
	VSCEEntra bool
	// Permissions are the GitHub token permissions plugins asked for.
	Permissions []string
}

// ApplySignIns drops the secrets the keyless registry sign-ins the [release]
// section turns on replace: RubyGems and NuGet trusted publishing, and
// Microsoft Entra ID for the Marketplace. Applying it twice changes nothing.
//
// Parameters: r is the [release] section.
func (c *Contributions) ApplySignIns(r workspace.ReleaseSection) {
	if r.RubyGemsTrustedOn() {
		c.UseRubyGemsTrustedPublishing()
	}
	if r.NuGetTrustedOn() {
		c.UseNuGetTrustedPublishing()
	}
	if r.VSCEEntraOn() {
		c.UseVSCEEntra()
	}
}

// UseRubyGemsTrustedPublishing makes gems publish with the workflow's OIDC
// token: the key is no longer a secret the release needs, because the
// pipeline signs in to RubyGems right before it.
func (c *Contributions) UseRubyGemsTrustedPublishing() {
	c.RubyGemsTrusted = true
	c.Credentials = slices.DeleteFunc(c.Credentials, func(cred protocol.Credential) bool { return cred.Env == "GEM_HOST_API_KEY" })
}

// UseNuGetTrustedPublishing makes NuGet packages publish with the workflow's
// OIDC token: NUGET_API_KEY is no longer a secret the release needs, because
// the pipeline signs in to NuGet right before it and passes the short-lived
// key it gets to the release step.
func (c *Contributions) UseNuGetTrustedPublishing() {
	c.NuGetTrusted = true
	c.Credentials = slices.DeleteFunc(c.Credentials, func(cred protocol.Credential) bool { return cred.Env == "NUGET_API_KEY" })
}

// UseVSCEEntra makes extensions publish with Microsoft Entra ID: the
// Marketplace token is no longer a secret the release needs, because the
// pipeline signs in to Azure right before it.
func (c *Contributions) UseVSCEEntra() {
	c.VSCEEntra = true
	c.Credentials = slices.DeleteFunc(c.Credentials, func(cred protocol.Credential) bool { return cred.Env == "VSCE_PAT" })
}

// SetupSection is the run of setup steps one plugin contributed.
type SetupSection struct {
	// Plugin is the plugin (language) name.
	Plugin string
	// Projects is how many projects the plugin was asked about.
	Projects int
	// Steps is how many of Contributions.Setup are the plugin's.
	Steps int
}

// Add merges one plugin's contribution, keeping the first of duplicates.
func (c *Contributions) Add(r protocol.CIResult) {
	for _, t := range r.Toolchains {
		if !hasToolchain(c.Toolchains, t.Name) {
			c.Toolchains = append(c.Toolchains, t)
		}
	}
	for _, a := range r.Authenticate {
		if !hasToolchain(c.Authenticate, a.Name) {
			c.Authenticate = append(c.Authenticate, a)
		}
	}
	for _, perm := range r.Permissions {
		if !slices.Contains(c.Permissions, perm) {
			c.Permissions = append(c.Permissions, perm)
		}
	}
	for _, s := range r.Stores {
		if !slices.ContainsFunc(c.Stores, func(have protocol.PackageStore) bool { return have.Name == s.Name }) {
			c.Stores = append(c.Stores, s)
		}
	}
	c.Setup = append(c.Setup, r.Setup...)
	c.Audit = append(c.Audit, r.Audit...)
	c.PostRelease = append(c.PostRelease, r.PostRelease...)
	for _, cred := range r.Credentials {
		dup := false
		for _, have := range c.Credentials {
			dup = dup || have.Env == cred.Env
		}
		if !dup {
			c.Credentials = append(c.Credentials, cred)
		}
		// A credential setup needs as well as the release keeps that need,
		// whichever plugin asked first.
		for i := range c.Credentials {
			if c.Credentials[i].Env == cred.Env && cred.Setup {
				c.Credentials[i].Setup = true
			}
			if c.Credentials[i].Env == cred.Env && cred.Tasks {
				c.Credentials[i].Tasks = true
			}
		}
	}
}

// TriggerBranches are the branches the pipelines trigger on: Branches, with the
// release branch and the channel branches first when they leave them out, or
// those alone.
func (m Model) TriggerBranches() []string {
	out := []string{}
	for _, b := range m.ReleaseBranches() {
		if !slices.Contains(m.Branches, b) {
			out = append(out, b)
		}
	}
	return append(out, m.Branches...)
}

// Native modes: when the native job runs (see Model.NativeOn).
const (
	NativeOnRelease = "release"
	NativeOnMain    = "main"
	NativeOnAlways  = "always"
)

// Audit modes: when the audit step runs (see Model.Audit).
const (
	AuditAlways   = "always"
	AuditMain     = "main"
	AuditSchedule = "schedule"
)

// DefaultAuditCron runs a scheduled audit on Mondays at 06:00 UTC.
const DefaultAuditCron = "0 6 * * 1"

// NativeMode is NativeOn with its default, "release", filled in.
func (m Model) NativeMode() string {
	if m.NativeOn == "" {
		return NativeOnRelease
	}
	return m.NativeOn
}

// AuditMode is Audit with its default, "always", filled in.
func (m Model) AuditMode() string {
	if m.Audit == "" {
		return AuditAlways
	}
	return m.Audit
}

// AuditSchedule is the cron expression of a scheduled audit.
func (m Model) AuditSchedule() string {
	if m.AuditCron == "" {
		return DefaultAuditCron
	}
	return m.AuditCron
}

// TriggersOn says whether the pipelines start on the event: "push" or "pull_request".
func (m Model) TriggersOn(event string) bool {
	return len(m.Triggers) == 0 || slices.Contains(m.Triggers, event)
}

// ReleaseBranches are the branches `smith ci release` runs on: the release
// branch, then each release channel's branch. Packing and the other steps that
// publish more than a package stay on the release branch.
func (m Model) ReleaseBranches() []string {
	return append([]string{m.ReleaseBranch}, m.ChannelBranches...)
}

// PublishBranches are the branches that pack, upload, attest and build the
// release files: the release branch, or with [ci] publish_on = "channels" the
// channel branches too.
func (m Model) PublishBranches() []string {
	if m.PublishOn == "channels" {
		return m.ReleaseBranches()
	}
	return []string{m.ReleaseBranch}
}

// branchCondition joins one condition per release branch with join, which
// writes the provider's "any of" for two or more.
func (m Model) branchCondition(one func(branch string) string, join func(conditions []string) string) string {
	return conditionOf(m.ReleaseBranches(), one, join)
}

// publishCondition is branchCondition over the publish branches.
func (m Model) publishCondition(one func(branch string) string, join func(conditions []string) string) string {
	return conditionOf(m.PublishBranches(), one, join)
}

func conditionOf(branches []string, one func(branch string) string, join func(conditions []string) string) string {
	var conditions []string
	for _, b := range branches {
		conditions = append(conditions, one(b))
	}
	if len(conditions) == 1 {
		return conditions[0]
	}
	return join(conditions)
}

// NewModel builds the model, sorted so the YAML is deterministic.
func NewModel(c Contributions, smithVersion, releaseBranch string) Model {
	if smithVersion == "" || smithVersion == "dev" {
		smithVersion = "latest"
	}
	m := Model{SmithVersion: smithVersion, ReleaseBranch: releaseBranch, Pack: c.Pack, Native: c.Native, NativePublish: c.NativePublish, AssetPlatforms: c.AssetPlatforms,
		NativeRunners: c.NativeRunners, NativeLinuxPackages: c.NativeLinuxPackages, Provenance: c.Provenance, Attest: c.Attest, Deployments: c.Deployments, Pub: c.Pub, RubyGemsTrusted: c.RubyGemsTrusted, NuGetTrusted: c.NuGetTrusted, VSCEEntra: c.VSCEEntra}
	if len(m.NativeRunners) == 0 {
		m.NativeRunners = DefaultNativeRunners
	}
	m.Permissions = append(m.Permissions, c.Permissions...)
	sort.Strings(m.Permissions)
	m.Authenticate = append(m.Authenticate, c.Authenticate...)
	sort.Slice(m.Authenticate, func(i, j int) bool { return m.Authenticate[i].Name < m.Authenticate[j].Name })
	m.Toolchains = append(m.Toolchains, c.Toolchains...)
	sort.Slice(m.Toolchains, func(i, j int) bool { return m.Toolchains[i].Name < m.Toolchains[j].Name })
	m.Stores = append(m.Stores, c.Stores...)
	sort.Slice(m.Stores, func(i, j int) bool { return m.Stores[i].Name < m.Stores[j].Name })
	m.Credentials = append(m.Credentials, c.Credentials...)
	sort.Slice(m.Credentials, func(i, j int) bool { return m.Credentials[i].Env < m.Credentials[j].Env })
	return m
}

func hasToolchain(list []protocol.Toolchain, name string) bool {
	for _, t := range list {
		if t.Name == name {
			return true
		}
	}
	return false
}

// TaskCredentials are the credentials every step that runs tasks needs: the
// remote cache's key and its backend's credentials.
func (m Model) TaskCredentials() []protocol.Credential {
	var out []protocol.Credential
	for _, c := range m.Credentials {
		if c.Tasks {
			out = append(out, c)
		}
	}
	return out
}

// nativeCredentials are the credentials the native job's step needs: those of
// the tasks it runs, and the release's when it publishes a native package.
func (m Model) nativeCredentials() []protocol.Credential {
	var out []protocol.Credential
	for _, c := range m.Credentials {
		if c.Tasks || (m.NativePublish && c.Env != "GITHUB_TOKEN") {
			out = append(out, c)
		}
	}
	return out
}

// SetupCredentials are the credentials setup needs too: a token installs
// read from a private registry.
func (m Model) SetupCredentials() []protocol.Credential {
	var out []protocol.Credential
	for _, c := range m.Credentials {
		if c.Setup {
			out = append(out, c)
		}
	}
	return out
}
