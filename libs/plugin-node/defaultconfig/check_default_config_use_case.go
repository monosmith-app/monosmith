package defaultconfig

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/tsconfigchain"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/lineendings"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// FixDescription is the description of every package's fix, so the host folds
// them into one ("applies to 22 projects").
const FixDescription = "move the package to smith's default Node config"

// DefaultBuild is the build of a default package: tsc into its own dist.
const DefaultBuild = "tsc -p tsconfig.build.json --outDir dist"

var (
	// libraryBuildStep is a step of a converted build that the default build
	// replaces: the esbuild bundle of the entry, a tsc run, or the rewrite of
	// declaration specifiers.
	libraryBuildStep = regexp.MustCompile(`^(esbuild src/index\.ts\b|tsc\b|smith declaration-specifiers\b)`)
	// testFileSuffix finds the suffix of a test file.
	testFileSuffix = regexp.MustCompile(`\.(spec|test)\.ts$`)
)

// jestConfigs are the files a package may keep its Jest settings in.
var jestConfigs = []string{"jest.config.cts", "jest.config.ts", "jest.config.js", "jest.config.cjs", "jest.config.mjs"}

// replacedFiles are the files of a converted package the default has no use
// for: the settings they held are in tsconfig.json and package.json.
var replacedFiles = []string{"tsconfig.lib.json", "tsconfig.spec.json", ".spec.swcrc"}

// knownLibOptions are the compiler options of a converted tsconfig.lib.json
// that the default config sets its own way. Another option is a choice of the
// package, and the move is refused rather than lose it.
var knownLibOptions = map[string]bool{
	"rootDir": true, "outDir": true, "declarationDir": true, "tsBuildInfoFile": true,
	"emitDeclarationOnly": true, "declaration": true, "declarationMap": true, "module": true,
	"moduleResolution": true, "forceConsistentCasingInFileNames": true, "types": true,
	"composite": true, "sourceMap": true, "noEmit": true, "rewriteRelativeImportExtensions": true,
	"allowImportingTsExtensions": true, "incremental": true,
}

// CheckDefaultConfig checks that a TypeScript package tested with Jest uses
// smith's default Node config, and offers the fix that moves it there. It has
// nothing to say about an app, a lib, or a package without src/index.ts or Jest.
//
// Parameters: workspaceRoot is the absolute workspace folder; p the project.
// Returns: the finding, and false when the check does not apply.
func CheckDefaultConfig(workspaceRoot string, p protocol.Project) (protocol.Finding, bool) {
	if p.Kind != protocol.ProjectPackage {
		return protocol.Finding{}, false
	}
	dir := filepath.Join(workspaceRoot, filepath.FromSlash(p.Root))
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil || !isFile(filepath.Join(dir, "src", "index.ts")) || !usesJest(dir, raw) {
		return protocol.Finding{}, false
	}
	move := planMove(workspaceRoot, p, dir, raw)
	finding := protocol.Finding{
		Check:   p.Name + " uses smith's default Node config",
		Project: p.Name,
		OK:      move.refusal == "" && len(move.files) == 0,
		Warning: true,
	}
	switch {
	case move.refusal != "":
		finding.Problem = p.Root + " differs from smith's default Node config, and the move cannot carry " + move.refusal
		finding.Detail = finding.Problem
		finding.Remedy = "move what is named into the package's code or into smith.toml, then run smith doctor again; or keep the package's own config"
	case !finding.OK:
		finding.Problem = p.Root + " differs from smith's default Node config: " + strings.Join(move.reasons, ", ")
		finding.Detail = finding.Problem
		finding.Remedy = "smith doctor --fix moves it: one tsconfig.json and a tsconfig.build.json, a tsc build into dist, the Jest settings in package.json, and relative imports that name their .ts file. It keeps the extra build steps and the Jest setup files. Rebuild and test after it"
		finding.Fix = &protocol.Fix{Description: FixDescription, AppliesTo: []string{p.Name}, Files: move.files}
	}
	return finding, true
}

// move is what moving one package to the default config writes.
type move struct {
	files   []protocol.FileEdit
	reasons []string
	refusal string
}

func (m *move) write(rel, content, reason string) {
	m.files = append(m.files, protocol.FileEdit{Path: rel, Content: content})
	if reason != "" && !contains(m.reasons, reason) {
		m.reasons = append(m.reasons, reason)
	}
}

func (m *move) remove(rel, reason string) {
	m.files = append(m.files, protocol.FileEdit{Path: rel, Delete: true})
	if !contains(m.reasons, reason) {
		m.reasons = append(m.reasons, reason)
	}
}

