package selfupdate

import (
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/features/updatenotice"
)

func TestDescribeNamesEachBlockingProcess(t *testing.T) {
	got := describe([]updatenotice.Blocker{{PID: 12, Command: "smith.exe mcp"}, {PID: 40, Command: "smith.exe serve"}})
	if got != "smith.exe mcp (PID 12), smith.exe serve (PID 40)" {
		t.Errorf("describe = %q", got)
	}
}

func TestCommandHasTheCheckFlagNoYesFlagAndTakesNoArgument(t *testing.T) {
	cmd := Command("1.0.0")
	if cmd.Flags().Lookup("check") == nil {
		t.Error("no --check flag")
	}
	if cmd.Flags().Lookup("yes") != nil {
		t.Error("smith update does not ask, so it has no --yes flag")
	}
	if err := cmd.Args(cmd, []string{"x"}); err == nil {
		t.Error("an argument was accepted")
	}
}
