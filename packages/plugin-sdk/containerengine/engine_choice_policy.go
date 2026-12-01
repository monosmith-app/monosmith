package containerengine

import (
	"os"
	"os/exec"
	"strings"
)

// EnvVar names the container engine. A person sets it for one run (or on CI);
// smith sets it from the choice saved for the machine (smith tools engine).
const EnvVar = "SMITH_CONTAINER_ENGINE"

// Auto is the value that asks smith to find the engine itself.
const Auto = "auto"

// Known are the engines smith offers and looks for, in the order it tries them.
var Known = []string{"docker", "podman", "nerdctl"}

// Source says how the engine was picked.
type Source string

const (
	// Chosen is an engine named by EnvVar (or the machine's saved choice).
	Chosen Source = "chosen"
	// Found is the first Known engine on PATH.
	Found Source = "found"
	// Missing is docker when no Known engine is on PATH.
	Missing Source = "none found"
)

// Choice is the engine smith runs and how it was picked.
type Choice struct {
	Program string
	Source  Source
}

// String is the line smith prints: "container engine: podman (found)".
func (c Choice) String() string {
	return "container engine: " + c.Program + " (" + string(c.Source) + ")"
}

// Resolve picks the engine: EnvVar unless it is empty or Auto, else the first
// Known engine on PATH, else docker.
//
// Parameters: getenv reads a variable; lookPath finds a program on PATH.
// Returns: the engine and how it was picked.
func Resolve(getenv func(string) string, lookPath func(string) (string, error)) Choice {
	if p := strings.TrimSpace(getenv(EnvVar)); p != "" && !strings.EqualFold(p, Auto) {
		return Choice{Program: p, Source: Chosen}
	}
	for _, k := range Known {
		if _, err := lookPath(k); err == nil {
			return Choice{Program: k, Source: Found}
		}
	}
	return Choice{Program: Known[0], Source: Missing}
}

// Current is Resolve on this process's environment and PATH.
func Current() Choice { return Resolve(os.Getenv, exec.LookPath) }

// Argv is argv with its program replaced by the current engine: the commands
// are written as docker commands, which podman and nerdctl accept too.
//
// Parameters: argv is a docker command line, "docker" first.
// Returns: a copy that runs the current engine.
func Argv(argv []string) []string {
	out := append([]string{}, argv...)
	if len(out) > 0 {
		out[0] = Current().Program
	}
	return out
}
