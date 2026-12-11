package settingsview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/pane"
)

var webRef = ProjectRef{Name: "web", Root: "apps/web", Language: "node", Kind: "app", Version: "1.2.0"}

// projectSample is the sample workspace whose backend also reads the
// settings of web: two read-only values from its manifest and two settings.
func projectSample() (*fake, Backend) {
	f := sample()
	b := f.backend()
	tagPrefix := Setting{Path: "projects.web.tag_prefix", Name: "tag_prefix", Type: "string", Explanation: "Replaces the release tag prefix."}
	b.LoadProject = func(p ProjectRef) ProjectView {
		f.calls = append(f.calls, "load "+p.Name)
		st := tagPrefix
		for _, c := range f.calls {
			if strings.HasPrefix(c, "set projects.web.tag_prefix ") {
				st.Value, st.Set, st.Current = `"web-v"`, true, []string{"web-v"}
			}
		}
		return ProjectView{
			Name: p.Name, Manifest: "apps/web/package.json",
			Facts: []Fact{
				{Key: "name", Value: "web", Explanation: "The project's name, as its manifest gives it.", Source: "apps/web/package.json"},
				{Key: "version", Value: "1.2.0", Explanation: "The version its manifest records.", Source: "apps/web/package.json"},
			},
			Settings: []Setting{
				{Path: "projects.web.bare_tags", Name: "bare_tags", Type: "boolean", Explanation: "Tag releases with the bare version."},
				st,
			},
		}
	}
	return f, b
}

func openedProject(t *testing.T) (*fake, Model) {
	t.Helper()
	f, b := projectSample()
	m, cmd := New(b, nil).Open()
	m, _ = settle(m, Result{Cmd: cmd})
	m, cmd = m.OpenProject(webRef)
	m, _ = settle(m, Result{Cmd: cmd})
	return f, m
}

func TestTheProjectSectionShowsTheManifestValuesReadOnlyAndTheProjectsSettings(t *testing.T) {
	_, m := openedProject(t)
	if m.Section() != Project || m.ProjectOpen() != "web" {
		t.Fatalf("section %v, project %q", m.Section(), m.ProjectOpen())
	}
	out := text(m, 110, 30)
	for _, want := range []string{"Project web", "From apps/web/package.json (read-only)", "version", "1.2.0", "[projects.web] in smith.toml", "bare_tags", "tag_prefix"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the section lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "projects.web.tag_prefix  ") {
		t.Fatalf("a row names the setting, not its whole path:\n%s", out)
	}
}

func TestEnterOnAReadOnlyValueSaysWhereToChangeItAndWritesNothing(t *testing.T) {
	f, m := openedProject(t)
	m, _ = press(m, "down", "enter") // version
	if !strings.Contains(m.note, "version comes from apps/web/package.json") {
		t.Fatalf("note %q", m.note)
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "set ") || strings.HasPrefix(c, "unset ") {
			t.Fatalf("a read-only value wrote %q", c)
		}
	}
	if m.Reasons()["settings.change"] == "" {
		t.Fatal("the footer must say a read-only value cannot be changed")
	}
}

func TestAProjectSettingIsWrittenAtItsPathAndTheSectionReadsItAgain(t *testing.T) {
	f, m := openedProject(t)
	m, _ = press(m, "end", "enter")
	for _, r := range "web-v" {
		m, _ = press(m, string(r))
	}
	m, _ = press(m, "enter")
	if got := f.calls[len(f.calls)-2]; got != "set projects.web.tag_prefix web-v" {
		t.Fatalf("calls %v", f.calls)
	}
	if f.calls[len(f.calls)-1] != "load web" {
		t.Fatalf("the section must read the project again after the change: %v", f.calls)
	}
	if out := text(m, 110, 30); !strings.Contains(out, `"web-v"`) {
		t.Fatalf("the new value is not shown:\n%s", out)
	}
	_, _ = press(m, "u")
	if got := f.calls[len(f.calls)-2]; got != "unset projects.web.tag_prefix" {
		t.Fatalf("u must clear the key: %v", f.calls)
	}
}

