package stackselect

import (
	"fmt"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/configedit"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectgraph"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/shared/nearmatch"
)

// Change is what smith stack set does to one existing project: the stack its
// choices make, and the stack it records now.
type Change struct {
	// Project is the project's name.
	Project string
	// Before is the stack the project records now; "" for none.
	Before string
	// Plan is the stack the choices make.
	Plan *Plan
}

// PlanSet settles the stack that the given choices make for an existing
// project. It writes nothing.
//
// Parameters: s is the open session; project is the project's name; with are
// the choices.
// Returns: the change.
// Errors: no project has the name, or the choices cannot be solved for its
// language.
func PlanSet(s *session.Session, project string, with []string) (Change, error) {
	p := s.Graph.Get(project)
	if p == nil {
		return Change{}, fmt.Errorf("no project named %q (projects: %s).%s", project, strings.Join(s.Graph.Names(), ", "), nearmatch.Suggestion(project, s.Graph.Names()))
	}
	plan, err := Settle(s, p.Language, with, true)
	if err != nil {
		return Change{}, err
	}
	return Change{Project: p.Name, Before: projectgraph.StackOf(p, s.Config), Plan: plan}, nil
}

// Same is true when the project records the stack already.
func (c Change) Same() bool { return c.Before == c.Plan.Stack.Name }

// Lines say what Apply writes, one change a line.
//
// Returns: the lines, none when the project records the stack already.
func (c Change) Lines() []string {
	if c.Same() {
		return nil
	}
	var out []string
	if !c.Plan.Reuse {
		out = append(out, "  declares [stacks."+c.Plan.Stack.Name+"] in smith.toml")
	}
	was := c.Before
	if was == "" {
		was = "none"
	}
	return append(out, fmt.Sprintf("  records stack = %q under [projects.%s] (was %s)", c.Plan.Stack.Name, configedit.TableKey(c.Project), was))
}

// Apply declares the stack when it is new and records it for the project in
// smith.toml, then reloads the session. It changes no file of the project:
// smith standardize gives the project the stack's scripts and config files.
//
// Parameters: s is the open session.
// Errors: smith.toml cannot be written or does not load; smith.toml is then
// as it was.
func (c Change) Apply(s *session.Session) error {
	if c.Same() {
		return nil
	}
	undo, err := c.Plan.Declare(s, "smith stack set "+c.Project+" --with "+strings.Join(c.Plan.Given, ","))
	if err != nil {
		return err
	}
	if err := configedit.Set(s.Root, configedit.ProjectPath(c.Project, "stack"), []string{c.Plan.Stack.Name}); err != nil {
		undo()
		return err
	}
	return s.Reload()
}
