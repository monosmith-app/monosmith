//go:build e2e

package goldenpath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConvertTurborepoFullLevel converts the pnpm Turborepo of
// testdata/turborepo-pnpm at the full level, after giving it the leftovers of
// a Rollup build: the plan names them and the flags that apply it, a run
// without a terminal refuses to change anything, and --yes removes the
// config, takes the package out of package.json, and leaves a workspace that
// builds and tests.
func TestConvertTurborepoFullLevel(t *testing.T) {
	base := t.TempDir()
	w := &workspace{t: t, bin: buildSmith(t, base), dir: filepath.Join(base, "turbo"), env: identity()}
	copyTree(t, filepath.Join("testdata", "turborepo-pnpm"), w.dir)
	if err := os.WriteFile(filepath.Join(w.dir, "packages", "util", "rollup.config.cjs"), []byte("module.exports = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := w.read("package.json")
	root = strings.Replace(root, `"devDependencies": {`, `"devDependencies": {
    "rollup": "^4.14.0",`, 1)
	if err := os.WriteFile(filepath.Join(w.dir, "package.json"), []byte(root), 0o644); err != nil {
		t.Fatal(err)
	}
	w.git("init", "-q", "-b", "main")
	w.git("add", "-A")
	w.git("commit", "-qm", "chore: turborepo with a rollup leftover", "--no-verify")

	plan := w.smith(true, "convert", "--level", "full", "--build", "smith", "--dry-run")
	for _, want := range []string{
		"Full conversion: smith becomes the only tool",
		"Remove 1 build package and 1 build config file of the old build",
		"rollup.config.cjs",
		"smith convert --level full --lint keep --test",
		"Nothing changed (dry run)",
	} {
		if !strings.Contains(plan, want) {
			t.Fatalf("plan lacks %q:\n%s", want, plan)
		}
	}

	// Without a terminal and without --yes nothing may change.
	out := w.smith(false, "convert", "--level", "full")
	if !strings.Contains(out, "needs a terminal: nothing was changed") || !strings.Contains(out, "--yes") {
		t.Fatalf("a run that cannot ask must say so and name the flags:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(w.dir, "smith.toml")); err == nil {
		t.Fatal("the refused run changed the workspace")
	}

	w.smith(true, "convert", "--level", "full", "--build", "smith", "--yes")
	if _, err := os.Stat(filepath.Join(w.dir, "packages", "util", "rollup.config.cjs")); err == nil {
		t.Fatal("the Rollup config must be gone")
	}
	if got := w.read("package.json"); strings.Contains(got, "rollup") {
		t.Fatalf("package.json still depends on rollup:\n%s", got)
	}
	if out := w.smith(true, "run", "build", "test"); !strings.Contains(out, "tasks succeeded") {
		t.Fatal(out)
	}
}

// A full conversion with smith's configuration (the default) gives each
// TypeScript project the stack its files show and the standard's files, keeps
// what it replaces as .pre-smith, and leaves a JavaScript project alone.
func TestConvertFullLevelAppliesTheStandard(t *testing.T) {
	base := t.TempDir()
	w := &workspace{t: t, bin: buildSmith(t, base), dir: filepath.Join(base, "turbo"), env: identity()}
	copyTree(t, filepath.Join("testdata", "turborepo-pnpm"), w.dir)
	for rel, content := range map[string]string{
		"tsconfig.base.json": `{"compilerOptions": {"target": "es2022", "module": "commonjs", "strict": true}}` + "\n",
		"apps/fn/host.json":  `{"version": "2.0"}` + "\n",
		"apps/fn/package.json": `{
  "name": "@acme/fn",
  "private": true,
  "type": "module",
  "version": "0.0.0",
  "main": "dist/functions.js",
  "scripts": {"build": "tsc -p tsconfig.json", "test": "jest", "deploy:old": "echo deploy"},
  "dependencies": {"@azure/functions": "^4.5.0"},
  "devDependencies": {"jest": "^30.0.0", "typescript": "^5.6.0"}
}
`,
		"apps/fn/tsconfig.json":         `{"extends": "../../tsconfig.base.json", "compilerOptions": {"outDir": "dist", "noUnusedLocals": true}}` + "\n",
		"apps/fn/src/functions.ts":      "export const greet = (name: string): string => `hello ${name}`\n",
		"apps/fn/src/functions.spec.ts": "import { greet } from './functions.js'\n\ntest('greets', () => {\n  expect(greet('a')).toBe('hello a')\n})\n",
	} {
		full := filepath.Join(w.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w.git("init", "-q", "-b", "main")
	w.git("add", "-A")
	w.git("commit", "-qm", "chore: turborepo with a function app", "--no-verify")

	if plan := w.smith(true, "convert", "--level", "full", "--dry-run"); !strings.Contains(plan, "● Give each project its stack and smith's standard configuration") || !strings.Contains(plan, "--config smith --yes") {
		t.Fatalf("the plan must name the standard step and the flag:\n%s", plan)
	}
	out := w.smith(true, "convert", "--level", "full", "--yes")
	for _, want := range []string{
		"fn  stack azure-functions-http-trigger-node24-eslint-jest  (host.json)",
		"web (not TypeScript)",
		"tsconfig.base.json (yours kept as tsconfig.base.json.pre-smith)",
		"drops scripts.deploy:old",
		"eslint.config.mjs (new)",
		"✓ Standard applied:",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the output lacks %q:\n%s", want, out)
		}
	}
	if got := w.read("tsconfig.base.json"); !strings.Contains(got, `"extends": "@monosmith/tsconfig/node.json"`) || strings.Contains(got, "commonjs") {
		t.Fatalf("the root base must be a new workspace's:\n%s", got)
	}
	if got := w.read("apps/fn/package.json.pre-smith"); !strings.Contains(got, "deploy:old") {
		t.Fatalf("the manifest that lost a script must be kept:\n%s", got)
	}
	if got := w.read("apps/web/package.json"); !strings.Contains(got, `"build": "node build.js"`) {
		t.Fatalf("a JavaScript project keeps its scripts:\n%s", got)
	}
	if out := w.smith(true, "run", "build", "test", "lint"); !strings.Contains(out, "tasks succeeded") {
		t.Fatal(out)
	}
}
