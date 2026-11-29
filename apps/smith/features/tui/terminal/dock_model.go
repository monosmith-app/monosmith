package terminal

// Screen is what the dock needs of a program in a pseudo-terminal. Session is
// the real one; tests give a script.
type Screen interface {
	// Lines is the screen as it is now, one styled string per row.
	Lines() []string
	// Write sends input to the program.
	Write(b []byte) error
	// Paste sends pasted text the way a terminal does.
	Paste(text string)
	// Resize changes the size of the terminal.
	Resize(w, h int)
	// Stop asks the program to stop, and ends it after a while.
	Stop()
	// Exit is the exit code and true once the program ended.
	Exit() (int, bool)
	// Changed receives a value when the screen changed.
	Changed() <-chan struct{}
	// Done is closed when the program ended.
	Done() <-chan struct{}
}

// Tab is one program in the dock: the project it runs for and its command line.
type Tab struct {
	// Name names the tab: the project and the task, as in api:start.
	Name string
	// Line is the command line, as a person would type it.
	Line string
	// Screen is the running program.
	Screen Screen
}

// Running reports whether the program of the tab still runs.
//
// Returns: false once it ended.
func (t Tab) Running() bool {
	_, ended := t.Screen.Exit()
	return !ended
}

// Dock is the terminal pane under the content: its tabs, the open one, whether
// it is shown and whether it has the keys.
type Dock struct {
	// Tabs are the programs, in the order they started.
	Tabs []Tab
	// Active is the index of the open tab.
	Active int
	// Shown is true while the dock is on screen.
	Shown bool
	// Focus is true while the keys go to the open program.
	Focus bool
}

// Find is the index of the tab with a name.
//
// Parameters: name is the tab name to look for (project:task).
// Returns: the index, or -1.
func (d Dock) Find(name string) int {
	for i, t := range d.Tabs {
		if t.Name == name {
			return i
		}
	}
	return -1
}

// Current is the open tab.
//
// Returns: the tab, and false when the dock has none.
func (d Dock) Current() (Tab, bool) {
	if d.Active < 0 || d.Active >= len(d.Tabs) {
		return Tab{}, false
	}
	return d.Tabs[d.Active], true
}

// Live is how many programs still run.
//
// Returns: the count.
func (d Dock) Live() int {
	n := 0
	for _, t := range d.Tabs {
		if t.Running() {
			n++
		}
	}
	return n
}

// Visible reports whether the dock is drawn: it is shown and has a tab.
//
// Returns: true when it is drawn.
func (d Dock) Visible() bool { return d.Shown && len(d.Tabs) > 0 }

// Open adds a tab, or replaces the ended tab of the same project, and shows
// it with the keys.
//
// Parameters: t is the new tab.
func (d *Dock) Open(t Tab) {
	if i := d.Find(t.Name); i >= 0 {
		d.Tabs[i] = t
		d.Active = i
	} else {
		d.Tabs = append(d.Tabs, t)
		d.Active = len(d.Tabs) - 1
	}
	d.Shown, d.Focus = true, true
}

// Show shows the tab at i with the keys.
//
// Parameters: i is the index of the tab.
func (d *Dock) Show(i int) {
	if i < 0 || i >= len(d.Tabs) {
		return
	}
	d.Active, d.Shown, d.Focus = i, true, true
}

// Close removes the tab at i, after its program ended. The dock hides when
// no tab is left.
//
// Parameters: i is the index of the tab.
func (d *Dock) Close(i int) {
	if i < 0 || i >= len(d.Tabs) {
		return
	}
	d.Tabs = append(d.Tabs[:i:i], d.Tabs[i+1:]...)
	if d.Active >= len(d.Tabs) {
		d.Active = len(d.Tabs) - 1
	}
	if len(d.Tabs) == 0 {
		d.Active, d.Shown, d.Focus = 0, false, false
	}
}

// StopAll asks every running program to stop.
func (d Dock) StopAll() {
	for _, t := range d.Tabs {
		if t.Running() {
			t.Screen.Stop()
		}
	}
}
