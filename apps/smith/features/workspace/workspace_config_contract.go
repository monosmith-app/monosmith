package workspace

// FileName is the workspace marker and configuration file.
const FileName = "smith.toml"

// SchemaVersion is the smith.toml schema this build reads and writes.
const SchemaVersion = 1

// Config is smith.toml. Every field is optional except workspace.name.
type Config struct {
	Schema    int              `toml:"schema"`
	Workspace WorkspaceSection `toml:"workspace"`
	CI        CISection        `toml:"ci"`
	Release   ReleaseSection   `toml:"release"`
	Cache     CacheSection     `toml:"cache"`
	// Derive turns on derived files (smith derive).
	Derive DeriveSection `toml:"derive"`
	// Doctor holds what the workspace has decided about smith doctor.
	Doctor DoctorSection `toml:"doctor"`
	// Agent configures the MonoSmith agent files (smith agent install).
	Agent AgentSection `toml:"agent"`
	// Toolchains pins the runtime versions the workspace builds with, by
	// toolchain label (node, go, python, rustc, java, dotnet, ruby, php,
	// dart, cmake): "22" accepts any 22.x. smith doctor reports a machine
	// that runs another version, and --fix writes .tool-versions for mise
	// and asdf. Default: none.
	Toolchains map[string]string `toml:"toolchains"`
	// Facts are shared facts every project gets, by namespaced key
	// ("module.aliases", "source.roots"): typed values that plugins read when
	// they set a project up. They win over the defaults plugins publish and
	// lose to a project's own [projects.<name>.facts]. Default: none.
	Facts map[string]any `toml:"facts"`
	// Dependencies is the workspace's policy for the versions its projects
	// declare.
	Dependencies DependenciesSection `toml:"dependencies"`
	// Boundaries are the rules for which projects may depend on which.
	Boundaries BoundariesSection `toml:"boundaries"`
	Plugins    PluginsSection    `toml:"plugins"`
	// Conventions apply convention plugins, by name, to the projects of the
	// languages they support.
	Conventions map[string]ConventionConfig `toml:"conventions"`
	// Stacks declares stacks by name, next to the ones plugins publish; a
	// stack declared here wins over a published one of the same name.
	Stacks map[string]StackConfig `toml:"stacks"`
	// DefaultStacks is the stack of a project that records none, and of
	// `smith add` without --stack, by language.
	DefaultStacks map[string]string `toml:"default_stacks"`
	// Recipes names the recipe for one project kind (app, lib or package),
	// instead of [workspace] recipe.
	Recipes map[string]string       `toml:"recipes"`
	Tasks   map[string]TaskOverride `toml:"tasks"`
	// Groups set task fields, tags and the release for the projects their
	// selectors name, so a set of similar projects states them once. A
	// group's tasks sit between [tasks.<task>] and
	// [projects.<name>.tasks.<task>]; with several matching, a later group
	// wins field by field.
	Groups   []Group                    `toml:"groups"`
	Projects map[string]ProjectOverride `toml:"projects"`
	// Registries are private package registries, by name, that the
	// workspace installs from ([workspace] registry) and publishes to
	// ([release] registry, [projects.<name>] registry).
	Registries map[string]RegistryConfig `toml:"registries"`
}

// RegistryConfig is one private registry: how to sign in to it, and its URL
// for each ecosystem it serves. Every URL is optional.
type RegistryConfig struct {
	// Auth is "azure-artifacts" (the pipeline's own token, through Azure
	// Pipelines' authenticate tasks), "github-packages" (GITHUB_TOKEN) or
	// "token" (the variable TokenEnv names).
	Auth string `toml:"auth"`
	// TokenEnv names the environment variable holding the token, for auth
	// "token".
	TokenEnv string `toml:"token_env"`
	// NPM is the npm registry URL.
	NPM string `toml:"npm"`
	// PyPI is the simple index pip installs from (.../simple/).
	PyPI string `toml:"pypi"`
	// PyPIUpload is where twine uploads; default: PyPI with /simple/
	// replaced by /upload/, as Azure Artifacts names them.
	PyPIUpload string `toml:"pypi_upload"`
	// NuGet is the NuGet v3 service index (.../index.json).
	NuGet string `toml:"nuget"`
	// Maven is the Maven repository packages deploy to: an https URL, or
	// "github" for GitHub Packages (https://maven.pkg.github.com/<owner>/<repo>
	// of the repository the release runs in; needs auth = "github-packages").
	Maven string `toml:"maven"`
}

// StackConfig is a stack declared in smith.toml: the plugins a project is
// built with, by name.
type StackConfig struct {
	Description string   `toml:"description"`
	Language    string   `toml:"language"`
	Toolchain   []string `toml:"toolchain"`
	Structure   []string `toml:"structure"`
	Scaffold    string   `toml:"scaffold"`
	Deploy      []string `toml:"deploy"`
	// Choices make the stack a saved selection: smith derives the language, the
	// scaffold and the toolchain from them (ADR 0045).
	Choices []string `toml:"choices"`
}