// planMove computes the files the move writes and deletes, or why it cannot.
func planMove(workspaceRoot string, p protocol.Project, dir string, raw []byte) move {
	var m move
	if hasTSX(filepath.Join(dir, "src")) {
		return move{refusal: "the .tsx files under src (the default builds and tests .ts files only)"}
	}
	if reason := libOptionsRefusal(dir); reason != "" {
		return move{refusal: reason}
	}
	jest := keptJest(raw)
	for _, name := range jestConfigs {
		text, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		options, unknown := carryJest(dir, string(text))
		if len(unknown) > 0 {
			return move{refusal: "the Jest settings " + strings.Join(unknown, ", ") + " of " + path.Join(p.Root, name)}
		}
		jest = options
		m.remove(path.Join(p.Root, name), name+" (its settings go to package.json)")
	}
	manifest, reason, refusal := defaultManifest(raw, jest)
	if refusal != "" {
		return move{refusal: refusal}
	}
	if manifest != "" {
		m.write(path.Join(p.Root, "package.json"), manifest, reason)
	}
	for _, name := range replacedFiles {
		if isFile(filepath.Join(dir, name)) {
			m.remove(path.Join(p.Root, name), name)
		}
	}
	for name, content := range tsconfigs(p.Root, dir) {
		if !sameJSON(filepath.Join(dir, name), content) {
			m.write(path.Join(p.Root, name), content, name)
		}
	}
	rewrites := 0
	_ = filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if file != dir && (d.Name() == "node_modules" || d.Name() == "dist" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(file, ".ts") || strings.HasSuffix(file, ".d.ts") {
			return nil
		}
		src, err := os.ReadFile(file)
		if err != nil {
			return nil
		}
		if out, changed := RewriteSpecifiers(filepath.Dir(file), string(src)); changed {
			rel, _ := filepath.Rel(workspaceRoot, file)
			m.write(filepath.ToSlash(rel), out, "")
			rewrites++
		}
		return nil
	})
	if rewrites > 0 {
		m.reasons = append(m.reasons, "relative imports in "+plural(rewrites, "file")+" name no .ts file")
	}
	return m
}

// keptJest is JestOptions with the settings a package keeps (carriedJestKeys)
// taken from the jest field of its package.json, where an earlier move put them.
func keptJest(raw []byte) map[string]any {
	jest := JestOptions()
	var pkg struct {
		Jest map[string]any `json:"jest"`
	}
	if json.Unmarshal(raw, &pkg) == nil {
		for _, key := range carriedJestKeys {
			if v, ok := pkg.Jest[key]; ok {
				jest[key] = v
			}
		}
	}
	return jest
}

// libOptionsRefusal names the options of tsconfig.lib.json the move would lose.
func libOptionsRefusal(dir string) string {
	raw, err := os.ReadFile(filepath.Join(dir, "tsconfig.lib.json"))
	if err != nil {
		return ""
	}
	var lib struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
	}
	if json.Unmarshal(jsondoc.StripComments(raw), &lib) != nil {
		return "tsconfig.lib.json, which is not JSON"
	}
	var lost []string
	for option := range lib.CompilerOptions {
		if !knownLibOptions[option] {
			lost = append(lost, option)
		}
	}
	if len(lost) == 0 {
		return ""
	}
	sort.Strings(lost)
	return "the compiler options " + strings.Join(lost, ", ") + " of tsconfig.lib.json"
}

// defaultManifest is the package.json of the package with the default entry,
// scripts and Jest settings, or "" when it has them already. refusal says why
// the move cannot be made.
func defaultManifest(raw []byte, jest map[string]any) (content, reason, refusal string) {
	doc, err := jsondoc.ParseDocument(raw)
	if err != nil {
		return "", "", "package.json, which is not JSON"
	}
	var current struct {
		Exports json.RawMessage `json:"exports"`
		Jest    any             `json:"jest"`
	}
	_ = json.Unmarshal(raw, &current)
	if subpaths := exportSubpaths(current.Exports); len(subpaths) > 0 {
		return "", "", "the exports " + strings.Join(subpaths, ", ") + " (the default exports one entry)"
	}
	var changed []string
	for _, field := range []string{"main", "module", "types", "typings"} {
		if doc.Has(field) {
			doc.Delete(field)
			changed = appendOnce(changed, "entry fields")
		}
	}
	if s, ok := doc.String("exports"); !ok || s != "./src/index.ts" {
		doc.SetString("exports", "./src/index.ts")
		changed = appendOnce(changed, "exports")
	}
	scripts := doc.Object("scripts", true)
	build, _ := scripts.String("build")
	for name, want := range map[string]string{"build": defaultBuild(build), "typecheck": "tsc -p tsconfig.json --noEmit", "test": "jest"} {
		if got, _ := scripts.String(name); got != want {
			scripts.SetString(name, want)
			changed = appendOnce(changed, "scripts")
		}
	}
	if !sameValue(current.Jest, jest) {
		if err := doc.SetJSON("jest", jest); err != nil {
			return "", "", "package.json, whose jest field cannot be written"
		}
		changed = appendOnce(changed, "Jest settings")
	}
	if len(changed) == 0 {
		return "", "", ""
	}
	sort.Strings(changed)
	return lineendings.Match(string(raw), string(doc.Bytes())), "package.json " + strings.Join(changed, " and "), ""
}

