package standardfiles

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/defaultconfig"
	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/libs/plugin-node/tsconfigchain"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Reasons the files carry, for the doctor finding and the conversion summary.
const (
	reasonSource = "With the source condition, Ctrl+click on an import of the library opens its TypeScript source, not the built .d.ts, and tsc reads the source with no build first; Node and npm still use the build."
)

// sourceEntries are the entry sources a library can have, in the order
// looked for.
var sourceEntries = []string{"src/index.ts", "src/index.mts", "src/index.tsx"}

// reasonBase says what the default base gives the team.
const reasonBase = "The workspace's TypeScript options are smith's default, the ones a new workspace has; the options the old base set are in its copy."

// Standard gives smith's standard version of the configuration files of the
// Node projects: the source condition in each library's "exports", the root
// tsconfig.base.json as a new workspace has it, and the patterns of each
// project's config files. The stack's scaffold and toolchain plugins give the
// config files themselves (ADR 0115).
//
// Parameters: root is the workspace; params name the projects.
// Returns: the standard files, project by project, the workspace's base last,
// and the config patterns of each project.
func Standard(root string, params protocol.StandardParams) (protocol.StandardResult, error) {
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{}}
	var roots []string
	libraries := false
	for _, p := range params.Projects {
		dir := filepath.Join(root, filepath.FromSlash(p.Root))
		raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
		if err != nil {
			continue
		}
		roots = append(roots, p.Root)
		if p.Kind == protocol.ProjectLib || p.Kind == protocol.ProjectPackage {
			if f, ok := libraryExports(p, dir, raw); ok {
				res.Files = append(res.Files, f)
				libraries = true
			}
		}
		// The stack's own plugins give the config files; the node plugin names
		// which files are config, so smith standardize removes the others.
		res.Configs = append(res.Configs, protocol.StandardConfigs{Project: p.Name, Patterns: scaffolding.ConfigPatterns})
	}
	if len(roots) == 0 {
		return res, nil
	}
	res.Files = append(res.Files, protocol.StandardFileContent{
		Path: tsconfigchain.Base, Mode: protocol.StandardFile,
		Content: BaseFile(libraries, defaultconfig.NeedsNonErasable(root, roots)), Reason: reasonBase,
	})
	return res, nil
}

// BaseFile is the root tsconfig.base.json of the standard: the base of a new
// workspace, which extends the shared preset and sets nothing else. Two
// options join it only where the code needs them.
//
// Parameters: sourceCondition is true when a library's "exports" carry the
// source condition, which tsc reads only when the base names it; nonErasable
// is true when the code has enums, namespaces or parameter properties, which
// the preset's erasableSyntaxOnly rejects.
// Returns: the file's content.
func BaseFile(sourceCondition, nonErasable bool) string {
	var options []string
	if sourceCondition {
		options = append(options, `"customConditions": ["`+Condition+`"]`)
	}
	if nonErasable {
		options = append(options, `"erasableSyntaxOnly": false`)
	}
	if len(options) == 0 {
		return tsconfigchain.BaseFile
	}
	return "{\n  \"extends\": \"" + tsconfigchain.Preset + "\",\n  \"compilerOptions\": {\n    " + strings.Join(options, ",\n    ") + "\n  }\n}\n"
}

// libraryExports is the "exports" with the source condition, for a library
// whose entry points lead to its build and whose source entry exists.
func libraryExports(p protocol.Project, dir string, raw []byte) (protocol.StandardFileContent, bool) {
	for _, entry := range sourceEntries {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(entry))); err != nil {
			continue
		}
		exports, ok := SourceExports(raw, "./"+entry)
		if !ok {
			return protocol.StandardFileContent{}, false
		}
		return protocol.StandardFileContent{
			Project: p.Name, Path: path.Join(p.Root, "package.json"), Mode: protocol.StandardKeys, Format: "json",
			Keys: map[string]json.RawMessage{"exports": exports}, Reason: reasonSource,
		}, true
	}
	return protocol.StandardFileContent{}, false
}