// WorkspaceSection names the monorepo.
type WorkspaceSection struct {
	Name string `toml:"name"`
	// Namespace is the word every language puts before a new project's name:
	// acme gives @acme/core, acme-core, acme_core and Acme.Core. It defaults to
	// the workspace name. scope and module_prefix derive from it unless set.
	Namespace string `toml:"namespace"`
	// Smith is the smith this workspace runs: "latest" or an exact version
	// (ADR 0101). The launchers (npm, pip and .NET), the committed launcher
	// of smith bootstrap and the generated pipelines run this version.
	// Default: the newest release for the launchers, and the smith that
	// generates them for the pipelines, so a workspace whose pipelines build
	// smith from source (smith itself) sets "latest".
	Smith string `toml:"smith"`
	// Scope is the npm scope for packages, e.g. "@acme". Unset: @<namespace>.
	Scope string `toml:"scope"`
	// ModulePrefix is the Go module path prefix, e.g. github.com/acme/repo.
	// Unset: the origin remote, else example.com/<namespace>.
	ModulePrefix string `toml:"module_prefix"`
	// Exclude are workspace-relative globs ("examples/**") of directories
	// whose manifests are not projects: discovery leaves them out in every
	// language, and a change there affects no project.
	Exclude []string `toml:"exclude"`
	// AllowedOutputs are workspace-relative paths a task may write to outside
	// the build directory (dist/): a folder a tool needs the output in, such as
	// a go:embed folder. smith doctor does not report them.
	AllowedOutputs []string `toml:"allowed_outputs"`
	// SharedOutputs are workspace-relative folders (dist/drop) that several
	// tasks fill on purpose, each with its own files: smith never clears them,
	// and smith run does not warn when tasks that write there run together.
	SharedOutputs []string `toml:"shared_outputs"`
	// Environments are the environments a new web app is built for, one build
	// each (lcl, dev, uat, prd): the list the add question starts from. A web
	// app keeps its own list in [projects.<name>.settings.vite].
	Environments []string `toml:"environments"`
	// Registry names the [registries] entry the workspace installs from;
	// empty means the public registries.
	Registry string `toml:"registry"`
	// Recipe is the recipe new projects are created from: a path relative
	// to smith.toml, or an https URL (docs/reference/recipes.md). Empty means
	// stacks only. `smith add --stack` bypasses it.
	Recipe string `toml:"recipe"`
	// Confirm says which plans ask before they are applied: "always" (the
	// default) asks for every plan; "risky" asks only for a plan that deletes
	// a file or edits a file that exists, and applies a plan that only creates
	// files after printing it (ADR 0073). A flag always wins: --yes never
	// asks, a terminal is never needed for a plan that is not risky.
	Confirm string `toml:"confirm"`
	// UpdateCheck is "on" or "off": whether smith may ask the npm registry,
	// once a day, if a newer smith exists on the channel you installed (stable
	// or next). Empty means the choice is not made yet: smith announces the
	// request once and makes it only after a day. SMITH_UPDATE_CHECK, a user
	// setting, wins over this; CI never asks.
	UpdateCheck string `toml:"update_check"`
	// CommitOperations makes every mutating command (smith add, remove,
	// upgrade, derive, sync) commit what it changed as one commit, when the
	// work tree is clean before it starts. smith undo reverts the last such
	// commit. Default: false (ADR 0047).
	CommitOperations bool `toml:"commit_operations"`
	// Defaults is the defaults vintage the workspace was made with (for
	// example "2026.11", ADR 0054). A newer smith keeps the defaults of this
	// vintage until `smith upgrade --defaults` adopts a newer one. Empty means
	// a workspace made before vintages.
	Defaults string `toml:"defaults"`
}

