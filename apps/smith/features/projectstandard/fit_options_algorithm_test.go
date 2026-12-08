package projectstandard

import (
	"io"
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

// loaderTsconfig is a project tsconfig with choices of its own (lib, types,
// jsx), options the build owns (noEmit, sourceMap) and options the
// workspace's base gives (target, strict).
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
    "strict": true
  },
  "include": ["src"]
}
`

func tsconfigStandard() protocol.StandardFileContent {
	return protocol.StandardFileContent{
		Project: "loader", Path: "apps/loader/tsconfig.json", Mode: protocol.StandardFile, Format: "json",
		Content:    standardTsconfig,
		Owned:      []string{"compilerOptions.rootDir", "compilerOptions.noEmit", "compilerOptions.sourceMap", "compilerOptions.outDir"},
		Recordable: []string{"compilerOptions.lib", "compilerOptions.types", "compilerOptions.jsx", "include"},
	}
}

func TestAProjectsChoicesAreRecordedOwnedKeysStayAndTheRestIsDropped(t *testing.T) {
	root := t.TempDir()
	write(t, root, "smith.toml", "[workspace]\nname = \"acme\"\n")
	write(t, root, "apps/loader/tsconfig.json", loaderTsconfig)
	projects := []protocol.Project{{Name: "loader", Root: "apps/loader"}}
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}

	a, err := Collect(root, projects, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("one difference, got %+v %v", a.Differences, err)
	}
	d := a.Differences[0]
	var recorded []string
	for _, o := range d.Record {
		recorded = append(recorded, strings.Join(o.Path, "."))
	}
	if !slices.Equal(recorded, []string{"compilerOptions.lib", "compilerOptions.types", "compilerOptions.jsx"}) {
		t.Errorf("the project's choices are recorded: %v", recorded)
	}
	if !slices.Equal(d.Lost, []string{"compilerOptions.strict", "compilerOptions.target"}) {
		t.Errorf("only what is neither a choice nor owned is dropped: %v", d.Lost)
	}
	if d.Safe() || d.ConfigFile != "tsconfig.json" {
		t.Errorf("a file that drops options is not safe: %+v", d)
	}
	for _, want := range []string{`"DOM"`, `"jest"`, `"jsx": "react-jsx"`, `"noEmit": true`, `"sourceMap": true`} {
		if !strings.Contains(string(d.New), want) {
			t.Errorf("the new file keeps %s:\n%s", want, d.New)
		}
	}
	if strings.Contains(string(d.New), "es2024") || strings.Contains(string(d.New), "strict") {
		t.Errorf("the new file drops target and strict:\n%s", d.New)
	}

	if _, err := Apply(root, a.Differences, io.Discard); err != nil {
		t.Fatal(err)
	}
	toml := read(t, root, "smith.toml")
	for _, want := range []string{`[projects.loader.config."tsconfig.json".compilerOptions]`, `lib = ["es2025", "DOM"]`, `types = ["jest", "node"]`, `jsx = "react-jsx"`} {
		if !strings.Contains(toml, want) {
			t.Errorf("smith.toml records %s:\n%s", want, toml)
		}
	}
	if read(t, root, "apps/loader/tsconfig.json.pre-smith") != loaderTsconfig {
		t.Error("the replaced file is kept as .pre-smith")
	}

	// Once recorded, the standard with the recorded options is the file.
	recordedOptions := Recorded{"loader": {"tsconfig.json": {"compilerOptions": map[string]any{
		"lib": []any{"es2025", "DOM"}, "types": []any{"jest", "node"}, "jsx": "react-jsx",
	}}}}
	again, err := Collect(root, projects, res, recordedOptions)
	if err != nil || len(again.Differences) != 0 {
		t.Fatalf("the standardized file is the standard: %+v %v", again.Differences, err)
	}
}

func TestAFileWithOnlyTheStandardsValuesIsTheSameWhateverItsLayout(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", `{"include": ["src"], "compilerOptions": {"types": ["node"], "rootDir": "src"}, "extends": "../../tsconfig.base.json"}`)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}
	a, err := Collect(root, []protocol.Project{{Name: "loader", Root: "apps/loader"}}, res, nil)
	if err != nil || len(a.Differences) != 0 {
		t.Fatalf("compared by value, not by text: %+v %v", a.Differences, err)
	}
}

func TestAFileThatOnlyLacksStandardKeysIsSafe(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", `{"extends": "../../tsconfig.base.json", "compilerOptions": {"outDir": "../../dist/apps/loader"}}`)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}
	a, err := Collect(root, []protocol.Project{{Name: "loader", Root: "apps/loader"}}, res, nil)
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("%+v %v", a.Differences, err)
	}
	if d := a.Differences[0]; !d.Safe() || len(d.Record) != 0 || !strings.Contains(string(d.New), `"outDir": "../../dist/apps/loader"`) {
		t.Errorf("an owned key stays and nothing is dropped: %+v\n%s", d, d.New)
	}
}

func TestAProjectWhoseFileRecordsOptionsIsFixedBySmithStandardize(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", loaderTsconfig)
	projects := []protocol.Project{{Name: "loader", Root: "apps/loader"}}
	a, err := Collect(root, projects, protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := Findings(a)
	if len(f) != 1 || f[0].Fix == nil || len(f[0].Fix.Files) != 0 || len(f[0].Fix.Steps) != 1 {
		t.Fatalf("one finding whose fix runs a step: %+v", f)
	}
	if got := strings.Join(f[0].Fix.Steps[0].Argv, " "); got != "smith standardize loader --yes" {
		t.Errorf("the fix runs smith standardize on the project: %s", got)
	}
	if !strings.Contains(f[0].Problem, "drops compilerOptions.strict, compilerOptions.target") {
		t.Errorf("the problem says what is dropped: %s", f[0].Problem)
	}
}

func TestAnOwnedKeyTheFileLeavesOutStaysOut(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/loader/tsconfig.json", `{"extends": "../../tsconfig.base.json", "compilerOptions": {"types": ["node"]}, "include": ["src"]}`)
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{tsconfigStandard()}}
	a, err := Collect(root, []protocol.Project{{Name: "loader", Root: "apps/loader"}}, res, nil)
	if err != nil || len(a.Differences) != 0 {
		t.Fatalf("a file without rootDir already has the standard's shape: %+v %v", a.Differences, err)
	}
}
