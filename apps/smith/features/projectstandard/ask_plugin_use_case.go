package projectstandard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/host"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Answer is what smith's standard changes in the projects asked about.
type Answer struct {
	// Differences are the files that are not as the standard has them: whole
	// files, manifest keys, and config files the standard removes.
	Differences []Difference
	// NoStandard names the projects no plugin gives config files for (a
	// project with no stack, or a stack whose plugins have no standard yet):
	// smith leaves them as they are.
	NoStandard []string
	// Unrecorded are the options smith.toml records that the standard no
	// longer keeps; applying removes them from smith.toml.
	Unrecorded []Unrecorded
	// Owned are the workspace-relative config files the projects own
	// ([projects.<name>] owns): smith leaves them as they are.
	Owned []string
	// Warnings say what a change may break: a kept script that names a file
	// the standard removes.
	Warnings []string
}

// Ask asks one plugin for the standard of its projects.
//
// Parameters: c is the plugin; projects are the projects it is asked about;
// choices are the choices of each project's stack, by project name.
// Returns: the plugin's answer; nothing for a plugin without the standard
// capability, or with no projects.
// Errors: the call fails.
func Ask(c *host.Client, projects []protocol.Project, choices map[string][]string) (protocol.StandardResult, error) {
	if len(projects) == 0 || !c.Supports(protocol.MethodStandard) {
		return protocol.StandardResult{}, nil
	}
	var res protocol.StandardResult
	err := c.Call(protocol.MethodStandard, protocol.StandardParams{Projects: projects, Choices: choices}, &res, time.Minute)
	return res, err
}

// Collect compares the standard the plugins gave with the files on disk
// (ADR 0115). A project counts only when some plugin gives it a whole config
// file; the others are named in NoStandard and stay as they are. For each
// project that counts:
//   - each standard file is compared; a JSON one keeps the keys its plugin
//     names as Recordable (recorded in smith.toml) and the options smith.toml
//     records, and is compared by value;
//   - the keys standards of one manifest are joined, the scripts among them:
//     the manifest's scripts become the standard's alone, and a manifest that
//     loses a script is kept as <file>.pre-smith;
//   - a file of the project's folder that matches its config patterns and that
//     no plugin gives is removed, its copy kept as <file>.pre-smith;
//   - a file the project owns is neither compared nor removed, and a key it
//     owns ("package.json#jest") keeps its value.
//
// Parameters: root is the workspace; projects are the projects asked about;
// res is the plugins' answers joined; recorded are the options smith.toml
// records; owned are the workspace-relative files, and keys of files, the
// projects own.
// Returns: the answer.
// Errors: a standard file does not fit its mode, or a file on disk does not
// parse in its format.
func Collect(root string, projects []protocol.Project, res protocol.StandardResult, recorded Recorded, owned map[string]bool) (Answer, error) {
	var a Answer
	roots := map[string]string{"": ""}
	covered := map[string]bool{"": true}
	for _, p := range projects {
		roots[p.Name] = p.Root
	}
	for _, f := range res.Files {
		if f.Mode == protocol.StandardFile && f.Project != "" {
			covered[f.Project] = true
		}
	}
	for _, p := range projects {
		if !covered[p.Name] {
			a.NoStandard = append(a.NoStandard, p.Name)
		}
	}
	files, dropped, err := joinKeys(root, res, covered)
	if err != nil {
		return a, err
	}
	standard := map[string]bool{}
	for _, f := range files {
		projectRoot, asked := roots[f.Project]
		if !asked || !covered[f.Project] {
			continue
		}
		if f.Mode == protocol.StandardFile && standard[f.Path] {
			// Two plugins give the same workspace file (tsconfig.browser.json): once is enough.
			continue
		}
		standard[f.Path] = true
		if owned[f.Path] {
			a.Owned = append(a.Owned, f.Path)
			continue
		}
		if f.Mode == protocol.StandardKeys {
			for _, k := range slices.Sorted(maps.Keys(f.Keys)) {
				if owned[f.Path+"#"+k] {
					delete(f.Keys, k)
					a.Owned = append(a.Owned, f.Path+"#"+k)
				}
			}
			if len(f.Keys) == 0 {
				continue
			}
		}
		d, differs, err := compareFile(root, projectRoot, f, recorded)
		if err != nil {
			return a, fmt.Errorf("the standard of %s: %w", f.Path, err)
		}
		if differs {
			if lost := dropped[f.Path]; len(lost) > 0 && d.Exists && d.Copy == "" {
				// The scripts that go are the team's: the manifest they were in stays beside it.
				d.Copy = copyPath(root, f.Path)
				for _, name := range lost {
					d.Lost = append(d.Lost, "scripts."+name)
				}
			}
			a.Differences = append(a.Differences, d)
		}
	}
	a.Unrecorded = unrecorded(projects, covered, files, recorded)
	for p := range owned {
		standard[p] = true
	}
	removed, err := removals(root, roots, covered, res.Configs, standard)
	if err != nil {
		return a, err
	}
	slices.SortStableFunc(a.Differences, func(x, y Difference) int { return strings.Compare(x.File.Path, y.File.Path) })
	a.Differences = append(a.Differences, removed...)
	a.Warnings = scriptWarnings(root, res.Scripts, removed)
	return a, nil
}

