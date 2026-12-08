package projectstandard

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

const standardTsconfig = `{
  "extends": "../../tsconfig.base.json",
  "compilerOptions": {
    "rootDir": "src",
    "types": ["node"]
  },
  "include": ["src"]
}
`

// loaderTsconfig is a project tsconfig with import aliases of its own (paths)
// and options that differ from the stack's standard (lib, types, jsx, noEmit,
// sourceMap, target, strict).
const loaderTsconfig = `{
  // its own
  "extends": "../../tsconfig.base.json",
  "compilerOptions": {
    "rootDir": "src",
    "target": "es2024",
    "lib": ["es2025", "DOM"],
    "types": ["jest", "node"],
    "jsx": "react-jsx",
    "noEmit": true,
    "sourceMap": true,
    "strict": true,
    "paths": {"@admin-access": ["./src/features/admin-access/index.ts"]}
  },
  "include": ["src"]
}
`

func tsconfigStandard() protocol.StandardFileContent {
	return protocol.StandardFileContent{
		Project: "loader", Path: "apps/loader/tsconfig.json", Mode: protocol.StandardFile, Format: "json",
		Content: standardTsconfig, Recordable: []string{"compilerOptions.paths"},
	}
}

var loader = []protocol.Project{{Name: "loader", Root: "apps/loader"}}

func TestTheStandardReplacesTheFileAndKeepsOnlyTheImportPaths(t *testing.T) {
	root := t.TempDir()
	write(t, root, "smith.toml", "[workspace]\nname = \"acme\"\n")
	write(t, root, "apps/loader/tsconfig.json", loaderTsconfig)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}

	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("one difference, got %+v %v", a.Differences, err)
	}
	d := a.Differences[0]
	if len(d.Record) != 1 || strings.Join(d.Record[0].Path, ".") != "compilerOptions.paths" || d.ConfigFile != "tsconfig.json" {
		t.Errorf("only the import paths are recorded: %+v", d.Record)
	}
	want := []string{"compilerOptions.jsx", "compilerOptions.lib", "compilerOptions.noEmit", "compilerOptions.sourceMap", "compilerOptions.strict", "compilerOptions.target", "compilerOptions.types"}
	if !slices.Equal(d.Lost, want) {
		t.Errorf("every other option of the file is the standard's: %v", d.Lost)
	}
	if !strings.Contains(string(d.New), `"@admin-access"`) {
		t.Errorf("the new file keeps the import paths:\n%s", d.New)
	}
	for _, gone := range []string{"DOM", "jest", "noEmit", "sourceMap", "es2024", "strict"} {
		if strings.Contains(string(d.New), gone) {
			t.Errorf("the new file is the standard, without %s:\n%s", gone, d.New)
		}
	}

	if _, err := Apply(root, a.Differences, io.Discard); err != nil {
		t.Fatal(err)
	}
	toml := read(t, root, "smith.toml")
	if !strings.Contains(toml, `[projects.loader.config."tsconfig.json".compilerOptions]`) || !strings.Contains(toml, `paths = { "@admin-access" = ["./src/features/admin-access/index.ts"] }`) {
		t.Errorf("smith.toml records the import paths:\n%s", toml)
	}
	if read(t, root, "apps/loader/tsconfig.json.pre-smith") != loaderTsconfig {
		t.Error("the replaced file is kept as .pre-smith")
	}

	recorded := Recorded{"loader": {"tsconfig.json": {"compilerOptions": map[string]any{
		"paths": map[string]any{"@admin-access": []any{"./src/features/admin-access/index.ts"}},
	}}}}
	again, err := Collect(root, loader, res, recorded)
	if err != nil || len(again.Differences) != 0 {
		t.Fatalf("the standardized file is the standard: %+v %v", again.Differences, err)
	}
}

func TestAFileWithOnlyTheStandardsValuesIsTheSameWhateverItsLayout(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", `{"include": ["src"], "compilerOptions": {"types": ["node"], "rootDir": "src"}, "extends": "../../tsconfig.base.json"}`)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}
	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 0 {
		t.Fatalf("compared by value, not by text: %+v %v", a.Differences, err)
	}
}

