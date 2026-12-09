package scaffolding

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/toolchainversions"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
)

// tscBuild is a tsc command that writes JavaScript: tsc with a project file,
// up to the next && or the end. A command with --noEmit writes nothing and
// one with --watch is the watch script; both are left as they are.
var tscBuild = regexp.MustCompile(`tsc -p (\S+)([^&]*)`)

// outDirFlag is the --outDir flag of a tsc command.
var outDirFlag = regexp.MustCompile(`--outDir\s+(\S+)`)

// HasImportPaths says whether the project's tsconfig.json sets
// compilerOptions.paths: its import aliases, which the standard keeps.
//
// Parameters: workspaceRoot is the workspace; projectRoot is the project's
// workspace-relative folder.
// Returns: true when the tsconfig has at least one path.
func HasImportPaths(workspaceRoot, projectRoot string) bool {
	raw, err := os.ReadFile(filepath.Join(workspaceRoot, filepath.FromSlash(projectRoot), "tsconfig.json"))
	if err != nil {
		return false
	}
	var cfg struct {
		CompilerOptions struct {
			Paths map[string]any `json:"paths"`
		} `json:"compilerOptions"`
	}
	return json.Unmarshal(jsondoc.StripComments(raw), &cfg) == nil && len(cfg.CompilerOptions.Paths) > 0
}

// WithAliasRewrite gives the scripts of a project that keeps import paths
// what resolves them at runtime: each tsc command that writes JavaScript is
// followed by tsc-alias on the same project file and output folder, and a
// "watch" script that runs tsc in watch mode runs tsc-alias in watch mode
// beside it (watch:tsc and watch:alias, run with run-p).
//
// Parameters: scripts are the standard's scripts of the project.
// Returns: the scripts, changed in a copy, and the packages they need in the
// root's devDependencies; nil when no script compiles with tsc.
func WithAliasRewrite(scripts map[string]string) (map[string]string, map[string]string) {
	out := make(map[string]string, len(scripts))
	changed := false
	for name, cmd := range scripts {
		out[name] = cmd
		if name == "watch" && strings.Contains(cmd, "--watch") {
			if m := tscBuild.FindStringSubmatch(cmd); m != nil {
				out["watch"] = "run-p watch:tsc watch:alias"
				out["watch:tsc"] = cmd
				out["watch:alias"] = "tsc-alias -p " + m[1] + " --watch" + outDir(m[2])
				changed = true
			}
			continue
		}
		if strings.Contains(cmd, "tsc-alias") {
			continue
		}
		out[name] = tscBuild.ReplaceAllStringFunc(cmd, func(seg string) string {
			if strings.Contains(seg, "--noEmit") || strings.Contains(seg, "--watch") || strings.Contains(seg, "--emitDeclarationOnly") {
				return seg
			}
			m := tscBuild.FindStringSubmatch(seg)
			changed = true
			trimmed := strings.TrimRight(seg, " ")
			return trimmed + " && tsc-alias -p " + m[1] + outDir(m[2]) + seg[len(trimmed):]
		})
	}
	if !changed {
		return scripts, nil
	}
	deps := map[string]string{"tsc-alias": toolchainversions.TscAlias}
	if out["watch"] == "run-p watch:tsc watch:alias" {
		deps["npm-run-all2"] = runAllVersion
	}
	return out, deps
}

// runAllVersion is the range of npm-run-all2, which gives run-p.
const runAllVersion = "^9.1.0"

// outDir is the --outDir flag of tsc flags, with a leading space, or "".
func outDir(flags string) string {
	if m := outDirFlag.FindStringSubmatch(flags); m != nil {
		return " --outDir " + m[1]
	}
	return ""
}
