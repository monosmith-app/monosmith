package manifestfixes

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/libs/plugin-node/standardfiles"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// StandardAppBuildDescription names the fix that gives a VS Code extension
// smith's standard build layout.
const StandardAppBuildDescription = "give the VS Code extension smith's standard build: one tsconfig.build.json, built into the workspace's dist, where its .vsix is packed, with a .pre-smith copy of each replaced file"

// preSmith is the suffix of the copy kept of a replaced file (ADR 0110).
const preSmith = ".pre-smith"

var (
	// projectFlag is the -p or --project flag of a tsc or tsc-alias command.
	projectFlag = regexp.MustCompile(`(?:^|\s)(?:-p|--project)[= ]+"?([^"\s&;|]+\.json)"?`)
	// tscCommand is a command part that runs tsc or tsc-alias.
	tscCommand = regexp.MustCompile(`(?:^|\s|/)tsc(?:-alias)?(?:\s|$)`)
	// projectTsconfig names the tsconfig files of a project folder.
	projectTsconfig = regexp.MustCompile(`^tsconfig\.[A-Za-z0-9_-]+\.json$`)
)

// StandardAppBuildFix gives a VS Code extension smith's standard build layout
// (ADR 0102, ADR 0110, ADR 0116): one tsconfig.build.json that names no output folder, and the
// build scripts that pass --outDir dist/<project dir> to tsc and tsc-alias.
// Every tsconfig.<name>.json that sets outDir is replaced: tsconfig.build.json
// takes the standard content (it keeps its "tsc-alias" options, which the
// project's paths need), and any other one (tsconfig.release.json) is
// removed, with the scripts that named it moved to tsconfig.build.json. Each
// replaced file is kept as <file>.pre-smith (-2 and up when a copy exists).
// package.json main, types and the scripts that read the old local folder
// follow the build. tsconfig.json keeps its own options (paths, lib, types):
// they are choices of the project (ADR 0110, decision 3).
//
// Doctor offers it only for a VS Code extension: every other Node project, an
// app included, builds inside its own folder and gets BuildInPlaceFix.
//
// Parameters: workspaceRoot is the absolute workspace folder; p is the
// extension.
// Returns: the fix, or nil when the extension has no package.json or no tsconfig
// that sets an output folder.
func StandardAppBuildFix(workspaceRoot string, p protocol.Project) *protocol.Fix {
	dir := filepath.Join(workspaceRoot, filepath.FromSlash(p.Root))
	rawManifest, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil
	}
	doc, err := jsondoc.ParseDocument(rawManifest)
	if err != nil {
		return nil
	}
	emitting := emittingTsconfigs(dir)
	if len(emitting) == 0 {
		return nil
	}
	newDir := protocol.BuildDirFromProject(p.Root)
	fix := &protocol.Fix{Description: StandardAppBuildDescription}

	alias, oldLocal := json.RawMessage(nil), ""
	for _, name := range emitting {
		raw, _ := os.ReadFile(filepath.Join(dir, name))
		var cfg struct {
			CompilerOptions struct {
				OutDir string `json:"outDir"`
			} `json:"compilerOptions"`
			Alias json.RawMessage `json:"tsc-alias"`
		}
		_ = json.Unmarshal(jsondoc.StripComments(raw), &cfg)
		if alias == nil && cfg.Alias != nil {
			alias = cfg.Alias
		}
		if local := cleanDir(cfg.CompilerOptions.OutDir); oldLocal == "" && local != "." && !strings.HasPrefix(local, "..") {
			oldLocal = local
		}
		rel := path.Join(p.Root, name)
		fix.Files = append(fix.Files, protocol.FileEdit{Path: preSmithCopy(workspaceRoot, rel), Content: string(raw)})
		if name != standardfiles.TsconfigBuild {
			fix.Files = append(fix.Files, protocol.FileEdit{Path: rel, Delete: true})
		}
	}
	fix.Files = append(fix.Files, protocol.FileEdit{
		Path:    path.Join(p.Root, standardfiles.TsconfigBuild),
		Content: standardBuildTsconfig(scaffolding.TestSuffix(workspaceRoot), alias),
	})

	if scripts := doc.Object("scripts", false); scripts != nil {
		for _, name := range scripts.Keys() {
			v, ok := scripts.String(name)
			if !ok {
				continue
			}
			moved := standardBuildScript(v, emitting, newDir)
			moved = rewriteScriptPaths(moved, oldLocal, newDir)
			if moved != v {
				scripts.SetString(name, moved)
			}
		}
	}
	if oldLocal != "" {
		doc.RewriteStrings(buildPathKeys, func(v string) string { return followOutDir(v, oldLocal, newDir) })
	}
	fix.Files = append(fix.Files, protocol.FileEdit{Path: path.Join(p.Root, "package.json"), Content: render(doc, rawManifest)})
	if step, ok := dropDeclaredOutputs(workspaceRoot, p, oldLocal, protocol.ProjectBuildDir(p.Root)); ok && oldLocal != "" {
		fix.Steps = append(fix.Steps, step)
	}
	return fix
}

// emittingTsconfigs names the tsconfig.<name>.json files of a project folder
// that set compilerOptions.outDir, sorted.
func emittingTsconfigs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !projectTsconfig.MatchString(e.Name()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var cfg struct {
			CompilerOptions struct {
				OutDir string `json:"outDir"`
			} `json:"compilerOptions"`
		}
		if json.Unmarshal(jsondoc.StripComments(raw), &cfg) == nil && cfg.CompilerOptions.OutDir != "" {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// standardBuildTsconfig is the standard tsconfig.build.json, with the
// project's "tsc-alias" options when it had them.
func standardBuildTsconfig(testSuffix string, alias json.RawMessage) string {
	content := standardfiles.BuildTsconfig(testSuffix)
	if alias == nil {
		return content
	}
	edited, err := jsondoc.SetKeysInPlace([]byte(content), map[string]any{"tsc-alias": alias})
	if err != nil {
		return content
	}
	return string(edited)
}

// standardBuildScript moves a script to the standard build: the tsconfig
// files that are removed become tsconfig.build.json, and each tsc or
// tsc-alias command on tsconfig.build.json that emits writes newDir.
func standardBuildScript(script string, emitting []string, newDir string) string {
	for _, name := range emitting {
		if name != standardfiles.TsconfigBuild {
			script = strings.ReplaceAll(script, name, standardfiles.TsconfigBuild)
		}
	}
	parts := strings.Split(script, " && ")
	for i, part := range parts {
		m := projectFlag.FindStringSubmatch(part)
		if m == nil || !tscCommand.MatchString(part) || strings.Contains(part, "--noEmit") {
			continue
		}
		if path.Base(strings.ReplaceAll(m[1], "\\", "/")) != standardfiles.TsconfigBuild {
			continue
		}
		if outDirScript.MatchString(part) {
			parts[i] = outDirScript.ReplaceAllString(part, "--outDir${1}"+newDir)
		} else {
			parts[i] = part + " --outDir " + newDir
		}
	}
	return strings.Join(parts, " && ")
}

// preSmithCopy is the workspace-relative path of the copy kept of rel: rel
// with .pre-smith, or .pre-smith-2 and up when that copy is already there.
func preSmithCopy(workspaceRoot, rel string) string {
	candidate := rel + preSmith
	for n := 2; ; n++ {
		if _, err := os.Stat(filepath.Join(workspaceRoot, filepath.FromSlash(candidate))); err != nil {
			return candidate
		}
		candidate = rel + preSmith + "-" + strconv.Itoa(n)
	}
}
