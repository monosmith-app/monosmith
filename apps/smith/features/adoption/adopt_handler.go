package adoption

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/monosmith-app/monosmith/apps/smith/shared/statuspaint"
	"io"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/adoptdecision"
	"github.com/monosmith-app/monosmith/apps/smith/features/adoptmove"
	"github.com/monosmith-app/monosmith/apps/smith/features/operationplan"
	"github.com/monosmith-app/monosmith/apps/smith/features/projecttooling"
	"github.com/monosmith-app/monosmith/apps/smith/shared/commandflags"
	"github.com/monosmith-app/monosmith/apps/smith/shared/marks"
	"github.com/monosmith-app/monosmith/apps/smith/shared/problem"
	"github.com/spf13/cobra"
)

// FullLevelIssue tracks the full level of the adopt wizard for repositories
// that are not Nx or Turborepo workspaces (the command line has it, ADR 0107).
const FullLevelIssue = "https://github.com/monosmith-app/monosmith/issues/1161"

// The levels --level takes.
const (
	LevelConservative = "conservative"
	LevelFull         = "full"
)

// ErrBlocked is a report with blockers left.
var ErrBlocked = errors.New("something blocks; each blocker above names the step that clears it")

// Command is `smith adopt`.
func Command(version string) *cobra.Command {
	var asJSON, tags, initialise, dryRun, install, eslint, commit, yes bool
	var move string
	var hoist []string
	var eslintSetup, manifest string
	var toolingFlag []string
	var decided adoptdecision.Flags
	level := LevelConservative
	cmd := &cobra.Command{
		Use:   "adopt",
		Short: "Bring an existing repository under smith: report what it involves; --init takes the steps (start here)",
		Long: `Read an existing repository (npm workspaces, Go modules, Python projects) and
report what bringing it under smith involves: the projects smith would see, the
blockers and warnings, and the step that clears each. Read-only unless a step
is asked for, and both steps need a clean git tree:

  --tags  creates, locally, the release tags a project needs where its tags
          were made under another name (nothing is pushed). It also works
          in a workspace that smith already manages
  --init  writes smith.toml and the pipelines (with --install it also runs npm
          install; with --eslint it writes the root eslint.config.mjs and adds
          @monosmith/eslint-config to the devDependencies); a pipeline of yours
          at a path smith owns is kept beside it as .pre-smith. It does not
          commit: add --commit to commit the change as one operation that
          smith undo reverts

A repository whose one project is at the root (a package.json, go.mod,
pyproject.toml or Cargo.toml there) needs the project in a folder of its own,
because smith manages one folder per project. --init asks where (apps/<name>,
packages/<name>, libs/<name> or another folder) and never picks for you. Without
a terminal, or with --yes, it moves nothing unless --move <folder> says where
(--move none keeps the project where it is). The move is git mv of the project's
files, and what belongs to the workspace stays or goes there: the repository's own
files (.git, .github, README, LICENSE, the .code-workspace file, ...) and the tool
configuration (prettier, ESLint, ...) stay at the root (a published package also
gets a copy of README and LICENSE in its folder), documents go to doc/, and a
Node project's tools (typescript, jest, ...) move from its package.json to the
workspace's, with a root tsconfig.base.json it extends. A development dependency
smith does not know is asked about (--hoist <name> sends it to the workspace), and so is
the project's own ESLint setup (--eslint-setup shared|keep answers; it is kept without an answer).
A root of source files with no manifest (loose .ts, .py or .cs files) is
offered the manifest of the language's own scaffold, written from smith add's
template before the move (--manifest <language> answers, none refuses); the
sources keep their layout.
With --commit the move is a commit of its own, before the adoption's. --dry-run
lists the git mv commands for the suggested folder, or for --move.

--init asks, for each Node project, whether it keeps its own build and lint
tools or uses smith's, and recommends smith's when a tool is legacy (an ESLint 8
.eslintrc, create-react-app, a tsc build into lib/, a rollup or webpack build).
--tooling smith|keep answers for every project, --tooling <project>=smith|keep
for one; with --yes an open project keeps its tools. smith's tooling puts
smith's build (into dist; Vite for create-react-app) and the root
eslint.config.mjs with @monosmith/eslint-config in place first, then removes the
old tools group by group (each group is shown and asked, --yes removes them),
then installs, builds, tests, lints and runs doctor. What smith cannot replace
is listed under "Left to do".

--level conservative (the default) keeps the repository's build and lint setup
unless --tooling says otherwise. --level full makes smith the only tool: for a
plain repository it is --tooling smith for every project without an answer of
its own, and for Nx and Turborepo workspaces it is smith convert --level full's.

An Nx or Turborepo workspace is converted rather than adopted: adopt hands it to
smith convert (a report stays a --dry-run, --init applies), and --level, --json and
--dry-run carry over, so one command brings in either kind of repository. Exits
non-zero while something blocks.`,
		Example: `  smith adopt --dry-run
  smith adopt --tags --init
  smith adopt --init --move apps/web --commit`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			if move != "" && !initialise && !dryRun {
				return problem.New("--move says where --init puts the project, and --init is not given", "smith adopt --init --move "+move, "or add --dry-run to see the git mv commands")
			}
			if Convertible(".") {
				return handOverToConvert(cmd, level, asJSON, dryRun, initialise, tags, install, eslint, commit)
			}
			answers, err := ToolingAnswers(toolingFlag, level)
			if err != nil {
				return err
			}
			if commit && !initialise {
				return problem.New("--commit commits what --init writes, and --init is not given", "smith adopt --init --commit")
			}
			if dryRun && tags {
				return problem.New("--dry-run reports and changes nothing, so it cannot be combined with --tags", "drop --dry-run to take the step, or drop the step to only look")
			}
			if tags && !initialise && IsWorkspace(".") {
				// smith release and smith doctor point an adopted workspace here.
				return TagWorkspaceBaselines(".", version, out)
			}
			report, err := Inspect(".", version, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			if (tags || initialise) && !report.Clean && report.Adoptable() {
				return ErrDirty
			}
			if dryRun && move != "" && move != adoptmove.Leave && report.Adoptable() {
				if err := planForDryRun(&report, move); err != nil {
					return err
				}
			}
			var settled SettledInit
			var moved bool
			// One reader for the questions and the confirmation: two would each swallow the other's input.
			in := bufio.NewReader(cmd.InOrStdin())
			env := operationplan.DetectEnvironment()
			// Every answer and the terminal check come before the first change, the move included.
			if initialise && !dryRun && report.Adoptable() {
				decided.CIGiven = cmd.Flags().Changed("ci")
				if settled, err = SettleInit(report, InitSettings{
					Move: MoveOptions{Dir: move, Hoist: hoist, EslintSetup: eslintSetup, Manifest: manifest}, Flags: decided, Yes: yes, Install: install, Tooling: answers, Env: env, In: in, Out: out,
				}); err != nil {
					return err
				}
				if settled.Move != nil {
					if report, err = MoveRootProject(report, *settled.Candidate, *settled.Move, commit, version, cmd.ErrOrStderr(), out); err != nil {
						return err
					}
					moved = true
				}
			}
			// undoMove takes the move back when a later step stops, so the tree is as it was.
			undoMove := func(cause error) error {
				if !moved || cause == nil {
					return cause
				}
				if rerr := adoptmove.Rollback(report.Root, commit); rerr != nil {
					return fmt.Errorf("%w\nThe move into %s is still in place: run git reset --hard %s to put it back (%v)", cause, settled.Move.Dir, rollbackTarget(commit), rerr)
				}
				fmt.Fprintf(out, "  put the move into %s back: the tree is as it was\n", settled.Move.Dir)
				return cause
			}
			if tags {
				if _, err := CreateBaselines(report, out); err != nil {
					return err
				}
			}
			if initialise && !dryRun {
				fmt.Fprintln(out)
				proceed, err := operationplan.Present(out, in, PlanInit(report, settled.Choices, install), operationplan.Options{
					Yes: yes, Ask: true, Env: env,
				})
				if err != nil || !proceed {
					return undoMove(err)
				}
				run := ToolingRun{Answers: settled.Tooling, In: in, Interactive: env.Terminal && !env.CI, Yes: yes}
				if err := Init(report, version, install, eslint, commit, settled.Choices, run, out); err != nil {
					if moved {
						err = fmt.Errorf("%w\nThe move into %s stays in place: git reset --hard %s puts the tree back as it was", err, settled.Move.Dir, rollbackTarget(commit))
					}
					return err
				}
				return nil
			}
			if tags {
				if report, err = Inspect(".", version, cmd.ErrOrStderr()); err != nil {
					return err
				}
			}
			if asJSON {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if err := enc.Encode(report); err != nil {
					return err
				}
			} else {
				printReport(statuspaint.Writer(out), report)
				if initialise && dryRun && report.Adoptable() {
					// A dry run settles the open choices with their safe defaults, asks nothing, and shows the plan.
					decided.CIGiven = cmd.Flags().Changed("ci")
					choices, err := adoptdecision.Resolve(adoptdecision.Request{Flags: decided, Facts: InitFacts(report), Preview: true, Out: out})
					if err != nil {
						return err
					}
					if _, err := DecideTooling(report, answers, false, false, true, nil, out); err != nil {
						return err
					}
					fmt.Fprintln(out)
					operationplan.Render(statuspaint.Writer(out), PlanInit(report, choices, install))
					fmt.Fprintln(out, "Dry run: nothing was changed.")
				}
				if !tags && !initialise && report.Adoptable() {
					fmt.Fprintln(out, "\nNothing changed (adopt only reports). To apply:\n  → smith adopt --init")
				}
			}
			if len(report.Blockers) > 0 {
				return ErrBlocked
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&level, "level", LevelConservative, "how far to go: conservative (keep the build and lint setup) or full (smith's tooling for every project; smith convert's for Nx and Turborepo workspaces)")
	cmd.Flags().StringSliceVar(&toolingFlag, "tooling", nil, "with --init, the build and lint tools of the Node projects: smith (smith's build and ESLint config, then the old tools go) or keep, for all, or <project>=smith|keep for one")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "only report (this is the default; the flag makes it explicit)")
	cmd.Flags().BoolVar(&tags, "tags", false, "create the baseline release tags the report asks for, locally")
	cmd.Flags().BoolVar(&install, "install", false, "with --init, also run npm install for the Node projects and create the Python .venv")
	cmd.Flags().BoolVar(&eslint, "eslint", false, "with --init, write the two-line root eslint.config.mjs and add @monosmith/eslint-config to the root devDependencies")
	cmd.Flags().BoolVar(&initialise, "init", false, "write smith.toml and the pipelines (nothing is committed unless --commit)")
	cmd.Flags().StringVar(&move, "move", "", "with --init (or --dry-run), the folder to move the project at the repository root into (apps/web); none keeps it where it is")
	cmd.Flags().StringVar(&manifest, "manifest", "", "with --init, a root of sources without a manifest: the language whose default manifest smith writes before the move (node, python, dotnet), or none; asked in a terminal")
	cmd.Flags().StringSliceVar(&hoist, "hoist", nil, "with --init and --move, development dependencies to move to the workspace package.json without asking (the known tools move anyway)")
	cmd.Flags().StringVar(&eslintSetup, "eslint-setup", "", "with --init and --move, what happens to the project's own ESLint setup: shared (the shared config replaces it, the old file is kept as .pre-smith) or keep (it stays in the project)")
	commandflags.AddYesFlag(cmd, &yes, "do not ask: a project at the root moves only when --move says where, and every other open choice of --init takes its safe default and prints it")
	cmd.Flags().StringVar(&decided.Gitattributes, "gitattributes", "", "with --init, add or skip the .gitattributes that sets `* text=auto eol=lf` (a repository that has one keeps it)")
	cmd.Flags().StringVar(&decided.Agent, "agent", "", "with --init, add the MonoSmith agent files (and merge .mcp.json), skip them for now, or never (records [agent] enabled = false)")
	cmd.Flags().StringSliceVar(&decided.CI, "ci", nil, "with --init, the CI providers to write pipelines for (github, azure, gitlab, circleci, bitbucket), or none")
	var projectConfig string
	cmd.Flags().StringVar(&projectConfig, "project-config", "", "no effect: adopt keeps the projects' configuration")
	_ = cmd.Flags().MarkDeprecated("project-config", "smith adopt keeps the projects' configuration; smith standardize brings it to smith's standard when you ask")
	cmd.Flags().StringVar(&decided.Existing, "ci-existing", "", "with --init, replace a pipeline of yours (kept as <file>.pre-smith) or keep it and write none for that provider")
	cmd.Flags().BoolVar(&commit, "commit", false, "with --init, commit the change as one operation, so smith undo can revert it")
	return cmd
}

// ToolingAnswers reads --tooling and --level together. --level full is
// smith's tooling for every project that has no --tooling answer of its own.
//
// Parameters: values are the --tooling values; level is --level.
// Returns: the answers; a problem for a value or a level smith does not know.
func ToolingAnswers(values []string, level string) (projecttooling.Answers, error) {
	answers, err := projecttooling.ParseAnswers(values)
	if err != nil {
		return answers, problem.New(err.Error(), "--tooling smith|keep, or --tooling <project>=smith|keep")
	}
	switch level {
	case LevelConservative:
	case LevelFull:
		if answers.All == "" {
			answers.All = projecttooling.Smith
		}
	default:
		return answers, problem.New(fmt.Sprintf("--level %q is not one of conservative, full", level), "smith adopt --level conservative")
	}
	return answers, nil
}

func printReport(w io.Writer, r Report) {
	if len(r.Projects) > 0 {
		fmt.Fprintf(w, "%s would be workspace %q (scope %s, CI %s) with:\n", r.Root, r.Name, r.Scope, strings.Join(r.Providers, ", "))
		fmt.Fprintf(w, "  %-20s %-8s %-8s %s\n", "PROJECT", "LANGUAGE", "KIND", "FOLDER")
		for _, p := range r.Projects {
			fmt.Fprintf(w, "  %-20s %-8s %-8s %s\n", p.Name, p.Language, p.Kind, p.Root)
		}
		fmt.Fprintln(w, "  kind: apps/ holds apps, libs/ libs, packages/ packages; elsewhere a Go main package is an app,")
		fmt.Fprintln(w, "  a public Node package is a package and the rest are libs. To change one: \"smith\": {\"kind\": \"app\"}")
		fmt.Fprintln(w, "  in its package.json, or a // smith:kind app comment in its go.mod.")
		fmt.Fprintln(w)
	}
	for _, b := range r.Blockers {
		printItem(w, marks.Failed, b)
	}
	for _, x := range r.Warnings {
		printItem(w, "!", x)
	}
	switch {
	case len(r.Projects) == 0 && r.Adoptable() && r.RootProject != nil:
		printMoveOffer(w, r)
	case len(r.Projects) == 0 && r.Adoptable():
		fmt.Fprintln(w, "! no project to adopt yet: follow a step above, or run smith adopt --init to make an empty workspace and add projects with smith add")
	case len(r.Blockers) == 0 && r.Adoptable():
		fmt.Fprintln(w, marks.Passed+" nothing blocks: smith adopt --init makes it a workspace (add --install to run npm install, --eslint to write the lint config), then says what smith doctor still reports")
	case r.Adoptable():
		fmt.Fprintln(w, "Nothing blocks --init; the release blockers above need clearing before the first release.")
	}
	if !r.Clean && r.Adoptable() {
		fmt.Fprintln(w, "(uncommitted changes: commit them before --tags or --init)")
	}
}

// printItem prints a finding and each way out on its own arrow line.
func printItem(w io.Writer, mark string, it Item) {
	fmt.Fprintf(w, "%s %s\n", mark, it.Message)
	steps := it.Steps
	if len(steps) == 0 {
		steps = []string{it.Step}
	}
	for _, step := range steps {
		fmt.Fprintf(w, "  → %s\n", step)
	}
}
