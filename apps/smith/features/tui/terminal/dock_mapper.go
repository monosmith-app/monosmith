package terminal

import (
	"strconv"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/pane"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/theme"
	"github.com/monosmith-app/monosmith/libs/words/words"
)

// Render draws the dock in a frame of w cells and h rows: the title holds
// "Terminal" and one tab for each program with its state, the open tab
// in bold; inside is the screen of the open program, one cell of padding
// at each side. A dock with the keys has the accent border and title. Render sets the size of the open program to the inside of the
// frame.
//
// Parameters: th styles the text; d is the dock; w and h are its size.
// Returns: exactly h lines of w cells.
func Render(th theme.Theme, d Dock, w, h int) []string {
	inW, inH := Inner(w, h)
	var body []string
	if t, ok := d.Current(); ok && inW > 0 && inH > 0 {
		t.Screen.Resize(inW, inH)
		for _, l := range t.Screen.Lines() {
			body = append(body, " "+pane.Fit(l, inW)+" ")
		}
	}
	return pane.Frame(th, title(th, d), body, w, h, d.Focus)
}

// Inner is the size of the screen inside a dock of w cells and h rows.
//
// Parameters: w and h are the size of the dock.
// Returns: the width and height of the program's screen.
func Inner(w, h int) (int, int) { return max(w-4, 0), max(h-2, 0) }

// title is "Terminal ─" and the tabs.
func title(th theme.Theme, d Dock) string {
	var parts []string
	for i, t := range d.Tabs {
		name := t.Project
		if i == d.Active {
			name = th.Bold(name)
		}
		parts = append(parts, name+" "+state(th, t))
	}
	return words.Say("terminal.dock.title") + " ─ " + strings.Join(parts, "  ")
}

// state is "● running" or "× exited 1" / "✓ exited 0", in the colour of the state.
func state(th theme.Theme, t Tab) string {
	code, ended := t.Screen.Exit()
	switch {
	case !ended:
		return th.Success("● " + words.Say("terminal.dock.running"))
	case code == 0:
		return th.Muted(th.Icons.Passed + " " + words.Say("terminal.dock.exited", "code", strconv.Itoa(code)))
	}
	return th.Failure(th.Icons.Failed + " " + words.Say("terminal.dock.exited", "code", strconv.Itoa(code)))
}

// TabAt is the tab whose name is drawn at column x of the dock's top border.
//
// Parameters: th styles the text as Render does; d is the dock; x counts from
// the dock's left edge.
// Returns: the index of the tab, or -1.
func TabAt(th theme.Theme, d Dock, x int) int {
	// The title starts after "╭─ ", as pane.Frame draws it.
	at := 3 + pane.Width(words.Say("terminal.dock.title")+" ─ ")
	for i, t := range d.Tabs {
		w := pane.Width(t.Project + " " + state(th, t))
		if x >= at && x < at+w {
			return i
		}
		at += w + 2
	}
	return -1
}
