package standardize

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/shared/problem"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Plan is what smith standardize changes.
type Plan struct {
	// Differences are the files that are not as smith's standard has them,
	// and the config files the standard removes.
	Differences []projectstandard.Difference
	// Notes say what could not be asked (a plugin that did not answer) and
	// which projects have no standard.
	Notes []string
	// Warnings say what the change may break: a kept script that names a
	// file the change removes.
	Warnings []string
	// Unrecorded are the options smith.toml records that the standard no
	// longer keeps, removed from smith.toml.
	Unrecorded []projectstandard.Unrecorded
}

// Empty is true when the plan changes nothing.
func (p Plan) Empty() bool { return len(p.Differences) == 0 && len(p.Unrecorded) == 0 }

// Projects are the names of the projects whose files change, in order.
//
// Returns: the names; the workspace's own files count as no project.
func (p Plan) Projects() []string {
	var out []string
	for _, d := range p.Differences {
		if d.File.Project != "" && !slices.Contains(out, d.File.Project) {
			out = append(out, d.File.Project)
		}
	}
	return out
}

// PlanStandardize asks the plugins for the standard of the projects' files
// and compares it with the files on disk.
//
// Parameters: s is the open session; names are the projects to standardize
// (none for every project and the workspace's own files).
// Returns: the plan; a plugin that fails to answer is a note.
// Errors: a name is no project of the workspace.
func PlanStandardize(s *session.Session, names []string) (Plan, error) {
	var only map[string]bool
	if len(names) > 0 {
		only = map[string]bool{}
		for _, n := range names {
			if s.Graph.Get(n) == nil {
				return Plan{}, problem.New(fmt.Sprintf("there is no project named %q", n), "smith projects lists the projects")
			}
			only[n] = true
		}
	}
	a, err := projectstandard.Differences(s, only)
	plan := Plan{Differences: a.Differences, Warnings: a.Warnings, Unrecorded: a.Unrecorded}
	plan.Notes = noStandard(s, a.NoStandard)
	if len(a.Owned) > 0 {
		plan.Notes = append(plan.Notes, "kept as the project owns it ([projects.<name>] owns in smith.toml): "+strings.Join(a.Owned, ", "))
	}
	if err != nil {
		plan.Notes = append(plan.Notes, err.Error())
	}
	return plan, nil
}

// noStandard says which projects keep their configuration, and why: they have
// no stack, or their stack's plugins give no standard yet.
func noStandard(s *session.Session, names []string) []string {
	var stackless []string
	byStack := map[string][]string{}
	for _, name := range names {
		p := s.Graph.Get(name)
		if p == nil || p.Stack == "" || p.Stack == protocol.NoStack {
			stackless = append(stackless, name)
			continue
		}
		byStack[p.Stack] = append(byStack[p.Stack], name)
	}
	var out []string
	if len(stackless) > 0 {
		out = append(out, fmt.Sprintf("no stack, so no standard (set stack under [projects.<name>] in smith.toml; smith stacks lists them): %s", strings.Join(stackless, ", ")))
	}
	for _, st := range slices.Sorted(maps.Keys(byStack)) {
		out = append(out, fmt.Sprintf("the stack %s gives no standard yet, so these keep their configuration: %s", st, strings.Join(byStack[st], ", ")))
	}
	return out
}
