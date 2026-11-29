package tui

import (
	"strings"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/monosmith-app/monosmith/apps/smith/features/tui/terminal"
)

// fakeScreen is a program in the dock that never runs: it records its input
// and ends when the test says.
type fakeScreen struct {
	mu      sync.Mutex
	input   []string
	pasted  string
	w, h    int
	code    int
	ended   bool
	stopped bool
	changed chan struct{}
	done    chan struct{}
}

func newFakeScreen() *fakeScreen {
	return &fakeScreen{changed: make(chan struct{}, 1), done: make(chan struct{})}
}

func (f *fakeScreen) Lines() []string {
	out := make([]string, f.h)
	if f.h > 0 {
		out[0] = "VITE ready on http://localhost:1420/"
	}
	return out
}

func (f *fakeScreen) Write(b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.input = append(f.input, string(b))
	return nil
}
func (f *fakeScreen) Paste(text string) { f.pasted = text }
func (f *fakeScreen) Resize(w, h int)   { f.w, f.h = w, h }
func (f *fakeScreen) Stop()             { f.stopped = true }
func (f *fakeScreen) Exit() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.code, f.ended
}
func (f *fakeScreen) Changed() <-chan struct{} { return f.changed }
func (f *fakeScreen) Done() <-chan struct{}    { return f.done }

func (f *fakeScreen) end(code int) {
	f.mu.Lock()
	f.code, f.ended = code, true
	f.mu.Unlock()
	close(f.done)
}

// dockLab is the project page of web with a start task, and a dock whose
// programs are fake screens.
func dockLab(t *testing.T) (*lab, *[]*fakeScreen) {
	t.Helper()
	l := buttonLab(t, 160, 60)
	var started []*fakeScreen
	sh := l.sh()
	sh.openTerminal = func(spec terminal.Spec) (terminal.Screen, error) {
		f := newFakeScreen()
		f.w, f.h = spec.Width, spec.Height
		started = append(started, f)
		return f, nil
	}
	l.m = sh
	return l, &started
}

// startKey is the key of the start task of web.
func startKey(t *testing.T, l *lab) string {
	t.Helper()
	for _, a := range l.sh().detailPanel().Actions {
		if a.ID == "x:run:start" {
			return a.Shortcut
		}
	}
	t.Fatal("web has no start action")
	return ""
}

func TestTheFirstStartAsksThenRunsInTheDockWithTheKeys(t *testing.T) {
	l, started := dockLab(t)
	l.keys(startKey(t, l))
	if l.sh().confirm == nil || len(*started) != 0 {
		t.Fatal("the first start asks before it runs anything")
	}
	l.has("Run in the dock", "Always run start and tauri-dev in the dock")
	l.keys("y")
	if len(*started) != 1 || !l.sh().dock.Visible() || !l.sh().dock.Focus {
		t.Fatalf("the start runs in the dock, which has the keys: %d started", len(*started))
	}
	lay := l.sh().lay()
	if lay.Dock.H == 0 || lay.Dock.Y != lay.Main.Y+lay.Main.H || lay.Dock.W != lay.Detail.X+lay.Detail.W-lay.Main.X {
		t.Fatalf("the dock is under the content and as wide as it: %+v", lay)
	}
	l.has("Terminal ─", "web:start ● running", "VITE ready on http://localhost:1420/", "Ctrl+] back to smith")
	f := (*started)[0]
	if w, h := terminal.Inner(lay.Dock.W, lay.Dock.H); f.w != w || f.h != h {
		t.Fatalf("the program's terminal is the inside of the dock: %dx%d, want %dx%d", f.w, f.h, w, h)
	}
}

func TestTheDockSendsKeysToTheProgramUntilCtrlCloseBracket(t *testing.T) {
	l, started := dockLab(t)
	l.sh()
	sh := l.sh()
	sh.dockAlways = true
	l.m = sh
	l.keys(startKey(t, l))
	f := (*started)[0]
	l.keys("h", "enter", "ctrl+c")
	l.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pasted"), Paste: true})
	if got := strings.Join(f.input, ""); got != "h\r\x03" || f.pasted != "pasted" {
		t.Fatalf("the keys go to the program: %q, pasted %q", got, f.pasted)
	}
	if l.quit {
		t.Fatal("Ctrl+C in the dock goes to the program, it does not quit smith")
	}
	l.send(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
	if l.sh().dock.Focus {
		t.Fatal("Ctrl+] gives the keys back to smith")
	}
	l.keys("`")
	if l.sh().dock.Visible() || l.sh().lay().Dock.H != 0 {
		t.Fatal("` hides the dock")
	}
	l.keys("`")
	if !l.sh().dock.Visible() || !l.sh().dock.Focus {
		t.Fatal("` shows the dock again with the keys")
	}
}

func TestAStartOfARunningProjectShowsItsTabAndStartsNoCopy(t *testing.T) {
	l, started := dockLab(t)
	sh := l.sh()
	sh.dockAlways = true
	l.m = sh
	key := startKey(t, l)
	l.keys(key)
	l.send(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket}).keys("`", key)
	if len(*started) != 1 || !l.sh().dock.Visible() {
		t.Fatalf("one program, shown again: %d", len(*started))
	}
}

func TestAnEndedProgramSaysSoAndItsTabClosesWithEnter(t *testing.T) {
	l, started := dockLab(t)
	sh := l.sh()
	sh.dockAlways = true
	l.m = sh
	l.keys(startKey(t, l))
	f := (*started)[0]
	f.end(1)
	l.send(dockMsg{screen: f})
	l.has("web:start × exited 1", "Enter or Esc closes the tab")
	l.keys("enter")
	if len(l.sh().dock.Tabs) != 0 || l.sh().dock.Visible() {
		t.Fatal("Enter closes the tab of an ended program and the empty dock hides")
	}
}

func TestQuitAsksFirstWhileAProgramRunsThenStopsIt(t *testing.T) {
	l, started := dockLab(t)
	sh := l.sh()
	sh.dockAlways = true
	l.m = sh
	l.keys(startKey(t, l))
	l.send(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
	l.keys("q")
	if l.quit || !strings.Contains(l.sh().hint, "press q again") {
		t.Fatalf("the first q says a program runs: quit %v, hint %q", l.quit, l.sh().hint)
	}
	l.keys("q")
	if !l.quit || !(*started)[0].stopped {
		t.Fatal("the second q stops the program and quits")
	}
}
