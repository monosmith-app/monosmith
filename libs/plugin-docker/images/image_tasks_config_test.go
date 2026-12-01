package images

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestContribute(t *testing.T) {
	ws := t.TempDir()
	for _, dir := range []string{"apps/API", "apps/cli", "libs/core"} {
		_ = os.MkdirAll(filepath.Join(ws, filepath.FromSlash(dir)), 0o755)
	}
	_ = os.WriteFile(filepath.Join(ws, "apps", "API", Dockerfile), nil, 0o644)
	_ = os.WriteFile(filepath.Join(ws, "libs", "core", Dockerfile), nil, 0o644)
	build := map[string]protocol.Task{"build": {}}
	res := Contribute(ws, protocol.ContributeParams{Projects: []protocol.Project{
		{Name: "API", Root: "apps/API", Kind: protocol.ProjectApp, Version: "1.2.0", Tasks: build},
		{Name: "cli", Root: "apps/cli", Kind: protocol.ProjectApp, Tasks: build},
		{Name: "core", Root: "libs/core", Kind: protocol.ProjectLib},
	}})
	if len(res.Projects) != 1 {
		t.Fatalf("only an app with a Dockerfile ships: %+v", res.Projects)
	}
	image := res.Projects["API"].Tasks[TaskName]
	if got := strings.Join(image.Command, " "); got != "docker build -f apps/API/Dockerfile -t api:local -t api:latest ." {
		t.Errorf("command %q: the manifest's version is not what release publishes", got)
	}
	if image.Cwd != "." || image.DependsOn[0] != "build" || image.Cache {
		t.Errorf("image %+v", image)
	}
}

func TestTheImageIsNamedAsReleasePushesIt(t *testing.T) {
	ws := t.TempDir()
	_ = os.MkdirAll(filepath.Join(ws, "apps", "azure-host"), 0o755)
	_ = os.WriteFile(filepath.Join(ws, "apps", "azure-host", Dockerfile), nil, 0o644)
	res := Contribute(ws, protocol.ContributeParams{Projects: []protocol.Project{
		{Name: "azure-host", Root: "apps/azure-host", Kind: protocol.ProjectApp, Version: "0.0.1", Settings: map[string]map[string]any{"docker": {
			"registries": []any{"ghcr.io/open-craw", "docker.io/opencraw"}, "image": "opencraw-azure-host",
		}}},
	}})
	got := strings.Join(res.Projects["azure-host"].Tasks[TaskName].Command, " ")
	if got != "docker build -f apps/azure-host/Dockerfile -t ghcr.io/open-craw/opencraw-azure-host:local -t ghcr.io/open-craw/opencraw-azure-host:latest ." {
		t.Errorf("command %q", got)
	}
	// Settings that contradict each other leave the image buildable under its
	// bare name; doctor and release report the contradiction.
	res = Contribute(ws, protocol.ContributeParams{Projects: []protocol.Project{
		{Name: "azure-host", Root: "apps/azure-host", Kind: protocol.ProjectApp, Settings: map[string]map[string]any{"docker": {
			"registry": "ghcr.io/a", "registries": []any{"docker.io/b"},
		}}},
	}})
	if got := strings.Join(res.Projects["azure-host"].Tasks[TaskName].Command, " "); !strings.Contains(got, "-t azure-host:local") {
		t.Errorf("command %q", got)
	}
}

func TestTheContextIsTheDirectoryTheSettingsName(t *testing.T) {
	p := protocol.Project{Root: "apps/azure-host", Settings: map[string]map[string]any{"docker": {"context": "apps/azure-host"}}}
	if got := strings.Join(BuildArgs(p, "host:dev"), " "); got != "docker build -f apps/azure-host/Dockerfile -t host:dev apps/azure-host" {
		t.Errorf("command %q", got)
	}
	if got := Context(protocol.Project{}); got != "." {
		t.Errorf("default context %q", got)
	}
}

func TestTheImageIsVerifiedOnPullRequestsUnlessTurnedOff(t *testing.T) {
	ws := t.TempDir()
	for _, dir := range []string{"apps/on", "apps/off"} {
		_ = os.MkdirAll(filepath.Join(ws, filepath.FromSlash(dir)), 0o755)
		_ = os.WriteFile(filepath.Join(ws, filepath.FromSlash(dir), Dockerfile), nil, 0o644)
	}
	res := Contribute(ws, protocol.ContributeParams{Projects: []protocol.Project{
		{Name: "on", Root: "apps/on", Kind: protocol.ProjectApp},
		{Name: "off", Root: "apps/off", Kind: protocol.ProjectApp, Settings: map[string]map[string]any{"docker": {"verify": false}}},
	}})
	if !res.Projects["on"].Tasks[TaskName].Verify || res.Projects["off"].Tasks[TaskName].Verify {
		t.Errorf("on %v, off %v", res.Projects["on"].Tasks[TaskName].Verify, res.Projects["off"].Tasks[TaskName].Verify)
	}
}

func TestTheImageIsBuiltAfterTheAppIsPruned(t *testing.T) {
	ws := t.TempDir()
	_ = os.MkdirAll(filepath.Join(ws, "apps", "api"), 0o755)
	_ = os.WriteFile(filepath.Join(ws, "apps", "api", Dockerfile), nil, 0o644)
	res := Contribute(ws, protocol.ContributeParams{Projects: []protocol.Project{
		{Name: "api", Root: "apps/api", Kind: protocol.ProjectApp, Tasks: map[string]protocol.Task{"build": {}, PruneTask: {}}},
	}})
	if got := strings.Join(res.Projects["api"].Tasks[TaskName].DependsOn, ","); got != "build,prune" {
		t.Errorf("dependsOn %s", got)
	}
}

// TestMain fixes the container engine to docker, so the build commands the
// tests expect do not depend on what this machine has on PATH.
func TestMain(m *testing.M) {
	_ = os.Setenv(containerengine.EnvVar, "docker")
	os.Exit(m.Run())
}
