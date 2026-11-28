package terminal

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/vt"
	"github.com/charmbracelet/x/xpty"
)

// Spec is the program to start in a pseudo-terminal.
type Spec struct {
	// Program is the executable; empty means this very smith (os.Executable).
	Program string
	// Argv is the arguments, without the program name.
	Argv []string
	// Dir is the directory to run in.
	Dir string
	// Width and Height are the first size of the terminal, in cells.
	Width, Height int
}

// Session is a program that runs in a pseudo-terminal: ConPTY on Windows, a
// PTY on macOS and Linux. A screen emulator keeps what the program drew, and
// smith draws that screen into the dock.
type Session struct {
	pty     xpty.Pty
	cmd     *exec.Cmd
	screen  *vt.SafeEmulator
	changed chan struct{}
	done    chan struct{}

	mu     sync.Mutex
	exit   int
	ended  bool
	closed bool
}

// stopWait is how long Stop waits after Ctrl+C before it ends the program.
const stopWait = 5 * time.Second

// scrollbackLines is how many lines that left the top of the screen are kept.
const scrollbackLines = 5000

// Start opens a pseudo-terminal of spec's size and starts the program in it.
// The program sees a terminal on its input and output.
//
// Parameters: spec is the program, its directory and the first size.
// Returns: the running session.
// Errors: when the executable is not found, the system has no pseudo-terminal
// (Windows before 10 1809) or the program does not start.
func Start(spec Spec) (*Session, error) {
	program := spec.Program
	if program == "" {
		self, err := os.Executable()
		if err != nil {
			return nil, err
		}
		program = self
	}
	w, h := max(spec.Width, 2), max(spec.Height, 1)
	p, err := xpty.NewPty(w, h)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(program, spec.Argv...)
	cmd.Dir = spec.Dir
	cmd.Env = append(os.Environ(), "SMITH_INTERFACE=tui-terminal", "TERM=xterm-256color", "COLORTERM=truecolor") // words:literal
	if err := p.Start(cmd); err != nil {
		_ = p.Close()
		return nil, err
	}
	s := &Session{pty: p, cmd: cmd, screen: vt.NewSafeEmulator(w, h), changed: make(chan struct{}, 1), done: make(chan struct{})}
	s.screen.SetScrollbackSize(scrollbackLines)
	go s.pump()
	go s.answer()
	go s.wait()
	return s, nil
}

// pump feeds what the program prints to the screen emulator.
func (s *Session) pump() {
	buf := make([]byte, 32*1024)
	for {
		n, err := s.pty.Read(buf)
		if n > 0 {
			_, _ = s.screen.Write(buf[:n])
			s.signal()
		}
		if err != nil {
			return
		}
	}
}

// answer sends the emulator's replies (cursor position, colours) and the keys
// it encodes back to the program.
func (s *Session) answer() {
	buf := make([]byte, 4096)
	for {
		n, err := s.screen.Read(buf)
		if n > 0 {
			if _, werr := s.pty.Write(buf[:n]); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// wait records the exit code when the program ends.
func (s *Session) wait() {
	err := xpty.WaitProcess(context.Background(), s.cmd)
	code := 0
	var ee *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &ee):
		code = ee.ExitCode()
	default:
		code = -1
	}
	s.mu.Lock()
	s.exit, s.ended = code, true
	s.mu.Unlock()
	// Give the last output a moment to reach the screen before the end shows.
	time.Sleep(50 * time.Millisecond)
	close(s.done)
	s.signal()
}

// signal tells a waiting Changed that the screen changed. It never blocks.
func (s *Session) signal() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

// Changed receives a value when the screen changed since the last receive.
//
// Returns: a channel with room for one signal, so bursts of output merge.
func (s *Session) Changed() <-chan struct{} { return s.changed }

// Done is closed when the program has ended.
//
// Returns: the channel.
func (s *Session) Done() <-chan struct{} { return s.done }

// Exit reports how the program ended.
//
// Returns: the exit code and true once it ended; 0 and false while it runs.
func (s *Session) Exit() (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exit, s.ended
}

// Lines is the screen as it is now, one string of styled text per row.
//
// Returns: exactly the screen's height of lines.
func (s *Session) Lines() []string {
	lines := strings.Split(strings.ReplaceAll(s.screen.Render(), "\r\n", "\n"), "\n")
	h := s.screen.Height()
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lines[:h]
}

// Write sends input (keys, pasted text) to the program.
//
// Parameters: b is the bytes as a terminal would send them.
// Returns: an error when the terminal is closed.
func (s *Session) Write(b []byte) error {
	if _, ended := s.Exit(); ended {
		return io.ErrClosedPipe
	}
	_, err := s.pty.Write(b)
	return err
}

// Paste sends text the way a terminal sends a paste: as a bracketed paste
// when the program asked for one.
//
// Parameters: text is what was pasted.
func (s *Session) Paste(text string) { s.screen.Paste(text) }

// Resize changes the size of the terminal and of its screen.
//
// Parameters: w and h are the new size in cells.
func (s *Session) Resize(w, h int) {
	w, h = max(w, 2), max(h, 1)
	if s.screen.Width() == w && s.screen.Height() == h {
		return
	}
	s.screen.Resize(w, h)
	_ = s.pty.Resize(w, h)
}

// Stop asks the program to stop the way a terminal would (Ctrl+C) and ends it
// when it is still running after a while. It returns at once.
func (s *Session) Stop() {
	if _, ended := s.Exit(); ended {
		s.close()
		return
	}
	_ = s.Write([]byte{0x03})
	go func() {
		select {
		case <-s.done:
		case <-time.After(stopWait):
			if s.cmd.Process != nil {
				_ = s.cmd.Process.Kill()
			}
		}
		s.close()
	}()
}

// close releases the pseudo-terminal once.
func (s *Session) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	_ = s.pty.Close()
	_ = s.screen.Close()
}
