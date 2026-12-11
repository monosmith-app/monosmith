package convertstandard

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/configedit"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectgraph"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/features/stackselect"
	"github.com/monosmith-app/monosmith/apps/smith/features/standardize"
	"github.com/monosmith-app/monosmith/apps/smith/shared/marks"
)

// Apply gives each Node project of the converted workspace the stack its
// files show, then brings the configuration of those projects and the
// workspace's base to smith's standard. A project the standard does not fit
// (not TypeScript, or CommonJS) is named and keeps its configuration. A stack the solver refuses is named
// and that project keeps the stack it has; the others go on.
//
// Parameters: root is the converted workspace; version is smith's, for the
// session; test is the test runner the conversion chose (jest, vitest, or
// anything else for the one each project's files show); out takes the lines
// for the person.
// Returns: nil when the standard is in place.
// Errors: the workspace does not load, smith.toml cannot be written, or a
// standard file cannot be written.
func Apply(root, version, test string, out io.Writer) error {
	s, err := session.Open(session.Options{Dir: root, Exact: true, Version: version, Log: io.Discard})
	if err != nil {
		return err
	}
	defer s.Close()
	rootManifest, _ := os.ReadFile(filepath.Join(root, "package.json"))
	fmt.Fprintln(out, "Standard: giving each project its stack and smith's configuration; every file replaced is kept as <file>.pre-smith.")
	var names, standard, kept []string
	for _, p := range s.Graph.Projects {
		if p.Language == "node" {
			names = append(names, p.Name)
		}
	}
	for _, name := range names {
		p := s.Graph.Get(name)
		if p == nil {
			continue
		}
		d, unfit := DetectNode(filepath.Join(root, filepath.FromSlash(p.Root)), rootManifest, test)
		if unfit != "" {
			kept = append(kept, name+" ("+unfit+")")
			continue
		}
		stack := d.Stack
		if len(d.Choices) > 0 {
			change, err := stackselect.PlanSet(s, name, d.Choices)
			if err != nil {
				fmt.Fprintf(out, "%s %s: looks like %s (%s), but that is no stack: %v\n  → smith stack set %s --with <choices> gives it one; smith choices lists them\n", marks.Warning, name, strings.Join(d.Choices, ", "), d.Why, err, name)
				continue
			}
			stack = change.Plan.Stack.Name
			if !change.Same() {
				if err := change.Apply(s); err != nil {
					return err
				}
			}
		} else if projectgraph.StackOf(p, s.Config) != stack {
			if err := configedit.Set(root, configedit.ProjectPath(name, "stack"), []string{stack}); err != nil {
				return err
			}
			if err := s.Reload(); err != nil {
				return err
			}
		}
		standard = append(standard, name)
		fmt.Fprintf(out, "  %s  stack %s  (%s)\n", name, stack, d.Why)
	}
	if len(kept) > 0 {
		fmt.Fprintf(out, "  smith's standard does not fit these, so their configuration stays as it is: %s\n", strings.Join(kept, ", "))
	}
	if len(standard) == 0 {
		fmt.Fprintln(out, "Standard: it fits no project (it is for TypeScript built as ES modules), so nothing changed.")
		return nil
	}
	plan, err := standardize.PlanStandardize(s, standard)
	if err != nil {
		return err
	}
	for _, n := range plan.Notes {
		fmt.Fprintf(out, "Note: %s\n", n)
	}
	for _, w := range plan.Warnings {
		fmt.Fprintf(out, "%s %s\n", marks.Warning, w)
	}
	if plan.Empty() {
		fmt.Fprintln(out, "Standard: the configuration is smith's standard already.")
		return nil
	}
	written, err := projectstandard.Apply(root, plan.Differences, plan.Unrecorded, io.Discard)
	if err != nil {
		return err
	}
	copies := 0
	for _, d := range plan.Differences {
		fmt.Fprintf(out, "  %s\n", d.Summary())
		if d.Copy != "" {
			copies++
		}
	}
	fmt.Fprintf(out, "%s Standard applied: %d files written, %d of yours kept as <file>%s. Compare a copy with its new file to take back what you need.\n", marks.Passed, len(written), copies, projectstandard.CopySuffix)
	return nil
}
