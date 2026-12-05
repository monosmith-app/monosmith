package defaultconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// convertedWorkspace is a package as smith convert leaves an Nx library: an
// esbuild bundle and declarations under dist/src, a tsconfig.lib.json and a
// tsconfig.spec.json, and a jest.config.cts on a local preset.
func convertedWorkspace(t *testing.T) (string, protocol.Project) {
	ws := t.TempDir()
	write(t, ws, "package.json", `{"name": "acme", "devDependencies": {"jest": "^30.5.2"}}`)
	write(t, ws, "tsconfig.base.json", `{"compilerOptions": {"composite": true, "emitDeclarationOnly": true, "module": "nodenext", "target": "es2025", "lib": ["ESNext"], "noUnusedLocals": true, "customConditions": ["source"]}}`)
	write(t, ws, "tsconfig.json", `{"files": [], "references": [{"path": "./packages/kit"}]}`)
	write(t, ws, "jest.preset.js", "module.exports = { ...require('@monosmith/jest-preset'), setupFilesAfterEnv: [require.resolve('./jest.setup.cjs')] }\n")
	write(t, ws, "packages/kit/package.json", `{
  "name": "@acme/kit",
  "type": "module",
  "main": "./dist/index.esm.js",
  "types": "./dist/src/index.d.ts",
  "exports": {"./package.json": "./package.json", ".": {"types": "./dist/src/index.d.ts", "import": "./dist/index.esm.js"}},
  "scripts": {
    "build": "esbuild src/index.ts --bundle --outfile=dist/index.esm.js && tsc -p tsconfig.lib.json --declarationDir dist/src && smith declaration-specifiers dist/src && esbuild bin/kit.js --outfile=dist/bin/kit.js",
    "test": "jest",
    "typecheck": "tsc --build tsconfig.json --emitDeclarationOnly"
  }
}
`)
	write(t, ws, "packages/kit/tsconfig.lib.json", `{"compilerOptions": {"rootDir": "src", "declarationDir": "dist/src", "module": "esnext"}, "include": ["src/**/*.ts"]}`)
	write(t, ws, "packages/kit/tsconfig.spec.json", `{"compilerOptions": {"types": ["jest", "node"]}}`)
	write(t, ws, "packages/kit/.spec.swcrc", `{}`)
	write(t, ws, "packages/kit/jest.config.cts", `module.exports = {
  displayName: '@acme/kit',
  preset: '../../jest.preset.js',
  testEnvironment: 'node',
  setupFiles: ['<rootDir>/test-setup.ts'],
  clearMocks: true,
  coverageDirectory: 'test-output/jest/coverage'
}
`)
	write(t, ws, "packages/kit/src/index.ts", "export { greet } from './greeting'\nexport { Level } from './level/level.enum'\n")
	write(t, ws, "packages/kit/src/greeting/index.ts", "export { greet } from './greet.use-case.js'\n")
	write(t, ws, "packages/kit/src/greeting/greet.use-case.ts", "export const greet = (n: string) => n\n")
	write(t, ws, "packages/kit/src/greeting/greet.use-case.test.ts", "import { greet } from '..'\nimport data from './fixtures/data.json'\n")
	write(t, ws, "packages/kit/src/level/level.enum.ts", "export enum Level { Low }\n")
	return ws, protocol.Project{Name: "kit", Root: "packages/kit", Kind: protocol.ProjectPackage}
}

func fixFiles(t *testing.T, f protocol.Finding) map[string]protocol.FileEdit {
	t.Helper()
	if f.Fix == nil {
		t.Fatalf("no fix: %+v", f)
	}
	out := map[string]protocol.FileEdit{}
	for _, e := range f.Fix.Files {
		out[e.Path] = e
	}
	return out
}

