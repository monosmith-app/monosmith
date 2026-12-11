package stackselect

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/operation"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/shared/problem"
	"github.com/spf13/cobra"
)

// Command is `smith stack`, with its `set` subcommand.
//
// Parameters: version is smith's version, for the session.
// Returns: the command.
func Command(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stack",
		Short: "Give a project the stack its choices make",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(setCommand(version))
	return cmd
}

// setCommand is `smith stack set <project> --with <choices>`.
func setCommand(version string) *cobra.Command {
	var with []string
	var dry bool
	cmd := &cobra.Command{
		Use:   "set <project>",
		Short: "Give an existing project the stack its choices make",
		Long: `Give an existing project the stack that a selection of choices makes, as
smith add --with does for a new project. smith choices lists the choices.

smith checks the choices with the choice solver: one per axis, and what each
requires or conflicts with. It reuses a stack with the same choices, or
declares a new one in smith.toml as [stacks.<name>], and records it under
[projects.<project>] stack. The project's own files do not change: run
smith standardize <project> next to give it the stack's scripts and config
files.`,
		Example: "  smith stack set api --with azure-functions,http-trigger,node24,eslint,jest\n  smith stack set web --with react,vitest --dry-run",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(with) == 0 {
				return fmt.Errorf("name the choices with --with (smith choices lists them)")
			}
			s, err := session.Open(session.Options{Dir: ".", Version: version, Log: cmd.ErrOrStderr()})
			if err != nil {
				return err
			}
			defer s.Close()
			change, err := PlanSet(s, args[0], with)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, change.Plan.Describe())
			if change.Same() {
				fmt.Fprintf(out, "%s records the stack %s already: nothing to change.\n", change.Project, change.Plan.Stack.Name)
				return nil
			}
			for _, line := range change.Lines() {
				fmt.Fprintln(out, line)
			}
			if dry {
				fmt.Fprintln(out, "Dry run: nothing was changed.")
				return nil
			}
			if yes, _ := cmd.Flags().GetBool("yes"); !yes {
				fmt.Fprint(out, "Go ahead? [y/N] ")
				answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if !strings.EqualFold(strings.TrimSpace(answer), "y") {
					return problem.New("stack set cancelled: nothing was changed", "run it again with --yes to go ahead without asking")
				}
			}
			if err := change.Apply(s); err != nil {
				return err
			}
			fmt.Fprintf(out, "Next: smith standardize %s --dry-run shows the scripts and config files the stack gives it.\n", change.Project)
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&with, "with", nil, "the choices, comma-separated (smith choices lists them)")
	cmd.Flags().BoolVar(&dry, "dry-run", false, "show the stack and what would change, and change nothing")
	return operation.Wrap(cmd, operation.Spec{AddYes: true, Describe: func(_ *cobra.Command, args []string) string {
		return "stack set " + strings.Join(args, " ") + " --with " + strings.Join(with, ",")
	}})
}
