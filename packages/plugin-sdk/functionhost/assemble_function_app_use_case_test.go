package functionhost

import (
	"os"
	"path/filepath"
	"testing"
)

// projectWithOwnDependencies writes a project folder whose node_modules holds
// one package, as npm leaves it when it cannot hoist the package to the root.
func projectWithOwnDependencies(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	pkg := filepath.Join(project, "node_modules", "@auto", "azure.table")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "index.js"), []byte("export const table = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte(`{"main":"dist/functions.js"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return project
}

func TestAssembleLinksTheProjectsOwnDependenciesIntoTheBuildFolder(t *testing.T) {
	project := projectWithOwnDependencies(t)
	build := filepath.Join(t.TempDir(), "dist", "apps", "api")

	if err := AssembleFunctionApp(project, build); err != nil {
		t.Fatal(err)
	}
	// A second build finds the link already there.
	if err := AssembleFunctionApp(project, build); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(build, "node_modules", "@auto", "azure.table", "index.js"))
	if err != nil {
		t.Fatalf("the host cannot reach the project's package from the build folder: %v", err)
	}
	if string(raw) != "export const table = 1\n" {
		t.Fatalf("read %q", raw)
	}
}

func TestAssembleMakesNoLinkWhenTheProjectHasNoDependenciesOfItsOwn(t *testing.T) {
	project := t.TempDir()
	build := t.TempDir()

	if err := AssembleFunctionApp(project, build); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(build, "node_modules")); !os.IsNotExist(err) {
		t.Fatalf("want no node_modules in the build folder, got %v", err)
	}
}

func TestThePackageStageLeavesTheDependencyLinkOut(t *testing.T) {
	project := projectWithOwnDependencies(t)
	build := t.TempDir()
	if err := AssembleFunctionApp(project, build); err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()

	if err := copyTree(build, stage); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(stage, "node_modules")); !os.IsNotExist(err) {
		t.Fatalf("want the link left out of the stage, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "package.json")); err != nil {
		t.Fatalf("want the manifest in the stage: %v", err)
	}
}
