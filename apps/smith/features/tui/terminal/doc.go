// Package terminal runs a program in a pseudo-terminal (ConPTY on Windows, a
// PTY on macOS and Linux) and draws its screen in the terminal dock, the pane
// under the content of the shell. The program sees a real terminal, so a dev
// server, a TUI or a REPL works as it does in a terminal of its own. See ADR
// 0112.
package terminal
