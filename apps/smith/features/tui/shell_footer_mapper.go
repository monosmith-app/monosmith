package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/footer"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/pane"
)

// footerHints are the key hints of the open view, placed in the screen's width.
//
// While a dialog is open the footer is empty: the dialog takes every key and
// click, so a hint of the view behind it would promise a key that does nothing.
// The dialog shows its own keys, on its buttons and in its key line.
func (s Shell) footerHints() []footer.Placed {
	if s.modalOpen() {
		return nil
	}
	if s.inlineFix() || s.fixedShown() {
		return s.fixFooter()
	}
	view, tail := s.page().Footer()
	return footer.Place(s.th, view, tail, s.w)
}

// footerRow draws the hints; the one under the pointer is highlighted.
func (s Shell) footerRow() string {
	if hint, ok := s.dockHint(); ok {
		return pane.Fit(" "+s.th.Muted(hint), s.w)
	}
	hover := -1
	if s.mouseY == s.lay().Footer.Y {
		hover = s.mouseX
	}
	return footer.Render(s.th, s.footerHints(), hover, s.w)
}

// namedKeys are the keys of the footer that are not one character.
var namedKeys = map[string]tea.KeyType{
	"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab, "shift+tab": tea.KeyShiftTab,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd,
	"ctrl+c": tea.KeyCtrlC, "ctrl+u": tea.KeyCtrlU, "ctrl+k": tea.KeyCtrlK, "ctrl+p": tea.KeyCtrlP, "f1": tea.KeyF1, "delete": tea.KeyDelete,
}

// pressedKey is the key message a click on a footer hint stands for.
func pressedKey(name string) tea.KeyMsg {
	if t, ok := namedKeys[name]; ok {
		return tea.KeyMsg{Type: t}
	}
	if name == " " {
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
}
