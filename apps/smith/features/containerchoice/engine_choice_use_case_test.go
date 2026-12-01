package containerchoice

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
)

func TestTheSavedEngineReachesTheRunUnlessTheVariableIsSet(t *testing.T) {
	home := t.TempDir()
	if err := Save(home, MachineSettings{ContainerEngine: "podman"}); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	set := func(k, v string) error { env[k] = v; return nil }
	ApplySaved(home, func(k string) string { return env[k] }, set)
	if env[containerengine.EnvVar] != "podman" {
		t.Fatalf("the saved engine is not applied: %v", env)
	}
	env[containerengine.EnvVar] = "docker"
	ApplySaved(home, func(k string) string { return env[k] }, set)
	if env[containerengine.EnvVar] != "docker" {
		t.Fatalf("the variable the person set must win: %v", env)
	}
}

func TestChoosingAutoForgetsTheEngine(t *testing.T) {
	home := t.TempDir()
	t.Setenv(containerengine.EnvVar, "")
	var out bytes.Buffer
	if err := choose(&out, home, "podman"); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load(home); s.ContainerEngine != "podman" || !strings.Contains(out.String(), "now uses podman") {
		t.Fatalf("saved %+v, said %q", s, out.String())
	}
	if err := choose(&out, home, "auto"); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load(home); s.ContainerEngine != "" {
		t.Fatalf("auto must forget the engine: %+v", s)
	}
}

func TestTheQuestionTakesAKnownEngineOrATypedProgram(t *testing.T) {
	var out bytes.Buffer
	if got := ask(bufio.NewReader(strings.NewReader("3\n")), &out, ""); got != "podman" {
		t.Fatalf("3 is podman (after Find it and docker): %q\n%s", got, out.String())
	}
	if got := ask(bufio.NewReader(strings.NewReader("5\n/opt/finch/bin/finch\n")), &out, ""); got != "/opt/finch/bin/finch" {
		t.Fatalf("Other takes the typed program: %q", got)
	}
	for _, want := range []string{"Find it", "docker", "podman", "nerdctl", "Other…"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the list misses %q:\n%s", want, out.String())
		}
	}
}