// unrecorded are the options smith.toml records for the covered projects that
// their standard does not keep: on a file the standard has, every key outside
// its Recordable paths; on a file it does not have, every key.
func unrecorded(projects []protocol.Project, covered map[string]bool, files []protocol.StandardFileContent, recorded Recorded) []Unrecorded {
	var out []Unrecorded
	for _, p := range projects {
		if !covered[p.Name] {
			continue
		}
		recordable := map[string][]string{}
		for _, f := range files {
			if f.Project == p.Name {
				recordable[strings.TrimPrefix(f.Path, strings.TrimSuffix(p.Root, "/")+"/")] = f.Recordable
			}
		}
		tables := recorded[p.Name]
		names := make([]string, 0, len(tables))
		for name := range tables {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			for _, path := range staleOf(tables[name], recordable[name], nil) {
				out = append(out, Unrecorded{Project: p.Name, ConfigFile: name, Path: path})
			}
		}
	}
	return out
}

// compareFile fits a JSON whole-file standard to its project, then compares
// the file with it.
func compareFile(root, projectRoot string, f protocol.StandardFileContent, recorded Recorded) (Difference, bool, error) {
	configFile := strings.TrimPrefix(f.Path, strings.TrimSuffix(projectRoot, "/")+"/")
	var fit fitted
	if f.Mode == protocol.StandardFile && f.Format == "json" {
		var err error
		if fit, err = fitFile(root, f, recorded[f.Project][configFile]); err != nil {
			return Difference{}, false, err
		}
		if fit.Same {
			return Difference{}, false, nil
		}
		f.Content = string(fit.Content)
	}
	d, differs, err := Compare(root, f)
	if differs {
		d.ConfigFile, d.Record, d.Lost = configFile, fit.Record, fit.Lost
	}
	return d, differs, err
}