// CISection chooses which pipelines smith generates.
type CISection struct {
	// Providers is any of "github", "azure", "gitlab", "circleci", "bitbucket". Default: ["github"].
	Providers []string `toml:"providers"`
	// Attest says what the generated GitHub pipeline does about the build
	// provenance attestation of a release's archives: "on" attests and fails the
	// release job when GitHub refuses (the default); "optional" attests but lets
	// the job go on when GitHub refuses, as on a private repository of a free
	// organisation, which has no attestations; "off" leaves the step out.
	Attest string `toml:"attest"`
	// Artifacts says what the generated GitHub pipeline does when GitHub
	// refuses to keep a build as an artifact (the artifact storage quota is
	// full): "on" fails the job (the default); "optional" lets the job go on,
	// so a release is not lost to a full quota.
	Artifacts string `toml:"artifacts"`
	// ArtifactRetentionDays is how many days GitHub keeps the artifacts the
	// generated pipeline uploads. Default (and 0): 7, so old builds do not
	// fill the storage quota a release needs; 90 is GitHub's longest.
	ArtifactRetentionDays int `toml:"artifact_retention_days"`
	// Secrets name repository secrets the generated pipelines hand to every
	// step that runs smith, as environment variables of the same name: the ci
	// job, the native jobs and the assets jobs, for a build command that reads
	// a token. Default: none.
	Secrets []string `toml:"secrets"`
	// Devcontainer writes .devcontainer/devcontainer.json with the
	// toolchains CI installs, at the same versions. Default: false (smith new
	// turns it on).
	Devcontainer bool `toml:"devcontainer"`
	// ManualRelease adds to the generated pipelines a way to start a release by
	// hand: a package no commit releases (the same code under a new version),
	// chosen with an input, parameter or variable of the provider. Off by
	// default, because whoever can run the pipeline can then publish.
	ManualRelease bool `toml:"manual_release"`
	// NativeRunners are the machines the native job runs on, one per OS,
	// as the provider names them. Default: ubuntu-latest, windows-latest,
	// macos-latest.
	NativeRunners []string `toml:"native_runners"`
	// NativeOn is when the generated native job runs: "release" (the default)
	// only for a run that releases, "main" also for a push or pull request
	// into the release branch whose ci job passed, "always" for every run.
	NativeOn string `toml:"native_on"`
	// Triggers are the events that start the generated GitHub and Azure
	// pipelines: "push", "pull_request". Default: both.
	Triggers []string `toml:"triggers"`
	// Audit is when the generated pipelines run smith ci audit: "always" (the
	// default), "main" on a push to the release branch only, or "schedule" on a
	// timer (GitHub only) and on the release branch.
	Audit string `toml:"audit"`
	// AuditCron is the cron schedule of audit = "schedule". Default: weekly,
	// Mondays at 06:00 UTC.
	AuditCron string `toml:"audit_cron"`
	// PublishOn is where the generated GitHub and Azure pipelines pack apps,
	// keep the packed apps, attest the release archives and build the release
	// files: "release" (the default) on the release branch only, "channels" on
	// the release branch and every [[release.channels]] branch.
	PublishOn string `toml:"publish_on"`
	// NativeLinuxPackages are apt packages the native job installs on
	// Linux before building (libraries a cgo app links).
	NativeLinuxPackages []string `toml:"native_linux_packages"`
	// Branches are the branches the generated GitHub and Azure pipelines run
	// on, for pushes and pull requests. The release branch is always one of
	// them, and the only one a release runs from. Default: the release branch.
	Branches []string `toml:"branches"`
	// AzurePool is the agent pool an Azure Pipelines definition runs on (a
	// self-hosted or managed pool's name). Default: Microsoft's hosted
	// ubuntu-latest image.
	AzurePool string `toml:"azure_pool"`
	// AzureVariableGroups are the variable groups of the Library an Azure
	// Pipelines definition links, for the secrets its steps read. Default: none.
	AzureVariableGroups []string `toml:"azure_variable_groups"`
	// AuditPolicies opts ecosystems into the policy checks `smith ci audit`
	// runs beyond the vulnerability scan: "node" (lockfile integrity, no git
	// or http dependencies, install-script allow-list) and "go" (go mod
	// verify), "python" (hashed requirements, only the expected index) and
	// "rust" (cargo-deny licences and bans, an unsafe-block budget).
	// Default: none.
	AuditPolicies []string `toml:"audit_policies"`
	// AuditWarn lists audit policies that only report instead of failing the
	// audit. Default: none (every enabled policy blocks).
	AuditWarn []string `toml:"audit_warn"`
	// AuditAllowInstallScripts names the npm packages whose install scripts
	// the node policy accepts. Default: none.
	AuditAllowInstallScripts []string `toml:"audit_allow_install_scripts"`
	// AuditMaxUnsafe is how many unsafe blocks the rust policy accepts in all
	// the workspace's Rust sources. Default: 0 (none).
	AuditMaxUnsafe int `toml:"audit_max_unsafe"`
	// SiblingRepos are other repositories the generated GitHub Actions
	// workflow checks out beside the workspace, with the path exported in an
	// environment variable and an optional pre-build command. Default: none.
	SiblingRepos []SiblingRepo `toml:"sibling_repos"`
	// Azure configures what smith ci pack tells Azure Pipelines about the
	// release plan ([ci.azure]): build tags, deploy variables and the build
	// number. Default: all three on when the run is on Azure Pipelines.
	Azure AzureSection `toml:"azure"`
}

// AzureSection is [ci.azure]: what smith ci pack writes to Azure Pipelines
// (TF_BUILD set) from the release plan. Every key is on by default.
type AzureSection struct {
	// BuildTags adds a build tag for each project in the release plan, named
	// after the project. A table renames the tag of a project
	// ({ api = "api-release" }); false adds no tags. Default: true.
	BuildTags any `toml:"build_tags"`
	// DeployVariables sets DEPLOY_<PROJECT> to true or false for every app and
	// every project with a package task: true when the release plan has it.
	// Default: true.
	DeployVariables *bool `toml:"deploy_variables"`
	// BuildNumber is the pattern of the build number, with {project} and
	// {version}, written for each planned project and joined with "-". An
	// empty string or false leaves the build number alone.
	// Default: "{project}_{version}".
	BuildNumber any `toml:"build_number"`
}

// DefaultBuildNumber is the build number pattern of [ci.azure] when
// build_number is not set.
const DefaultBuildNumber = "{project}_{version}"

// BuildTag returns the build tag of a planned project.
//
// Parameters: project is the project's name.
// Returns: the tag (the project's name unless build_tags renames it), and
// false when build_tags = false turns the tags off.
func (a AzureSection) BuildTag(project string) (string, bool) {
	switch v := a.BuildTags.(type) {
	case bool:
		return project, v
	case map[string]any:
		if name, ok := v[project].(string); ok && name != "" {
			return name, true
		}
	}
	return project, true
}

// DeployVariablesOn reports whether smith ci pack sets the DEPLOY_<PROJECT>
// variables: on unless deploy_variables = false.
func (a AzureSection) DeployVariablesOn() bool {
	return a.DeployVariables == nil || *a.DeployVariables
}

// BuildNumberPattern returns the build number pattern.
//
// Returns: DefaultBuildNumber when build_number is not set (or true), the
// pattern when it is a string, and "" (no build number) when it is "" or
// false.
func (a AzureSection) BuildNumberPattern() string {
	switch v := a.BuildNumber.(type) {
	case nil:
		return DefaultBuildNumber
	case bool:
		if v {
			return DefaultBuildNumber
		}
		return ""
	case string:
		return v
	}
	return ""
}

// AgentSection configures the MonoSmith agent: .claude/agents/smith.md and the
// MCP registration of smith mcp.
type AgentSection struct {
	// Enabled false says the workspace has no agent files on purpose, so
	// smith doctor and smith upgrade leave them alone. Default: true.
	Enabled *bool `toml:"enabled"`
}

// AgentEnabled reports whether the workspace keeps the MonoSmith agent files.
func (c Config) AgentEnabled() bool { return c.Agent.Enabled == nil || *c.Agent.Enabled }

