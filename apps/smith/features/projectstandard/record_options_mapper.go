package projectstandard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/workspace"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/tomltext"
)

// Recorded are the options projects record in smith.toml, by project name,
// then by project-relative file.
type Recorded map[string]map[string]map[string]any

// RecordedOf reads the options smith.toml records ([projects.<name>.config]).
//
// Parameters: cfg is smith.toml.
// Returns: the recorded options; empty when none.
func RecordedOf(cfg workspace.Config) Recorded {
	out := Recorded{}
	for name, p := range cfg.Projects {
		if len(p.Config) > 0 {
			out[name] = p.Config
		}
	}
	return out
}

// RecordEdit is the smith.toml that records the options of the differences,
// each under [projects.<name>.config."<file>"], with the rest of the file as
// it is.
//
// Parameters: root is the workspace; diffs are the differences.
// Returns: the edit, and false when no difference records an option.
// Errors: smith.toml cannot be read, or a value cannot be written as TOML.
func RecordEdit(root string, diffs []Difference) (protocol.FileEdit, bool, error) {
	records := false
	for _, d := range diffs {
		records = records || len(d.Record) > 0
	}
	if !records {
		return protocol.FileEdit{}, false, nil
	}
	raw, err := os.ReadFile(filepath.Join(root, workspace.FileName))
	if err != nil {
		return protocol.FileEdit{}, false, err
	}
	text := string(raw)
	for _, d := range diffs {
		for _, o := range d.Record {
			value, err := tomlValue(o.Value)
			if err != nil {
				return protocol.FileEdit{}, false, fmt.Errorf("%s %s: %w", d.File.Path, strings.Join(o.Path, "."), err)
			}
			table := "projects." + tomlKey(d.File.Project) + ".config." + tomlKey(d.ConfigFile)
			for _, k := range o.Path[:len(o.Path)-1] {
				table += "." + tomlKey(k)
			}
			text = tomltext.SetRaw(text, table, tomlKey(o.Path[len(o.Path)-1]), value)
		}
	}
	return protocol.FileEdit{Path: workspace.FileName, Content: text}, true, nil
}

var bareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// tomlKey writes a key bare when TOML allows it, quoted otherwise.
func tomlKey(k string) string {
	if bareKey.MatchString(k) {
		return k
	}
	return strconv.Quote(k)
}

// tomlValue writes a decoded JSON value as an inline TOML value.
func tomlValue(v any) (string, error) {
	switch v := v.(type) {
	case string:
		return strconv.Quote(v), nil
	case bool:
		return strconv.FormatBool(v), nil
	case json.Number:
		return v.String(), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), nil
	case []any:
		parts := make([]string, len(v))
		for i, e := range v {
			s, err := tomlValue(e)
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			s, err := tomlValue(v[k])
			if err != nil {
				return "", err
			}
			parts[i] = tomlKey(k) + " = " + s
		}
		return "{ " + strings.Join(parts, ", ") + " }", nil
	}
	return "", fmt.Errorf("a %T value cannot be written in smith.toml", v)
}
