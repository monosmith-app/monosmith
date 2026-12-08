package functions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestStandardIsWhatGenerateWrites(t *testing.T) {
	real := scaffolding.Installer
	defer func() { scaffolding.Installer = real }()
	scaffolding.Installer = func(string) error { return nil }
	ws := t.TempDir()
	p := New("1.0.0")
	_, _ = p.Describe(protocol.InitializeParams{WorkspaceRoot: ws})
	choices := []string{"azure-functions", "http-trigger", "node24"}
	if _, err := p.Generate(protocol.GenerateParams{Kind: protocol.ProjectApp, Name: "fn", Directory: "apps/fn", Choices: choices, Workspace: protocol.WorkspaceInfo{Name: "Acme", Scope: "acme"}}); err != nil {
		t.Fatal(err)
	}
	project := protocol.Project{Name: "fn", Kind: protocol.ProjectApp, Root: "apps/fn"}
	res, err := p.Standard(protocol.StandardParams{Projects: []protocol.Project{project}, Choices: map[string][]string{"fn": choices}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) == 0 {
		t.Fatal("a function app has a standard")
	}
	for _, f := range res.Files {
		got, err := os.ReadFile(filepath.Join(ws, filepath.FromSlash(f.Path)))
		if err != nil || string(got) != f.Content {
			t.Errorf("%s: the standard is the file smith add wrote (%v)", f.Path, err)
		}
	}
	project.Kind = protocol.ProjectLib
	res, _ = p.Standard(protocol.StandardParams{Projects: []protocol.Project{project}, Choices: map[string][]string{"fn": choices}})
	if len(res.Files) != 0 {
		t.Errorf("the functions plugin scaffolds apps only: %+v", res.Files)
	}
}
