package cipipeline

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// PreflightStep is one gate of smith preflight: the phase it stands for and
// the smith command that runs it.
type PreflightStep struct {
	// Phase names the gate in the output ("audit").
	Phase string
	// Argv is the smith command, without the program ("ci", "audit").
	Argv []string
}

// PreflightSteps are the gates CI runs before a release, in pipeline order:
// setup (only when asked), audit, verify and the release preview. The release
// is a dry run, so nothing is versioned, published or pushed.
//
// Parameters: setup adds the setup phase first; noCache makes verify run every
// task, as a clean CI agent does.
// Returns: the steps in order.
func PreflightSteps(setup, noCache bool) []PreflightStep {
	var steps []PreflightStep
	if setup {
		steps = append(steps, PreflightStep{Phase: "setup", Argv: []string{"ci", "setup"}})
	}
	verify := []string{"verify"}
	if noCache {
		verify = append(verify, "--no-cache")
	}
	// The audit always runs fresh: it asks an outside advisory database, and a
	// verdict replayed from earlier today can pass a lock file that CI fails.
	return append(steps,
		PreflightStep{Phase: "audit", Argv: []string{"ci", "audit", "--no-cache"}},
		PreflightStep{Phase: "verify", Argv: verify},
		PreflightStep{Phase: "release preview", Argv: []string{"release", "--dry-run"}},
	)
}

// PreflightCommand is `smith preflight`: the CI gates of a release, run on this
// machine in the order CI runs them, stopping at the first that fails.
//
// Returns: the cobra command.
func PreflightCommand() *cobra.Command {
	var setup, noCache bool
	cmd := &cobra.Command{
		Use:   "preflight",
		Short: "Run the CI gates before you push: audit, verify and the release preview",
		Long: `Run on this machine the gates CI runs before a release, in the same order, and stop at the
first one that fails:

  audit            smith ci audit: known vulnerabilities in every dependency of the lock files
  verify           smith verify: boundaries, lint, typecheck, test and build
  release preview  smith release --dry-run: what the release would version, changing nothing

smith verify alone does not run the audit, so a change can pass it here and fail in CI.
Run smith preflight before you push. The pipelines keep the phases apart: the audit reads an
outside advisory database and checks the whole lock file, verify checks the affected projects.

--setup runs smith ci setup first, as a clean CI agent does (it installs every dependency).`,
		Example: "  smith preflight\n  smith preflight --setup --no-cache",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			self, err := os.Executable()
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return runPreflight(PreflightSteps(setup, noCache), c.OutOrStdout(), func(argv []string) error {
				child := exec.CommandContext(ctx, self, argv...)
				child.Stdin, child.Stdout, child.Stderr = c.InOrStdin(), c.OutOrStdout(), c.ErrOrStderr()
				return child.Run()
			})
		},
	}
	cmd.Flags().BoolVar(&setup, "setup", false, "run smith ci setup first, as a clean CI agent does")
	cmd.Flags().BoolVar(&noCache, "no-cache", false, "run every verify task even if a cached result exists, as a clean CI agent does")
	return cmd
}

// ErrPreflight is returned when a gate fails; the output names which.
var ErrPreflight = errors.New("preflight failed")

// runPreflight runs the steps in order with run and stops at the first that
// fails, naming its phase and the command that repeats it.
func runPreflight(steps []PreflightStep, out io.Writer, run func(argv []string) error) error {
	for i, step := range steps {
		command := "smith " + strings.Join(step.Argv, " ")
		fmt.Fprintf(out, "\n▶ Preflight %d/%d: %s (%s)\n", i+1, len(steps), step.Phase, command)
		if err := run(step.Argv); err != nil {
			fmt.Fprintf(out, "\n× Preflight stopped: %s failed. Fix it, then repeat it with %s or run smith preflight again.\n", step.Phase, command)
			return fmt.Errorf("%w: %s", ErrPreflight, step.Phase)
		}
	}
	names := make([]string, len(steps))
	for i, step := range steps {
		names[i] = step.Phase
	}
	fmt.Fprintf(out, "\n✓ Preflight passed: %s. CI runs the same gates.\n", strings.Join(names, ", "))
	return nil
}