// Declared reports whether the table declares a project, one with a Root.
func (o ProjectOverride) Declared() bool { return o.Root != "" }

// DeploymentsOn reports whether a release records its registries as GitHub
// deployments: on unless [release] github_deployments = false.
func (r ReleaseSection) DeploymentsOn() bool {
	return r.GitHubDeployments == nil || *r.GitHubDeployments
}

// RubyGemsTrustedOn reports whether gems publish with RubyGems trusted
// publishing: only when [release] rubygems_trusted_publishing = true.
func (r ReleaseSection) RubyGemsTrustedOn() bool {
	return r.RubyGemsTrustedPublishing != nil && *r.RubyGemsTrustedPublishing
}

// NuGetTrustedOn reports whether NuGet packages publish with NuGet trusted
// publishing: only when [release] nuget_trusted_publishing = true.
func (r ReleaseSection) NuGetTrustedOn() bool {
	return r.NuGetTrustedPublishing != nil && *r.NuGetTrustedPublishing
}

// VSCEEntraOn reports whether VS Code extensions publish with Microsoft Entra
// ID: only when [release] vsce_entra = true.
func (r ReleaseSection) VSCEEntraOn() bool { return r.VSCEEntra != nil && *r.VSCEEntra }

// ReleaseSection configures `smith release`.
type ReleaseSection struct {
	// Branch is the only branch a real release runs from. Default: main.
	Branch string `toml:"branch"`
	// Remote receives release tags. Default: origin.
	Remote string `toml:"remote"`
	// GitHubReleases creates a GitHub Release for every tag, with the
	// release's commits as notes and an app's assets attached. Needs
	// GITHUB_TOKEN (or GH_TOKEN). Default: false.
	GitHubReleases bool `toml:"github_releases"`
	// GitHubDeployments records each registry a release publishes to as a
	// GitHub deployment (the repository's Deployments sidebar), on GitHub
	// Actions only; needs the deployments: write permission. Default: true.
	GitHubDeployments *bool `toml:"github_deployments"`
	// TagFormat is the release tag prefix of every project that sets no
	// tag_prefix (and no bare_tags), with {name} for the project's name and
	// {scope} for [workspace] scope: "{scope}/{name}@" gives "@acme/kit@" for
	// the project kit. It must contain {name}. A prefix a plugin reports (a Go
	// module's <dir>/v) wins over it. Default: "{name}@".
	TagFormat string `toml:"tag_format"`
	// RubyGemsTrustedPublishing publishes gems with the GitHub workflow's
	// OIDC token (RubyGems trusted publishing) instead of the GEM_HOST_API_KEY
	// secret, which needs a one-time password when the account asks for one.
	// GitHub Actions only. Unset means not decided yet: smith ci generate
	// asks, and false records the answer "keep the key". Default: false.
	RubyGemsTrustedPublishing *bool `toml:"rubygems_trusted_publishing"`
	// NuGetTrustedPublishing publishes NuGet packages with the GitHub
	// workflow's OIDC token (NuGet trusted publishing) instead of the
	// NUGET_API_KEY secret: the workflow signs in with NuGet/login, which
	// reads the nuget.org profile name from the repository secret NUGET_USER
	// and needs a trusted publishing policy on nuget.org for the repository
	// and the workflow file ci.yml. GitHub Actions only. Unset means not
	// decided yet: smith ci generate asks, and false records the answer
	// "keep the key". Default: false.
	NuGetTrustedPublishing *bool `toml:"nuget_trusted_publishing"`
	// VSCEEntra publishes VS Code extensions with Microsoft Entra ID instead
	// of the VSCE_PAT secret: the GitHub workflow signs in to Azure with its
	// OIDC token (workload identity federation) and vsce publishes as that
	// identity. Needs the repository secrets AZURE_CLIENT_ID and
	// AZURE_TENANT_ID. GitHub Actions only. Unset means not decided yet:
	// smith ci generate asks, and false records the answer "keep the token".
	// Default: false.
	VSCEEntra *bool `toml:"vsce_entra"`
	// Registry names the [registries] entry packages are published to;
	// empty means [workspace] registry, and then the public registries.
	Registry string `toml:"registry"`
	// APICheck says what smith does when the commits ask for a smaller version
	// bump than the change of a package's public API needs (a removed export
	// needs a major, an added one a minor): "warn" prints the warning and the
	// bump to use, "error" stops the release too, "off" does not look. Plugins
	// that cannot list a public API are never checked. Default: "warn".
	APICheck string `toml:"api_check"`
	// PropagationWait is the longest a release waits, before it moves a
	// dist-tag (next, latest), for the platform packages of an npm release to
	// be fetchable the way a person fetches them. "0" does not wait. A project
	// sets its own with [projects.<name>.release] propagation_wait.
	// Default: "15m".
	PropagationWait string `toml:"propagation_wait"`
	// Channels let a long-lived branch release its own line of prerelease
	// versions (see ReleaseChannel). Default: none.
	Channels []ReleaseChannel `toml:"channels"`
	// Promote says what a release on the release branch does when its planned
	// version is not the one a channel without a major last released as a
	// prerelease (6.2.0 after 6.2.0-beta.N), that is, not the version that was
	// tested there: "warn" prints the difference, "strict" refuses the
	// release, "off" does not look. Only channels without a major are
	// compared. Default: "warn".
	Promote string `toml:"promote"`
}

