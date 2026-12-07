package cipipeline

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/monosmith-app/monosmith/apps/smith/shared/commandflags"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/monosmith-app/monosmith/apps/smith/features/operationplan"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/spf13/cobra"
)

// changeVerb says what Write did to a file it reports as changed: a file that
// is gone was removed (a provider dropped from [ci] providers), not written.
func changeVerb(root, path string) string {
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); errors.Is(err, fs.ErrNotExist) {
		return "removed"
	}
	return "wrote"
}

// Command is `smith ci`.
func Command(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ci",
		Short: "Install what a clean checkout needs, run a CI phase, or regenerate the pipelines",
		Long: `With no phase, smith ci installs every dependency a clean checkout needs: the setup phase below.

The generated pipelines call these phases, so CI runs exactly what you can run locally:

  setup    install every toolchain dependency the workspace's plugins need
  audit    check dependencies for known vulnerabilities
  verify   lint, typecheck, test and build — only affected projects on a pull request
  pack     run every project's package task into dist/drop, kept as the pipeline's
           "drop" artifact on pushes to the release branch
  native   lint, test, build and package the projects tagged native (cgo) on this
           OS; the pipeline runs it on each OS and, on a release, attaches the build
  assets   run the build command of the apps released at HEAD that have one in
           [release] and upload its files to their GitHub Release; the pipeline
           runs it on one runner per platform
  release  version, publish and tag every package with releasable commits`,
		Args: cobra.NoArgs,
	}
	for _, phase := range Phases {
		var assets bool
		var run AssetsRun
		phaseCmd := &cobra.Command{
			Use:   phase,
			Short: "Run the " + phase + " phase",
			Args:  cobra.NoArgs,
			RunE: func(c *cobra.Command, _ []string) error {
				s, err := session.Open(session.Options{Dir: ".", Version: version, Log: c.ErrOrStderr()})
				if err != nil {
					return err
				}
				defer s.Close()
				ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
				defer stop()
				run.In, run.Terminal = c.InOrStdin(), operationplan.DetectEnvironment().Terminal
				return RunPhaseFor(ctx, s, phase, assets, run, c.OutOrStdout())
			},
		}
		if phase == "setup" {
			phaseCmd.Flags().BoolVar(&assets, "assets", false, "install for the assets job: leave out the projects whose [release] install is false")
		}
		if phase == "audit" {
			phaseCmd.Flags().BoolVar(&run.NoCache, "no-cache", false, "run every audit step, even when the same lock files passed today: the advisory database is not in the cache key")
		}
		if phase == "release" {
			phaseCmd.Flags().StringSliceVar(&run.Manual.Bumps, "bump", nil, "release a package with this bump: <project>=patch|minor|major (a manual release from the CI provider's input)")
			phaseCmd.Flags().BoolVar(&run.Manual.Force, "force", false, "with --bump: release a package although no commit releases it (the same code under a new version)")
		}
		if phase == "assets" {
			phaseCmd.Flags().StringVar(&run.Tag, "tag", "", "run again for an existing release tag (project@version) and replace the files of its GitHub Release")
			phaseCmd.Flags().StringVar(&run.Source, "source", "", "with --tag, the code to build when the tag is not at HEAD: current (the code as it is now, named with the tag's version) or tag (the tag's own commit); default: ask in a terminal, refuse without one")
		}
		cmd.AddCommand(phaseCmd)
		if phase == "setup" {
			// smith ci alone is the install of a clean checkout, like npm ci.
			cmd.RunE = func(c *cobra.Command, _ []string) error {
				phaseCmd.SetContext(c.Context())
				return phaseCmd.RunE(phaseCmd, nil)
			}
		}
	}
	var check, dryRun, yes bool
	generate := &cobra.Command{
		Use:   "generate",
		Short: "Rewrite the CI pipelines from the workspace's projects (--check only reports drift, --dry-run shows a diff)",
		Long: `Rewrite the CI pipelines, the dev container and tools/smith/install.sh from the
workspace's projects. smith shows the plan first: every file it creates,
rewrites or deletes, with a diff of what changes, because edits you made
outside a smith:slot marker are lost and a pipeline file of a provider you
dropped from [ci] providers is deleted. In a terminal it asks before it writes;
without a terminal it needs --yes. --dry-run shows the plan and writes nothing.`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			s, err := session.Open(session.Options{Dir: ".", Version: version, Log: c.ErrOrStderr()})
			if err != nil {
				return err
			}
			defer s.Close()
			if check {
				contributions, err := Collect(s)
				if err != nil {
					return err
				}
				if drift := Drift(s.Root, s.Config, NewModel(contributions, SmithVersionFor(s.Config, s.Version), s.Config.Release.Branch)); len(drift) > 0 {
					return errors.New("pipelines are out of date: " + strings.Join(drift, "; ") + " — run `smith ci generate`")
				}
				fmt.Fprintln(c.OutOrStdout(), "pipelines are up to date")
				return nil
			}
			contributions, err := Collect(s)
			if err != nil {
				return err
			}
			env := operationplan.DetectEnvironment()
			if err := OfferSignIns(s, &contributions, SignInAsk{Ask: !dryRun && operationplan.ShouldAsk(env, yes), In: bufio.NewReader(c.InOrStdin()), Out: c.OutOrStdout()}); err != nil {
				return err
			}
			model := NewModel(contributions, SmithVersionFor(s.Config, s.Version), s.Config.Release.Branch)
			plan, _, err := Preview(s.Root, s.Config, model)
			if err != nil {
				return err
			}
			if plan.Empty() {
				fmt.Fprintln(c.OutOrStdout(), "pipelines are up to date")
				return nil
			}
			if goOn, err := operationplan.Present(c.OutOrStdout(), c.InOrStdin(), plan, operationplan.Options{Yes: yes, DryRun: dryRun, Ask: true, Env: env}); err != nil || !goOn {
				return err
			}
			changed, lost, err := Write(s.Root, s.Config, model)
			if err != nil {
				return err
			}
			for _, limit := range Limits(s.Config, model) {
				fmt.Fprintln(c.ErrOrStderr(), "note: "+limit)
			}
			for _, f := range changed {
				fmt.Fprintln(c.OutOrStdout(), changeVerb(s.Root, f)+" "+f)
			}
			for _, l := range lost {
				fmt.Fprintln(c.ErrOrStderr(), "warning: slot no longer exists, its content was not kept: "+l)
			}
			if len(changed) == 0 {
				fmt.Fprintln(c.OutOrStdout(), "pipelines are up to date")
			}
			return nil
		},
	}
	generate.Flags().BoolVar(&check, "check", false, "report drift without writing")
	generate.Flags().BoolVar(&dryRun, "dry-run", false, "show every file it would create, rewrite or delete, with a diff; write nothing")
	commandflags.AddYesFlag(generate, &yes, "write without asking")
	cmd.AddCommand(generate)
	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "List what to set up by hand for the pipelines: secrets, and each private registry's permissions",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			s, err := session.Open(session.Options{Dir: ".", Version: version, Log: c.ErrOrStderr()})
			if err != nil {
				return err
			}
			defer s.Close()
			contributions, err := Collect(s)
			if err != nil {
				return err
			}
			model := NewModel(contributions, SmithVersionFor(s.Config, s.Version), s.Config.Release.Branch)
			steps := append(ManualSteps(s.Config, model), Limits(s.Config, model)...)
			if len(steps) == 0 {
				fmt.Fprintln(c.OutOrStdout(), "nothing to set up by hand")
				return nil
			}
			fmt.Fprintln(c.OutOrStdout(), "To set up by hand before the pipelines run:")
			for _, step := range steps {
				fmt.Fprintln(c.OutOrStdout(), "  - "+step)
			}
			return nil
		},
	})
	return cmd
}
