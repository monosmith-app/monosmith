package tooling

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/libs/plugin-node/tsconfigchain"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Standard implements serve.Standardizer: what Generate adds to each project,
// as smith standardize applies it (ADR 0115). Each config file of the Setup is
// a whole standard file, its scripts are set in the project's package.json,
// and its package.json fields replace the ones the project has. A starter
// source is not configuration and is left out. A file the Setup writes at the
// workspace root (eslint.config.mjs) is given when the workspace lacks it, as
// Generate writes it: one the workspace has holds the team's own blocks and
// stays. The root tsconfig.base.json is the node plugin's to give.
//
// Parameters: params are the host's question.
// Returns: the standard of every project asked about.
// Errors: a field cannot be written as JSON.
func (c *Toolchain) Standard(params protocol.StandardParams) (protocol.StandardResult, error) {
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{}}
	var all []string
	for _, p := range params.Projects {
		for _, choice := range params.Choices[p.Name] {
			if !slices.Contains(all, choice) {
				all = append(all, choice)
			}
		}
	}
	if len(params.Projects) > 0 {
		// One root file serves every project, so it is the one for all their choices.
		root := c.Setup(c.root, protocol.GenerateParams{Choices: all}).RootFiles
		for _, rel := range slices.Sorted(maps.Keys(root)) {
			if rel == tsconfigchain.Base {
				continue
			}
			if _, err := os.Stat(filepath.Join(c.root, filepath.FromSlash(rel))); !errors.Is(err, fs.ErrNotExist) {
				continue
			}
			res.Files = append(res.Files, protocol.StandardFileContent{Path: rel, Mode: protocol.StandardFile, Content: root[rel], Reason: reason(c.Name)})
		}
	}
	for _, p := range params.Projects {
		gp := protocol.GenerateParams{Kind: p.Kind, Name: p.Name, Directory: p.Root, Stack: p.Stack, Shape: scaffolding.StandardShape(p.Shape), Facts: p.Facts, Choices: params.Choices[p.Name], Settings: p.Settings[c.Name]}
		s := c.Setup(c.root, gp)
		manifest := path.Join(p.Root, "package.json")
		for _, rel := range slices.Sorted(maps.Keys(s.Files)) {
			if path.Dir(rel) != "." || !scaffolding.IsConfig(rel) {
				continue
			}
			f := protocol.StandardFileContent{Project: p.Name, Path: path.Join(p.Root, rel), Mode: protocol.StandardFile, Content: s.Files[rel], Reason: reason(c.Name)}
			if strings.HasSuffix(rel, ".json") {
				f.Format = "json"
			}
			res.Files = append(res.Files, f)
		}
		if len(s.DevDependencies) > 0 {
			res.DevDependencies = append(res.DevDependencies, protocol.StandardDependencies{Project: p.Name, Path: "package.json", Packages: s.DevDependencies})
		}
		if len(s.Scripts) > 0 {
			res.Scripts = append(res.Scripts, protocol.StandardScripts{Project: p.Name, Path: manifest, Scripts: s.Scripts})
		}
		if len(s.Fields) > 0 {
			keys := map[string]json.RawMessage{}
			for k, v := range s.Fields {
				raw, err := json.Marshal(v)
				if err != nil {
					return res, err
				}
				keys[k] = raw
			}
			res.Files = append(res.Files, protocol.StandardFileContent{Project: p.Name, Path: manifest, Mode: protocol.StandardKeys, Format: "json", Keys: keys, Reason: reason(c.Name)})
		}
	}
	return res, nil
}

// reason says what a toolchain's standard gives the team.
func reason(tool string) string {
	return "every project runs " + tool + " the same way, as smith add sets it up"
}
