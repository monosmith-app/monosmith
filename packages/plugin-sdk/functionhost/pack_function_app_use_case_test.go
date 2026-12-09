package functionhost

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func zipNames(t *testing.T, file string) []string {
	t.Helper()
	zr, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return names
}

func TestAssembleFunctionAppCopiesTheManifestFilesThatExist(t *testing.T) {
	project, build := t.TempDir(), filepath.Join(t.TempDir(), "dist", "app")
	write(t, filepath.Join(project, "package.json"), `{"name":"app"}`)
	write(t, filepath.Join(project, "host.json"), `{"version":"2.0"}`)
	if err := AssembleFunctionApp(project, build); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"package.json", "host.json"} {
		if _, err := os.Stat(filepath.Join(build, name)); err != nil {
			t.Errorf("%s was not copied: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(build, "local.settings.json")); err == nil {
		t.Error("a file the project lacks is not made")
	}
}

func TestPackFunctionAppZipsTheBuildWithoutDependenciesForAZipHost(t *testing.T) {
	project, build := t.TempDir(), filepath.Join(t.TempDir(), "out")
	write(t, filepath.Join(build, "dist", "functions", "a.js"), "x")
	write(t, filepath.Join(build, "package.json"), `{"name":"app","dependencies":{"left-pad":"1"}}`)
	write(t, filepath.Join(build, "host.json"), `{}`)
	var ran [][]string
	tools := Tools{Run: func(dir string, argv []string) error { ran = append(ran, argv); return nil }}
	zipPath, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "app", Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	if got := zipNames(t, zipPath); !slices.Equal(got, []string{"dist/functions/a.js", "host.json", "package.json"}) {
		t.Errorf("zip holds %v", got)
	}
	if len(ran) != 1 || strings.Join(ran[0], " ") != "npm run build" {
		t.Errorf("only the build runs for a zip host: %v", ran)
	}
	if _, err := os.Stat(filepath.Join(build, "stage")); err == nil {
		t.Error("the stage folder is removed")
	}
}

func TestPackFunctionAppInstallsDependenciesWhenAsked(t *testing.T) {
	project, build := t.TempDir(), filepath.Join(t.TempDir(), "out")
	write(t, filepath.Join(build, "package.json"), `{"name":"app","dependencies":{"left-pad":"1"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	var ran []string
	tools := Tools{Run: func(dir string, argv []string) error {
		ran = append(ran, strings.Join(argv[:2], " "))
		if argv[1] == "install" {
			write(t, filepath.Join(dir, "node_modules", "left-pad", "index.js"), "x")
		}
		return nil
	}}
	zipPath, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "app", WithDependencies: true, Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(zipNames(t, zipPath), "node_modules/left-pad/index.js") {
		t.Errorf("the installed dependency is in the zip: %v", zipNames(t, zipPath))
	}
	if !slices.Equal(ran, []string{"npm run", "npm install"}) {
		t.Errorf("ran %v", ran)
	}
}

func TestPackFunctionAppVendorsALibraryOfTheWorkspace(t *testing.T) {
	ws := t.TempDir()
	lib := filepath.Join(ws, "libs", "greeter")
	write(t, filepath.Join(lib, "package.json"), `{"name":"@acme/greeter","main":"index.js","scripts":{"build":"x"}}`)
	write(t, filepath.Join(lib, "index.js"), "module.exports = 1")
	project := filepath.Join(ws, "apps", "fn")
	write(t, filepath.Join(project, "package.json"), `{"name":"fn"}`)
	if err := os.MkdirAll(filepath.Join(ws, "node_modules", "@acme"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(lib, filepath.Join(ws, "node_modules", "@acme", "greeter")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	build := filepath.Join(ws, "dist", "apps", "fn")
	write(t, filepath.Join(build, "package.json"), `{"name":"fn","dependencies":{"@acme/greeter":"*"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	var packed []string
	tools := Tools{
		Run: func(string, []string) error { return nil },
		Output: func(dir string, argv []string) (string, error) {
			packed = argv
			return "acme-greeter-1.0.0.tgz\n", nil
		},
	}
	if _, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "fn", Tools: tools}); err != nil {
		t.Fatal(err)
	}
	if len(packed) < 3 || packed[1] != "pack" || packed[2] != "./acme-greeter" {
		t.Errorf("the library is packed as a tarball: %v", packed)
	}
}

func TestPackFunctionAppInstallsWithTheWorkspaceNpmrcAndNeverZipsIt(t *testing.T) {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "smith.toml"), "")
	write(t, filepath.Join(ws, ".npmrc"), "@acme:registry=https://feed.example/npm/\n//feed.example/npm/:_authToken=${FEED_TOKEN}\n")
	project := filepath.Join(ws, "apps", "api")
	write(t, filepath.Join(project, "package.json"), `{"name":"api"}`)
	build := filepath.Join(ws, "dist", "apps", "api")
	write(t, filepath.Join(build, "package.json"), `{"name":"api","dependencies":{"@acme/core":"1"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	var seen string
	tools := Tools{Run: func(dir string, argv []string) error {
		if argv[1] == "install" {
			raw, err := os.ReadFile(filepath.Join(dir, ".npmrc"))
			if err != nil {
				t.Errorf("the install ran without the workspace .npmrc: %v", err)
			}
			seen = string(raw)
		}
		return nil
	}}
	zipPath, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "api", WithDependencies: true, Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seen, "@acme:registry=https://feed.example/npm/") {
		t.Errorf("npm saw %q", seen)
	}
	for _, name := range zipNames(t, zipPath) {
		if strings.HasSuffix(name, ".npmrc") {
			t.Errorf("%s is in the zip: a token line must never ship", name)
		}
	}
}

func TestNearestNpmrcStopsAtTheWorkspaceRoot(t *testing.T) {
	outer := t.TempDir()
	write(t, filepath.Join(outer, ".npmrc"), "outside the workspace\n")
	ws := filepath.Join(outer, "ws")
	write(t, filepath.Join(ws, "smith.toml"), "")
	project := filepath.Join(ws, "apps", "api")
	write(t, filepath.Join(project, "package.json"), "{}")
	if got := nearestNpmrc(project); got != "" {
		t.Errorf("found %s above the workspace root", got)
	}
	write(t, filepath.Join(project, ".npmrc"), "own\n")
	if got := nearestNpmrc(project); got != filepath.Join(project, ".npmrc") {
		t.Errorf("the project's own .npmrc was not first: %q", got)
	}
}

func TestAPrebuiltCheckLaysOutTheStageButBuildsInstallsAndZipsNothing(t *testing.T) {
	ws := t.TempDir()
	lib := filepath.Join(ws, "libs", "greeter")
	write(t, filepath.Join(lib, "package.json"), `{"name":"@acme/greeter","main":"index.js","scripts":{"build":"x"}}`)
	write(t, filepath.Join(lib, "index.js"), "module.exports = 1")
	project := filepath.Join(ws, "apps", "fn")
	write(t, filepath.Join(project, "package.json"), `{"name":"fn","dependencies":{"@acme/greeter":"*"}}`)
	if err := os.MkdirAll(filepath.Join(ws, "node_modules", "@acme"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(lib, filepath.Join(ws, "node_modules", "@acme", "greeter")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	build := filepath.Join(ws, "dist", "apps", "fn")
	write(t, filepath.Join(build, "package.json"), `{"name":"fn","main":"dist/index.js","dependencies":{"@acme/greeter":"*","left-pad":"1"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	var ran []string
	packed := false
	tools := Tools{
		Run: func(dir string, argv []string) error { ran = append(ran, strings.Join(argv, " ")); return nil },
		Output: func(dir string, argv []string) (string, error) {
			packed = true
			return "acme-greeter-1.0.0.tgz\n", nil
		},
	}
	got, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "fn", WithDependencies: true, Prebuilt: true, CheckOnly: true, Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	if got != "" || len(ran) != 0 || !packed {
		t.Fatalf("zip %q, ran %v, library vendored %v: the graph built everything, a check installs nothing", got, ran, packed)
	}
	for _, left := range []string{"stage", "fn.zip"} {
		if _, err := os.Stat(filepath.Join(build, left)); err == nil {
			t.Errorf("%s is left behind", left)
		}
	}
}

func TestACheckLeavesTheStageAndZipOfThePackageTaskAlone(t *testing.T) {
	ws := t.TempDir()
	project := filepath.Join(ws, "apps", "fn")
	write(t, filepath.Join(project, "package.json"), `{"name":"fn"}`)
	build := filepath.Join(ws, "dist", "apps", "fn")
	write(t, filepath.Join(build, "package.json"), `{"name":"fn","main":"dist/index.js"}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	// What a package task of the same app, running at the same time, has written.
	write(t, filepath.Join(build, "stage", "dist", "index.js"), "x")
	write(t, filepath.Join(build, "fn.zip"), "zip")
	tools := Tools{Run: func(string, []string) error { return nil }, Output: func(string, []string) (string, error) { return "", nil }}
	if _, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "fn", Prebuilt: true, CheckOnly: true, Tools: tools}); err != nil {
		t.Fatal(err)
	}
	for _, kept := range []string{filepath.Join("stage", "dist", "index.js"), "fn.zip"} {
		if _, err := os.Stat(filepath.Join(build, kept)); err != nil {
			t.Errorf("the check removed %s of the package task: %v", kept, err)
		}
	}
}

func TestPackFunctionAppVendorsATarballTheAppNamesByPath(t *testing.T) {
	workspace := t.TempDir()
	project := filepath.Join(workspace, "apps", "api")
	build := filepath.Join(workspace, "dist", "apps", "api")
	write(t, filepath.Join(workspace, "libs", "craw", "craw-1.0.0.tgz"), "tarball")
	write(t, filepath.Join(build, "package.json"), `{"name":"api","dependencies":{"craw":"file:../../libs/craw/craw-1.0.0.tgz"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	tools := Tools{Run: func(dir string, argv []string) error { return nil }}
	zipPath, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "api", Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	names := zipNames(t, zipPath)
	if !slices.Contains(names, "vendor/craw-1.0.0.tgz") {
		t.Errorf("the tarball is copied into the zip: %v", names)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	for _, f := range zr.File {
		if f.Name != "package.json" {
			continue
		}
		r, _ := f.Open()
		raw := make([]byte, f.UncompressedSize64)
		_, _ = r.Read(raw)
		_ = r.Close()
		if !strings.Contains(string(raw), `"file:./vendor/craw-1.0.0.tgz"`) {
			t.Errorf("the manifest points at the copy: %s", raw)
		}
	}
}

func TestPackFunctionAppNamesATarballThatIsMissing(t *testing.T) {
	project, build := t.TempDir(), filepath.Join(t.TempDir(), "out")
	write(t, filepath.Join(build, "package.json"), `{"name":"api","dependencies":{"craw":"file:../gone/craw-1.0.0.tgz"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	tools := Tools{Run: func(dir string, argv []string) error { return nil }}
	_, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "api", Tools: tools})
	if err == nil || !strings.Contains(err.Error(), "craw names ../gone/craw-1.0.0.tgz") {
		t.Errorf("err = %v", err)
	}
}

func TestPackFunctionAppCarriesTheWorkspaceOverrides(t *testing.T) {
	workspace := t.TempDir()
	project := filepath.Join(workspace, "apps", "api")
	build := filepath.Join(workspace, "dist", "apps", "api")
	write(t, filepath.Join(workspace, "package.json"), `{"workspaces":["apps/*"],
		"dependencies":{"core":"file:libs/core-2.tgz"},
		"overrides":{"core":"$core","cli":"$cli","x":{"y":"1"}}}`)
	write(t, filepath.Join(workspace, "libs", "core-2.tgz"), "core")
	write(t, filepath.Join(workspace, "libs", "cli-1.tgz"), "cli")
	write(t, filepath.Join(build, "package.json"), `{"name":"api","dependencies":{"cli":"file:../../libs/cli-1.tgz"}}`)
	write(t, filepath.Join(build, "dist", "index.js"), "x")
	var staged map[string]any
	var vendored error
	tools := Tools{Run: func(dir string, argv []string) error {
		if argv[1] == "install" {
			staged, _ = readManifest(filepath.Join(dir, "package.json"))
			_, vendored = os.Stat(filepath.Join(dir, "vendor", "core-2.tgz"))
		}
		return nil
	}}
	if _, err := PackFunctionApp(PackOptions{ProjectDir: project, BuildDir: build, Name: "api", Tools: tools, WithDependencies: true}); err != nil {
		t.Fatal(err)
	}
	overrides := stringMap(staged["overrides"])
	if overrides["core"] != "file:./vendor/core-2.tgz" {
		t.Errorf("a $name override takes the root's tarball, vendored: %v", overrides["core"])
	}
	if overrides["cli"] != "$cli" {
		t.Errorf("an override of a direct dependency follows it: %v", overrides["cli"])
	}
	if stringMap(overrides["x"])["y"] != "1" {
		t.Errorf("a nested override is carried: %v", overrides["x"])
	}
	if vendored != nil {
		t.Errorf("the root's tarball is in the stage: %v", vendored)
	}
}
