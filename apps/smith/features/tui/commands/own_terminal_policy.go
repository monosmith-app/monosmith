package commands

import "github.com/monosmith-app/monosmith/libs/plugin-node-toolchains/tauri"

// NeedsOwnTerminal reports whether a command line runs an app's start task or
// a Tauri app's tauri-dev task:
// the app may draw on the screen and read keys (a TUI, a REPL, a dev server
// with key shortcuts), so it needs a terminal of its own, which the shell's
// run panel cannot give it.
//
// Parameters: argv is the command line without the program name.
// Returns: true for `run start` or `run tauri-dev` with any projects and flags.
func NeedsOwnTerminal(argv []string) bool {
	req, ok := ParseRun(argv)
	if !ok || argv[0] != "run" || len(req.Tasks) != 1 {
		return false
	}
	return req.Tasks[0] == "start" || req.Tasks[0] == tauri.DevTask
}
