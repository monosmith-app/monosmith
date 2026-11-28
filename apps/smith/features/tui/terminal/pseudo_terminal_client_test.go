package terminal

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

// echo is a small program that prints one word, never a smith session.
func echo(word string) Spec {
	if runtime.GOOS == "windows" {
		return Spec{Program: "cmd.exe", Argv: []string{"/c", "echo " + word}, Width: 40, Height: 5}
	}
	return Spec{Program: "/bin/sh", Argv: []string{"-c", "echo " + word}, Width: 40, Height: 5}
}

func TestAProgramDrawsIntoTheScreenAndItsEndIsReported(t *testing.T) {
	s, err := Start(echo("hello-dock"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	select {
	case <-s.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("the program did not end")
	}
	lines := s.Lines()
	if len(lines) != 5 || !strings.Contains(strings.Join(lines, "\n"), "hello-dock") {
		t.Fatalf("the screen has the output: %q", lines)
	}
	if code, ended := s.Exit(); !ended || code != 0 {
		t.Fatalf("exit = %d, %v", code, ended)
	}
	if s.Write([]byte("x")) == nil {
		t.Fatal("an ended program takes no input")
	}
}

func TestResizeChangesTheScreen(t *testing.T) {
	s, err := Start(echo("x"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	s.Resize(30, 8)
	if got := len(s.Lines()); got != 8 {
		t.Fatalf("rows = %d", got)
	}
}
