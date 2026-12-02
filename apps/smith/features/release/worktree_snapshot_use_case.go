package release

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/integrations/gitclient"
)

// worktreeSnapshot is the working tree before StampPlanned writes versions:
// the tracked files that had uncommitted changes, with their content, so that
// putting the tree back never loses an edit smith did not make.
type worktreeSnapshot struct {
	git *gitclient.Git
	top string
	// saved holds each changed tracked file's content, by its path from the
	// top of the repository.
	saved map[string][]byte
}

// changedTracked lists the tracked files with uncommitted changes, by their
// path from the top of the repository.
func changedTracked(git *gitclient.Git) ([]string, error) {
	out, err := git.Run("status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		file := strings.TrimSpace(line[3:])
		if _, to, renamed := strings.Cut(file, " -> "); renamed {
			file = to
		}
		files = append(files, strings.Trim(file, `"`))
	}
	return files, nil
}

// snapshotWorktree reads the tracked files that have uncommitted changes.
func snapshotWorktree(git *gitclient.Git) (worktreeSnapshot, error) {
	top, err := git.TopLevel()
	if err != nil {
		return worktreeSnapshot{}, err
	}
	w := worktreeSnapshot{git: git, top: top, saved: map[string][]byte{}}
	files, err := changedTracked(git)
	if err != nil {
		return w, err
	}
	for _, f := range files {
		if data, err := os.ReadFile(filepath.Join(top, filepath.FromSlash(f))); err == nil {
			w.saved[f] = data
		}
	}
	return w, nil
}

// restore puts the working tree back as the snapshot found it: a tracked file
// that was clean and changed since (a stamped manifest, a Cargo.lock a build
// rewrote) goes back to its committed content; a file that had uncommitted
// changes gets exactly those changes back.
//
// Parameters: say reports a file that could not be put back.
func (w worktreeSnapshot) restore(say func(string, ...any)) {
	if w.git == nil {
		return
	}
	files, err := changedTracked(w.git)
	if err != nil {
		say("could not read the working tree to put it back: %v", err)
		return
	}
	var clean []string
	for _, f := range files {
		abs := filepath.Join(w.top, filepath.FromSlash(f))
		data, had := w.saved[f]
		if !had {
			clean = append(clean, abs)
			continue
		}
		if now, err := os.ReadFile(abs); err == nil && bytes.Equal(now, data) {
			continue
		}
		if err := os.WriteFile(abs, data, 0o644); err != nil {
			say("could not put back your changes to %s: %v", f, err)
		}
	}
	if err := w.git.RestoreFiles(clean...); err != nil {
		say("could not restore %v: %v", clean, err)
	}
}