// joinKeys is the plugins' files with the keys standards of one file joined
// into one, so a manifest is written once. The scripts of a project join its
// manifest as the "scripts" key: the standard's scripts and no other. dropped
// names, by manifest, the scripts that go.
func joinKeys(root string, res protocol.StandardResult, covered map[string]bool) (files []protocol.StandardFileContent, dropped map[string][]string, err error) {
	var out []protocol.StandardFileContent
	at := map[string]int{}
	keysOf := func(f protocol.StandardFileContent) *protocol.StandardFileContent {
		if i, ok := at[f.Path]; ok {
			return &out[i]
		}
		f.Keys = map[string]json.RawMessage{}
		at[f.Path] = len(out)
		out = append(out, f)
		return &out[len(out)-1]
	}
	for _, f := range res.Files {
		if f.Mode != protocol.StandardKeys {
			out = append(out, f)
			continue
		}
		joined := keysOf(f)
		for k, v := range f.Keys {
			joined.Keys[k] = unescapeHTML(v)
		}
	}
	scripts := map[string]map[string]string{}
	var order []protocol.StandardScripts
	for _, s := range res.Scripts {
		if !covered[s.Project] {
			continue
		}
		if scripts[s.Path] == nil {
			scripts[s.Path] = map[string]string{}
			order = append(order, s)
		}
		maps.Copy(scripts[s.Path], s.Scripts)
	}
	if err := joinDevDependencies(root, res.DevDependencies, covered, keysOf); err != nil {
		return nil, nil, err
	}
	dropped = map[string][]string{}
	for _, s := range order {
		merged, gone, ok, err := standardScripts(root, s.Path, scripts[s.Path])
		if err != nil {
			return nil, nil, fmt.Errorf("the scripts of %s: %w", s.Path, err)
		}
		if !ok {
			continue
		}
		dropped[s.Path] = gone
		joined := keysOf(protocol.StandardFileContent{Project: s.Project, Path: s.Path, Mode: protocol.StandardKeys, Format: "json", Reason: reasonScripts})
		joined.Keys["scripts"] = merged
	}
	return out, dropped, nil
}

// joinDevDependencies sets, on each manifest that lacks some of the packages
// the covered projects' tools need, its "devDependencies" with them added; a
// package the manifest has keeps its version.
func joinDevDependencies(root string, deps []protocol.StandardDependencies, covered map[string]bool, keysOf func(protocol.StandardFileContent) *protocol.StandardFileContent) error {
	want := map[string]map[string]string{}
	var paths []string
	for _, d := range deps {
		if !covered[d.Project] {
			continue
		}
		if want[d.Path] == nil {
			want[d.Path] = map[string]string{}
			paths = append(paths, d.Path)
		}
		maps.Copy(want[d.Path], d.Packages)
	}
	for _, p := range paths {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		doc, err := jsondoc.ParseDocument(jsondoc.StripComments(raw))
		if err != nil {
			return fmt.Errorf("%s: not a JSON object smith can read: %w", p, err)
		}
		var have struct {
			Dependencies, DevDependencies, OptionalDependencies map[string]any
		}
		_ = json.Unmarshal(jsondoc.StripComments(raw), &have)
		dev := doc.Object("devDependencies", true)
		added := false
		for _, name := range slices.Sorted(maps.Keys(want[p])) {
			if slices.ContainsFunc(append([]string{name}, sameTool[name]...), func(n string) bool {
				return have.Dependencies[n] != nil || have.DevDependencies[n] != nil || have.OptionalDependencies[n] != nil
			}) {
				continue
			}
			dev.SetString(name, want[p][name])
			added = true
		}
		if !added {
			continue
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, dev.Bytes()); err != nil {
			return err
		}
		joined := keysOf(protocol.StandardFileContent{Path: p, Mode: protocol.StandardKeys, Format: "json", Reason: reasonDevDependencies})
		joined.Keys["devDependencies"] = compact.Bytes()
	}
	return nil
}

// sameTool names, for a package the standard adds, the packages that give
// the same commands: a manifest that has one of them needs no other.
// npm-run-all2 is the maintained fork of npm-run-all, and both install run-p.
var sameTool = map[string][]string{"npm-run-all2": {"npm-run-all"}}

// reasonDevDependencies says why the standard adds packages to a manifest.
const reasonDevDependencies = "the standard's scripts run these tools; run npm install after"

// reasonScripts says what the standard scripts give the team.
const reasonScripts = "every project of the stack runs its tasks with the same commands, as smith add writes them"

