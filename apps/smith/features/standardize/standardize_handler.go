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
		Short: "Replace projects' configuration with smith's standard for their stack",
		Long: `Replace the configuration of projects (every project when none is named)
with smith's standard: exactly what smith add writes for a project of the
same kind and stack. The standard is smith's opinion, not a merge.

Each config file the stack has (tsconfig*.json, the ESLint, Jest, Vitest
and Vite configs) becomes the stack's file. One thing stays: a tsconfig's
compilerOptions.paths, recorded in smith.toml under
[projects.<name>.config."<file>"]. The package.json scripts become the
stack's scripts alone: a script the stack does not have is removed. A config
file the stack does not have (a third tsconfig, a project's own ESLint
config) is removed. The root tsconfig.base.json becomes the base of a new
workspace. Options you set by hand in that smith.toml table apply on top of
the standard.

smith shows the plan with a diff of every file and asks once (--yes skips the
question, --dry-run stops after the plan). It writes smith.toml, then each
file, keeping every file it replaces or removes, and a package.json that
loses a script, as <file>.pre-smith: take back from the copy what you need. Then it
runs the changed projects' typecheck, build and tests. smith undo puts
everything back.

Nothing else checks the standard: smith doctor, convert and adopt leave the
projects' configuration as it is. A project with no stack, or whose stack's
plugins give no standard yet, is named and left alone.`,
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
			if plan.Empty() {
				fmt.Fprintln(out, "Nothing to standardize: the configuration of every project with a standard is the standard.")
				return nil
			}
			for _, w := range plan.Warnings {
				fmt.Fprintf(out, "Warning: %s\n", w)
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
			written, err := projectstandard.Apply(s.Root, plan.Differences, plan.Unrecorded, out)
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