// defaultBuild is the build script with the default build in place of the
// steps it replaces; the other steps (a bin bundle) keep their place.
func defaultBuild(build string) string {
	var steps []string
	placed := false
	for _, step := range strings.Split(build, " && ") {
		step = strings.TrimSpace(step)
		switch {
		case step == "":
		case libraryBuildStep.MatchString(step):
			if !placed {
				steps, placed = append(steps, DefaultBuild), true
			}
		default:
			steps = append(steps, step)
		}
	}
	if !placed {
		steps = append([]string{DefaultBuild}, steps...)
	}
	return strings.Join(steps, " && ")
}

// exportSubpaths are the subpaths of an exports map other than "." and
// "./package.json".
func exportSubpaths(raw json.RawMessage) []string {
	var m map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return nil
	}
	var out []string
	for key := range m {
		if strings.HasPrefix(key, ".") && key != "." && key != "./package.json" {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

// tsconfigs are the default tsconfig.json and tsconfig.build.json of the
// package at root (dir on disk). The build leaves out the tests, by each test
// suffix the package uses.
func tsconfigs(root, dir string) map[string]string {
	project := "{\n  \"extends\": \"" + tsconfigchain.Up(root) + "tsconfig.base.json\",\n  \"compilerOptions\": {\n    \"rootDir\": \"src\",\n    \"rewriteRelativeImportExtensions\": true,\n    \"types\": [\"node\", \"jest\"]\n  },\n  \"include\": [\"src\"]\n}\n"
	var excludes []string
	for _, suffix := range testSuffixes(filepath.Join(dir, "src")) {
		excludes = append(excludes, `"src/**/*.`+suffix+`.ts"`)
	}
	build := "{\n  \"extends\": \"./tsconfig.json\",\n  \"exclude\": [" + strings.Join(excludes, ", ") + "]\n}\n"
	return map[string]string{"tsconfig.json": project, "tsconfig.build.json": build}
}

// testSuffixes are the test suffixes the files under dir use, sorted ("spec",
// "test"); "spec" when there is no test.
func testSuffixes(dir string) []string {
	seen := map[string]bool{}
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if m := testFileSuffix.FindStringSubmatch(d.Name()); m != nil {
				seen[m[1]] = true
			}
		}
		return nil
	})
	if len(seen) == 0 {
		return []string{"spec"}
	}
	var out []string
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// hasTSX reports whether a file under dir is a .tsx file.
func hasTSX(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".tsx") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// usesJest reports a package whose tests run with Jest: a jest.config, a jest
// field, or a test script that starts jest.
func usesJest(dir string, raw []byte) bool {
	for _, name := range jestConfigs {
		if isFile(filepath.Join(dir, name)) {
			return true
		}
	}
	var pkg struct {
		Jest    any               `json:"jest"`
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(raw, &pkg) != nil {
		return false
	}
	return pkg.Jest != nil || strings.HasPrefix(pkg.Scripts["test"], "jest")
}

// sameJSON reports whether the JSON file holds the same value as want.
func sameJSON(file, want string) bool {
	raw, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	var got, expected any
	if json.Unmarshal(jsondoc.StripComments(raw), &got) != nil || json.Unmarshal([]byte(want), &expected) != nil {
		return false
	}
	return reflect.DeepEqual(got, expected)
}

// sameValue compares two values as JSON would.
func sameValue(a, b any) bool {
	ra, errA := json.Marshal(a)
	rb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	var va, vb any
	_ = json.Unmarshal(ra, &va)
	_ = json.Unmarshal(rb, &vb)
	return reflect.DeepEqual(va, vb)
}

func appendOnce(list []string, s string) []string {
	if contains(list, s) {
		return list
	}
	return append(list, s)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}
