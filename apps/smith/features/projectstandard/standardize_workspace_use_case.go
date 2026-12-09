package projectstandard

import (
	"fmt"
	"path"
	"slices"

	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Differences asks the plugins of each project's stack for the standard of its
// configuration and compares it with the files on disk (ADR 0115). The
// language plugin and the stack's toolchain plugins are asked about every
// project they serve; a scaffold plugin only about the projects whose stack it
// scaffolds, so two templates never give the same file. Each plugin reads
// from the project's shape only what the standard keeps (how it builds), never
// the layout of the files it has now.
//
// Parameters: s is the open session; only names the projects to ask about
// (nil for every project).
// Returns: the answer; a plugin that fails to answer is named in the error and
// the others still count.
func Differences(s *session.Session, only map[string]bool) (Answer, error) {
	var projects []protocol.Project
	scaffold := map[string]string{}
	choices := map[string][]string{}
	for _, p := range s.Graph.Projects {
		if only != nil && !only[p.Name] {
			continue
		}
		projects = append(projects, p.Project)
		if p.Stack == "" || p.Stack == protocol.NoStack || s.Stacks == nil {
			continue
		}
		if st, err := s.Stacks.Get(p.Stack); err == nil {
			scaffold[p.Name], choices[p.Name] = st.Scaffold, st.Choices
		}
	}
	var joined protocol.StandardResult
	var failed error
	for _, c := range s.Plugins.Clients {
		name := c.Info.Plugin.Name
		scaffolds := slices.Contains(c.Info.Roles, protocol.RoleScaffold)
		var asked []protocol.Project
		for _, p := range s.Graph.Projects {
			if only != nil && !only[p.Name] || !p.ServedBy(name) {
				continue
			}
			if scaffolds && scaffold[p.Name] != name {
				continue
			}
			asked = append(asked, p.Project)
		}
		res, err := Ask(c, asked, choices)
		if err != nil {
			failed = fmt.Errorf("plugin %s did not give its standard files: %w", name, err)
			continue
		}
		joined.Files = append(joined.Files, res.Files...)
		joined.Scripts = append(joined.Scripts, res.Scripts...)
		joined.Configs = append(joined.Configs, res.Configs...)
		joined.DevDependencies = append(joined.DevDependencies, res.DevDependencies...)
	}
	a, err := Collect(s.Root, projects, joined, RecordedOf(s.Config), ownedOf(s))
	if err != nil {
		return a, err
	}
	return a, failed
}

// ownedOf are the workspace-relative config files, and the keys of JSON files
// ("apps/web/package.json#jest"), the projects own, from each project's owns
// in smith.toml.
func ownedOf(s *session.Session) map[string]bool {
	out := map[string]bool{}
	for _, p := range s.Graph.Projects {
		for _, f := range s.Config.Projects[p.Name].Owns {
			out[path.Join(p.Root, f)] = true
		}
	}
	return out
}
