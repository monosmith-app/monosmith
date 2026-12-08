package standardize

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/operationplan"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/shared/textdiff"
)

// OperationPlan turns a standardize plan into the plan smith shows before it
// writes: smith.toml with the options it records, then each file that becomes
// the standard with what it drops and a diff, then each config file the
// standard removes.
//
// Parameters: root is the workspace; p is the plan.
// Returns: the plan to present.
// Errors: smith.toml cannot be read, or an option cannot be written as TOML.
func OperationPlan(root string, p Plan) (operationplan.Plan, error) {
	plan := operationplan.Plan{Title: fmt.Sprintf("bring the configuration of %s to smith's standard", projectCount(p))}
	record, ok, err := projectstandard.RecordEdit(root, p.Differences)
	if err != nil {
		return plan, err
	}
	if ok {
		plan.Add("The projects' own options (import paths), recorded in smith.toml so the standard keeps them", operationplan.Line{
			Action: operationplan.Change, Path: record.Path, Diff: diffWith(root, record.Path, record.Content),
		})
	}
	for _, d := range p.Differences {
		if d.Remove {
			continue
		}
		line := operationplan.Line{Action: operationplan.Change, Path: d.File.Path, Note: notes(d), Diff: textdiff.UnifiedDiff(d.File.Path, lf(string(d.Old)), lf(string(d.New)))}
		if !d.Exists {
			line.Action, line.Diff = operationplan.Create, ""
		}
		plan.Add("Files that become smith's standard", line)
	}
	for _, d := range p.Differences {
		if d.Remove {
			plan.Add("Config files smith's standard does not have, removed", operationplan.Line{Action: operationplan.Remove, Path: d.File.Path, Note: "yours kept as " + d.Copy})
		}
	}
	return plan, nil
}

// notes say what applying a difference keeps and drops.
func notes(d projectstandard.Difference) string {
	var out []string
	if d.Copy != "" {
		out = append(out, "yours kept as "+d.Copy)
	}
	if len(d.Lost) > 0 {
		out = append(out, "drops "+strings.Join(d.Lost, ", "))
	}
	return strings.Join(out, "; ")
}

// diffWith is the diff of a file on disk against new content.
func diffWith(root, path, content string) string {
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return ""
	}
	return textdiff.UnifiedDiff(path, lf(string(before)), lf(content))
}

func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func projectCount(p Plan) string {
	if n := len(p.Projects()); n != 1 {
		return fmt.Sprintf("%d projects", n)
	}
	return p.Projects()[0]
}
