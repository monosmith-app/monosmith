package standardize

import (
	"fmt"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/operation"
	"github.com/monosmith-app/monosmith/apps/smith/features/operationplan"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/spf13/cobra"
)

// Command is `smith standardize`.
//
// Parameters: version is smith's version, for the session.
// Returns: the command.
func Command(version string) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "standardize [project...]",
		Short: "Bring projects' configuration files to smith's standard, keeping their own options in smith.toml",
		Long: `Bring the configuration files of projects (every project when none is named)
to smith's standard: the files smith add writes for a project of the same
kind and stack.

A project's own choices stay. Each plugin says which keys of a file are the
project's choices (a tsconfig's lib, types, jsx, paths, include): smith
records them in smith.toml, under [projects.<name>.config."<file>"], and the
standard file keeps them. Keys the build owns (outDir, noEmit, sourceMap)
stay as they are. Every other key the file sets differently is dropped,
since the workspace's base gives it; the plan names each one.

smith shows the plan with a diff of every file and asks once (--yes skips the
question, --dry-run stops after the plan). It writes smith.toml, then each
file, keeping the file it replaces as <file>.pre-smith. Then it runs the
changed projects' typecheck and build. smith undo puts everything back.

A project whose framework owns its configuration (a Vite, Next, Angular or
Electron app) keeps it for now. smith doctor lists every file that differs
from the standard.`,
		Example: "  smith standardize --dry-run\n  smith standardize loader\n  smith standardize --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := session.Open(session.Options{Dir: ".", Version: version, Log: cmd.ErrOrStderr()})
			if err != nil {
				return err
			}
			defer s.Close()
			plan, err := PlanStandardize(s, args)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, n := range plan.Notes {
				fmt.Fprintf(out, "Note: %s\n", n)
			}
			if len(plan.Differences) == 0 {
				fmt.Fprintln(out, "Nothing to standardize: every configuration file smith has a standard for is as the standard has it.")
				return nil
			}
			shown, err := OperationPlan(s.Root, plan)
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			proceed, err := operationplan.Present(out, cmd.InOrStdin(), shown, operationplan.Options{Yes: yes, DryRun: dryRun, Ask: true, Env: operationplan.DetectEnvironment()})
			if err != nil || !proceed {
				return err
			}
			written, err := projectstandard.Apply(s.Root, plan.Differences, out)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Wrote %d file(s).\n", len(written))
			if err := Verify(cmd.Context(), s, plan.Projects(), out); err != nil {
				return operation.AfterWork(err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show the plan with a diff of every file; write nothing")
	return operation.Wrap(cmd, operation.Spec{AddYes: true, ChecksResult: true, Describe: func(_ *cobra.Command, args []string) string {
		if len(args) == 0 {
			return "standardize project configuration"
		}
		return "standardize " + strings.Join(args, " ")
	}})
}
