package projectstandard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Option is one value a project records in smith.toml for a file: Path is the
// key path inside the file (["compilerOptions", "lib"]).
type Option struct {
	Path  []string
	Value any
}

// fitted is a JSON standard file fitted to one project.
type fitted struct {
	// Content is the standard with the recorded options and the new options
	// to record merged in.
	Content []byte
	// Record are the project's choices the file has and smith.toml lacks.
	Record []Option
	// Lost are the dotted key paths the file sets that Content does not.
	Lost []string
	// Same is true when the file on disk already has Content's values.
	Same bool
}

// fit merges into a JSON standard file what the project keeps: the options
// smith.toml records for the file, and the values the file has at the paths
// its plugin names as Recordable, which are then to be recorded. Every other
// key the file sets differently is lost: the standard is smith's opinion
// (ADR 0115).
//
// Parameters: f is the plugin's standard (Format "json"); disk is the file on
// disk, read only when exists; recorded is the file's table in smith.toml.
// Returns: the fitted file.
// Errors: the standard or the file on disk is not a JSON object.
func fit(f protocol.StandardFileContent, disk []byte, exists bool, recorded map[string]any) (fitted, error) {
	doc, err := jsondoc.ParseDocument([]byte(f.Content))
	if err != nil {
		return fitted{}, fmt.Errorf("the standard is not a JSON object: %w", err)
	}
	if err := mergeInto(doc, keptOf(recorded, f.Recordable)); err != nil {
		return fitted{}, err
	}
	if !exists {
		return fitted{Content: doc.Bytes()}, nil
	}
	have, err := decodeJSON(jsondoc.StripComments(disk))
	if err != nil {
		return fitted{}, fmt.Errorf("not a JSON object smith can read: %w", err)
	}
	want, err := decodeJSON(doc.Bytes())
	if err != nil {
		return fitted{}, err
	}
	var out fitted
	for _, p := range f.Recordable {
		path := splitPath(p)
		v, ok := lookup(have, path)
		if !ok || hasNull(v) {
			continue
		}
		if w, ok := lookup(want, path); ok && reflect.DeepEqual(v, w) {
			continue
		}
		if err := setPath(doc, path, v); err != nil {
			return fitted{}, err
		}
		out.Record = append(out.Record, Option{Path: path, Value: v})
	}
	if want, err = decodeJSON(doc.Bytes()); err != nil {
		return fitted{}, err
	}
	out.Lost = lostKeys(have, want, "")
	out.Same = reflect.DeepEqual(have, want)
	out.Content = doc.Bytes()
	return out, nil
}

// keptOf is the part of a file's recorded table at the paths the standard lets
// the project keep; an option recorded anywhere else is stale and has no
// effect.
func keptOf(recorded map[string]any, recordable []string) map[string]any {
	out := map[string]any{}
	for _, p := range recordable {
		path := splitPath(p)
		v, ok := lookup(recorded, path)
		if !ok {
			continue
		}
		m := out
		for _, k := range path[:len(path)-1] {
			sub, ok := m[k].(map[string]any)
			if !ok {
				sub = map[string]any{}
				m[k] = sub
			}
			m = sub
		}
		m[path[len(path)-1]] = v
	}
	return out
}

// staleOf are the key paths of a file's recorded table that the standard does
// not let the project keep, down to each recorded value, so each one can be
// removed from its table.
func staleOf(recorded map[string]any, recordable []string, prefix []string) [][]string {
	var out [][]string
	keys := make([]string, 0, len(recorded))
	for k := range recorded {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		path := append(append([]string{}, prefix...), k)
		dotted := strings.Join(path, ".")
		if slices.Contains(recordable, dotted) {
			continue
		}
		if sub, ok := recorded[k].(map[string]any); ok {
			out = append(out, staleOf(sub, recordable, path)...)
			continue
		}
		out = append(out, path)
	}
	return out
}

// mergeInto sets the recorded values in the document: an object merges into
// the document's object, member by member; any other value replaces.
func mergeInto(doc *jsondoc.Document, recorded map[string]any) error {
	keys := make([]string, 0, len(recorded))
	for k := range recorded {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if sub, ok := recorded[k].(map[string]any); ok {
			if err := mergeInto(doc.Object(k, true), sub); err != nil {
				return err
			}
			continue
		}
		if err := doc.SetJSON(k, recorded[k]); err != nil {
			return fmt.Errorf("the option %s recorded in smith.toml: %w", k, err)
		}
	}
	return nil
}

// setPath sets the value at a key path, making the objects on the way.
func setPath(doc *jsondoc.Document, path []string, v any) error {
	for _, k := range path[:len(path)-1] {
		doc = doc.Object(k, true)
	}
	return doc.SetJSON(path[len(path)-1], v)
}

// lookup finds the value at a key path of a decoded JSON object.
func lookup(v any, path []string) (any, bool) {
	for _, k := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		if v, ok = m[k]; !ok {
			return nil, false
		}
	}
	return v, true
}

// lostKeys are the dotted key paths whose value have sets and want does not
// have; an object both have is compared member by member.
func lostKeys(have, want any, prefix string) []string {
	hm, ok := have.(map[string]any)
	if !ok {
		return nil
	}
	wm, _ := want.(map[string]any)
	keys := make([]string, 0, len(hm))
	for k := range hm {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		w, ok := wm[k]
		switch {
		case !ok:
			out = append(out, prefix+k)
		case isObject(hm[k]) && isObject(w):
			out = append(out, lostKeys(hm[k], w, prefix+k+".")...)
		case !reflect.DeepEqual(hm[k], w):
			out = append(out, prefix+k)
		}
	}
	return out
}

func isObject(v any) bool { _, ok := v.(map[string]any); return ok }

// hasNull says whether a value holds a JSON null, which TOML cannot record.
func hasNull(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case []any:
		for _, e := range v {
			if hasNull(e) {
				return true
			}
		}
	case map[string]any:
		for _, e := range v {
			if hasNull(e) {
				return true
			}
		}
	}
	return false
}

// splitPath reads a dotted key path.
func splitPath(p string) []string { return strings.Split(p, ".") }

// decodeJSON decodes a JSON value with its numbers kept as written.
func decodeJSON(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if !isObject(v) {
		return nil, fmt.Errorf("not a JSON object")
	}
	return v, nil
}
