package terminal

import tea "github.com/charmbracelet/bubbletea"

// keyBytes holds the bytes an xterm sends for keys that are not text.
var keyBytes = map[tea.KeyType]string{
	tea.KeyEnter: "\r", tea.KeyTab: "\t", tea.KeyShiftTab: "\x1b[Z", tea.KeyBackspace: "\x7f",
	tea.KeyEsc: "\x1b", tea.KeySpace: " ", tea.KeyDelete: "\x1b[3~", tea.KeyInsert: "\x1b[2~",
	tea.KeyUp: "\x1b[A", tea.KeyDown: "\x1b[B", tea.KeyRight: "\x1b[C", tea.KeyLeft: "\x1b[D",
	tea.KeyHome: "\x1b[H", tea.KeyEnd: "\x1b[F", tea.KeyPgUp: "\x1b[5~", tea.KeyPgDown: "\x1b[6~",
	tea.KeyCtrlUp: "\x1b[1;5A", tea.KeyCtrlDown: "\x1b[1;5B", tea.KeyCtrlRight: "\x1b[1;5C", tea.KeyCtrlLeft: "\x1b[1;5D",
	tea.KeyShiftUp: "\x1b[1;2A", tea.KeyShiftDown: "\x1b[1;2B", tea.KeyShiftRight: "\x1b[1;2C", tea.KeyShiftLeft: "\x1b[1;2D",
	tea.KeyF1: "\x1bOP", tea.KeyF2: "\x1bOQ", tea.KeyF3: "\x1bOR", tea.KeyF4: "\x1bOS",
	tea.KeyF5: "\x1b[15~", tea.KeyF6: "\x1b[17~", tea.KeyF7: "\x1b[18~", tea.KeyF8: "\x1b[19~",
	tea.KeyF9: "\x1b[20~", tea.KeyF10: "\x1b[21~", tea.KeyF11: "\x1b[23~", tea.KeyF12: "\x1b[24~",
}

// KeyInput is the bytes a terminal sends to a program for a key.
//
// Parameters: k is the key smith read.
// Returns: the bytes, or nil for a key a terminal does not send.
func KeyInput(k tea.KeyMsg) []byte {
	var out string
	switch {
	case k.Type == tea.KeyRunes:
		out = string(k.Runes)
	case k.Type >= tea.KeyCtrlAt && k.Type <= tea.KeyCtrlUnderscore:
		// The control characters are their own bytes: Ctrl+C is 0x03.
		out = string(rune(k.Type))
	default:
		out = keyBytes[k.Type]
	}
	if out == "" {
		return nil
	}
	if k.Alt {
		out = "\x1b" + out
	}
	return []byte(out)
}

// IsRelease reports whether a key gives the keys back to smith: Ctrl+].
//
// Parameters: k is the key smith read.
// Returns: true for Ctrl+].
func IsRelease(k tea.KeyMsg) bool { return k.Type == tea.KeyCtrlCloseBracket }
