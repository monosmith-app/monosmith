package standardfiles

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/tsconfigchain"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
)

// The tsconfig files of a project smith writes (the typescript stack).
const (
	TsconfigJSON  = "tsconfig.json"
	TsconfigBuild = "tsconfig.build.json"
	// tsconfigLib marks the Nx layout, whose tsconfig.json only references
	// tsconfig.lib.json: the standard leaves it alone.
	tsconfigLib = "tsconfig.lib.json"
)

// ProjectTsconfig is the tsconfig.json of a project, as the typescript stack
// writes it: the workspace's base, its sources in src, Node's types.
func ProjectTsconfig(dir string) string {
	return `{
  "extends": "` + tsconfigchain.Extends(dir, tsconfigchain.Base) + `",
  "compilerOptions": {
    "rootDir": "src",
    "rewriteRelativeImportExtensions": true,
    "types": ["node"]
  },
  "include": ["src"]
}
`
}

// BuildTsconfig is the tsconfig.build.json of a project: its tsconfig.json
// without the tests.
func BuildTsconfig(testSuffix string) string {
	return `{
  "extends": "./tsconfig.json",
  "exclude": ["src/**/*.` + testSuffix + `.ts"]
}
`
}

// ownedOptions are the tsconfig keys that say where and what the build writes.
// The build command owns them: a standardized file keeps them as it has them
// (ADR 0114).
var ownedOptions = []string{
	"compilerOptions.outDir", "compilerOptions.declaration", "compilerOptions.declarationMap",
	"compilerOptions.sourceMap", "compilerOptions.inlineSourceMap", "compilerOptions.inlineSources",
	"compilerOptions.tsBuildInfoFile", "compilerOptions.incremental", "compilerOptions.composite",
	"compilerOptions.noEmit", "compilerOptions.emitDeclarationOnly", "compilerOptions.removeComments",
	"compilerOptions.rootDir",
}

// recordableOptions are the tsconfig keys that hold a choice of the project:
// the libraries and types it compiles against, JSX, module paths, the files it
// compiles. A standardized file keeps them, and smith.toml records them.
// Every other key a project sets the standard drops: the workspace's base
// gives the target, the module system and the strictness.
var recordableOptions = []string{
	"include", "exclude", "files", "references",
	"compilerOptions.lib", "compilerOptions.types", "compilerOptions.typeRoots",
	"compilerOptions.jsx", "compilerOptions.jsxImportSource",
	"compilerOptions.paths", "compilerOptions.baseUrl",
	"compilerOptions.allowJs", "compilerOptions.checkJs", "compilerOptions.resolveJsonModule",
	"compilerOptions.experimentalDecorators", "compilerOptions.emitDecoratorMetadata",
	"compilerOptions.plugins",
	// How the code runs: a bundler, CommonJS or Node's type stripping each need
	// their own module settings, so they are the project's choice.
	"compilerOptions.module", "compilerOptions.moduleResolution",
	"compilerOptions.allowImportingTsExtensions", "compilerOptions.rewriteRelativeImportExtensions",
	"compilerOptions.verbatimModuleSyntax", "compilerOptions.erasableSyntaxOnly",
	"compilerOptions.esModuleInterop", "compilerOptions.allowSyntheticDefaultImports",
}

// bundlers are the packages of a project whose tsconfig is its framework's
// (a Vite, Next or Angular app, an Electron app). Their toolchains give that
// standard; the typescript stack's would break them.
var bundlers = []string{
	"vite", "next", "nuxt", "astro", "@angular/core", "react-scripts", "webpack",
	"electron", "@sveltejs/kit", "expo", "react-native", "parcel", "@remix-run/dev",
}

// Bundled says whether a project's package.json depends on a bundler or a
// framework that owns its tsconfig.
//
// Parameters: pkg is the project's package.json.
// Returns: true when it does, or when the file does not parse.
func Bundled(pkg []byte) bool {
	var m struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(pkg, &m) != nil {
		return true
	}
	for _, name := range bundlers {
		if _, ok := m.Dependencies[name]; ok {
			return true
		}
		if _, ok := m.DevDependencies[name]; ok {
			return true
		}
	}
	return false
}

// sameSources gives the standard the project's own "include" when it names
// only src, and its "exclude" when it names only build folders: they compile
// the same files, so they are no difference.
func sameSources(standard string, raw []byte) string {
	var have map[string]json.RawMessage
	if json.Unmarshal(jsondoc.StripComments(raw), &have) != nil {
		return standard
	}
	doc, err := jsondoc.ParseDocument([]byte(standard))
	if err != nil {
		return standard
	}
	changed := false
	if v, ok := have["include"]; ok && sourcesOnly(v) {
		changed = doc.SetJSON("include", v) == nil || changed
	}
	if v, ok := have["exclude"]; ok && buildFoldersOnly(v) {
		changed = doc.SetJSON("exclude", v) == nil || changed
	}
	if !changed {
		return standard
	}
	return string(doc.Bytes())
}

// nxLayout says whether the project keeps its build options in
// tsconfig.lib.json (the Nx layout), which the standard leaves alone.
func nxLayout(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, tsconfigLib))
	return err == nil
}

// sourcesOnly says whether an "include" names only the src folder.
func sourcesOnly(value json.RawMessage) bool {
	var list []string
	if json.Unmarshal(value, &list) != nil || len(list) == 0 {
		return false
	}
	for _, p := range list {
		switch strings.TrimPrefix(p, "./") {
		case "src", "src/", "src/**/*", "src/**/*.ts":
		default:
			return false
		}
	}
	return true
}

// buildFoldersOnly says whether an "exclude" names only folders that hold no
// sources (node_modules, a build folder), which "include": ["src"] leaves out
// anyway.
func buildFoldersOnly(value json.RawMessage) bool {
	var list []string
	if json.Unmarshal(value, &list) != nil {
		return false
	}
	for _, p := range list {
		switch strings.Trim(strings.TrimPrefix(p, "./"), "/") {
		case "node_modules", "dist", "build", "out", "lib":
		default:
			return false
		}
	}
	return true
}
