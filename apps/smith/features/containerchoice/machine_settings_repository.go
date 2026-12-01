package containerchoice

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// fileName is the file in the smith home that holds the settings of this machine.
const fileName = "machine.json"

// MachineSettings are the settings of one machine, not of a workspace.
type MachineSettings struct {
	// ContainerEngine is the program smith runs for images; "" finds one.
	ContainerEngine string `json:"containerEngine,omitempty"`
}

// Path is the settings file in the smith home.
//
// Parameters: home is the smith home.
// Returns: the file path.
func Path(home string) string { return filepath.Join(home, fileName) }

// Load reads the machine settings; a missing file is the zero settings.
//
// Parameters: home is the smith home.
// Returns: the settings, or an error when the file cannot be read or parsed.
func Load(home string) (MachineSettings, error) {
	var s MachineSettings
	raw, err := os.ReadFile(Path(home))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

// Save writes the machine settings.
//
// Parameters: home is the smith home; s are the settings.
// Returns: an error when the file cannot be written.
func Save(home string, s MachineSettings) error {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(home), append(raw, '\n'), 0o644)
}