// standardScripts is the "scripts" object of a manifest as the standard has
// it: the standard's scripts alone. A script the manifest has keeps its place,
// a new one comes last, and every other script goes; gone names those. ok is
// false when the manifest does not exist.
func standardScripts(root, manifest string, want map[string]string) (scripts json.RawMessage, gone []string, ok bool, err error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(manifest)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, false, nil
	}
	if err != nil {
		return nil, nil, false, err
	}
	doc, err := jsondoc.ParseDocument(jsondoc.StripComments(raw))
	if err != nil {
		return nil, nil, false, fmt.Errorf("not a JSON object smith can read: %w", err)
	}
	have := doc.Object("scripts", true)
	for _, name := range have.Keys() {
		if _, standard := want[name]; !standard {
			have.Delete(name)
			gone = append(gone, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		have.SetString(name, want[name])
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, have.Bytes()); err != nil {
		return nil, nil, false, err
	}
	return json.RawMessage(compact.Bytes()), gone, true, nil
}

// removals are the config files of the covered projects that no plugin gives:
// each is removed and kept as <file>.pre-smith.
func removals(root string, roots map[string]string, covered map[string]bool, configs []protocol.StandardConfigs, standard map[string]bool) ([]Difference, error) {
	patterns := map[string][]string{}
	for _, c := range configs {
		if _, asked := roots[c.Project]; asked && covered[c.Project] && c.Project != "" {
			patterns[c.Project] = append(patterns[c.Project], c.Patterns...)
		}
	}
	var out []Difference
	for _, project := range slices.Sorted(maps.Keys(patterns)) {
		dir := roots[project]
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			continue
		}
		for _, e := range entries {
			rel := path.Join(dir, e.Name())
			if e.IsDir() || standard[rel] || strings.Contains(e.Name(), CopySuffix) || !matchesAny(e.Name(), patterns[project]) {
				continue
			}
			old, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				return nil, err
			}
			out = append(out, Difference{
				File:   protocol.StandardFileContent{Project: project, Path: rel, Mode: protocol.StandardFile},
				Exists: true, Old: old, Copy: copyPath(root, rel), Remove: true,
			})
		}
	}
	return out, nil
}

// matchesAny says whether a file name matches one of the patterns.
func matchesAny(name string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}

// scriptWarnings name the scripts the standard keeps that name a file it
// removes: they would fail once the file is gone.
func scriptWarnings(root string, standard []protocol.StandardScripts, removed []Difference) []string {
	if len(removed) == 0 {
		return nil
	}
	set := map[string]map[string]bool{}
	for _, s := range standard {
		if set[s.Path] == nil {
			set[s.Path] = map[string]bool{}
		}
		for name := range s.Scripts {
			set[s.Path][name] = true
		}
	}
	var out []string
	for _, d := range removed {
		manifest := path.Join(path.Dir(d.File.Path), "package.json")
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(manifest)))
		if err != nil {
			continue
		}
		var m struct {
			Scripts map[string]string `json:"scripts"`
		}
		if json.Unmarshal(jsondoc.StripComments(raw), &m) != nil {
			continue
		}
		base := path.Base(d.File.Path)
		for _, name := range slices.Sorted(maps.Keys(m.Scripts)) {
			if !set[manifest][name] && strings.Contains(m.Scripts[name], base) {
				out = append(out, fmt.Sprintf("%s: the script %q names %s, which this change removes", manifest, name, base))
			}
		}
	}
	return out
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

// unescapeHTML undoes the escaping Go's JSON encoder gives <, > and & on the
// way from a plugin (a backslash, u and the code 003c, 003e or 0026), so a
// value compares with, and is written as, the text a person writes. An escape
// that is itself escaped (two backslashes) stays.
func unescapeHTML(raw json.RawMessage) json.RawMessage {
	const backslash = 0x5c
	if !bytes.Contains(raw, []byte{backslash, 'u', '0', '0'}) {
		return raw
	}
	plain := map[string]byte{"003c": '<', "003C": '<', "003e": '>', "003E": '>', "0026": '&'}
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] != backslash || i+1 >= len(raw) {
			out = append(out, raw[i])
			continue
		}
		if raw[i+1] == 'u' && i+5 < len(raw) {
			if c, ok := plain[string(raw[i+2:i+6])]; ok {
				out, i = append(out, c), i+5
				continue
			}
		}
		out = append(out, raw[i], raw[i+1])
		i++
	}
	return out
}
