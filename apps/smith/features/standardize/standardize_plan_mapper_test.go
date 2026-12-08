package standardize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/features/operationplan"
	"github.com/monosmith-app/monosmith/apps/smith/features/projectstandard"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestThePlanShowsWhatSmithTomlRecordsAndWhatEachFileDrops(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "smith.toml"), []byte("[workspace]\nname = \"acme\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "apps", "loader"), 0o755); err != nil {
		t.Fatal(err)
	}
	d := projectstandard.Difference{
		File:       protocol.StandardFileContent{Project: "loader", Path: "apps/loader/tsconfig.json", Mode: protocol.StandardFile, Format: "json"},
		Exists:     true,
		Old:        []byte("{\"compilerOptions\": {\"target\": \"es2024\", \"lib\": [\"DOM\"]}}\n"),
		New:        []byte("{\"compilerOptions\": {\"lib\": [\"DOM\"]}}\n"),
		Copy:       "apps/loader/tsconfig.json.pre-smith",
		ConfigFile: "tsconfig.json",
		Record:     []projectstandard.Option{{Path: []string{"compilerOptions", "lib"}, Value: []any{"DOM"}}},
		Lost:       []string{"compilerOptions.target"},
	}
	plan, err := OperationPlan(root, Plan{Differences: []projectstandard.Difference{d}})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Title != "bring the configuration of loader to smith's standard" || len(plan.Groups) != 2 {
		t.Fatalf("smith.toml first, then the files: %+v", plan)
	}
	toml := plan.Groups[0].Lines[0]
	if toml.Path != "smith.toml" || !strings.Contains(toml.Diff, `+lib = ["DOM"]`) {
		t.Errorf("smith.toml shows the option it records: %+v", toml)
	}
	file := plan.Groups[1].Lines[0]
	if file.Action != operationplan.Change || !strings.Contains(file.Note, "drops compilerOptions.target") || !strings.Contains(file.Note, ".pre-smith") || file.Diff == "" {
		t.Errorf("each file says what it drops and where yours is kept: %+v", file)
	}
	if got := (Plan{Differences: []projectstandard.Difference{d, {File: protocol.StandardFileContent{Path: "tsconfig.base.json"}}}}).Projects(); len(got) != 1 || got[0] != "loader" {
		t.Errorf("the workspace's own files are no project: %v", got)
	}
}
