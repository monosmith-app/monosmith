package functionhost

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PackOptions say what PackFunctionApp packs.
type PackOptions struct {
	// ProjectDir is the project folder.
	ProjectDir string
	// BuildDir is the folder the build writes: the compiled code with the
	// manifest and host.json beside it (AssembleFunctionApp).
	BuildDir string
	// OutDir is where the stage and the zip are written: the workspace's
	// dist/<project dir> when the app builds in its own folder (ADR 0116).
	// Empty means BuildDir.
	OutDir string
	// Name is the project name: the zip is <Name>.zip in OutDir.
	Name string
	// WithDependencies installs the production dependencies into the zip, for
	// a host that does not install them itself (Azure Functions).
	WithDependencies bool
	// Prebuilt skips the build of the app and of the workspace libraries it
	// vendors: the task graph built them before the package task (its build
	// and ^build), so building again only costs time.
	Prebuilt bool
	// CheckOnly stops after the stage is laid out and the libraries are
	// vendored: the compiled entry is checked, nothing is installed or zipped,
	// and the stage is removed. It is the package check of smith verify. Its
	// stage is a temporary folder, so it never touches the stage or the zip of
	// a package task that runs at the same time.
	CheckOnly bool
	// Tools run npm; the zero value runs the real one.
	Tools Tools
}

// PackFunctionApp builds a function app (unless o.Prebuilt), then zips it: the compiled code, the
// manifest and, when the host does not install them, the production
// dependencies (installed with the workspace's .npmrc, so a private feed works; the
// file never reaches the zip). A library of this workspace is not on the registry: it is
// built and copied under vendor/, and the manifest of the stage points at the
// copy, so that npm installs it from there.
//
// Parameters: o says what to pack.
// Returns the path of the zip, or an error when a build, a copy, an npm
// command or the zip fails.
func PackFunctionApp(o PackOptions) (string, error) {
	tools := o.Tools
	if tools.Run == nil {
		tools = DefaultTools()
	}
	if !o.Prebuilt {
		if err := tools.Run(o.ProjectDir, []string{"npm", "run", "build"}); err != nil {
			return "", err
		}
	}
	out := o.OutDir
	if out == "" {
		out = o.BuildDir
	}
	stage := filepath.Join(out, "stage")
	zipPath := filepath.Join(out, o.Name+".zip")
	if o.CheckOnly {
		// The check runs beside the package task of the same app, so it never
		// touches that task's stage or zip: it lays out a stage of its own.
		checkStage, err := os.MkdirTemp("", "smith-package-check-*")
		if err != nil {
			return "", err
		}
		defer func() { _ = os.RemoveAll(checkStage) }()
		stage = checkStage
	} else {
		if err := os.RemoveAll(stage); err != nil {
			return "", err
		}
		if err := os.Remove(zipPath); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err := os.MkdirAll(stage, 0o755); err != nil {
			return "", err
		}
	}
	for _, item := range []string{"dist", "package.json", "host.json"} {
		from := filepath.Join(o.BuildDir, item)
		info, err := os.Stat(from)
		if err != nil {
			continue
		}
		if info.IsDir() {
			err = copyTree(from, filepath.Join(stage, item))
		} else {
			err = copyFile(from, filepath.Join(stage, item))
		}
		if err != nil {
			return "", err
		}
	}
	staged, err := readManifest(filepath.Join(stage, "package.json"))
	if err != nil {
		return "", fmt.Errorf("the build left no package.json in %s: %w", o.BuildDir, err)
	}
	if err := CheckCompiledEntry(stage, staged, o.BuildDir); err != nil {
		return "", err
	}
	if err := vendorLibraries(tools, o.ProjectDir, stage, staged, o.Prebuilt); err != nil {
		return "", err
	}
	if err := carryWorkspaceOverrides(o.ProjectDir, stage, staged); err != nil {
		return "", err
	}
	if err := vendorTarballs(o.ProjectDir, stage, staged); err != nil {
		return "", err
	}
	if o.CheckOnly {
		return "", nil
	}
	if deps := stringMap(staged["dependencies"]); o.WithDependencies && len(deps) > 0 {
		argv := []string{"npm", "install", "--omit=dev", "--ignore-scripts", "--no-audit", "--no-fund", "--workspaces=false"}
		// The stage is outside the workspace: give npm the .npmrc that maps a scope to a private feed.
		removeNpmrc, err := stageNpmrc(o.ProjectDir, stage)
		if err != nil {
			return "", err
		}
		err = tools.Run(stage, argv)
		removeNpmrc()
		if err != nil {
			return "", err
		}
		// The platform that runs the zip has node_modules; the copies of the libraries are not needed.
		if err := os.RemoveAll(filepath.Join(stage, "vendor")); err != nil {
			return "", err
		}
	}
	if err := zipFolder(stage, zipPath); err != nil {
		return "", err
	}
	return zipPath, os.RemoveAll(stage)
}

// vendorLibraries copies the libraries of the workspace that the app needs
// into the stage, and points the manifest of the stage at the copies. A
// library of a library is overridden, a direct one is pointed at.
func vendorLibraries(tools Tools, projectDir, stage string, staged map[string]any, prebuilt bool) error {
	libraries := map[string]string{}
	if err := workspaceLibraries(projectDir, stringMap(staged["dependencies"]), libraries); err != nil {
		return err
	}
	if len(libraries) == 0 {
		return nil
	}
	overrides := stringMap(staged["overrides"])
	if overrides == nil {
		overrides = map[string]any{}
	}
	staged["overrides"] = overrides
	deps := stringMap(staged["dependencies"])
	for name, folder := range libraries {
		tarball, err := vendorLibrary(tools, name, folder, filepath.Join(stage, "vendor"), prebuilt)
		if err != nil {
			return err
		}
		spec := "file:./vendor/" + tarball
		if _, direct := deps[name]; direct {
			deps[name] = spec
		} else {
			overrides[name] = spec
		}
	}
	return writeManifest(filepath.Join(stage, "package.json"), staged)
}

// vendorTarballs copies each package tarball the app names by a path
// (file:../../libs/x/x-1.0.0.tgz) into the stage, and points the manifest of
// the stage at the copy. The path is relative to the project, so from the
// stage, which is elsewhere, npm finds nothing. A file: folder is left alone:
// a library of the workspace is vendored by vendorLibraries.
//
// Parameters: projectDir is the app's folder; stage the folder that is zipped;
// staged its manifest, which is rewritten in place and on disk.
// Returns an error when a named tarball is missing or cannot be copied.
func vendorTarballs(projectDir, stage string, staged map[string]any) error {
	changed := false
	for _, key := range []string{"dependencies", "overrides"} {
		specs := stringMap(staged[key])
		for name, v := range specs {
			spec, _ := v.(string)
			rel, ok := strings.CutPrefix(spec, "file:")
			if !ok || strings.HasPrefix(rel, "./vendor/") || !strings.HasSuffix(rel, ".tgz") {
				continue
			}
			from := filepath.Join(projectDir, filepath.FromSlash(rel))
			if _, err := os.Stat(from); err != nil {
				return fmt.Errorf("%s names %s, which is not there: %w", name, rel, err)
			}
			to := filepath.Join(stage, "vendor", filepath.Base(from))
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			if err := copyFile(from, to); err != nil {
				return err
			}
			specs[name] = "file:./vendor/" + filepath.Base(from)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return writeManifest(filepath.Join(stage, "package.json"), staged)
}
