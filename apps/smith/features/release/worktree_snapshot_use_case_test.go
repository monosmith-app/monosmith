package release

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/integrations/gitclient"
)

// A pack stamps manifests and its build rewrites Cargo.lock. Putting the tree
// back returns every file that was clean to its commit, and gives back the
// person's uncommitted edits exactly: before, a checkout of the stamped
// manifests dropped those edits and left Cargo.lock changed.
func TestPuttingTheTreeBackKeepsUncommittedEditsAndUndoesTheLockFile(t *testing.T) {
	dir := t.TempDir()
	git := gitclient.New(dir)
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if err := git.Init(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"config", "core.autocrlf", "false"}} {
		if _, err := git.Run(args...); err != nil {
			t.Fatal(err)
		}
	}
	write("Cargo.lock", "version = \"0.0.0\"\n")
	write("crates/a/Cargo.toml", "version = \"0.0.0\"\n")
	write("crates/b/Cargo.toml", "version = \"0.0.0\"\n")
	if err := git.CommitAll("init"); err != nil {
		t.Fatal(err)
	}
	// The person's uncommitted edit, made before the pack.
	edited := "version = \"0.0.0\"\nrepository = \"https://example.com\"\n"
	write("crates/a/Cargo.toml", edited)

	snap, err := snapshotWorktree(git)
	if err != nil {
		t.Fatal(err)
	}
	// The stamp and the build.
	write("crates/a/Cargo.toml", "version = \"0.1.0\"\nrepository = \"https://example.com\"\n")
	write("crates/b/Cargo.toml", "version = \"0.1.0\"\n")
	write("Cargo.lock", "version = \"0.1.0\"\n")

	var said []string
	snap.restore(func(format string, _ ...any) { said = append(said, format) })
	if len(said) > 0 {
		t.Fatalf("restore complained: %v", said)
	}
	if got := read("crates/a/Cargo.toml"); got != edited {
		t.Errorf("the uncommitted edit is lost: %q", got)
	}
	if got := read("crates/b/Cargo.toml"); got != "version = \"0.0.0\"\n" {
		t.Errorf("a clean manifest is not back: %q", got)
	}
	if got := read("Cargo.lock"); got != "version = \"0.0.0\"\n" {
		t.Errorf("Cargo.lock is not back: %q", got)
	}
	files, _ := changedTracked(git)
	if len(files) != 1 || files[0] != "crates/a/Cargo.toml" {
		t.Errorf("only the person's edit is left: %v", files)
	}
}