// ReleaseChannel makes a branch other than [release] branch release a line
// of prerelease versions of its own. With branch "next", prerelease "beta" and
// major 2 the releases are 2.0.0-beta.1, 2.0.0-beta.2 and so on, whatever
// versions the release branch holds. Without a major, the channel releases
// prereleases of the next stable version the commits plan: after 6.1.0 and a
// feat commit, 6.2.0-beta.1, 6.2.0-beta.2, and the release branch then
// releases 6.2.0.
type ReleaseChannel struct {
	// Branch is the branch the channel releases from. It must differ from
	// [release] branch and from the branch of every other channel.
	Branch string `toml:"branch"`
	// Prerelease is the prerelease identifier of the channel's versions, such
	// as "beta" or "rc": letters, digits and hyphens, starting with a letter.
	Prerelease string `toml:"prerelease"`
	// Major is the major version of the channel's line, 1 or more. 0 (not
	// set) numbers the channel from the next planned stable version.
	Major int `toml:"major"`
	// DistTag is the name the channel publishes under: npm's dist-tag, which
	// keeps latest where it is. Default: Prerelease. It must not be "latest".
	DistTag string `toml:"dist_tag"`
}

// ChannelFor returns the channel that releases from branch.
func (r ReleaseSection) ChannelFor(branch string) (ReleaseChannel, bool) {
	for _, c := range r.Channels {
		if c.Branch == branch {
			return c, true
		}
	}
	return ReleaseChannel{}, false
}

// DependenciesSection is the one-version policy: a production dependency is
// declared at the same version by every project of an ecosystem, and dev
// tools are declared once, at the root.
type DependenciesSection struct {
	// OneVersion makes smith doctor report a dependency that projects of the
	// same ecosystem declare at different versions, and a dev tool declared
	// in a project as well as at the root. Default: false (smith new turns
	// it on).
	OneVersion bool `toml:"one_version"`
	// Allow lists dependencies, by name, that may differ between projects
	// (a library pinned for a legacy app): doctor, smith sync and
	// smith deps up --align leave them alone.
	Allow []string `toml:"allow"`
	// Presets lists the packages that carry the team's shared configuration
	// (an ESLint config, a Jest preset, a tsconfig base): smith up shows their
	// updates first, as one group, because a preset bump changes every project
	// that uses it (ADR 0060). Default: none.
	Presets []string `toml:"presets"`
}

// BoundariesSection says which projects may depend on which. smith doctor
// and smith boundaries report each dependency that breaks a rule, and smith
// ci verify fails on one.
type BoundariesSection struct {
	// Kinds turns the built-in rule on or off: no project depends on an app
	// (an app is deployed, so nothing builds on top of it). Unset, a
	// dependency on an app is reported as a warning; true makes it an error;
	// false switches the rule off.
	Kinds *bool `toml:"kinds"`
	// Rules are your own rules, by who they are about.
	Rules []BoundaryRule `toml:"rules"`
	// Exceptions are single dependencies that may stay though a rule forbids
	// them, each with the reason.
	Exceptions []BoundaryException `toml:"exceptions"`
}

// BoundaryRule is one rule of [boundaries]. A project is named the way
// --project names it: a name, a glob, kind:<kind>, lang:<language> or
// tag:<tag>.
type BoundaryRule struct {
	// From is who the rule is about.
	From string `toml:"from"`
	// Allow lists the only projects From may depend on. Empty: no limit.
	Allow []string `toml:"allow"`
	// Deny lists projects From may not depend on.
	Deny []string `toml:"deny"`
	// Reason is why the rule exists; it is shown with each violation.
	Reason string `toml:"reason"`
}

// BoundaryException lets one project depend on another though a rule says it
// may not.
type BoundaryException struct {
	// From and To are project names, globs, kind:, lang: or tag: selectors.
	From string `toml:"from"`
	To   string `toml:"to"`
	// Reason is why the dependency is acceptable (required).
	Reason string `toml:"reason"`
}

// DeriveSection configures derived files: files smith writes from facts and
// the project graph, with an ownership record in smith.lock.
type DeriveSection struct {
	// Enabled turns derived files on: smith derive works, smith doctor
	// reports drift and smith ci verify runs smith derive --check. Default:
	// false.
	Enabled bool `toml:"enabled"`
}

// DoctorSection is what the workspace has decided about smith doctor.
type DoctorSection struct {
	// Accept lists warnings the workspace has weighed and keeps on purpose.
	// Doctor shows each as passed, with the reason, and warns when an entry
	// matches nothing any more. Default: none.
	Accept []AcceptedWarning `toml:"accept"`
}

// AcceptedWarning is one warning the workspace keeps on purpose.
type AcceptedWarning struct {
	// Check is the warning's check, as `smith doctor` lists it.
	Check string `toml:"check"`
	// Project limits the entry to one project; empty accepts the warning
	// wherever it is raised.
	Project string `toml:"project"`
	// Reason says why the warning stays. It is required: a warning nobody
	// can explain is one nobody can judge later.
	Reason string `toml:"reason"`
}

// CacheSection configures the local task cache.
type CacheSection struct {
	// Dir is workspace-relative. Default: .smith/cache.
	Dir string `toml:"dir"`
	// MaxSizeMB is the size the local cache is kept under: after a run that
	// stored results, the least recently used entries past it are removed.
	// Default: 2048. 0 in smith.toml means no limit, and is loaded as -1
	// (zero is how a missing key reads, and that takes the default); a negative
	// number means no limit too.
	MaxSizeMB int `toml:"max_size_mb"`
	// Remote is a shared cache behind the local one: https://, s3:// or
	// azblob://. Objects are signed with SMITH_CACHE_KEY. Default: none.
	Remote string `toml:"remote"`
	// RemoteReadOnly reads the remote without writing to it (a developer's
	// machine, while CI fills it). Default: false.
	RemoteReadOnly bool `toml:"remote_read_only"`
}

