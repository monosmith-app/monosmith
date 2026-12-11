package defaultconfig

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/toolchainversions"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/lineendings"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// BaseFixDescription is the description of the workspace's fix.
const BaseFixDescription = "move the workspace's tsconfig base and test tools to smith's default"

// SharedBase is the tsconfig a default workspace base extends.
const SharedBase = "@monosmith/tsconfig/node.json"

// droppedBaseOptions are the options of a converted base that fight the default
// build or that the shared base sets: a composite build that emits only
// declarations writes no JavaScript, and conditions that lead an import to the
// source are not needed once exports name it. Every other option of the base
// is the workspace's choice and stays.
var droppedBaseOptions = map[string]bool{
	"composite": true, "emitDeclarationOnly": true, "declarationMap": true, "declaration": true,
	"module": true, "moduleResolution": true, "customConditions": true, "importHelpers": true,
	"isolatedModules": true, "noEmit": true, "outDir": true, "rootDir": true,
	"tsBuildInfoFile": true, "incremental": true,
}

// nonErasable finds syntax the shared base's erasableSyntaxOnly rejects: an
// enum, a namespace, a constructor parameter property.
var nonErasable = regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:declare\s+)?(?:const\s+)?(?:enum|namespace)\s+\w|constructor\s*\([^)]*\b(?:private|public|protected|readonly)\s+\w`)

// testTools are the root devDependencies the default Jest settings need.
func testTools() map[string]string {
	return map[string]string{"ts-jest": TsJestRange, "@types/jest": toolchainversions.TypesJest, "@monosmith/tsconfig": "^0.2.0"}
}

// CheckDefaultBase checks the workspace side of the default config: the root
// tsconfig.base.json extends the shared base and keeps only the options that
// do not fight it, no root tsconfig.json lists the projects (a solution file
// of the old build), and the root package.json has the test tools. It applies
// when a project is one CheckDefaultConfig checks.
//
// Parameters: workspaceRoot is the absolute workspace folder; projects the
// Node projects.
// Returns: the finding, and false when the check does not apply.
func CheckDefaultBase(workspaceRoot string, projects []protocol.Project) (protocol.Finding, bool) {
	var roots, blockers []string
	for _, p := range projects {
		f, ok := CheckDefaultConfig(workspaceRoot, p)
		switch {
		case ok && (f.OK || f.Fix != nil):
			roots = append(roots, p.Root)
		case ok || isFile(filepath.Join(workspaceRoot, filepath.FromSlash(p.Root), "tsconfig.json")):
			// A project the move does not reach still builds on the base.
			blockers = append(blockers, p.Root)
		}
	}
	baseRaw, err := os.ReadFile(filepath.Join(workspaceRoot, "tsconfig.base.json"))
	if len(roots) == 0 || err != nil {
		return protocol.Finding{}, false
	}
	var fix protocol.Fix
	var reasons []string
	base, ok := defaultBase(baseRaw, NeedsNonErasable(workspaceRoot, roots))
	if !ok {
		return protocol.Finding{}, false
	}
	if !sameJSON(filepath.Join(workspaceRoot, "tsconfig.base.json"), base) {
		fix.Files = append(fix.Files, protocol.FileEdit{Path: "tsconfig.base.json", Content: lineendings.Match(string(baseRaw), base)})
		reasons = append(reasons, "tsconfig.base.json does not extend "+SharedBase+" alone")
	}
	if raw, err := os.ReadFile(filepath.Join(workspaceRoot, "tsconfig.json")); err == nil && isSolution(raw) {
		fix.Files = append(fix.Files, protocol.FileEdit{Path: "tsconfig.json", Delete: true})
		reasons = append(reasons, "the root tsconfig.json lists the projects for the old build")
	}
	if manifest, missing := withTestTools(workspaceRoot); len(missing) > 0 {
		fix.Files = append(fix.Files, protocol.FileEdit{Path: "package.json", Content: manifest})
		fix.Steps = append(fix.Steps, protocol.FixStep{Description: "install " + strings.Join(missing, ", "), Argv: []string{"npm", "install", "--no-audit", "--no-fund"}})
		reasons = append(reasons, "the root package.json lacks "+strings.Join(missing, ", "))
	}
	finding := protocol.Finding{Check: "the workspace uses smith's default Node base", OK: len(reasons) == 0, Warning: true}
	switch {
	case !finding.OK && len(blockers) > 0 && len(fix.Files) > 0 && fix.Files[0].Path == "tsconfig.base.json":
		sort.Strings(blockers)
		finding.Problem = strings.Join(reasons, "; ") + "; the base cannot move while " + strings.Join(blockers, ", ") + " keep their own config and build on it"
		finding.Detail = finding.Problem
		finding.Remedy = "keep the workspace's config, or move those projects first (smith doctor names what each one needs)"
	case !finding.OK:
		finding.Problem = strings.Join(reasons, "; ")
		finding.Detail = finding.Problem
		finding.Remedy = "smith doctor --fix writes the default base (it keeps the base's other options), removes the old solution file and installs the test tools"
		fix.Description = BaseFixDescription
		finding.Fix = &fix
	}
	return finding, true
}

// defaultBase is the base that extends the shared one with the options of the
// current base that stay. allowEnums keeps the enums and namespaces of the code
// compiling. ok is false when the base is not JSON.
func defaultBase(raw []byte, allowEnums bool) (string, bool) {
	var current struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
	}
	if json.Unmarshal(jsondoc.StripComments(raw), &current) != nil {
		return "", false
	}
	kept := map[string]any{}
	for option, value := range current.CompilerOptions {
		if !droppedBaseOptions[option] {
			kept[option] = value
		}
	}
	if allowEnums {
		if _, set := kept["erasableSyntaxOnly"]; !set {
			kept["erasableSyntaxOnly"] = false
		}
	}
	type base struct {
		Extends         string         `json:"extends"`
		CompilerOptions map[string]any `json:"compilerOptions,omitempty"`
	}
	out, _ := json.MarshalIndent(base{SharedBase, kept}, "", "  ")
	return string(out) + "\n", true
}

// NeedsNonErasable reports whether the source of a project uses syntax the
// shared base's erasableSyntaxOnly rejects.
//
// Parameters: workspaceRoot is the absolute workspace folder; roots are the
// projects' workspace-relative folders.
// Returns: true when a .ts file under a project's src has an enum, a
// namespace or a constructor parameter property.
func NeedsNonErasable(workspaceRoot string, roots []string) bool {
	found := false
	for _, root := range roots {
		_ = filepath.WalkDir(filepath.Join(workspaceRoot, filepath.FromSlash(root), "src"), func(file string, d fs.DirEntry, err error) error {
			if err != nil || found {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(file, ".ts") {
				if src, err := os.ReadFile(file); err == nil && nonErasable.Match(src) {
					found = true
				}
			}
			return nil
		})
	}
	return found
}

// isSolution reports a tsconfig that only lists other tsconfig files.
func isSolution(raw []byte) bool {
	var doc struct {
		Files      *[]string        `json:"files"`
		References []map[string]any `json:"references"`
	}
	if json.Unmarshal(jsondoc.StripComments(raw), &doc) != nil {
		return false
	}
	return doc.Files != nil && len(*doc.Files) == 0 && len(doc.References) > 0
}

// withTestTools is the root package.json with the test tools it lacks added
// to devDependencies, and the names added.
func withTestTools(workspaceRoot string) (string, []string) {
	raw, err := os.ReadFile(filepath.Join(workspaceRoot, "package.json"))
	if err != nil {
		return "", nil
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	doc, err := jsondoc.ParseDocument(raw)
	if err != nil || json.Unmarshal(raw, &pkg) != nil {
		return "", nil
	}
	var missing []string
	dev := doc.Object("devDependencies", true)
	for name, version := range testTools() {
		if pkg.Dependencies[name] == "" && pkg.DevDependencies[name] == "" {
			dev.SetString(name, version)
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return lineendings.Match(string(raw), string(doc.Bytes())), missing
}

// CheckWorkspace runs CheckDefaultConfig for each project and CheckDefaultBase
// once. A package's move writes a tsconfig.json for the default base, so when
// the base cannot move, no package fix is offered either.
//
// Parameters: workspaceRoot is the absolute workspace folder; projects the
// Node projects.
// Returns: the findings of the checks that apply.
func CheckWorkspace(workspaceRoot string, projects []protocol.Project) []protocol.Finding {
	var packages []protocol.Finding
	for _, p := range projects {
		if f, ok := CheckDefaultConfig(workspaceRoot, p); ok {
			packages = append(packages, f)
		}
	}
	base, ok := CheckDefaultBase(workspaceRoot, projects)
	if !ok {
		return packages
	}
	if !base.OK && base.Fix == nil {
		for i := range packages {
			if packages[i].Fix != nil {
				packages[i].Fix = nil
				packages[i].Remedy = "the workspace's tsconfig base cannot move to smith's default (see that check), so this package keeps its config"
			}
		}
	}
	return append(packages, base)
}