func TestAConvertedPackageMovesToTheDefaultConfig(t *testing.T) {
	ws, p := convertedWorkspace(t)
	f, ok := CheckDefaultConfig(ws, p)
	if !ok || f.OK || f.Fix.Description != FixDescription {
		t.Fatalf("finding %+v", f)
	}
	files := fixFiles(t, f)
	for _, gone := range []string{"jest.config.cts", "tsconfig.lib.json", "tsconfig.spec.json", ".spec.swcrc"} {
		if !files["packages/kit/"+gone].Delete {
			t.Errorf("%s is not deleted: %v", gone, files)
		}
	}
	var pkg struct {
		Main    *string
		Types   *string
		Exports any
		Scripts map[string]string
		Jest    map[string]any
	}
	if err := json.Unmarshal([]byte(files["packages/kit/package.json"].Content), &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Main != nil || pkg.Types != nil || pkg.Exports != "./src/index.ts" {
		t.Errorf("entry fields %+v", pkg)
	}
	if want := DefaultBuild + " && esbuild bin/kit.js --outfile=dist/bin/kit.js"; pkg.Scripts["build"] != want {
		t.Errorf("the bin bundle must stay after the default build: %q", pkg.Scripts["build"])
	}
	if pkg.Scripts["typecheck"] != "tsc -p tsconfig.json --noEmit" {
		t.Errorf("typecheck %q", pkg.Scripts["typecheck"])
	}
	after, before := fmt.Sprint(pkg.Jest["setupFilesAfterEnv"]), fmt.Sprint(pkg.Jest["setupFiles"])
	if after != "[<rootDir>/../../jest.setup.cjs]" || before != "[<rootDir>/test-setup.ts]" || pkg.Jest["clearMocks"] != true {
		t.Errorf("the setup of the package and of its preset must stay: %v", pkg.Jest)
	}
	if !strings.Contains(files["packages/kit/tsconfig.json"].Content, `"types": ["node", "jest"]`) {
		t.Errorf("tsconfig.json %q", files["packages/kit/tsconfig.json"].Content)
	}
	if !strings.Contains(files["packages/kit/tsconfig.build.json"].Content, `"src/**/*.test.ts"`) {
		t.Errorf("the build must leave the tests out: %q", files["packages/kit/tsconfig.build.json"].Content)
	}
	index := files["packages/kit/src/index.ts"].Content
	if !strings.Contains(index, "'./greeting/index.ts'") || !strings.Contains(index, "'./level/level.enum.ts'") {
		t.Errorf("index.ts %q", index)
	}
	if got := files["packages/kit/src/greeting/index.ts"].Content; !strings.Contains(got, "'./greet.use-case.ts'") {
		t.Errorf("a .js specifier must name the .ts file: %q", got)
	}
	spec := files["packages/kit/src/greeting/greet.use-case.test.ts"].Content
	if !strings.Contains(spec, "from '../index.ts'") || !strings.Contains(spec, "data.json' with { type: 'json' }") {
		t.Errorf("test %q", spec)
	}
}

func TestADefaultPackageHasNothingToMove(t *testing.T) {
	ws, p := convertedWorkspace(t)
	f, _ := CheckDefaultConfig(ws, p)
	for _, e := range f.Fix.Files {
		target := filepath.Join(ws, filepath.FromSlash(e.Path))
		if e.Delete {
			_ = os.Remove(target)
			continue
		}
		write(t, ws, e.Path, e.Content)
	}
	if again, ok := CheckDefaultConfig(ws, p); !ok || !again.OK {
		t.Fatalf("after the fix the package is default: %+v", again)
	}
}

func TestTheMoveRefusesWhatItCannotCarry(t *testing.T) {
	ws, p := convertedWorkspace(t)
	write(t, ws, "packages/kit/package.json", `{"name": "@acme/kit", "exports": {".": "./dist/index.js", "./xlsx": "./dist/xlsx.js"}, "scripts": {"test": "jest"}}`)
	f, _ := CheckDefaultConfig(ws, p)
	if f.OK || f.Fix != nil || !strings.Contains(f.Problem, "./xlsx") {
		t.Fatalf("an exports subpath must be named and refused: %+v", f)
	}
	ws, p = convertedWorkspace(t)
	write(t, ws, "packages/kit/jest.config.cts", "module.exports = {\n  testMatch: ['**/*.it.ts']\n}\n")
	if f, _ := CheckDefaultConfig(ws, p); f.Fix != nil || !strings.Contains(f.Problem, "testMatch") {
		t.Fatalf("an unknown Jest setting must be named and refused: %+v", f)
	}
}

func TestTheWorkspaceBaseKeepsItsOwnOptions(t *testing.T) {
	ws, p := convertedWorkspace(t)
	f, ok := CheckDefaultBase(ws, []protocol.Project{p})
	if !ok || f.OK {
		t.Fatalf("finding %+v", f)
	}
	files := fixFiles(t, f)
	var base struct {
		Extends         string
		CompilerOptions map[string]any
	}
	if err := json.Unmarshal([]byte(files["tsconfig.base.json"].Content), &base); err != nil {
		t.Fatal(err)
	}
	o := base.CompilerOptions
	if base.Extends != SharedBase || o["composite"] != nil || o["emitDeclarationOnly"] != nil || o["customConditions"] != nil {
		t.Errorf("the options that fight the default build must go: %+v", base)
	}
	if o["target"] != "es2025" || o["noUnusedLocals"] != true || o["erasableSyntaxOnly"] != false {
		t.Errorf("the base's own choices and the enums must stay: %+v", o)
	}
	if !files["tsconfig.json"].Delete {
		t.Errorf("the solution file must go: %v", files)
	}
	if !strings.Contains(files["package.json"].Content, `"ts-jest"`) || len(f.Fix.Steps) != 1 {
		t.Errorf("the test tools must be added and installed: %+v", f.Fix)
	}
}

func TestTheMoveRefusesTSXAndAnotherTestEnvironment(t *testing.T) {
	ws, p := convertedWorkspace(t)
	write(t, ws, "packages/kit/src/button.component.tsx", "export const Button = () => null\n")
	if f, _ := CheckDefaultConfig(ws, p); f.Fix != nil || !strings.Contains(f.Problem, ".tsx") {
		t.Fatalf("a package with .tsx files must be refused: %+v", f)
	}
	ws, p = convertedWorkspace(t)
	write(t, ws, "packages/kit/jest.config.cts", "module.exports = {\n  testEnvironment: 'jsdom'\n}\n")
	if f, _ := CheckDefaultConfig(ws, p); f.Fix != nil || !strings.Contains(f.Problem, "jsdom") {
		t.Fatalf("a jsdom package must be refused: %+v", f)
	}
}

func TestTheBaseStaysWhileAProjectTheMoveCannotReachBuildsOnIt(t *testing.T) {
	ws, p := convertedWorkspace(t)
	write(t, ws, "packages/ui/package.json", `{"name": "@acme/ui", "scripts": {"test": "jest"}}`)
	write(t, ws, "packages/ui/tsconfig.json", `{"extends": "../../tsconfig.base.json"}`)
	write(t, ws, "packages/ui/src/index.ts", "export * from './button.component'\n")
	write(t, ws, "packages/ui/src/button.component.tsx", "export const Button = () => null\n")
	ui := protocol.Project{Name: "ui", Root: "packages/ui", Kind: protocol.ProjectPackage}
	findings := CheckWorkspace(ws, []protocol.Project{p, ui})
	for _, f := range findings {
		if f.Fix != nil {
			t.Errorf("no fix while packages/ui builds on the base: %+v", f)
		}
	}
	base := findings[len(findings)-1]
	if base.OK || !strings.Contains(base.Problem, "packages/ui") {
		t.Errorf("the base check must name the project that holds it: %+v", base)
	}
}