// PluginsSection chooses plugins.
type PluginsSection struct {
	// Enabled lists built-in plugins to load. Default: all of them.
	Enabled []string `toml:"enabled"`
	// Marketplace is the index `smith plugin search` and `smith plugin install
	// <name>` read: an https URL or a file path. The SMITH_MARKETPLACE
	// environment variable wins. Default: the index of
	// github.com/monosmith-app/plugins.
	Marketplace string `toml:"marketplace"`
	// External plugins are executables speaking the plugin protocol.
	External map[string]ExternalPlugin `toml:"external"`
}

// ExternalPlugin is a plugin outside the smith binary. It replaces a built-in
// plugin of the same name.
type ExternalPlugin struct {
	// Command runs the plugin. Empty means: find it installed on the plugin
	// search path (docs/reference/plugins.md).
	Command []string `toml:"command"`
	// Version constrains the plugin's version: "1.2.3", "^1.2", "~1.2",
	// ">=1.2". Empty means any.
	Version string `toml:"version"`
	// Env lists the environment variables the plugin may see beyond the
	// baseline smith gives every external plugin: names, or prefixes ending
	// in * (AWS_*). It adds to what the plugin's own plugin.json declares and
	// is the only way to give it a variable smith itself uses for a secret.
	Env []string `toml:"env"`
	// SHA256 pins the SHA-256 of the plugin's file (the script, when the
	// command runs an interpreter on one). In CI an external plugin starts
	// only when this matches. `smith plugin trust <name> --pin` writes it.
	SHA256 string `toml:"sha256"`
}

// ConventionConfig chooses the projects a convention applies to.
type ConventionConfig struct {
	// Languages narrows the convention to some of the languages it supports.
	// Default: all of them.
	Languages []string `toml:"languages"`
	// Exclude lists projects the convention leaves alone.
	Exclude []string `toml:"exclude"`
	// Vendors are the vendor packages only a slice in integrations/ may
	// import, as the language spells them (pg, github.com/aws/*). A name
	// matches itself and what is under it; a trailing * matches any name
	// that starts with the rest. vertical-slices only.
	Vendors []string `toml:"vendors"`
	// Registry is where the docker convention's release pushes images
	// (ghcr.io/acme). Unset: images are built, never pushed. Docker only.
	Registry string `toml:"registry"`
	// Registries is the list form: every image is pushed to each, as
	// "host/namespace" strings or tables with url, username_env and
	// password_env. Setting both Registry and Registries is an error.
	// Docker only.
	Registries []any `toml:"registries"`
	// DescriptionFrom is a workspace-relative file (README.md) whose text
	// becomes the repository description on Docker Hub. Docker only.
	DescriptionFrom string `toml:"description_from"`
	// ShortDescription is the one-line summary on Docker Hub (100 characters
	// at most). Unset: the project's own description. Docker only.
	ShortDescription string `toml:"short_description"`
	// TagCommit also tags every image sha-<short commit>, and TagBranch with
	// the release branch's name, for deployment platforms and GitOps agents
	// that follow them. Docker only.
	TagCommit *bool `toml:"tag_commit"`
	TagBranch *bool `toml:"tag_branch"`
	// Push turns the docker convention's push off for every app; default
	// true when a registry is set. Docker only.
	Push *bool `toml:"push"`
	// Verify false stops smith ci verify building the affected apps'
	// images on pull requests; default true. Docker only.
	Verify *bool `toml:"verify"`
}

// DockerOverride is one app's docker settings ([projects.<name>.docker]).
type DockerOverride struct {
	// Image is the image's name under the registry; default the project's
	// name, lowercase.
	Image string `toml:"image"`
	// Registry and Registries replace the convention's for this app (the
	// same forms; setting both is an error).
	Registry   string `toml:"registry"`
	Registries []any  `toml:"registries"`
	// DescriptionFrom replaces the convention's description file.
	DescriptionFrom string `toml:"description_from"`
	// ShortDescription replaces the convention's short description.
	ShortDescription string `toml:"short_description"`
	// TagCommit and TagBranch replace the convention's.
	TagCommit *bool `toml:"tag_commit"`
	TagBranch *bool `toml:"tag_branch"`
	// Push false builds the image but never pushes it on release.
	Push *bool `toml:"push"`
	// Context is the build context, workspace-relative: "." (the workspace,
	// the default) or a directory such as the app's own, for a Dockerfile
	// written for it (Nx's convention: docker build apps/api).
	Context string `toml:"context"`
	// Verify false stops smith ci verify building this app's image.
	Verify *bool `toml:"verify"`
}

