package typescript

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestStandardIsWhatGenerateWrites(t *testing.T) {
	scaffolding.Installer = func(string) error { return nil }
	ws := t.TempDir()
	p := New("1.0.0")
	_, _ = p.Describe(protocol.InitializeParams{WorkspaceRoot: ws})
	if _, err := p.Generate(protocol.GenerateParams{Kind: protocol.ProjectLib, Name: "core", Directory: "libs/core", Stack: "node-ts", Workspace: protocol.WorkspaceInfo{Name: "Acme", Scope: "acme"}}); err != nil {
		t.Fatal(err)
	}
	res, err := p.Standard(protocol.StandardParams{Projects: []protocol.Project{{Name: "core", Kind: protocol.ProjectLib, Root: "libs/core", Stack: "node-ts"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) == 0 {
		t.Fatal("a TypeScript project has a standard")
	}
	for _, f := range res.Files {
		got, err := os.ReadFile(filepath.Join(ws, filepath.FromSlash(f.Path)))
		if err != nil || string(got) != f.Content {
			t.Errorf("%s: the standard is the file smith add wrote (%v)\nstandard:\n%s\nwritten:\n%s", f.Path, err, f.Content, got)
		}
	}
	if len(res.Scripts) != 1 || res.Scripts[0].Scripts["typecheck"] == "" {
		t.Errorf("the standard scripts come from the template's package.json: %+v", res.Scripts)
	}
}