func TestAProjectSettingTheValidatorsRefuseShowsTheirMessageInTheEditor(t *testing.T) {
	f, m := openedProject(t)
	f.setErr = errTest("smith.toml: web and api all set bare_tags, but only one project can tag releases with the bare version")
	m, _ = press(m, "down", "down", "enter") // bare_tags: the switch is a choice
	if !m.Modal() {
		t.Fatal("Enter on a switch presents its choice")
	}
	m, _ = press(m, "down", "enter") // from Not decided to On, saved
	if out := pane.Strip(strings.Join(m.ProjectPane(plainTheme(), 100, 30, -1, -1), "\n")); !m.Modal() || !strings.Contains(out, "only one project") {
		t.Fatalf("the refusal shows in the open choice:\n%s", out)
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

func TestAPickerWithMoreValuesThanRowsScrollsToTheCursorAndTheWheelLeavesTheCursor(t *testing.T) {
	f := sample()
	st := Setting{Path: "ci.provider", Type: "string", Explanation: "The CI system."}
	for i := range 40 {
		st.Choices = append(st.Choices, Option{Value: fmt.Sprintf("value%02d", i)})
	}
	f.snap.Settings = append(f.snap.Settings, st)
	m := opened(t, f).Show(Workspace)
	m, _ = press(m, "end", "enter")
	if out := text(m, 100, 24); !strings.Contains(out, "value00") || strings.Contains(out, "value39") {
		t.Fatalf("the list starts at its first value:\n%s", out)
	}
	m, _ = press(m, "end")
	out := text(m, 100, 24)
	if !strings.Contains(out, "value39") || strings.Contains(out, "value00") || !strings.Contains(out, "Esc cancels") {
		t.Fatalf("the list follows the cursor to the last value and keeps its keys:\n%s", out)
	}
	m = m.Wheel(-1)
	if out := text(m, 100, 24); strings.Contains(out, ") value39") || !strings.Contains(out, "value22") || m.ed.at != 39 {
		t.Fatalf("the wheel scrolls the values and leaves the cursor (at %d):\n%s", m.ed.at, out)
	}
}

func TestTheStackRowOpensAPickerOfTheStacksPartsAndSavesTheTickedChoices(t *testing.T) {
	_, b := projectSample()
	inner := b.LoadProject
	b.LoadProject = func(p ProjectRef) ProjectView {
		v := inner(p)
		v.Settings = append(v.Settings, Setting{Path: "projects.web.stack", Name: "stack", Type: "string", Choices: []Option{{Value: "node-jest", Description: "TypeScript with ESLint and Jest"}}})
		return v
	}
	var saved []string
	b.SetStack = func(project string, choices []string) (string, error) {
		saved = append([]string{project}, choices...)
		return "web now has a stack", nil
	}
	m, cmd := New(b, nil).Open()
	m, _ = settle(m, Result{Cmd: cmd})
	ref := webRef
	ref.Stack = "node-jest"
	ref.Stacks = []StackChoice{{Name: "node-jest", Language: "node", Choices: []string{"eslint", "jest"}}}
	ref.Offers = []ChoiceOffer{
		{Name: "vitest", Axis: "test", Language: "node", Description: "test with Vitest"},
		{Name: "jest", Axis: "test", Language: "node", Description: "test with Jest"},
		{Name: "eslint", Axis: "lint", Language: "node", Description: "lint with ESLint"},
		{Name: "pytest", Axis: "test", Language: "python"},
	}
	m, cmd = m.OpenProject(ref)
	m, _ = settle(m, Result{Cmd: cmd})

	m, _ = press(m, "down", "down", "down", "down", "enter") // the stack row
	out := text(m, 110, 30)
	for _, want := range []string{"lint: eslint", "test: jest", "test: vitest", "test with Vitest"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the parts picker lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "pytest") {
		t.Fatalf("the parts picker offers only the project's language:\n%s", out)
	}
	m, results := press(m, "down", " ", "down", " ", "enter") // untick jest, tick vitest
	if strings.Join(saved, " ") != "web eslint vitest" {
		t.Fatalf("saved %v, want the project and the ticked choices", saved)
	}
	said := false
	for _, r := range results {
		said = said || strings.Contains(r.Note, "web now has a stack")
	}
	if !said || m.ed != nil {
		t.Fatalf("the picker closes and says what changed: %+v", results)
	}
}
