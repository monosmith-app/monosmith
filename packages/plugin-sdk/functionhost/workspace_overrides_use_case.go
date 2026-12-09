package functionhost

import (
	"os"
	"path/filepath"
	"strings"
)

// carryWorkspaceOverrides gives the stage the overrides of the workspace's
// root package.json, which the workspace's install applied and the stage's
// own install would not: the stage is installed with --workspaces=false, from
// the app's manifest alone. An override that names the root's own
// dependency ($name) takes the root's spec, and a package tarball that spec
// names by a path is copied into the stage's vendor folder. An override the
// app sets itself wins, and one for a direct dependency of the app follows
// that dependency ($name), so npm sees no conflict.
//
// Parameters: projectDir is the app's folder; stage the folder that is
// zipped; staged its manifest, which is changed in place and written.
// Returns an error when the root manifest cannot be read or a tarball cannot
// be copied; a workspace with no root manifest or no overrides changes nothing.
func carryWorkspaceOverrides(projectDir, stage string, staged map[string]any) error {
	rootDir, root := workspaceManifestAbove(projectDir)
	if root == nil {
		return nil
	}
	carried := stringMap(root["overrides"])
	if len(carried) == 0 {
		return nil
	}
	own := stringMap(staged["overrides"])
	if own == nil {
		own = map[string]any{}
	}
	deps := stringMap(staged["dependencies"])
	for name, value := range carried {
		if _, set := own[name]; set {
			continue
		}
		if _, direct := deps[name]; direct {
			own[name] = "$" + name
			continue
		}
		resolved, err := resolveOverride(value, rootDir, root, stage)
		if err != nil {
			return err
		}
		own[name] = resolved
	}
	staged["overrides"] = own
	return writeManifest(filepath.Join(stage, "package.json"), staged)
}

// resolveOverride turns one override value of the root manifest into one the
// stage can install: $name becomes the root's spec for name, and a tarball
// path, relative to the root, becomes a copy in the stage's vendor folder.
// A nested override (an object) is resolved key by key.
func resolveOverride(value any, rootDir string, root map[string]any, stage string) (any, error) {
	if nested, ok := value.(map[string]any); ok {
		out := map[string]any{}
		for k, v := range nested {
			r, err := resolveOverride(v, rootDir, root, stage)
			if err != nil {
				return nil, err
			}
			out[k] = r
		}
		return out, nil
	}
	spec, ok := value.(string)
	if !ok {
		return value, nil
	}
	if name, ref := strings.CutPrefix(spec, "$"); ref {
		for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies"} {
			if s, found := stringMap(root[key])[name].(string); found {
				spec = s
				break
			}
		}
	}
	rel, isFile := strings.CutPrefix(spec, "file:")
	if !isFile || !strings.HasSuffix(rel, ".tgz") {
		return spec, nil
	}
	from := filepath.Join(rootDir, filepath.FromSlash(rel))
	to := filepath.Join(stage, "vendor", filepath.Base(from))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return nil, err
	}
	if err := copyFile(from, to); err != nil {
		return nil, err
	}
	return "file:./vendor/" + filepath.Base(from), nil
}

// workspaceManifestAbove finds the nearest package.json above a project that
// declares workspaces: the root of an npm workspace.
// Returns its folder and manifest, or nil when there is none.
func workspaceManifestAbove(projectDir string) (string, map[string]any) {
	for dir := filepath.Dir(projectDir); ; dir = filepath.Dir(dir) {
		if m, err := readManifest(filepath.Join(dir, "package.json")); err == nil {
			if _, ok := m["workspaces"]; ok {
				return dir, m
			}
		}
		if filepath.Dir(dir) == dir {
			return "", nil
		}
	}
}
