# ADR 0112: The TUI runs start tasks in an embedded terminal

- Status: accepted
- Date: 2026-11-28

## Context

A `start` task (a dev server, a TUI, a REPL) draws on the screen and reads keys. The run panel of
the TUI captures output through pipes, so it cannot give the app a terminal. Today
`commands.NeedsOwnTerminal` stops such a run, and the TUI tells the person to run
`smith run start -p <project>` in another terminal. The person must leave smith to start the app.

The host terminal cannot help in every case. Windows Terminal (`wt sp`), tmux, WezTerm and kitty
can split a pane from a command, but each one needs its own code. Warp has no such command. A pane
of the host terminal is also outside smith, so smith cannot show its state or stop it.

## Decision

1. **A pseudo-terminal inside smith.** The TUI starts the same command line
   (`smith run start -p desktop`) under a pseudo-terminal: ConPTY on Windows, a PTY on macOS and
   Linux. The child smith sees a terminal on its standard input and output, so its `Terminal` mode
   (`run_handler.go`) works with no change. The dependencies that `start` needs build first and
   print into the same terminal.
2. **The libraries.** `github.com/charmbracelet/x/xpty` opens the pseudo-terminal on every system.
   `github.com/charmbracelet/x/vt` keeps the screen of that terminal (cells, colours, cursor,
   alternate screen, scrollback). Both come from the authors of Bubble Tea and Lip Gloss, which smith
   uses now. Phase 1 is a spike that proves them on Windows before any other work.
3. **A terminal session is not a run.** A dev server runs for hours. A session therefore does not
   block other runs (`Shell.running`), and the person can build or test while the app runs. smith
   keeps a list of sessions, one for each project. Pressing `s` again on a project with a live
   session shows that session, and starts no second copy.
4. **Where it shows: a terminal dock.** The dock is a pane under the project page and the detail
   pane, with the full width of the content area. A splitter Row spot sets its height, and
   `splits_repository.go` keeps that height, as for the other splits. The dock title holds one tab
   for each session, with its state: `desktop ● running`, `api × exited 1`. A key shows and hides the
   dock. The rail gets a mark when a session is live while the dock is hidden.
5. **Keys and focus.** The dock takes the keys when the person clicks in it or presses Enter on it.
   Then every key goes to the app, Ctrl+C included. One reserved key, `Ctrl+]`, gives the keys back
   to smith, and the footer shows it while the dock has focus. Paste goes to the app as a bracketed
   paste. The mouse wheel scrolls the scrollback when the app is not on its alternate screen.
6. **Size.** smith sets the size of the pseudo-terminal to the inner size of the dock. It changes
   that size when the window or the splitter changes.
7. **Drawing.** smith draws the cells of the `vt` screen into the dock, with the colour profile of
   the host terminal. smith draws at most 30 frames each second, so a noisy server does not slow the
   TUI.
8. **End of a session.** When the app exits, its tab keeps the last screen and the exit code until
   the person closes it. Before smith quits with live sessions, a dialog names them and gives two
   choices: stop them and quit, or stay. smith stops the whole process tree, as it does for a run now.
9. **Ask, never impose.** The first `start` shows a choice: "Run in a pane inside smith" or "Run in
   this terminal (smith leaves the screen)". smith keeps the answer in the user preferences, and
   Settings can change it. With the screen reader mode on, the second choice is first, because a
   screen reader cannot follow a terminal drawn inside another one.

## As built (owner decisions of 2026-11-28)

The owner approved the layout mock-up: the dock under the content, `` ` `` to show and hide it, one
tab for each project, `Ctrl+]` to give the keys back. The first version differs from the plan above
in four points:

1. **The question** offers `Run in the dock` or Cancel (with the line to run in another terminal),
   and a box `Always run start in the dock` (`A`). Today smith never ran `start` in its own screen,
   so "Run in this terminal" was not kept as a choice. The answer is `startInDock` in `tui.json`.
   A row in Settings to change it back is a follow-up.
2. **Quitting** with live apps asks with the footer line (press `q` again), not with a dialog.
3. **The height** of the dock is two fifths of the content; a splitter to change it is a follow-up.
4. **The scrollback** is kept by the emulator (5000 lines), but the wheel does not scroll it yet.

The code is the slice `features/tui/terminal` (`pseudo_terminal_client.go`, `dock_model.go`,
`dock_mapper.go`, `key_input_mapper.go`) and `shell_dock_use_case.go` in the shell; the layout gets
`Layout.Dock` and `WithDock`.

## Consequences

- The person starts, watches and stops an app without leaving smith, in every terminal.
- smith gets two new dependencies and code for each system. ConPTY needs Windows 10 1809 or later.
- A terminal inside a terminal has limits. An app that asks for the graphics protocols of a host
  terminal (Kitty images, Sixel) does not get them. The pane shows text, colours and the cursor.
- Later, the same dock can hold other tasks that need a terminal, such as `test --watch`. This ADR
  covers only `start`.

## Rejected

- **Splitting the host terminal.** It needs code for each terminal, Warp cannot do it, and smith
  cannot see or stop the app in it.
- **Pipes with a fake terminal flag** (`FORCE_COLOR`, `CI=false`). Colours work, but keys, the
  cursor and full-screen apps do not.
