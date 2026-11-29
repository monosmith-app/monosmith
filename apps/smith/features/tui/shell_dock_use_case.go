package tui

import (
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/commands"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/dialog"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/layout"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/terminal"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/toast"
	"github.com/monosmith-app/monosmith/libs/words/words"
)

// dockArgv marks the question before the first start in the dock.
const dockArgv = "dock-start" // words:literal

// dockFrame is the shortest time between two redraws of the dock, so a noisy
// program does not slow the interface: about 30 frames each second.
const dockFrame = 33 * time.Millisecond

// dockMsg says the screen of a program in the dock changed or it ended.
type dockMsg struct{ screen terminal.Screen }

// isDockDialog is true for the question opened by askDock.
func isDockDialog(c dialog.Confirm) bool {
	return !c.Info && len(c.Argv) > 1 && c.Argv[0] == dockArgv
}

// startInDock runs a command that needs a terminal of its own (start,
// tauri-dev) in the terminal dock. A task whose program still runs shows that
// tab and starts no second copy. Until the person ticks "always", a question comes first.
func (s *Shell) startInDock(argv []string) tea.Cmd {
	if s.openTerminal == nil {
		s.say(words.Say("tui.run.needs_own_terminal", "commandLine", commands.Line(argv)))
		return nil
	}
	name := dockName(argv)
	if i := s.dock.Find(name); i >= 0 && s.dock.Tabs[i].Running() {
		s.dock.Show(i)
		return nil
	}
	if !s.dockAlways {
		s.askDock(argv, name)
		return nil
	}
	return s.openDock(argv)
}

// dockName is the name of the tab of a command line: its first project and
// its task (api:start), or the line itself when it names no project.
func dockName(argv []string) string {
	if req, ok := commands.ParseRun(argv); ok && len(req.Projects) > 0 && len(req.Tasks) > 0 {
		return req.Projects[0] + ":" + req.Tasks[0]
	}
	return commands.Line(argv)
}

// askDock asks before the first start in the dock: run it there (and maybe
// always), or cancel and run it in another terminal.
func (s *Shell) askDock(argv []string, name string) {
	line := commands.Line(argv)
	c := dialog.NewConfirm(
		words.Say("terminal.ask.title", "task", name),
		words.Say("terminal.ask.why", "commandLine", line),
		append([]string{dockArgv}, argv...),
	).WithRunLabel(words.Say("terminal.ask.run")).
		WithLine(line).
		WithBox(words.Say("terminal.ask.always"), "a").
		Within(s.dialogMargins()).Place(s.w, s.h)
	s.confirm = &c
}

// afterDock acts on the answer to askDock.
func (s *Shell) afterDock(c dialog.Confirm, out dialog.Outcome) tea.Cmd {
	if !out.Confirmed {
		return nil
	}
	if c.BoxTicked() {
		s.dockAlways = true
		if s.saveDockAlways != nil {
			s.saveDockAlways()
		}
	}
	return s.openDock(c.Argv[1:])
}

// openDock starts the command in a pseudo-terminal of the dock's size and
// gives it the keys.
func (s *Shell) openDock(argv []string) tea.Cmd {
	l := s.lay()
	if !s.dock.Visible() {
		l = l.WithDock(0)
	}
	w, h := terminal.Inner(l.Dock.W, l.Dock.H)
	if l.Dock.W == 0 {
		w, h = terminal.Inner(s.w, s.h/3)
	}
	scr, err := s.openTerminal(terminal.Spec{Argv: argv, Width: w, Height: h})
	if err != nil {
		s.notify(words.Say("terminal.cannot_start", "commandLine", commands.Line(argv), "err", err.Error()), toast.Error)
		return nil
	}
	s.dock.Open(terminal.Tab{Name: dockName(argv), Line: commands.Line(argv), Screen: scr})
	s.say(words.Say("terminal.shown"))
	return watchDock(scr)
}

// watchDock waits, off the Update loop, until the program drew or ended. It
// waits a frame first, so a burst of output is one redraw.
func watchDock(scr terminal.Screen) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-scr.Changed():
		case <-scr.Done():
		}
		time.Sleep(dockFrame)
		return dockMsg{screen: scr}
	}
}