// ProjectOverride adjusts one project, or declares one that has no manifest of
// its own (Root and Language).
type ProjectOverride struct {
	// Root declares a project at a workspace-relative folder that has no
	// manifest of its own, such as a program or a library that is a package of
	// the Go module above it. Language names the plugin that owns it. Default:
	// none, the project is the one a plugin finds by a manifest.
	Root string `toml:"root"`
	// Language is the language of a declared project ("go"): the plugin that
	// describes it. Needs Root.
	Language string `toml:"language"`
	// Kind is the kind of a declared project: "app", "lib" or "package".
	// Default: the plugin's own choice (an app when the folder holds a program).
	Kind string `toml:"kind"`
	// TagPrefix replaces the release tag prefix ("<name>@" by default), so a
	// converted project keeps its existing tags.
	TagPrefix string `toml:"tag_prefix"`
	// BareTags makes the project's release tags the bare version (0.1.0),
	// for a registry that takes the tag name as the version (JitPack). Only
	// one project can; it excludes tag_prefix.
	BareTags bool `toml:"bare_tags"`
	// Stack replaces the stack the project's manifest records.
	Stack string `toml:"stack"`
	// Config holds the project's own options for a configuration file smith
	// standardizes, by project-relative file ("tsconfig.json"), as the file's
	// keys: [projects.<name>.config."tsconfig.json".compilerOptions] paths =
	// {...}. smith standardize records the import paths there and merges them
	// into the standard file; it keeps no other key (ADR 0115).
	Config map[string]map[string]any `toml:"config"`
	// Owns are project-relative configuration files the project owns, such as
	// a vite.config.ts that holds the app's own plugins, or one top-level key
	// of a JSON file after a # ("package.json#jest"): smith standardize
	// neither replaces nor removes them (ADR 0115).
	Owns []string `toml:"owns"`
	// Tags are added to the tags the project's plugin reports, so a
	// [boundaries] rule or --project tag:<tag> can name the project.
	Tags []string `toml:"tags"`
	// Release makes an app releasable: it is versioned by its tag and its
	// assets are built and attached to the release.
	Release *ProjectRelease `toml:"release"`
	// SplitRepo is a GitHub repository (owner/repo) each release of the
	// project is mirrored to: its directory's history split out, pushed to
	// the mirror's main branch and tagged vX.Y.Z there, for a registry that
	// reads a package at a repository root (Packagist). Needs SPLIT_REPO_TOKEN.
	SplitRepo string `toml:"split_repo"`
	// Registry names the [registries] entry this package is published to,
	// instead of [release] registry.
	Registry string `toml:"registry"`
	// Schemas are workspace-relative globs of the shared schema files the
	// project owns, besides the OpenAPI, AsyncAPI, Protocol Buffers and
	// GraphQL files inside its directory (which it owns without saying so).
	Schemas []string `toml:"schemas"`
	// ConsumesSchemas are workspace-relative globs of the schema files the
	// project consumes (a client generated from an OpenAPI spec): the project
	// depends on the owner of each, so a schema change affects it.
	ConsumesSchemas []string `toml:"consumes_schemas"`
	// Generate turns a shared schema into code in the project: a generate
	// task that runs before the project's build and is cached on the schema.
	Generate *GenerateConfig `toml:"generate"`
	// Docker is the app's settings for the docker convention.
	Docker *DockerOverride `toml:"docker"`
	// Settings are plugins' settings for this project, by plugin name
	// ([projects.<name>.settings.<plugin>]): what a recipe's settings became
	// when it created the project. A plugin reads its own table.
	Settings map[string]map[string]any `toml:"settings"`
	// Facts are shared facts for this project, the narrowest scope: they win
	// over [facts] and over the defaults plugins publish.
	Facts map[string]any `toml:"facts"`
	// SlotSettings names the app settings of an Azure function app that stay
	// with a deployment slot (slotSetting true in dist/drop/<app>/env/<env>.json).
	// Default: none, every setting moves with a slot swap.
	SlotSettings []string `toml:"slot_settings"`
	// Recipe records the recipe the project was created from.
	Recipe *ProjectRecipe          `toml:"recipe"`
	Tasks  map[string]TaskOverride `toml:"tasks"`
}

// GenerateConfig is [projects.<name>.generate]: the code generated from one
// shared schema (an OpenAPI spec, a Protocol Buffers file).
type GenerateConfig struct {
	// Schema is the workspace-relative schema file. The project consumes it.
	Schema string `toml:"schema"`
	// Generator is what to generate: the openapi-generator name ("go",
	// "typescript-fetch") for OpenAPI, the protoc plugin ("go", "python")
	// for Protocol Buffers. Not needed with Command.
	Generator string `toml:"generator"`
	// Version pins the generator tool: part of the default command, and in
	// the task's environment (SMITH_GENERATOR_VERSION), so a new version
	// regenerates.
	Version string `toml:"version"`
	// Out is the directory, relative to the project, the code is written to
	// and the task's output. Default: generated.
	Out string `toml:"out"`
	// Command replaces the generator's default command: an argv array in which
	// {schema} (the schema's path from the project), {schema_dir}, {out} and
	// {generator} are replaced.
	Command []string `toml:"command"`
}

// ProjectRecipe is the recipe a project was created from, written by
// `smith add` ([projects.<name>.recipe]): enough to resolve the same recipe
// again with the same answers.
type ProjectRecipe struct {
	Name    string `toml:"name"`
	Version string `toml:"version"`
	// Source is the recipe as [workspace] recipe named it: a path or a URL.
	Source string `toml:"source"`
	// Answers are the choices as they were answered, by choice name.
	Answers map[string]string `toml:"answers"`
}

// DefaultPlatforms are the platforms an app's assets are built for.
var DefaultPlatforms = []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64"}

