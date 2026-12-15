package releaseassets

import (
	"slices"
	"strings"
	"testing"
)

func TestBuildEnvLeavesSmithVersionToTheLauncher(t *testing.T) {
	env := buildEnv("windows-x64", "0.1.0", "desktop@0.1.0")
	want := []string{"SMITH_PLATFORM=windows-x64", "SMITH_RELEASE_VERSION=0.1.0", "SMITH_TAG=desktop@0.1.0"}
	if !slices.Equal(env, want) {
		t.Fatalf("buildEnv = %v, want %v", env, want)
	}
	for _, e := range env {
		if strings.HasPrefix(e, "SMITH_VERSION=") {
			t.Fatalf("buildEnv sets %s, which makes the smith launcher run that smith version", e)
		}
	}
}
