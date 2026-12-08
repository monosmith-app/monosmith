package projectstandard

import (
	"fmt"
	"io"

	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Differences asks every plugin of the open workspace for the standard of its
// projects' files and returns those that differ, plugin by plugin.
//
// Parameters: s is the open session; only names the projects to ask about
// (nil for every project, and the workspace's own files).
// Returns: the differences; a plugin that fails to answer is named in the
// error and the others still count.
func Differences(s *session.Session, only map[string]bool) ([]Difference, error) {
	var out []Difference
	var failed error
	for _, c := range s.Plugins.Clients {
		var own []protocol.Project
		for _, p := range s.Graph.Projects {
			if p.Plugin == c.Info.Plugin.Name && (only == nil || only[p.Name]) {
				own = append(own, p.Project)
			}
		}
		a, err := Ask(s.Root, c, own, RecordedOf(s.Config))
		if err != nil {
			failed = fmt.Errorf("plugin %s did not give its standard files: %w", c.Info.Plugin.Name, err)
			continue
		}
		for _, d := range a.Differences {
			if only == nil || only[d.File.Project] {
				out = append(out, d)
			}
		}
	}
	return out, failed
}

// Standardize is the step of smith adopt --init and smith convert that takes
// the answer to "your project configuration differs from smith's standard":
// with Replace it writes the standard files, keeping each whole file it
// replaces as <file>.pre-smith; with Keep it writes nothing and says that
// smith doctor lists the differences.
//
// Parameters: s is the session of the converted workspace; answer is Replace
// or Keep; out gets the lines.
// Returns: the workspace-relative paths written (copies included) and the
// steps left to do, in words.
// Errors: a file cannot be written.
func Standardize(s *session.Session, answer string, out io.Writer) (written, left []string, err error) {
	diffs, askErr := Differences(s, nil)
	if askErr != nil {
		left = append(left, askErr.Error()+": run smith doctor once it answers")
	}
	if len(diffs) == 0 {
		return nil, left, nil
	}
	if answer == Keep {
		fmt.Fprintf(out, "  standard: %d file(s) differ from smith's standard and stay as they are (--project-config keep); smith doctor lists them\n", len(diffs))
		return nil, left, nil
	}
	// A file that would drop options of its own stays: smith standardize
	// shows what goes and asks (ADR 0114).
	var safe []Difference
	for _, d := range diffs {
		if d.Safe() {
			safe = append(safe, d)
		}
	}
	if kept := len(diffs) - len(safe); kept > 0 {
		fmt.Fprintf(out, "  standard: %d file(s) set options smith's standard drops and stay as they are; smith standardize shows them and asks\n", kept)
		left = append(left, "smith standardize: bring the files that set options of their own to smith's standard")
	}
	written, err = Apply(s.Root, safe, out)
	return written, left, err
}
