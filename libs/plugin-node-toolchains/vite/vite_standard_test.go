package vite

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
	choices := []string{"react"}
	if _, err := p.Generate(protocol.GenerateParams{Kind: protocol.ProjectApp, Name: "web", Directory: "apps/web", Choices: choices, Workspace: protocol.WorkspaceInfo{Name: "Acme", Scope: "acme"}}); err != nil {
		t.Fatal(err)
	}
	res, err := p.Standard(protocol.StandardParams{
		Projects: []protocol.Project{{Name: "web", Kind: protocol.ProjectApp, Root: "apps/web"}},
		Choices:  map[string][]string{"web": choices},
	})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range res.Files {
		found = found || f.Path == "apps/web/vite.config.ts"
		got, err := os.ReadFile(filepath.Join(ws, filepath.FromSlash(f.Path)))
		if err != nil || string(got) != f.Content {
			t.Errorf("%s: the standard is the file smith add wrote (%v)", f.Path, err)
		}
	}
	if !found {
		t.Errorf("a Vite app's standard has its vite.config.ts: %+v", res.Files)
	}
	res, _ = p.Standard(protocol.StandardParams{Projects: []protocol.Project{{Name: "web", Kind: protocol.ProjectApp, Root: "apps/web"}}})
	if len(res.Files) != 0 {
		t.Errorf("without its stack's choices, vite has no standard for a project: %+v", res.Files)
	}
}