func TestABuildKeyTheStandardDoesNotSetIsDropped(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", `{"extends": "../../tsconfig.base.json", "compilerOptions": {"rootDir": ".", "outDir": "out", "types": ["node"]}, "include": ["src"]}`)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}
	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("%+v %v", a.Differences, err)
	}
	if d := a.Differences[0]; !slices.Equal(d.Lost, []string{"compilerOptions.outDir", "compilerOptions.rootDir"}) || strings.Contains(string(d.New), "out") {
		t.Errorf("rootDir and outDir are the standard's: %v\n%s", d.Lost, d.New)
	}
}

func TestStandardScriptsAreSetAndTheProjectsOwnScriptsStay(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", standardTsconfig)
	write(t, root, "apps/loader/package.json", "{\n  \"name\": \"loader\",\n  \"scripts\": {\n    \"build\": \"tsc -p tsconfig.release.json\",\n    \"migrate\": \"node scripts/migrate.mjs\"\n  }\n}\n")
	res := protocol.StandardResult{
		Files:   []protocol.StandardFileContent{tsconfigStandard()},
		Scripts: []protocol.StandardScripts{{Project: "loader", Path: "apps/loader/package.json", Scripts: map[string]string{"build": "tsc -p tsconfig.build.json", "typecheck": "tsc --noEmit"}}},
	}
	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("the manifest differs: %+v %v", a.Differences, err)
	}
	var m struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(a.Differences[0].New, &m); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"build": "tsc -p tsconfig.build.json", "typecheck": "tsc --noEmit", "migrate": "node scripts/migrate.mjs"}
	if len(m.Scripts) != 3 || m.Scripts["build"] != want["build"] || m.Scripts["typecheck"] != want["typecheck"] || m.Scripts["migrate"] != want["migrate"] {
		t.Errorf("the stack's scripts take its commands and the others stay: %v", m.Scripts)
	}
	if a.Differences[0].Copy != "" || !strings.Contains(string(a.Differences[0].New), `"name": "loader"`) {
		t.Errorf("only the scripts key changes:\n%s", a.Differences[0].New)
	}
}

func TestAConfigFileTheStandardDoesNotHaveIsRemovedAndKept(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", standardTsconfig)
	write(t, root, "apps/loader/tsconfig.release.json", `{"extends": "./tsconfig.json"}`)
	write(t, root, "apps/loader/tsconfig.json.pre-smith", "an earlier copy")
	write(t, root, "apps/loader/host.json", "{}")
	write(t, root, "apps/loader/package.json", `{"scripts": {"release": "tsc -p tsconfig.release.json"}}`)
	res := protocol.StandardResult{
		Files:   []protocol.StandardFileContent{tsconfigStandard()},
		Configs: []protocol.StandardConfigs{{Project: "loader", Patterns: []string{"tsconfig*.json"}}},
	}
	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("one removal: %+v %v", a.Differences, err)
	}
	d := a.Differences[0]
	if !d.Remove || d.File.Path != "apps/loader/tsconfig.release.json" || d.Copy != "apps/loader/tsconfig.release.json.pre-smith" {
		t.Fatalf("the third tsconfig is removed with a copy: %+v", d)
	}
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0], `"release"`) {
		t.Errorf("a kept script that names the removed file is a warning: %v", a.Warnings)
	}
	if _, err := Apply(root, a.Differences, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "apps/loader/tsconfig.release.json")); !os.IsNotExist(err) {
		t.Error("the file is removed")
	}
	if read(t, root, "apps/loader/tsconfig.release.json.pre-smith") != `{"extends": "./tsconfig.json"}` || read(t, root, "apps/loader/host.json") != "{}" {
		t.Error("the copy holds the old file, and a file that is not config stays")
	}
}

func TestAProjectWithNoStandardIsLeftAlone(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.app.json", "{}")
	res := protocol.StandardResult{
		Scripts: []protocol.StandardScripts{{Project: "loader", Path: "apps/loader/package.json", Scripts: map[string]string{"lint": "eslint ."}}},
		Configs: []protocol.StandardConfigs{{Project: "loader", Patterns: []string{"tsconfig*.json"}}},
	}
	a, err := Collect(root, loader, res, nil)
	if err != nil || len(a.Differences) != 0 || !slices.Equal(a.NoStandard, []string{"loader"}) {
		t.Fatalf("a project no plugin gives config files for keeps its own: %+v %v", a, err)
	}
}