// ProjectRelease configures the release of an app.
type ProjectRelease struct {
	// Build is a shell command, run at the workspace root once on a runner
	// of each of Platforms, that makes the release files Assets names. With
	// it, the files are attached to the GitHub Release with gh release
	// upload instead of being built by the project's plugin, and Platforms
	// are the CommandPlatforms names. It sees SMITH_PLATFORM, SMITH_RELEASE_VERSION
	// and SMITH_TAG.
	Build string `toml:"build"`
	// Assets are workspace-relative globs of the files Build leaves, each
	// uploaded to the release. Needed with Build.
	Assets []string `toml:"assets"`
	// AssetName is the file name pattern of each asset; placeholders are
	// {product}, {version}, {os}, {arch} and {ext}.
	// Default: {product}_{version}_{os}_{arch}.{ext}. With Build the files
	// are renamed when they are uploaded, and the placeholders are {product},
	// {version}, {platform} (windows-x64) and {ext}; without it they keep
	// their names.
	AssetName string `toml:"asset_name"`
	// Checksums attaches, with Build, a SHA-256 checksums file of the files
	// each runner uploads. Default: off (on for the apps whose plugin says).
	Checksums *bool `toml:"checksums"`
	// Install, with Build, says whether the assets job installs this
	// project's dependencies before it runs Build. false means the build
	// command needs none of them (it only zips files, say), so smith ci setup
	// --assets leaves the project out. Default: true.
	Install *bool `toml:"install"`
	// Product fills {product}. Default: the project name.
	Product string `toml:"product"`
	// Platforms are os/arch pairs. Default: DefaultPlatforms.
	Platforms []string `toml:"platforms"`
	// OSAlias and ArchAlias rename an os or arch in asset names.
	OSAlias   map[string]string `toml:"os_alias"`
	ArchAlias map[string]string `toml:"arch_alias"`
	// VersionVariable is the symbol the version is stamped into. Default for
	// Go: main.version.
	VersionVariable string `toml:"version_variable"`
	// PackageManagers are the manifests generated from the assets and
	// attached to the GitHub Release: homebrew, scoop, winget, aur, nix.
	PackageManagers []string `toml:"package_managers"`
	// LinuxPackages are the Linux packages built from the linux archives
	// and attached to the GitHub Release: deb, rpm.
	LinuxPackages []string `toml:"linux_packages"`
	// NPM are the npm packages the app is published as, each installing its
	// binary; the first also names the per-platform packages holding the
	// binaries (<first>-<os>-<cpu>). They publish to the project's registry
	// from smith.toml, else npmjs.org (with NODE_AUTH_TOKEN).
	NPM []string `toml:"npm"`
	// PropagationWait overrides [release] propagation_wait for this project:
	// the longest wait for its platform packages to be fetchable before a
	// dist-tag moves. Empty takes the workspace's.
	PropagationWait string `toml:"propagation_wait"`
	// PyPI is the PyPI project the app is published as, one wheel per
	// platform. Publishing needs PYPI_TOKEN.
	PyPI string `toml:"pypi"`
	// NuGet is the .NET tool package the app is published as, with one
	// <NuGet>.<rid> package per platform holding the binary. Publishing
	// needs NUGET_API_KEY.
	NuGet string `toml:"nuget"`
	// RubyGems is the gem the app is published as, one platform gem per
	// platform. Publishing needs GEM_HOST_API_KEY.
	RubyGems string `toml:"rubygems"`
	// StableOnly lists the registries (pypi, nuget, rubygems) that receive
	// stable versions only: a pre-release is skipped there and goes to the
	// others (npm, under the channel's tag). Use it for a registry with a size
	// limit that every pre-release would fill. Default: none, every registry
	// receives every version.
	StableOnly []string `toml:"stable_only"`
	// Pub is the pub.dev package the app is published as, holding every
	// platform's binary. pub.dev accepts it only from a GitHub Actions run on
	// a tag matching the package's tag pattern, so the release pushes PubTag
	// and starts the generated pub workflow on it.
	Pub string `toml:"pub"`
	// PubTag is that tag, with {name} (the release tag prefix without its
	// "@") and {version}. Default: {name}-v{version}.
	PubTag string `toml:"pub_tag"`
	// Channels false keeps the project out of the release channels
	// ([[release.channels]]): on a channel branch it is neither planned nor
	// published. Use it for a project that cannot take a prerelease yet, such
	// as a Go module whose path lacks the /v2 its channel's major needs.
	// Default: true.
	Channels *bool `toml:"channels"`
	// Description, Homepage and License describe the app in those manifests
	// and packages.
	Description string `toml:"description"`
	Homepage    string `toml:"homepage"`
	License     string `toml:"license"`
}

// Group is one [[groups]] entry: task overrides, tags and a release for every
// project that all its selectors name. A selector is written the way
// --project writes one: a name, a glob (packages/*), kind:<kind>,
// lang:<language> or tag:<tag>. A group sets at least one of Tasks, Tags and
// Release.
type Group struct {
	// Select lists the selectors; a project must match every one.
	Select []string `toml:"select"`
	// Tasks are the overrides, by task name, with the fields of [tasks.<task>].
	Tasks map[string]TaskOverride `toml:"tasks"`
	// Tags are added to the tags of every project the group names, like
	// [projects.<name>] tags.
	Tags []string `toml:"tags"`
	// Release is the [projects.<name>.release] table of every project the
	// group names that sets none of its own; a project's own table replaces
	// it whole. A group cannot name the package a project is published as
	// (npm, pypi, nuget, rubygems, pub), because that name is the project's.
	Release *ProjectRelease `toml:"release"`
}

// TaskOverride replaces individual fields of a plugin-inferred task. Unset
// fields keep the plugin's value.
type TaskOverride struct {
	Command []string `toml:"command"`
	// Cwd is workspace-relative ("." is the workspace root); empty keeps the
	// project root.
	Cwd       string            `toml:"cwd"`
	Inputs    []string          `toml:"inputs"`
	Outputs   []string          `toml:"outputs"`
	DependsOn []string          `toml:"depends_on"`
	Env       map[string]string `toml:"env"`
	Cache     *bool             `toml:"cache"`
	// Verify runs the task in smith ci verify on pull requests, for the
	// affected projects; false turns off what a plugin or smith marked.
	Verify *bool `toml:"verify"`
	// Serve, ServeURL and ServeTimeout start an app around the task (see
	// protocol.Task).
	Serve        string `toml:"serve"`
	ServeURL     string `toml:"serve_url"`
	ServeTimeout string `toml:"serve_timeout"`
}
