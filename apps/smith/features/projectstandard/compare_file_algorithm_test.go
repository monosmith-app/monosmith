package projectstandard

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const exportsValue = `{".": {"source": "./src/index.ts", "types": "./dist/index.d.ts", "default": "./dist/index.js"}}`

func keysStandard() protocol.StandardFileContent {
	return protocol.StandardFileContent{
		Project: "models", Path: "libs/models/package.json", Mode: protocol.StandardKeys, Format: "json",
		Keys:   map[string]json.RawMessage{"exports": json.RawMessage(exportsValue)},
		Reason: "Ctrl+click opens the source.",
	}
}

func TestCompare(t *testing.T) {
	var root string
	beforeEach := func() { root = t.TempDir() }

	t.Run("a whole file that differs is replaced and kept as .pre-smith", func(t *testing.T) {
		beforeEach()
		write(t, root, "libs/a/tsconfig.json", `{"compilerOptions": {"outDir": "x"}}`)
		write(t, root, "libs/a/tsconfig.json.pre-smith", "an earlier copy")
		f := protocol.StandardFileContent{Project: "a", Path: "libs/a/tsconfig.json", Mode: protocol.StandardFile, Content: "{}\n"}
		d, differs, err := Compare(root, f)
		if err != nil || !differs {
			t.Fatalf("differs %v err %v", differs, err)
		}
		if d.Copy != "libs/a/tsconfig.json.pre-smith-2" || string(d.New) != "{}\n" || strings.Contains(string(d.New), "Generated") {
			t.Fatalf("an earlier copy is never overwritten and no header is written: %+v", d)
		}
	})

	t.Run("a whole file as the standard has it is no difference", func(t *testing.T) {
		beforeEach()
		write(t, root, "libs/a/tsconfig.json", "{}\r\n")
		f := protocol.StandardFileContent{Project: "a", Path: "libs/a/tsconfig.json", Mode: protocol.StandardFile, Content: "{}\n"}
		if _, differs, err := Compare(root, f); err != nil || differs {
			t.Fatalf("line endings are not a difference: %v %v", differs, err)
		}
	})

	t.Run("keys are set in place, keeping their order and every other key", func(t *testing.T) {
		beforeEach()
		write(t, root, "libs/models/package.json", "{\n  \"name\": \"@quotes/models\",\n  \"main\": \"./dist/index.js\"\n}\n")
		d, differs, err := Compare(root, keysStandard())
		if err != nil || !differs || d.Copy != "" {
			t.Fatalf("differs %v err %v copy %q", differs, err, d.Copy)
		}
		got := string(d.New)
		if !strings.Contains(got, `"name": "@quotes/models"`) || strings.Index(got, `"source"`) > strings.Index(got, `"default"`) {
			t.Fatalf("other keys stay and the conditions keep their order:\n%s", got)
		}
		write(t, root, "libs/models/package.json", got)
		if _, differs, err := Compare(root, keysStandard()); err != nil || differs {
			t.Fatalf("once written it is the standard: %v %v", differs, err)
		}
	})

	t.Run("an exports map in another order differs", func(t *testing.T) {
		beforeEach()
		write(t, root, "libs/models/package.json", `{"exports": {".": {"default": "./dist/index.js", "types": "./dist/index.d.ts", "source": "./src/index.ts"}}}`)
		if _, differs, err := Compare(root, keysStandard()); err != nil || !differs {
			t.Fatalf("order is meaning in exports: %v %v", differs, err)
		}
	})

	t.Run("a path outside the workspace is refused", func(t *testing.T) {
		beforeEach()
		f := protocol.StandardFileContent{Path: "../elsewhere.json", Mode: protocol.StandardFile, Content: "{}"}
		if _, _, err := Compare(root, f); err == nil {
			t.Fatal("want a refusal")
		}
	})
}

func TestCollectAndApply(t *testing.T) {
	root := t.TempDir()
	write(t, root, "libs/models/package.json", `{"name": "@quotes/models", "types": "./dist/index.d.ts"}`)
	write(t, root, "libs/models/tsconfig.json", `{"compilerOptions": {"outDir": "x"}}`)
	projects := []protocol.Project{{Name: "models", Root: "libs/models"}, {Name: "web", Root: "apps/web"}}
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{
		keysStandard(),
		{Project: "models", Path: "libs/models/tsconfig.json", Mode: protocol.StandardFile, Content: "{}\n", Reason: "One tsconfig shape."},
		{Project: "stranger", Path: "libs/stranger/tsconfig.json", Mode: protocol.StandardFile, Content: "{}\n"},
	}}
	a, err := Collect(root, projects, res, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Differences) != 2 || len(a.NoStandard) != 1 || a.NoStandard[0] != "web" {
		t.Fatalf("a project not asked about is left out, and web has no standard: %+v", a)
	}
	written, err := Apply(root, a.Differences, nil, io.Discard)
	if err != nil || len(written) != 3 {
		t.Fatalf("%v %v", written, err)
	}
	if read(t, root, "libs/models/tsconfig.json.pre-smith") != `{"compilerOptions": {"outDir": "x"}}` || read(t, root, "libs/models/tsconfig.json") != "{}\n" {
		t.Fatal("the copy holds the old file and the file the standard")
	}
	again, err := Collect(root, projects, res, nil, nil)
	if err != nil || len(again.Differences) != 0 {
		t.Fatalf("applied, nothing differs: %+v %v", again.Differences, err)
	}
}

