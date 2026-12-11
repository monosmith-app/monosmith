package settingsview

import (
	"cmp"
	"fmt"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/commands"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/pathfinder"
	"github.com/monosmith-app/monosmith/libs/words/words"
)

type editorKind int

const (
	// editText is one line of text: a string, a number, a list written with commas.
	editText editorKind = iota
	// editMulti picks any of a fixed set of values.
	editMulti
	// editChoose picks one of a fixed set of values for a setting.
	editChoose
	// editReview is the review of an external plugin, with the keys that decide.
	editReview
	// editInstall asks what plugin to install.
	editInstall
	// editSearch asks what to look for in the plugin marketplace.
	editSearch
	// editRecipeName asks the name of the recipe written from the workspace.
	editRecipeName
	// editEngine asks the container engine program the person types.
	editEngine
)

// editor is what fills the right pane while a value is being changed.
type editor struct {
	kind  editorKind
	title string
	// about is what the thing does, shown above the field.
	about   string
	setting Setting
	input   textinput.Model
	// finder, when set, lists the folders and files under the field: the value
	// is a path (a setting such as cache.dir, or the source of a plugin).
	finder *pathfinder.Model
	// choices, marked and at are the picker's values, which are ticked and the cursor.
	choices []string
	marked  []bool
	at      int
	// current is the index of the value the setting has now in a picker of one
	// value (editChoose), -1 when it has none of the choices.
	current int
	// text and top are the review and the first line shown of it.
	text    string
	top     int
	plugin  string
	trusted bool
	// recipe is what the workspace's recipe fixes, for editRecipeName.
	recipe WorkspaceRecipe
	// stackOf is the project whose stack a picker of choices (editMulti)
	// builds; empty for any other picker.
	stackOf string
	// err is why the last save was refused.
	err string
}

func newInput(value, placeholder string) textinput.Model {
	in := textinput.New()
	in.CharLimit = 200
	in.Placeholder = placeholder
	in.SetValue(value)
	in.CursorEnd()
	in.Focus()
	return in
}

// newTextEditor edits a string, number or list setting as one line; a list is
// written with commas.
func newTextEditor(st Setting) *editor {
	value := ""
	if st.Set {
		value = strings.Join(st.Current, ", ")
		if st.Type != "array" && len(st.Current) > 0 {
			value = st.Current[0]
		}
	}
	placeholder := st.Default
	if placeholder == "" {
		placeholder = words.Say("settingsview.editor.placeholder", "type", st.Type)
	}
	e := &editor{kind: editText, title: st.Path, about: st.Explanation, setting: st, input: newInput(value, placeholder)}
	if takesPath(st) {
		e.withFinder()
	}
	return e
}

// withFinder puts the list of folders and files under the field.
func (e *editor) withFinder() {
	f := pathfinder.New("", nil).Sync(e.input.Value())
	e.finder = &f
}

