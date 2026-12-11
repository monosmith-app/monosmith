package tui

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/commands"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/guide"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/settingsview"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/theme"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/toast"
	"github.com/monosmith-app/monosmith/libs/words/words"
)

// The Settings tab (package settingsview) changes plugins, the style and the
// settings of smith.toml in this process, with the functions the matching
// smith commands call, so nothing leaves the interface. These are the few
// places the shell hands it keys, clicks and messages, and takes its results.

// undoOfferTicks is how long the status line keeps the offer to undo a plugin switch.
const undoOfferTicks = 120

// settingsForms are the guided forms the tab's last section opens; the
// action each presents places it in its own section too.
func settingsForms(actions []guide.Action) []settingsview.Form {
	forms := make([]settingsview.Form, 0, len(actions))
	for _, a := range actions {
		forms = append(forms, settingsview.Form{Title: a.Title, Hint: a.Hint, Presents: a.Presents})
	}
	return forms
}

// settingsKey gives the open Settings tab a key.
func (s *Shell) settingsKey(msg tea.KeyMsg) tea.Cmd {
	if undo := s.pluginUndo; undo != nil {
		// The offer lasts for one key: u takes it, any other key lets it go.
		s.pluginUndo = nil
		if msg.String() == "u" && !s.settings.Modal() {
			var res settingsview.Result
			s.settings, res = s.settings.Revert(*undo)
			return s.settingsResult(res)
		}
	}
	if why := s.settingsRefusal(msg.String()); why != "" {
		s.say(why)
		return nil
	}
	var res settingsview.Result
	s.settings, res = s.settings.Key(msg)
	return s.settingsResult(res)
}

// settingsRefusal is why a key of the tab does nothing on the row now, in the
// words every refused key uses; "" when the key works or is not one of those.
func (s Shell) settingsRefusal(key string) string {
	if s.settings.Modal() {
		return ""
	}
	reasons := s.settings.Reasons()
	for _, id := range []string{"settings.change", "settings.trust", "settings.forget", "settings.unset"} {
		if c, ok := commands.ByID(id); ok && slices.Contains(c.Keys, key) && reasons[id] != "" {
			return words.Say("tui.settings.is_unavailable", "title", c.Title, "reasons", reasons[id])
		}
	}
	return ""
}

// settingsClick gives the tab a click at (x, y) of its frame: the list of
// sections on a wide screen, the sections or the open section on a narrow one.
func (s *Shell) settingsClick(w, h, x, y int, double bool) tea.Cmd {
	if s.lay().HasDetail() {
		s.settings = s.settings.SectionsClick(w, h, y, double)
		return nil
	}
	var res settingsview.Result
	s.settings, res = s.settings.NarrowClick(w, h, x, y, double)
	return s.settingsResult(res)
}

// settingsFieldsClick gives the open section, in the frame beside the list of
// sections, a click at (x, y) of its body.
func (s *Shell) settingsFieldsClick(w, h, x, y int, double bool) tea.Cmd {
	var res settingsview.Result
	s.settings, res = s.settings.FieldsClick(w, h, x, y, double)
	return s.settingsResult(res)
}

// settingsFields is the open section drawn in the frame beside the list of
// sections, w by h cells.
func (s Shell) settingsFields(w, h int) content {
	r := s.detailInner()
	return content{lines: s.settings.Pulse(s.tick, s.settingsWaited()).FieldsPane(s.th, w, h, s.mouseX-r.X, s.mouseY-r.Y), hits: map[int]hit{}}
}

// settingsMsg takes what the tab's background work reports.
func (s *Shell) settingsMsg(msg settingsview.Msg) tea.Cmd {
	var res settingsview.Result
	s.settings, res = s.settings.Handle(msg)
	return s.settingsResult(res)
}

// settingsResult does what the tab asked of the shell: a toast, another
// theme, a guided form, background work.
func (s *Shell) settingsResult(res settingsview.Result) tea.Cmd {
	if res.Toggled != nil && res.Note != "" && !res.Failed {
		// The status line says what changed and offers to undo it; a warning that
		// is longer than the line (the projects that stop building) is a toast.
		s.pluginUndo = res.Toggled
		short := words.Say("settingsview.plugin.off", "name", res.Toggled.Name)
		if res.Toggled.Enabled {
			short = words.Say("settingsview.plugin.on", "name", res.Toggled.Name)
		}
		s.say(words.Say("tui.settings.undo_offer", "note", short, "shortcut", "u"))
		s.hintTicks = undoOfferTicks
		if res.Note == short {
			res.Note = ""
		}
	}
	if res.Note != "" {
		level := toast.Success
		if res.Failed {
			level = toast.Error
		}
		s.notify(res.Note, level)
	}
	if res.Theme != nil {
		s.th = theme.New(*res.Theme)
	}
	if res.Checked != nil {
		s.upd = *res.Checked
	}
	if res.MutedChanged {
		s.upd.Muted = res.Muted
	}
	if res.Update {
		return s.openUpdate()
	}
	if res.Run != nil {
		return s.execute(res.Run, false)
	}
	if res.CacheSetup {
		return s.openCacheSetup()
	}
	if res.Search {
		return s.openPluginSearch(res.Term)
	}
	if res.Form != "" {
		return s.perform(commands.Command{Kind: commands.Guided, Guide: res.Form})
	}
	if res.ProjectChanged {
		// A project's stack may be another now: the list, its stacks and the
		// parts the stack setting offers are read again.
		return tea.Batch(res.Cmd, s.loadProjects())
	}
	return res.Cmd
}

// settingsSectionFor is the section of the Settings tab that shows what a
// read-only command line prints: smith plugin, smith recipe, smith config list.
func settingsSectionFor(argv []string) (settingsview.Section, bool) {
	if len(argv) == 0 {
		return 0, false
	}
	rest := argv[1:]
	switch argv[0] {
	case "plugin":
		if len(rest) == 0 || (rest[0] == "list" && len(rest) == 1) {
			return settingsview.Plugins, true
		}
	case "architecture":
		if len(rest) == 0 {
			return settingsview.Architecture, true
		}
	case "recipe":
		if len(rest) == 0 {
			return settingsview.Recipes, true
		}
	case "config":
		if len(rest) == 0 || (rest[0] == "list" && len(rest) == 1) {
			return settingsview.Workspace, true
		}
	}
	return 0, false
}

// showSettings opens the Settings tab on a section.
func (s *Shell) showSettings(section settingsview.Section) tea.Cmd {
	cmd := s.gotoTab(commands.TabSettings)
	s.settings = s.settings.Show(section)
	return cmd
}
