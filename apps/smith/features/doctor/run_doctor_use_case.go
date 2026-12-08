package doctor

import (
	"context"
	"github.com/monosmith-app/monosmith/apps/smith/features/agentfiles"
	"github.com/monosmith-app/monosmith/apps/smith/features/doctorchecks"
	"github.com/monosmith-app/monosmith/apps/smith/features/lockfilechecks"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/monosmith-app/monosmith/apps/smith/features/cachemaintenance"
	"github.com/monosmith-app/monosmith/apps/smith/features/cipipeline"
	"github.com/monosmith-app/monosmith/apps/smith/features/corefixes"
	"github.com/monosmith-app/monosmith/apps/smith/features/dependencies"
	"github.com/monosmith-app/monosmith/apps/smith/features/doctorfix"
	"github.com/monosmith-app/monosmith/apps/smith/features/pluginadmit"
	"github.com/monosmith-app/monosmith/apps/smith/features/pluginhost"
	"github.com/monosmith-app/monosmith/apps/smith/features/plugintrust"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectgraph"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/features/release"
	"github.com/monosmith-app/monosmith/apps/smith/features/releaselineage"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/features/toolchainpin"
	"github.com/monosmith-app/monosmith/apps/smith/features/workspace"
	"github.com/monosmith-app/monosmith/apps/smith/features/workspacejoin"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Report is `smith doctor --json`.
type Report struct {
	Findings []Finding `json:"findings"`
	Passed   int       `json:"passed"`
	Failed   int       `json:"failed"`
	Warnings int       `json:"warnings"`
	// Fixes are the fixes the failed findings carry, folded: what `doctor
	// --fix` offers, with the steps to run, the questions it asks and the
	// projects each applies to.
	Fixes []doctorfix.Planned `json:"fixes,omitempty"`
}

// Finding is one check; Source is "smith" or the plugin's name.
type Finding struct {
	protocol.Finding
	Source string `json:"source"`
}

// trustFindings are the findings about the external plugins the workspace
// needs: where each comes from, whether it is trusted and pinned, and what it
// may see.
func trustFindings(root string, cfg workspace.Config) []Finding {
	var out []Finding
	for _, f := range pluginadmit.Findings(pluginhost.ExternalStatuses(root, cfg), plugintrust.InCI(os.Getenv)) {
		out = append(out, Finding{Finding: f, Source: "smith"})
	}
	return out
}

// tally counts the passed, failed and warning findings.
func (r *Report) tally() {
	for _, f := range r.Findings {
		switch {
		case f.OK:
			r.Passed++
		case f.Warning:
			r.Warnings++
		default:
			r.Failed++
		}
	}
}

// UntrustedReport is the report when the workspace cannot be opened because an
// external plugin it needs is not trusted: smith did not start the plugin, so
// no other check can run until it is.
func UntrustedReport(root string, cfg workspace.Config) Report {
	findings := trustFindings(root, cfg)
	report := Report{Findings: findings}
	report.tally()
	sort.SliceStable(report.Findings, func(i, j int) bool { return !report.Findings[i].OK && report.Findings[j].OK })
	return report
}

// Run collects every finding.
func Run(s *session.Session) Report { return run(s, true) }

// RunLocal collects every finding that needs no registry, for a caller that
// must not wait on the network (`smith report`).
func RunLocal(s *session.Session) Report { return run(s, false) }

func run(s *session.Session, askRegistries bool) Report {
	var findings []Finding
	add := func(source string, fs ...protocol.Finding) {
		for _, f := range fs {
			findings = append(findings, Finding{Finding: f, Source: source})
		}
	}
	add("smith", CoreChecks(s)...)
	if askRegistries {
		add("smith", lineageChecks(s)...)
	}
	add("smith", githubReleaseChecks(s)...)
	add("smith", stableOnlyChecks(s)...)
	add("smith", conventionCoverageChecks(s)...)
	add("smith", kindHintChecks(s)...)
	add("smith", boundaryChecks(s)...)
	add("smith", groupChecks(s)...)
	add("smith", overrideSuggestionChecks(s)...)
	add("smith", doctorchecks.TauriSidecarChecks(s)...)
	add("smith", doctorchecks.TaskFoldChecks(s)...)
	add("smith", sourceConditionChecks(s)...)
	add("smith", doctorchecks.RecipeChecks(s)...)
	add("smith", doctorchecks.RecipeReleaseChecks(s)...)
	add("smith", notStartedChecks(s)...)
	add("smith", dependencies.CheckOneVersionPolicy(s)...)
	add("smith", deriveChecks(s)...)
	add("smith", lockfilechecks.LockfileChecks(s)...)
	add("smith", lockfilechecks.LockfilePlatformChecks(s)...)
	findings = append(findings, trustFindings(s.Root, s.Config)...)
	findings = append(findings, PluginChecks(s, nil)...)
	findings = ToolFindings(context.Background(), s, findings)
	findings = applyAccepted(findings, s.Config.Doctor.Accept)
	report := Report{Findings: findings}
	report.tally()
	sort.SliceStable(report.Findings, func(i, j int) bool { return !report.Findings[i].OK && report.Findings[j].OK })
	report.Fixes = Plan(report)
	return report
}

// PluginChecks asks each plugin that does doctor about its projects, and
// each language plugin whether its projects are joined to its workspace, and
// returns what they find. With only, a plugin is asked about just the named
// projects, and not at all when it serves none of them.
func PluginChecks(s *session.Session, only map[string]bool) []Finding {
	var findings []Finding
	add := func(source string, fs ...protocol.Finding) {
		for _, f := range fs {
			findings = append(findings, Finding{Finding: f, Source: source})
		}
	}
	for _, c := range s.Plugins.Clients {
		var own []protocol.Project
		for _, p := range s.Graph.Projects {
			if p.Plugin == c.Info.Plugin.Name && (only == nil || only[p.Name]) {
				own = append(own, p.Project)
			}
		}
		joins, err := workspacejoin.Ask(c, own)
		if err != nil {
			add(c.Info.Plugin.Name, protocol.Finding{Check: "plugin " + c.Info.Plugin.Name + " answers workspace/join", Area: doctorchecks.AreaConfig, Problem: "plugin " + c.Info.Plugin.Name + " did not say whether its projects are joined to its workspace: " + err.Error(), Detail: err.Error(), Remedy: "report this to the plugin's maintainers"})
		}
		add(c.Info.Plugin.Name, joins...)
		standard, err := projectstandard.Ask(s.Root, c, own, projectstandard.RecordedOf(s.Config))
		if err != nil {
			add(c.Info.Plugin.Name, protocol.Finding{Check: "plugin " + c.Info.Plugin.Name + " answers project/standard", Area: doctorchecks.AreaConfig, Problem: "plugin " + c.Info.Plugin.Name + " did not give smith's standard files: " + err.Error(), Detail: err.Error(), Remedy: "report this to the plugin's maintainers", Warning: true})
		}
		add(c.Info.Plugin.Name, projectstandard.Findings(standard)...)
		if !c.Info.Capabilities.Doctor {
			continue
		}
		var projects []protocol.Project
		for _, p := range s.Graph.Projects {
			if p.ServedBy(c.Info.Plugin.Name) && (only == nil || only[p.Name]) {
				projects = append(projects, p.Project)
			}
		}
		if only != nil && len(projects) == 0 {
			continue
		}
		var res protocol.DoctorResult
		if err := c.Call(protocol.MethodDoctor, protocol.DoctorParams{Projects: projects}, &res, time.Minute); err != nil {
			add(c.Info.Plugin.Name, protocol.Finding{Check: "plugin " + c.Info.Plugin.Name + " answers doctor", Area: doctorchecks.AreaConfig, Problem: "plugin " + c.Info.Plugin.Name + " did not answer doctor: " + err.Error(), Detail: err.Error(), Remedy: "report this to the plugin's maintainers"})
			continue
		}
		add(c.Info.Plugin.Name, res.Findings...)
	}
	return findings
}

// lineageChecks report release tags a release would refuse to start from:
// under an old name, or behind the registry (this asks each registry).
func lineageChecks(s *session.Session) []protocol.Finding {
	failed := map[string]bool{}
	var out []protocol.Finding
	for _, f := range release.CheckLineage(s, false) {
		failed[f.Check] = true
		out = append(out, protocol.Finding{Check: f.Check, Area: doctorchecks.AreaRelease, Problem: strings.TrimSuffix(f.Message, "."), Detail: f.Message, Warning: !f.Blocking, Remedy: strings.Join(f.Remedy, "\n")})
	}
	for _, check := range []string{releaselineage.CheckResolve, releaselineage.CheckRegistry} {
		if !failed[check] {
			out = append(out, protocol.Finding{Check: check, OK: true, Area: doctorchecks.AreaRelease})
		}
	}
	return out
}

// CoreChecks are smith's own invariants.
func CoreChecks(s *session.Session) []protocol.Finding {
	var out []protocol.Finding
	_, err := s.Git.Run("check-ignore", ".smith/cache/x")
	ignoreCache := protocol.Finding{
		Check: "the cache directory is ignored by git", OK: err == nil, Area: doctorchecks.AreaGit,
		Detail: ".smith/ is not in .gitignore, so cache files could be committed", Remedy: "add `.smith/` to .gitignore",
	}
	if err != nil {
		ignoreCache.Problem = ".smith/ is not in .gitignore"
		ignoreCache.Fix = ignoreFix(s.Root)
	}
	out = append(out, ignoreCache)
	out = append(out, protocol.Finding{
		Check: "the repository has commits", OK: s.Git.HasCommits(), Area: doctorchecks.AreaGit,
		Problem: doctorchecks.ProblemWhen(!s.Git.HasCommits(), "the repository has no commits"),
		Detail:  "releases and affected detection need history", Remedy: "commit the workspace",
	})
	var ignored, tracked []string
	if raw, err := s.Git.Run("ls-files", "--cached", "--ignored", "--exclude-standard"); err == nil {
		ignored = lines(raw)
	}
	if raw, err := s.Git.Run("ls-files"); err == nil {
		tracked = lines(raw)
	}
	generatedFiles := TrackedGeneratedFiles(ignored, tracked, s.Graph.Projects)
	generated := TrackedGenerated(ignored, tracked, s.Graph.Projects)
	untrack := protocol.Finding{
		Check: "tracked files are not generated files", OK: len(generated) == 0, Warning: true, Area: doctorchecks.AreaGit,
		Detail: "these files are in git but a run rewrites them (.gitignore ignores them, or a task writes there), so the tree is dirty after a build and a release refuses it: " + doctorchecks.Summary(generated, "; ", doctorchecks.ShownProblems),
		Remedy: "stop tracking generated files: `git rm --cached <file>` (keep or add its .gitignore rule) and commit; a file a task updates on purpose is committed with the change",
	}
	if len(generated) > 0 {
		untrack.Check = "git tracks files that a build rewrites"
		untrack.Problem = "git tracks " + doctorchecks.LeadProblem(generated) + ", which a build rewrites"
		files := make([]corefixes.TrackedFile, len(generatedFiles))
		for i, f := range generatedFiles {
			files[i] = f.TrackedFile
		}
		untrack.Fix = corefixes.UntrackFix(s.Root, files)
	}
	out = append(out, untrack)
	remote := s.Config.Cache.Remote
	if env := os.Getenv("SMITH_CACHE_REMOTE"); env != "" {
		remote = env
	}
	out = append(out, cacheKeyFinding(remote, os.Getenv)...)
	if status, err := cachemaintenance.Inspect(s.LocalCacheDir(), session.CacheLimitBytes(s.Config)); err == nil {
		out = append(out, localCacheFindings(status)...)
	}
	out = append(out, defaultsVintageFinding(s.Config.Workspace.Defaults, readConfigText(s.Root)))
	out = append(out, toolchainPinFindings(s)...)
	out = append(out, jestHelperFilesFindings(s)...)
	outside := OutsideBuildDir(s.Graph.Projects, s.Config.Workspace.AllowedOutputs...)
	out = append(out, protocol.Finding{
		Check: "every build writes to " + protocol.BuildDir + "/", OK: len(outside) == 0, Area: doctorchecks.AreaLint,
		Problem: doctorchecks.LeadProblem(outside),
		Detail:  doctorchecks.Summary(outside, "; ", doctorchecks.ShownProblems),
		Remedy:  "build each project into " + protocol.BuildDir + "/<project dir>/: point the tool there (tsconfig outDir, --outdir, -o) and the task's outputs (smith.toml outputs = [...]); for a plugin's own task, update the plugin; or, for a folder a tool needs the output in (a go:embed folder), list it under [workspace] allowed_outputs",
	})
	out = append(out, sharedWorkOutputFinding(SharedWorkOutputs(s.Graph.Projects)))
	out = append(out, doctorchecks.BuildWritesFinding(s))
	out = append(out, doctorchecks.PackageNameFindings(s)...)
	out = append(out, doctorchecks.WebEnvironmentFindings(s.Root, s.Graph.Projects)...)
	badServe := BadServe(s.Graph)
	out = append(out, protocol.Finding{
		Check: "every task that serves an app can start it", OK: len(badServe) == 0, Area: doctorchecks.AreaLint,
		Problem: doctorchecks.LeadProblem(badServe),
		Detail:  strings.Join(badServe, "; "),
		Remedy:  "serve names a task (web:start) that exists; serve_url is an http(s) URL and serve_timeout a duration like 60s, both only with serve",
	})
	cycles := s.Graph.Cycles()
	var paths, edges []string
	for _, c := range cycles {
		paths = append(paths, strings.Join(c, " → "))
		edges = append(edges, projectgraph.CycleRemedy(c))
	}
	out = append(out, protocol.Finding{
		Check: "projects do not import each other in a cycle", OK: len(cycles) == 0, Area: doctorchecks.AreaDependencies,
		Problem: doctorchecks.ProblemWhen(len(cycles) > 0, "projects import each other in a cycle: "+doctorchecks.LeadProblem(paths)),
		Detail:  "import cycles: " + strings.Join(paths, "; ") + ". Tasks cannot be ordered and a release cannot version them",
		Remedy:  strings.Join(edges, "; ") + ", or move what both sides need into a project of its own that neither imports back, or merge the projects",
	})
	out = append(out, protocol.Finding{
		Check: "the clone has full history", OK: !s.Git.IsShallow(), Warning: true, Area: doctorchecks.AreaGit,
		Problem: doctorchecks.ProblemWhen(s.Git.IsShallow(), "the clone is shallow"),
		Detail:  "a shallow clone cannot compute versions or affected projects", Remedy: "`git fetch --unshallow` (in CI: checkout with fetch-depth 0)",
	})
	out = append(out, smithDependencyFinding(s.Root, s.Config.Workspace.Smith)...)
	if c, err := cipipeline.Collect(s); err == nil {
		model := cipipeline.NewModel(c, cipipeline.SmithVersionFor(s.Config, s.Version), s.Config.Release.Branch)
		drift := cipipeline.Drift(s.Root, s.Config, model)
		detail := ""
		if len(drift) > 0 {
			detail = drift[0]
		}
		pipelines := protocol.Finding{
			Check: "CI pipelines match the workspace", OK: len(drift) == 0, Area: doctorchecks.AreaCI,
			Problem: doctorchecks.LeadProblem(drift), Detail: detail, Remedy: "run `smith ci generate` and commit the result",
		}
		planned, lost := cipipeline.Planned(s.Root, s.Config, model)
		stale := cipipeline.Stale(s.Root, cipipeline.Rendered(s.Config, model))
		if len(planned)+len(stale) > 0 {
			// Regenerating is safe when every slot's content survives it; a
			// stale file carries smith's header, so it is smith's to delete.
			pipelines.Fix = &protocol.Fix{Description: "regenerate the pipelines, keeping your slot contents", Safe: len(lost) == 0}
			for _, path := range sortedKeys(planned) {
				pipelines.Fix.Files = append(pipelines.Fix.Files, protocol.FileEdit{Path: path, Content: planned[path]})
			}
			for _, path := range stale {
				pipelines.Fix.Files = append(pipelines.Fix.Files, protocol.FileEdit{Path: path, Delete: true})
			}
		}
		out = append(out, pipelines)
	}
	if s.Config.AgentEnabled() {
		out = append(out, agentfiles.Finding(s.Root))
	}
	// One smith.toml change gives every Node project without a lint task one,
	// so each of their checks carries the same fix.
	var lintless []string
	for _, p := range s.Graph.Projects {
		if _, ok := p.Tasks["lint"]; !ok && p.Plugin == "node" {
			lintless = append(lintless, p.Name)
		}
	}
	addLint := corefixes.AddLintTaskFix(s.Root, lintless)
	for _, p := range s.Graph.Projects {
		missing := []string{}
		for _, t := range []string{"lint", "test"} {
			if _, ok := p.Tasks[t]; !ok {
				missing = append(missing, t)
			}
		}
		if len(missing) > 0 {
			verifiable := protocol.Finding{
				Check: p.Name + " can be verified", Warning: true, Project: p.Name, Problem: "has no " + missing[0] + " task",
				Detail: p.Name + " has no " + missing[0] + " task, so CI never checks it", Remedy: "add the task to the project (or in smith.toml under [projects." + p.Name + ".tasks])",
			}
			if missing[0] == "lint" && slices.Contains(lintless, p.Name) {
				verifiable.Fix = addLint
			}
			out = append(out, verifiable)
		}
		out = append(out, droppedDependencies(p)...)
	}
	return out
}

// droppedDependencies names the dependencies a plugin gave a task that a
// smith.toml depends_on override leaves out: an override replaces the list,
// so a dependency it does not repeat is gone without a word.
func droppedDependencies(p *projectgraph.Project) []protocol.Finding {
	var out []protocol.Finding
	for _, task := range slices.Sorted(maps.Keys(p.Dropped)) {
		// The source names the override, and any dependency it kept after it.
		override, _, _ := strings.Cut(p.Sources[task+".dependsOn"], ", with ")
		out = append(out, protocol.Finding{
			Check: p.Name + ":" + task + " keeps the dependencies its plugins add", Warning: true, Project: p.Name,
			Problem: "depends_on in " + override + " leaves out " + strings.Join(p.Dropped[task], ", "),
			Detail:  "depends_on in " + override + " leaves out " + strings.Join(p.Dropped[task], ", "),
			Remedy:  "add them to depends_on, or leave them out if the task does not need them (`smith explain " + p.Name + ":" + task + "` shows where each field comes from)",
		})
	}
	return out
}

// toolchainPinFindings checks [toolchains] against what the plugins probed.
func toolchainPinFindings(s *session.Session) []protocol.Finding {
	if len(s.Config.Toolchains) == 0 {
		return nil
	}
	var projects []protocol.Project
	for _, p := range s.Graph.Projects {
		projects = append(projects, p.Project)
	}
	existing, _ := os.ReadFile(filepath.Join(s.Root, toolchainpin.ToolVersionsFile))
	return toolchainpin.CheckPins(s.Config.Toolchains, projects, string(existing))
}

// ignoreFix adds .smith/ to the workspace's .gitignore (creating it).
func ignoreFix(root string) *protocol.Fix {
	raw, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	text := string(raw)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return &protocol.Fix{Description: "ignore the cache directory", Safe: true, Files: []protocol.FileEdit{{Path: ".gitignore", Content: text + "\n# smith\n.smith/\n"}}}
}

// lines splits git's output into its lines.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// readConfigText is the text of smith.toml, or "" when it cannot be read.
func readConfigText(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, workspace.FileName))
	if err != nil {
		return ""
	}
	return string(raw)
}
