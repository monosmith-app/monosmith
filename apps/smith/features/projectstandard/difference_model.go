package projectstandard

import (
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// CopySuffix ends the name of the copy kept of a file the standard replaces,
// as for a pipeline smith adopt replaces.
const CopySuffix = ".pre-smith"

// Difference is one file that is not as smith's standard has it.
type Difference struct {
	// File is the plugin's standard for the file.
	File protocol.StandardFileContent
	// Exists is true when the file is on disk.
	Exists bool
	// Old is the file on disk; New is the whole file with the standard in.
	Old, New []byte
	// Copy is the workspace-relative path the file is kept at before the change:
	// for a whole file that exists, and for a manifest that loses scripts;
	// empty otherwise.
	Copy string
	// ConfigFile is the file's path inside its project, the key of its
	// [projects.<name>.config] table in smith.toml.
	ConfigFile string
	// Record are the project's own options the file has and smith.toml does
	// not record yet; applying the difference records them.
	Record []Option
	// Lost are the dotted key paths the file sets that the standard does not
	// keep, so the plan can name them.
	Lost []string
	// Remove is true for a config file the standard does not have: applying
	// the difference keeps its copy and removes it.
	Remove bool
}

// Unrecorded is an option smith.toml records for a project's file that the
// standard no longer keeps (ADR 0115 keeps only the Recordable paths, such as
// compilerOptions.paths). Applying the standard removes it from smith.toml.
type Unrecorded struct {
	// Project is the project's name; ConfigFile is the file's path inside it.
	Project, ConfigFile string
	// Path is the key path inside the file (["compilerOptions", "lib"]).
	Path []string
}

// Edits are the file writes that apply the difference: the copy of the file
// it replaces or removes first, then the new content or the removal.
func (d Difference) Edits() []protocol.FileEdit {
	var out []protocol.FileEdit
	if d.Copy != "" {
		out = append(out, protocol.FileEdit{Path: d.Copy, Content: string(d.Old)})
	}
	if d.Remove {
		return append(out, protocol.FileEdit{Path: d.File.Path, Delete: true})
	}
	return append(out, protocol.FileEdit{Path: d.File.Path, Content: string(d.New)})
}

// Summary says in a few words what applying the difference does to the file.
func (d Difference) Summary() string {
	var notes []string
	switch {
	case d.Remove:
		notes = append(notes, "removed; yours kept as "+d.Copy)
	case d.File.Mode == protocol.StandardKeys:
		notes = append(notes, keyList(d.File.Keys))
		if d.Copy != "" {
			notes = append(notes, "yours kept as "+d.Copy)
		}
	case d.Copy != "":
		notes = append(notes, "yours kept as "+d.Copy)
	default:
		notes = append(notes, "new")
	}
	if len(d.Record) > 0 {
		names := make([]string, len(d.Record))
		for i, o := range d.Record {
			names[i] = strings.Join(o.Path, ".")
		}
		notes = append(notes, "records "+strings.Join(names, ", ")+" in smith.toml")
	}
	if len(d.Lost) > 0 {
		notes = append(notes, "drops "+strings.Join(d.Lost, ", "))
	}
	return d.File.Path + " (" + strings.Join(notes, "; ") + ")"
}