// dockChanged redraws after a program drew, and watches it again while it
// runs. The end of a program is told once.
func (s *Shell) dockChanged(msg dockMsg) tea.Cmd {
	i := -1
	for j, t := range s.dock.Tabs {
		if t.Screen == msg.screen {
			i = j
		}
	}
	if i < 0 {
		return nil
	}
	if code, ended := msg.screen.Exit(); ended {
		if s.dockEnded == nil {
			s.dockEnded = map[terminal.Screen]bool{}
		}
		if !s.dockEnded[msg.screen] {
			s.dockEnded[msg.screen] = true
			kind := toast.Info
			if code != 0 {
				kind = toast.Error
			}
			s.notify(words.Say("terminal.ended", "project", s.dock.Tabs[i].Name, "code", strconv.Itoa(code)), kind)
		}
		return nil
	}
	return watchDock(msg.screen)
}

// dockKey sends a key to the program in the dock while the dock has the keys.
// Ctrl+] gives the keys back; on an ended program Enter or Esc closes its tab.
// ok is false when the dock does not have the keys.
func (s *Shell) dockKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if !s.dock.Focus || !s.dock.Visible() {
		return nil, false
	}
	if terminal.IsRelease(msg) {
		s.dock.Focus = false
		return nil, true
	}
	t, _ := s.dock.Current()
	if !t.Running() {
		if name := msg.String(); name == "enter" || name == "esc" {
			s.dock.Close(s.dock.Active)
		}
		return nil, true
	}
	if msg.Paste {
		t.Screen.Paste(string(msg.Runes))
		return nil, true
	}
	if b := terminal.KeyInput(msg); b != nil {
		_ = t.Screen.Write(b)
	}
	return nil, true
}

// toggleDock shows the dock with the keys, or hides it when it is shown and
// smith has the keys. ok is false when the dock has no tab.
func (s *Shell) toggleDock() bool {
	if len(s.dock.Tabs) == 0 {
		return false
	}
	if s.dock.Shown {
		s.dock.Shown, s.dock.Focus = false, false
	} else {
		s.dock.Show(s.dock.Active)
	}
	return true
}

// dockMouse gives the dock the keys on a press inside it; a press on a tab's
// name in the top border opens that tab. ok is false outside the dock.
func (s *Shell) dockMouse(e tea.MouseEvent) bool {
	if !s.dock.Visible() || e.Action != tea.MouseActionPress || e.Button != tea.MouseButtonLeft {
		return false
	}
	d := s.lay().Dock
	if !d.Contains(e.X, e.Y) {
		if s.dock.Focus {
			// A press elsewhere gives the keys back to smith.
			s.dock.Focus = false
		}
		return false
	}
	if e.Y == d.Y {
		if i := terminal.TabAt(s.th, s.dock, e.X-d.X); i >= 0 {
			s.dock.Show(i)
			return true
		}
	}
	s.dock.Focus = true
	return true
}

// quitWithDock holds the first quit while programs run in the dock and says
// so; the second stops them and quits. ok is true when the quit was held.
func (s *Shell) quitWithDock() bool {
	n := s.dock.Live()
	if n == 0 || s.dockQuitAsked {
		return false
	}
	s.dockQuitAsked = true
	s.say(words.Say("terminal.quit_live", "count", strconv.Itoa(n)))
	return true
}

// dockLayout takes the dock from the layout while it is shown.
func (s Shell) dockLayout(l layout.Layout) layout.Layout {
	if !s.dock.Visible() {
		return l
	}
	return l.WithDock(0)
}

// dockRows draws the dock beside the rail, for the rows under the content.
func (s Shell) dockRows(l layout.Layout, railLines []string) []string {
	if l.Dock.H == 0 {
		return nil
	}
	lines := terminal.Render(s.th, s.dock, l.Dock.W, l.Dock.H)
	rows := make([]string, len(lines))
	for i, line := range lines {
		rail := ""
		if y := l.Main.H + i; y < len(railLines) {
			rail = railLines[y]
		}
		rows[i] = rail + line
	}
	return rows
}

// dockHint is the footer while the dock has the keys.
func (s Shell) dockHint() (string, bool) {
	if !s.dock.Focus || !s.dock.Visible() {
		return "", false
	}
	t, _ := s.dock.Current()
	if !t.Running() {
		return words.Say("terminal.hint.ended", "project", t.Name), true
	}
	return words.Say("terminal.hint.focused", "project", t.Name), true
}
