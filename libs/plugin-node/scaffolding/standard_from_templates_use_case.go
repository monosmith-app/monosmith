package scaffolding

import (
	"encoding/json"
	"path"
	"slices"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/discovery"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/templating"
)

// ConfigPatterns name the configuration files of a Node project's tools, as
// they sit directly in the project's folder. smith standardize replaces each
// one the standard has, and removes each one it does not (ADR 0115).
var ConfigPatterns = []string{
	"tsconfig*.json", "jsconfig*.json",
	"eslint.config.*", ".eslintrc", ".eslintrc.*",
	"jest.config.*", "vitest.config.*", "vite.config.*",
	"babel.config.*", ".babelrc", ".babelrc.*",
}

// RecordablePaths are the tsconfig keys a project may set itself: its import
// aliases. smith standardize records them in smith.toml and keeps them.
var RecordablePaths = []string{"compilerOptions.paths"}

// buildShape are the shape keys the standard keeps: how the project builds and
// what it publishes. Other projects and the release depend on them, so the
// standard does not change them. The other keys describe the files the project
// has now (its tsconfig files, its lint and jest config), and the standard is
// the stack's own layout, not one fitted to those files.
var buildShape = []string{discovery.ShapeBuildTool, discovery.ShapeBuildOutput, discovery.ShapeExportsTarget, discovery.ShapeExportsMap}

// StandardShape is the part of a project's shape that its standard keeps.
//
// Parameters: shape is the project's shape, as discovery read it.
// Returns: only the keys of buildShape that the shape has; nil when it has none.
func StandardShape(shape map[string]string) map[string]string {
	var out map[string]string
	for _, k := range buildShape {
		if v, ok := shape[k]; ok {
			if out == nil {
				out = map[string]string{}
			}
			out[k] = v
		}
	}
	return out
}

// IsConfig says whether a file name is the configuration of a Node tool.
//
// Parameters: name is the file's base name.
// Returns: true when it matches one of ConfigPatterns.
func IsConfig(name string) bool {
	for _, p := range ConfigPatterns {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}

// StandardFrom renders what `smith add` writes for the project from the
// template set, and keeps the configuration of it: each config file in the
// project's folder whole, and the scripts of its package.json. Sources,
// starters and root files are not configuration and are left out. It writes
// nothing.
//
// Parameters: workspaceRoot is the workspace; p is the project; set is the
// template set the plugin scaffolds the project from.
// Returns: the standard of the project; it has no files when the set has no
// template of the project's kind.
func StandardFrom(workspaceRoot string, p protocol.Project, set TemplateSet) protocol.StandardResult {
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{}}
	gp := protocol.GenerateParams{Kind: p.Kind, Name: p.Name, Directory: p.Root, Stack: p.Stack, Shape: StandardShape(p.Shape), Facts: p.Facts}
	templates, err := kindTemplates(p.Kind, set)
	if err != nil {
		return res
	}
	data := newTemplateData(workspaceRoot, gp, set)
	dir := strings.TrimSuffix(p.Root, "/")
	for target, text := range templates {
		name, err := templating.Render("path", target, data)
		if err != nil {
			continue
		}
		rel := path.Clean(string(name))
		if path.Dir(rel) != path.Clean(dir) {
			continue
		}
		base := path.Base(rel)
		if base != "package.json" && !IsConfig(base) {
			continue
		}
		body, err := templating.Render(rel, text, data)
		if err != nil {
			continue
		}
		if base == "package.json" {
			if scripts := scriptsOf(body); len(scripts) > 0 {
				if HasImportPaths(workspaceRoot, p.Root) {
					var deps map[string]string
					if scripts, deps = WithAliasRewrite(scripts); deps != nil {
						res.DevDependencies = append(res.DevDependencies, protocol.StandardDependencies{Project: p.Name, Path: "package.json", Packages: deps})
					}
				}
				res.Scripts = append(res.Scripts, protocol.StandardScripts{Project: p.Name, Path: rel, Scripts: scripts})
			}
			continue
		}
		f := protocol.StandardFileContent{Project: p.Name, Path: rel, Mode: protocol.StandardFile, Content: string(body), Reason: reasonStandard}
		if strings.HasSuffix(base, ".json") {
			f.Format = "json"
		}
		if strings.HasPrefix(base, "tsconfig") {
			f.Recordable = RecordablePaths
		}
		res.Files = append(res.Files, f)
	}
	slices.SortFunc(res.Files, func(a, b protocol.StandardFileContent) int { return strings.Compare(a.Path, b.Path) })
	if len(set.DevDependencies) > 0 {
		res.DevDependencies = append(res.DevDependencies, protocol.StandardDependencies{Project: p.Name, Path: "package.json", Packages: set.DevDependencies})
	}
	return res
}

// reasonStandard says what a standard config file gives the team.
const reasonStandard = "every project of the stack is configured the same way, as smith add writes it"

// scriptsOf reads the scripts of a rendered package.json.
func scriptsOf(manifest []byte) map[string]string {
	var m struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(manifest, &m) != nil {
		return nil
	}
	return m.Scripts
}

// Standard answers project/standard for a scaffold plugin: the standard of each
// project the plugin can scaffold, from the template set it would scaffold the
// project from.
//
// Parameters: workspaceRoot is the workspace; params are the host's question;
// setFor gives the template set of a project from the project and its stack's
// choices, or false when the plugin does not scaffold it.
// Returns: the standard of every project the plugin scaffolds.
func Standard(workspaceRoot string, params protocol.StandardParams, setFor func(p protocol.Project, choices []string) (TemplateSet, bool)) protocol.StandardResult {
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{}}
	for _, p := range params.Projects {
		set, ok := setFor(p, params.Choices[p.Name])
		if !ok {
			continue
		}
		one := StandardFrom(workspaceRoot, p, set)
		res.Files = append(res.Files, one.Files...)
		res.Scripts = append(res.Scripts, one.Scripts...)
		res.DevDependencies = append(res.DevDependencies, one.DevDependencies...)
	}
	return res
}
