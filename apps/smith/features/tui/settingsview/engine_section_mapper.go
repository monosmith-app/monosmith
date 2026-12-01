package settingsview

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/choicerow"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/pane"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/theme"
	"github.com/monosmith-app/monosmith/libs/words/words"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
)

// engineOther is the row that lets the person type a program.
const engineOther = "other" // words:literal

// engineKeys are the rows of the container engine group: find it, the known
// engines, then a typed program.
func engineKeys() []string {
	return append(append([]string{containerengine.Auto}, containerengine.Known...), engineOther)
}

// engineChosen is true for the row of the engine saved now.
func (m Model) engineChosen(key string) bool {
	switch key {
	case containerengine.Auto:
		return m.savedEngine == ""
	case engineOther:
		return m.savedEngine != "" && !slices.Contains(containerengine.Known, m.savedEngine)
	}
	return m.savedEngine == key
}

// engineRow draws one row: the mark, the engine and whether it is on PATH.
func (m Model) engineRow(th theme.Theme, key string) string {
	label, hint := key, ""
	switch key {
	case containerengine.Auto:
		label, hint = words.Say("settingsview.engine.auto"), words.Say("settingsview.engine.auto.hint")
	case engineOther:
		label, hint = words.Say("settingsview.engine.other"), words.Say("settingsview.engine.other.hint")
		if m.engineChosen(key) {
			hint = m.savedEngine
		}
	default:
		hint = words.Say("settingsview.engine.missing")
		if m.b.Engine.Found != nil {
			if p := m.b.Engine.Found(key); p != "" {
				hint = words.Say("settingsview.engine.found", "path", p)
			}
		}
	}
	return "   " + choicerow.Radio(th, m.engineChosen(key)) + " " + pane.Cell(label, 10) + th.Muted(hint)
}

// engineLines are the box of the container engine group: what smith runs now
// and where the choice is kept.
func (m Model) engineLines(th theme.Theme) []string {
	now := words.Say("settingsview.engine.now.unknown")
	if m.b.Engine.Now != nil {
		now = m.b.Engine.Now()
	}
	return []string{
		th.Bold(words.Say("settingsview.engine.title")),
		words.Say("settingsview.engine.about"),
		th.Muted(now),
		th.Muted(words.Say("settingsview.engine.file", "file", m.b.Engine.Path)),
	}
}

// chooseEngine saves a row's engine, or opens the field for a typed one.
func (m Model) chooseEngine(key string) (Model, Result) {
	if key == engineOther {
		value := ""
		if m.engineChosen(engineOther) {
			value = m.savedEngine
		}
		m.ed = &editor{kind: editEngine, title: words.Say("settingsview.engine.title"), about: words.Say("settingsview.engine.type"), input: newInput(value, words.Say("settingsview.engine.placeholder"))}
		return m, Result{}
	}
	if key == containerengine.Auto {
		key = ""
	}
	m = m.begin(words.Say("settingsview.busy.engine"), false)
	return m, Result{Cmd: m.saveEngine(key)}
}

// saveEngine keeps the engine for this machine, "" to find it again.
func (m Model) saveEngine(engine string) tea.Cmd {
	save := m.b.Engine.Save
	return func() tea.Msg {
		if save == nil {
			return EngineSaved{Err: errUnavailable()}
		}
		return EngineSaved{Engine: engine, Err: save(engine)}
	}
}

// engineSaved takes the answer of saveEngine.
func (m Model) engineSaved(msg EngineSaved) (Model, Result) {
	m.busy = ""
	if msg.Err != nil {
		m.note, m.failed = words.Say("settingsview.engine.failed", "reason", msg.Err.Error()), true
		return m, Result{Note: m.note, Failed: true}
	}
	m.savedEngine, m.note, m.failed = msg.Engine, "", false
	shown := msg.Engine
	if shown == "" {
		shown = words.Say("settingsview.engine.auto")
	}
	return m, Result{Note: words.Say("settingsview.engine.saved", "engine", shown)}
}
