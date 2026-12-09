package projectstandard

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Apply writes the standard files: smith.toml first when a difference
// records options of its project, then the copy of each whole file it
// replaces or removes, then the new content or the removal.
//
// Parameters: root is the workspace; diffs are the differences to apply; stale
// are the recorded options smith.toml drops; out gets one line per file.
// Returns: the workspace-relative paths written or removed, copies and
// smith.toml included.
// Errors: a file cannot be written; the files written before stay.
func Apply(root string, diffs []Difference, stale []Unrecorded, out io.Writer) ([]string, error) {
	var written []string
	record, ok, err := RecordEdit(root, diffs, stale)
	if err != nil {
		return nil, err
	}
	if ok {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(record.Path)), []byte(record.Content), 0o644); err != nil {
			return nil, err
		}
		written = append(written, record.Path)
	}
	for _, d := range diffs {
		for _, e := range d.Edits() {
			full := filepath.Join(root, filepath.FromSlash(e.Path))
			if e.Delete {
				if err := os.Remove(full); err != nil {
					return written, err
				}
				written = append(written, e.Path)
				continue
			}
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				return written, err
			}
			if err := os.WriteFile(full, []byte(e.Content), 0o644); err != nil {
				return written, err
			}
			written = append(written, e.Path)
		}
		fmt.Fprintf(out, "  standard: %s\n", d.Summary())
	}
	return written, nil
}
