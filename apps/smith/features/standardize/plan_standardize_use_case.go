package standardize

import (
	"fmt"
	"slices"

	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/shared/problem"
)

// Plan is what smith standardize changes.
type Plan struct {
	// Differences are the files that are not as smith's standard has them.
	Differences []projectstandard.Difference
	// Notes say what could not be asked (a plugin that did not answer).
	Notes []string
}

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
	diffs, err := projectstandard.Differences(s, only)
	plan := Plan{Differences: diffs}
	if err != nil {
		plan.Notes = append(plan.Notes, err.Error())
	}
	return plan, nil
}