// takesPath reports whether a setting holds a path, by the name of its key:
// cache.dir, workspace.recipe.
func takesPath(st Setting) bool {
	if st.Type != "string" {
		return false
	}
	key := st.Path[strings.LastIndex(st.Path, ".")+1:]
	if key == "recipe" {
		return true
	}
	for _, suffix := range []string{"dir", "file", "path", "folder"} {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

// newPicker edits a list of fixed choices: Space ticks, Enter saves. When the
// setting is not set, what its default says is ticked.
func newPicker(st Setting) *editor {
	e := &editor{kind: editMulti, title: st.Path, about: st.Explanation, setting: st, choices: st.values(), marked: make([]bool, len(st.Choices))}
	for i, o := range st.Choices {
		if st.Set {
			e.marked[i] = slices.Contains(st.Current, o.Value)
		} else {
			e.marked[i] = o.Default
		}
	}
	return e
}

// stackPartsValue is the value of the stack option that opens the picker of
// the stack's parts. No stack can have the name: it holds a NUL.
const stackPartsValue = "\x00parts"

// projectOffers are the choices of the open project's language, by axis and
// then by name.
func (m Model) projectOffers() []ChoiceOffer {
	if m.project == nil {
		return nil
	}
	var out []ChoiceOffer
	for _, o := range m.project.Offers {
		if o.Language == m.project.Language {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b ChoiceOffer) int {
		return cmp.Or(cmp.Compare(a.Axis, b.Axis), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// withStackParts adds to the stack setting of a project the option that opens
// the picker of the stack's parts, when the project's language has choices.
func (m Model) withStackParts(st Setting) Setting {
	if st.Name != "stack" || len(m.projectOffers()) == 0 {
		return st
	}
	st.Choices = append(slices.Clone(st.Choices), Option{
		Value: stackPartsValue, Label: words.Say("settingsview.stack.parts"), Description: words.Say("settingsview.stack.parts.about"),
	})
	return st
}

// newStackParts is the picker of the parts of a project's stack: every choice
// of its language, one row each with its axis and what it gives, the choices
// of the stack it records now ticked. Enter gives the project the stack the
// ticked choices make.
func (m Model) newStackParts(st Setting) *editor {
	now := map[string]bool{}
	for _, s := range m.project.Stacks {
		if s.Name == m.project.Stack {
			for _, c := range s.Choices {
				now[c] = true
			}
		}
	}
	parts := Setting{Path: st.Path, Name: st.Name, Type: "array", Explanation: words.Say("settingsview.stack.parts.explain"), Set: true}
	for _, o := range m.projectOffers() {
		title := cmp.Or(o.Title, o.Name)
		parts.Choices = append(parts.Choices, Option{Value: o.Name, Label: o.Axis + ": " + title, Description: o.Description})
		if now[o.Name] {
			parts.Current = append(parts.Current, o.Name)
		}
	}
	e := newPicker(parts)
	e.title = words.Say("settingsview.stack.parts.title", "project", m.project.Name)
	e.stackOf = m.project.Name
	return e
}

// newChooser edits a setting that takes one of a fixed set of values: the arrows
// move, Enter saves the one under the cursor. The cursor starts on the value the
// setting has now, which is its default while it is not set.
func newChooser(st Setting) *editor {
	e := &editor{kind: editChoose, title: st.Path, about: st.Explanation, setting: st, choices: st.values(), current: -1}
	now := ""
	for _, o := range st.Choices {
		if o.Default {
			now = o.Value
		}
	}
	if st.Set && len(st.Current) > 0 {
		now = st.Current[0]
	}
	if i := slices.Index(e.choices, now); i >= 0 {
		e.current, e.at = i, i
	}
	return e
}

// newSwitch edits a switch as a presented choice: On and Off, and Not decided
// (the setting left unset) for a switch with no default. The cursor starts on
// what the switch is now; nothing is written until Enter saves the choice.
func newSwitch(st Setting) *editor {
	shown := st
	shown.Choices = []Option{
		{Value: words.Say("settingspage.switch.on"), Default: st.Default == "true"},
		{Value: words.Say("settingspage.switch.off"), Default: st.Default == "false"},
	}
	choices := []string{"true", "false"}
	if st.Default == "" {
		shown.Choices = append([]Option{{Value: words.Say("settingspage.switch.undecided"), Description: words.Say("settingspage.switch.undecided.about")}}, shown.Choices...)
		choices = append([]string{""}, choices...)
	}
	e := &editor{kind: editChoose, title: st.Path, about: st.Explanation, setting: shown, choices: choices, current: -1}
	now := ""
	if st.Set || st.Default != "" {
		now = fmt.Sprint(boolValue(st))
	}
	if i := slices.Index(choices, now); i >= 0 {
		e.current, e.at = i, i
	}
	return e
}

func newReview(name string, r TrustReview) *editor {
	return &editor{kind: editReview, title: words.Say("settingsview.editor.trust.title", "name", name), plugin: name, text: r.Text, trusted: r.Trusted}
}

func newInstall() *editor {
	e := &editor{
		kind:  editInstall,
		title: words.Say("settingsview.install.title"),
		about: words.Say("settingsview.install.about"),
		input: newInput("", words.Say("settingsview.install.placeholder")),
	}
	e.withFinder()
	return e
}

func newSearch() *editor {
	return &editor{
		kind:  editSearch,
		title: words.Say("settingsview.search.title"),
		about: words.Say("settingsview.search.about"),
		input: newInput("", words.Say("settingsview.search.placeholder")),
	}
}

// installArgv is the command line the typed text stands for, or why it is not one.
func installArgv(typed string) ([]string, string) {
	fields := strings.Fields(typed)
	if len(fields) == 0 {
		return []string{"plugin", "install", "<source>"}, words.Say("settingsview.install.missing")
	}
	argv := []string{"plugin", "install"}
	if n := len(fields); n > 1 && isSHA256(fields[n-1]) {
		argv = append(argv, strings.Join(fields[:n-1], " "), "--sha256", fields[n-1])
	} else {
		argv = append(argv, strings.Join(fields, " "))
	}
	return argv, ""
}

func isSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// values are what the editor would save.
func (e editor) values() []string {
	switch e.kind {
	case editMulti:
		var out []string
		for i, c := range e.choices {
			if e.marked[i] {
				out = append(out, c)
			}
		}
		return out
	case editChoose:
		return []string{e.choices[e.at]}
	case editText:
		if e.setting.Type == "array" {
			var out []string
			for _, part := range strings.Split(e.input.Value(), ",") {
				if part = strings.TrimSpace(part); part != "" {
					out = append(out, part)
				}
			}
			return out
		}
	}
	return []string{strings.TrimSpace(e.input.Value())}
}

// editorKey gives the open editor a key.
func (m Model) editorKey(msg tea.KeyMsg) (Model, Result) {
	e := *m.ed
	name := msg.String()
	if name == "esc" {
		m.ed = nil
		return m, Result{}
	}
	switch e.kind {
	case editRecipeName:
		if name == "enter" {
			argv, why := workspaceRecipeArgv(e.plugin, e.input.Value())
			if why != "" {
				e.err = why
				m.ed = &e
				return m, Result{}
			}
			m.ed = nil
			return m, Result{Run: argv}
		}
		e.err = ""
		e.input, _ = e.input.Update(msg)
	case editSearch:
		if name == "enter" {
			m.ed = nil
			return m, Result{Search: true, Term: strings.TrimSpace(e.input.Value())}
		}
		e.input, _ = e.input.Update(msg)
	case editEngine:
		if name == "enter" {
			typed := strings.TrimSpace(e.input.Value())
			if typed == "" {
				e.err = words.Say("settingsview.engine.empty")
				m.ed = &e
				return m, Result{}
			}
			m.ed = nil
			m = m.begin(words.Say("settingsview.busy.engine"), false)
			return m, Result{Cmd: m.saveEngine(typed)}
		}
		e.err = ""
		e.input, _ = e.input.Update(msg)
	case editText, editInstall:
		if e.finder != nil {
			f, out := e.finder.Handle(msg)
			e.finder = &f
			if out.Handled {
				if out.Set {
					e.input.SetValue(out.Value)
					e.input.CursorEnd()
					e.err = ""
				}
				if !out.Confirm {
					m.ed = &e
					return m, Result{}
				}
				name = "enter"
			}
		}
		if name == "enter" {
			e.err = ""
			m.ed = &e
			if e.kind == editInstall {
				argv, why := installArgv(e.input.Value())
				if why != "" {
					e.err = why
					m.ed = &e
					return m, Result{}
				}
				m.ed = nil
				return m, Result{Run: argv}
			}
			m = m.begin(words.Say("settingsview.busy.saving", "path", e.setting.Path), false)
			return m, Result{Cmd: m.setSetting(e.setting.Path, e.values())}
		}
		e.err = ""
		e.input, _ = e.input.Update(msg)
		if e.finder != nil {
			f := e.finder.Sync(e.input.Value())
			e.finder = &f
		}
	case editChoose:
		switch commands.Nav(name) {
		case commands.NavUp:
			e.at = max(e.at-1, 0)
		case commands.NavDown:
			e.at = min(e.at+1, len(e.choices)-1)
		case commands.NavHome:
			e.at = 0
		case commands.NavEnd:
			e.at = len(e.choices) - 1
		case commands.NavConfirm:
			e.err = ""
			m.ed = &e
			if e.choices[e.at] == stackPartsValue {
				m.ed = m.newStackParts(e.setting)
				return m, Result{}
			}
			if e.choices[e.at] == "" {
				// Not decided: the switch is left unset, which writes only when a value is there.
				if !e.setting.Set {
					m.ed = nil
					return m, Result{}
				}
				m = m.begin(words.Say("settingsview.busy.resetting", "path", e.setting.Path), false)
				return m, Result{Cmd: m.unsetSetting(e.setting.Path)}
			}
			m = m.begin(words.Say("settingsview.busy.saving", "path", e.setting.Path), false)
			return m, Result{Cmd: m.setSetting(e.setting.Path, e.values())}
		}
	case editMulti:
		switch commands.Nav(name) {
		case commands.NavUp:
			e.at = max(e.at-1, 0)
		case commands.NavDown:
			e.at = min(e.at+1, len(e.choices)-1)
		default:
			switch name {
			case " ":
				e.marked = slices.Clone(e.marked)
				e.marked[e.at] = !e.marked[e.at]
			case "enter":
				e.err = ""
				m.ed = &e
				if e.stackOf != "" {
					m = m.begin(words.Say("settingsview.busy.stack", "project", e.stackOf), false)
					return m, Result{Cmd: m.setStack(e.stackOf, e.values())}
				}
				m = m.begin(words.Say("settingsview.busy.saving", "path", e.setting.Path), false)
				return m, Result{Cmd: m.setSetting(e.setting.Path, e.values())}
			}
		}
	case editReview:
		switch commands.Nav(name) {
		case commands.NavUp:
			e.top = max(e.top-1, 0)
		case commands.NavDown:
			e.top++
		case commands.NavPageUp:
			e.top = max(e.top-8, 0)
		case commands.NavPageDown:
			e.top += 8
		default:
			switch name {
			case "y":
				m.ed = &e
				m = m.begin(words.Say("settingsview.busy.trusting", "name", e.plugin), false)
				return m, Result{Cmd: m.trust(e.plugin, false)}
			case "p":
				m.ed = &e
				m = m.begin(words.Say("settingsview.busy.pinning", "name", e.plugin), false)
				return m, Result{Cmd: m.trust(e.plugin, true)}
			case "f", "u":
				if e.trusted {
					m.ed = &e
					m = m.begin(words.Say("settingsview.busy.forgetting", "name", e.plugin), false)
					return m, Result{Cmd: m.untrust(e.plugin)}
				}
			}
		}
	}
	m.ed = &e
	return m, Result{}
}

// keyOf is the key message of a key name the model turns a wheel notch into.
func keyOf(name string) tea.KeyMsg {
	return tea.KeyMsg{Type: map[string]tea.KeyType{"up": tea.KeyUp, "down": tea.KeyDown}[name]}
}
