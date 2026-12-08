package scaffolding

import (
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestStandardFromKeepsOnlyTheProjectsConfiguration(t *testing.T) {
	set := TemplateSet{Slice: map[string]string{}, Lib: map[string]string{
		"[[.Dir]]/package.json":      "{\n  \"name\": \"[[.Package]]\",\n  \"scripts\": {\"build\": \"tsc -b\", \"test\": \"jest\"}\n}\n",
		"[[.Dir]]/tsconfig.json":     "{ \"extends\": \"[[.Up]]tsconfig.base.json\" }\n",
		"[[.Dir]]/eslint.config.mjs": "export default []\n",
		"[[.Dir]]/src/index.ts":      "export {}\n",
		"[[.Dir]]/src/tsconfig.json": "{}\n",
		"[[.Dir]]/README.md":         "# [[.Name]]\n",
	}}
	p := protocol.Project{Name: "core", Kind: protocol.ProjectLib, Root: "libs/core"}
	res := StandardFrom(t.TempDir(), p, set)

	if len(res.Files) != 2 || res.Files[0].Path != "libs/core/eslint.config.mjs" || res.Files[1].Path != "libs/core/tsconfig.json" {
		t.Fatalf("only the config files directly in the project's folder, sorted: %+v", res.Files)
	}
	ts := res.Files[1]
	if ts.Mode != protocol.StandardFile || ts.Format != "json" || len(ts.Recordable) != 1 || ts.Recordable[0] != "compilerOptions.paths" {
		t.Errorf("a tsconfig is a whole JSON file whose paths the project keeps: %+v", ts)
	}
	if ts.Content != "{ \"extends\": \"../../tsconfig.base.json\" }\n" {
		t.Errorf("the template is rendered for the project: %q", ts.Content)
	}
	if es := res.Files[0]; es.Format != "" || es.Recordable != nil {
		t.Errorf("an eslint config is taken whole, with nothing kept: %+v", es)
	}
	if len(res.Scripts) != 1 || res.Scripts[0].Path != "libs/core/package.json" || res.Scripts[0].Scripts["build"] != "tsc -b" || len(res.Scripts[0].Scripts) != 2 {
		t.Errorf("package.json gives only its scripts: %+v", res.Scripts)
	}
}

func TestStandardAsksOnlyAboutProjectsThePluginScaffolds(t *testing.T) {
	set := TemplateSet{Slice: map[string]string{}, App: map[string]string{"[[.Dir]]/tsconfig.json": "{}\n"}}
	params := protocol.StandardParams{
		Projects: []protocol.Project{
			{Name: "web", Kind: protocol.ProjectApp, Root: "apps/web"},
			{Name: "api", Kind: protocol.ProjectApp, Root: "apps/api"},
		},
		Choices: map[string][]string{"web": {"react"}},
	}
	var seen []string
	res := Standard(t.TempDir(), params, func(p protocol.Project, choices []string) (TemplateSet, bool) {
		seen = append(seen, p.Name+":"+strings.Join(choices, ","))
		return set, p.Name == "web"
	})
	if len(seen) != 2 || seen[0] != "web:react" || seen[1] != "api:" {
		t.Errorf("each project is asked about with its stack's choices: %v", seen)
	}
	if len(res.Files) != 1 || res.Files[0].Project != "web" {
		t.Errorf("a project the plugin does not scaffold has no standard from it: %+v", res.Files)
	}
}

func TestIsConfigNamesTheToolsConfigurationFiles(t *testing.T) {
	for _, name := range []string{"tsconfig.json", "tsconfig.build.json", ".eslintrc.json", "eslint.config.mjs", "jest.config.cts", "vite.config.ts", ".babelrc"} {
		if !IsConfig(name) {
			t.Errorf("%s is configuration", name)
		}
	}
	for _, name := range []string{"package.json", "index.ts", "README.md", "tsconfig.json.pre-smith.bak", "host.json"} {
		if IsConfig(name) {
			t.Errorf("%s is not configuration", name)
		}
	}
}

func TestStandardShapeKeepsOnlyHowTheProjectBuilds(t *testing.T) {
	got := StandardShape(map[string]string{"build.tool": "tsc", "exports.target": "dist", "jest.config": "file", "tsconfig.files": "build", "lint.config": "file"})
	if len(got) != 2 || got["build.tool"] != "tsc" || got["exports.target"] != "dist" {
		t.Errorf("only the build and publish keys stay: %v", got)
	}
	if StandardShape(map[string]string{"layout": "nx"}) != nil {
		t.Error("a shape with no build key gives no shape")
	}
}