func TestAFileTheProjectOwnsIsNeitherReplacedNorRemoved(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/web/vite.config.ts", "// mine\n")
	write(t, root, "apps/web/vite.documentation.ts", "// mine too\n")
	projects := []protocol.Project{{Name: "web", Root: "apps/web"}}
	res := protocol.StandardResult{
		Files:   []protocol.StandardFileContent{{Project: "web", Path: "apps/web/vite.config.ts", Mode: protocol.StandardFile, Content: "// standard\n"}},
		Configs: []protocol.StandardConfigs{{Project: "web", Patterns: []string{"vite.config.*", "vite.*.ts"}}},
	}
	owned := map[string]bool{"apps/web/vite.config.ts": true, "apps/web/vite.documentation.ts": true}
	a, err := Collect(root, projects, res, nil, owned)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Differences) != 0 {
		t.Errorf("an owned file stays as it is: %+v", a.Differences)
	}
	if len(a.Owned) != 1 || a.Owned[0] != "apps/web/vite.config.ts" {
		t.Errorf("the owned standard file is named: %v", a.Owned)
	}
}

func TestTheStandardAddsOnlyTheDevDependenciesTheRootLacks(t *testing.T) {
	root := t.TempDir()
	write(t, root, "package.json", `{"name": "acme", "devDependencies": {"typescript": "5.0.0", "npm-run-all": "^4.1.5"}, "dependencies": {"azurite": "^3.0.0"}}`)
	write(t, root, "apps/fn/tsconfig.json", "{}\n")
	projects := []protocol.Project{{Name: "fn", Root: "apps/fn"}}
	res := protocol.StandardResult{
		Files:           []protocol.StandardFileContent{{Project: "fn", Path: "apps/fn/tsconfig.json", Mode: protocol.StandardFile, Format: "json", Content: "{}\n"}},
		DevDependencies: []protocol.StandardDependencies{{Project: "fn", Path: "package.json", Packages: map[string]string{"typescript": "~6.0.0", "azurite": "^3.38.0", "npm-run-all2": "^9.1.0", "tsc-alias": "^1.9.12"}}},
	}
	a, err := Collect(root, projects, res, nil, nil)
	if err != nil || len(a.Differences) != 1 || a.Differences[0].File.Path != "package.json" {
		t.Fatalf("the root manifest gets the missing package: %+v %v", a.Differences, err)
	}
	got := string(a.Differences[0].New)
	if strings.Contains(got, "npm-run-all2") {
		t.Errorf("npm-run-all gives run-p already: %s", got)
	}
	if !strings.Contains(got, `"tsc-alias": "^1.9.12"`) || !strings.Contains(got, `"typescript": "5.0.0"`) || strings.Contains(got, `"azurite": "^3.38.0"`) {
		t.Errorf("a package the root has keeps its version, a missing one is added:\n%s", got)
	}
}

func TestAKeyTheProjectOwnsIsKeptInItsFile(t *testing.T) {
	root := t.TempDir()
	write(t, root, "apps/web/package.json", `{"name": "web", "jest": {"testEnvironment": "jsdom"}, "type": "commonjs"}`)
	write(t, root, "apps/web/tsconfig.json", "{}\n")
	projects := []protocol.Project{{Name: "web", Root: "apps/web"}}
	res := protocol.StandardResult{Files: []protocol.StandardFileContent{{Project: "web", Path: "apps/web/tsconfig.json", Mode: protocol.StandardFile, Format: "json", Content: "{}\n"}, {Project: "web", Path: "apps/web/package.json", Mode: protocol.StandardKeys, Format: "json", Keys: map[string]json.RawMessage{
		"jest": json.RawMessage(`{"testEnvironment":"node"}`), "type": json.RawMessage(`"module"`),
	}}}}
	a, err := Collect(root, projects, res, nil, map[string]bool{"apps/web/package.json#jest": true})
	if err != nil || len(a.Differences) != 1 {
		t.Fatalf("the other key still becomes the standard: %+v %v", a.Differences, err)
	}
	got := string(a.Differences[0].New)
	if !strings.Contains(got, `"jsdom"`) || !strings.Contains(got, `"module"`) || len(a.Owned) != 1 {
		t.Errorf("the owned key keeps its value, the other changes:\n%s %v", got, a.Owned)
	}
}
