package functionhost

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// assembledFiles are the files that a function host wants next to the compiled
// code. local.settings.json is the Azure Functions Core Tools settings file: it
// is copied only when the person made one, so that `func start` finds it.
var assembledFiles = []string{"package.json", "host.json", "local.settings.json"}

// AssembleFunctionApp copies the manifest files of a function app next to its
// compiled code, when the build folder is not the project folder. A Node
// function app builds in its own folder and runs from it (ADR 0116), so for
// it the function does nothing. A build folder elsewhere (an app that keeps
// an old layout, or a plugin that builds outside the project) is what the
// function host runs, so it gets the files. A file the project does not have
// is skipped.
//
// When the build folder differs from the project and the project has its own
// node_modules (npm installs a package there, not in the workspace root, when
// it cannot hoist it), the build folder gets a node_modules link to it. Node
// looks for a package in the node_modules of the importing file's folders,
// upward; from a build folder outside the project, that walk never reaches
// the project's folder. The link is not shipped: the package step and the
// task cache leave it out.
//
// Parameters: projectDir is the project folder; buildDir the folder the
// compiler wrote the code into.
// Returns an error when the folder, a copy or the link cannot be written.
func AssembleFunctionApp(projectDir, buildDir string) error {
	if same, err := sameFolder(projectDir, buildDir); err != nil || same {
		// The app builds in its own folder (ADR 0116): its manifest, host.json
		// and node_modules are already where the host looks.
		return err
	}
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return err
	}
	for _, name := range assembledFiles {
		err := copyFile(filepath.Join(projectDir, name), filepath.Join(buildDir, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return linkProjectDependencies(projectDir, buildDir)
}

// sameFolder reports whether two paths name the same folder.
func sameFolder(a, b string) (bool, error) {
	absA, err := filepath.Abs(a)
	if err != nil {
		return false, err
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		return false, err
	}
	return filepath.Clean(absA) == filepath.Clean(absB), nil
}

// linkProjectDependencies points buildDir/node_modules at the project's own
// node_modules. It does nothing when the project has none or the build folder
// already has one (a link from an earlier build, or a real folder).
//
// Parameters: projectDir is the project folder; buildDir the build folder.
// Returns an error when the link cannot be made.
func linkProjectDependencies(projectDir, buildDir string) error {
	target, err := filepath.Abs(filepath.Join(projectDir, "node_modules"))
	if err != nil {
		return err
	}
	if info, err := os.Stat(target); err != nil || !info.IsDir() {
		return nil
	}
	link := filepath.Join(buildDir, "node_modules")
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	if err := os.Symlink(target, link); err == nil || runtime.GOOS != "windows" {
		return err
	}
	// A directory symlink on Windows needs Developer Mode or an elevated
	// shell; a junction needs neither.
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		return errors.New("link " + link + " to " + target + ": " + string(out))
	}
	return nil
}

// copyFile copies one file and keeps its mode.
func copyFile(from, to string) error {
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, raw, info.Mode().Perm())
}
