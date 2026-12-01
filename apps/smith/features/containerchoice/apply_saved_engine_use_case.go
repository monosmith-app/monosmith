package containerchoice

import (
	"os"
	"os/exec"
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
)

// ApplySaved hands the engine saved for this machine to the run: it sets
// containerengine.EnvVar, which plugins and tasks inherit. A variable the
// person set already wins, and nothing saved leaves smith to find an engine.
//
// Parameters: home is the smith home; getenv and setenv read and set a variable.
func ApplySaved(home string, getenv func(string) string, setenv func(string, string) error) {
	if home == "" || getenv(containerengine.EnvVar) != "" {
		return
	}
	if s, err := Load(home); err == nil && s.ContainerEngine != "" {
		_ = setenv(containerengine.EnvVar, s.ContainerEngine)
	}
}

// Use saves the engine for this machine ("" or auto to find one) and makes
// this process and the runs it starts use it at once.
//
// Parameters: home is the smith home; engine is the program, "" or auto.
// Returns: an error when the choice cannot be saved.
func Use(home, engine string) error {
	engine = strings.TrimSpace(engine)
	if strings.EqualFold(engine, containerengine.Auto) {
		engine = ""
	}
	s, err := Load(home)
	if err != nil {
		return err
	}
	s.ContainerEngine = engine
	if err := Save(home, s); err != nil {
		return err
	}
	if engine == "" {
		return os.Unsetenv(containerengine.EnvVar)
	}
	return os.Setenv(containerengine.EnvVar, engine)
}

// FoundOnPath is where a program is on PATH, "" when it is not there.
//
// Parameters: program is the name to look for.
// Returns: its path, or "".
func FoundOnPath(program string) string {
	p, err := exec.LookPath(program)
	if err != nil {
		return ""
	}
	return p
}
