package convertstandard

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const esm = `{"type": "module"}`

func TestAHostJSONIsAnAzureFunctionsApp(t *testing.T) {
	dir := project(t, map[string]string{"package.json": `{"type": "module", "engines": {"node": ">=22"}}`, "host.json": "{}", "tsconfig.json": "{}"})
	d, unfit := DetectNode(dir, []byte(`{"devDependencies": {"vitest": "^3"}}`), "jest")
	want := []string{"azure-functions", "http-trigger", "node22", "eslint", "jest"}
	if unfit != "" || !slices.Equal(d.Choices, want) || d.Why != "host.json" {
		t.Fatalf("choices %v (%s), unfit %q; want %v", d.Choices, d.Why, unfit, want)
	}
}

func TestAWebFrameworkIsReadFromTheProjectOrFromTheRootWithItsSources(t *testing.T) {
	own := project(t, map[string]string{"package.json": `{"type": "module", "dependencies": {"vue": "^3"}}`, "tsconfig.json": "{}"})
	if d, _ := DetectNode(own, nil, "vitest"); !slices.Equal(d.Choices, []string{"vue", "eslint", "vitest"}) {
		t.Fatalf("a framework in the project's own package.json: %v", d.Choices)
	}
	root := []byte(`{"dependencies": {"react": "^19"}, "devDependencies": {"jest": "^30"}}`)
	nx := project(t, map[string]string{"package.json": esm, "index.html": "", "src/main.tsx": ""})
	if d, _ := DetectNode(nx, root, "keep"); !slices.Equal(d.Choices, []string{"react", "eslint", "jest"}) {
		t.Fatalf("a framework at the root, with an index.html and .tsx sources: %v", d.Choices)
	}
	api := project(t, map[string]string{"package.json": esm, "src/main.ts": ""})
	if d, _ := DetectNode(api, root, "keep"); d.Stack != "node-jest" || d.Choices != nil {
		t.Fatalf("react at the root does not make an API a web app: %+v", d)
	}
}

func TestAPlainProjectTakesTheBuiltInStackOfItsTestRunner(t *testing.T) {
	for runner, stack := range map[string]string{"jest": "node-jest", "vitest": "node-vitest", "keep": "node-ts"} {
		dir := project(t, map[string]string{"package.json": esm, "tsconfig.json": "{}"})
		if d, unfit := DetectNode(dir, nil, runner); unfit != "" || d.Stack != stack {
			t.Errorf("--test %s: stack %q, unfit %q; want %s", runner, d.Stack, unfit, stack)
		}
	}
	own := project(t, map[string]string{"package.json": esm, "tsconfig.json": "{}", "vitest.config.ts": ""})
	if d, _ := DetectNode(own, []byte(`{"devDependencies": {"jest": "^30"}}`), "keep"); d.Stack != "node-vitest" {
		t.Errorf("the project's own config wins over the root's packages: %q", d.Stack)
	}
}

func TestAProjectTheStandardDoesNotFitSaysWhy(t *testing.T) {
	js := project(t, map[string]string{"package.json": esm, "build.js": ""})
	if _, unfit := DetectNode(js, nil, "jest"); unfit != "not TypeScript" {
		t.Errorf("a JavaScript project: %q", unfit)
	}
	cjs := project(t, map[string]string{"package.json": `{}`, "tsconfig.json": "{}", "host.json": "{}"})
	if _, unfit := DetectNode(cjs, nil, "jest"); unfit != `CommonJS (no "type": "module" in package.json)` {
		t.Errorf("a CommonJS project: %q", unfit)
	}
}
