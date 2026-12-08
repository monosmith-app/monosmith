package projectstandard

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/host"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Answer is what one plugin said about its projects' files.
type Answer struct {
	// Projects are the projects the plugin was asked about.
	Projects []protocol.Project
	// Standard lists, by project name ("" for the workspace), the files the
	// plugin has a standard for, whether they differ or not.
	Standard map[string][]string
	// Differences are the files that are not as the standard has them, in the
	// plugin's order.
	Differences []Difference
}

// Ask asks one plugin for the standard of its projects' files and compares
// them with the files on disk. A plugin without the standard capability, or
// with no projects, gives nothing.
//
// Parameters: root is the workspace; c is the plugin; projects are the
// projects it serves; recorded are the options smith.toml records.
// Returns: the answer.
// Errors: the call fails, or a standard file does not fit its mode or the
// file on disk does not parse.
func Ask(root string, c *host.Client, projects []protocol.Project, recorded Recorded) (Answer, error) {
	a := Answer{Projects: projects, Standard: map[string][]string{}}
	if len(projects) == 0 || !c.Supports(protocol.MethodStandard) {
		return a, nil
	}
	var res protocol.StandardResult
	if err := c.Call(protocol.MethodStandard, protocol.StandardParams{Projects: projects}, &res, time.Minute); err != nil {
		return a, err
	}
	return Collect(root, projects, res, recorded)
}

// Collect compares a plugin's standard files with the files on disk. A JSON
// file standard is first fitted to its project: the options smith.toml
// records, the keys the build owns and the project's own choices are merged
// in, and it is compared by value (ADR 0114).
//
// Parameters: root is the workspace; projects are the projects asked about;
// res is the plugin's answer; recorded are the options smith.toml records.
// Returns: the answer; a file of a project not asked about is left out.
// Errors: a standard file does not fit its mode, or the file on disk does not
// parse in its format.
func Collect(root string, projects []protocol.Project, res protocol.StandardResult, recorded Recorded) (Answer, error) {
	a := Answer{Projects: projects, Standard: map[string][]string{}}
	roots := map[string]string{"": ""}
	for _, p := range projects {
		roots[p.Name] = p.Root
	}
	for _, f := range res.Files {
		projectRoot, asked := roots[f.Project]
		if !asked {
			continue
		}
		a.Standard[f.Project] = append(a.Standard[f.Project], f.Path)
		configFile := strings.TrimPrefix(f.Path, strings.TrimSuffix(projectRoot, "/")+"/")
		var fit fitted
		if f.Mode == protocol.StandardFile && f.Format == "json" {
			var err error
			if fit, err = fitFile(root, f, recorded[f.Project][configFile]); err != nil {
				return a, fmt.Errorf("the standard of %s: %w", f.Path, err)
			}
			if fit.Same {
				continue
			}
			f.Content = string(fit.Content)
		}
		d, differs, err := Compare(root, f)
		if err != nil {
			return a, fmt.Errorf("the standard of %s: %w", f.Path, err)
		}
		if differs {
			d.ConfigFile, d.Record, d.Lost = configFile, fit.Record, fit.Lost
			a.Differences = append(a.Differences, d)
		}
	}
	return a, nil
}

// fitFile reads the file a JSON standard is for and fits the standard to it.
func fitFile(root string, f protocol.StandardFileContent, recorded map[string]any) (fitted, error) {
	if !filepath.IsLocal(filepath.FromSlash(f.Path)) {
		return fitted{}, fmt.Errorf("%s: a standard file must be inside the workspace", f.Path)
	}
	disk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Path)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fitted{}, err
	}
	return fit(f, disk, err == nil, recorded)
}
