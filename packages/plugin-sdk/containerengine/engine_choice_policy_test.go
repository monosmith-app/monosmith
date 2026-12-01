package containerengine

import (
	"errors"
	"testing"
)

func TestResolvePicksTheVariableThenThePathThenDocker(t *testing.T) {
	onPath := func(names ...string) func(string) (string, error) {
		return func(n string) (string, error) {
			for _, x := range names {
				if x == n {
					return "/bin/" + n, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	env := func(v string) func(string) string { return func(string) string { return v } }
	cases := map[string]struct {
		env  string
		path []string
		want Choice
	}{
		"the variable wins":       {"podman", []string{"docker"}, Choice{"podman", Chosen}},
		"a typed program":         {`C:\tools\finch.exe`, nil, Choice{`C:\tools\finch.exe`, Chosen}},
		"auto finds docker first": {"auto", []string{"podman", "docker"}, Choice{"docker", Found}},
		"podman alone":            {"", []string{"podman"}, Choice{"podman", Found}},
		"nothing on PATH":         {"", nil, Choice{"docker", Missing}},
	}
	for name, c := range cases {
		if got := Resolve(env(c.env), onPath(c.path...)); got != c.want {
			t.Errorf("%s: got %+v, want %+v", name, got, c.want)
		}
	}
	if s := (Choice{"podman", Found}).String(); s != "container engine: podman (found)" {
		t.Errorf("String %q", s)
	}
}
