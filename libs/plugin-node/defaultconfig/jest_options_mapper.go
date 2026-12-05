package defaultconfig

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TsJestRange is the ts-jest range the default Jest settings need.
const TsJestRange = "^29.4.15"

// JestOptions are the Jest settings of a default package, the "jest" field of
// its package.json: ts-jest compiles the tests to CommonJS and type-checks
// them. The jest toolchain plugin writes the same (a test there compares).
//
// Returns: a new map; the caller may change it.
func JestOptions() map[string]any {
	return map[string]any{
		"moduleNameMapper": map[string]any{`^(\.{1,2}/.*)\.js$`: "$1"},
		"roots":            []any{"<rootDir>/src"},
		"testEnvironment":  "node",
		"transform": map[string]any{`^.+\.ts$`: []any{"ts-jest", map[string]any{
			"tsconfig": map[string]any{
				"isolatedModules": false, "module": "commonjs", "moduleResolution": "bundler",
				"noEmitOnError": false, "resolveJsonModule": true, "verbatimModuleSyntax": false,
			},
			"diagnostics": map[string]any{"ignoreCodes": []any{float64(2823)}},
		}}},
	}
}

// replacedJestKeys are the settings of a converted jest.config that the default
// settings replace: what they did, the default does its own way.
var replacedJestKeys = map[string]bool{
	"displayName": true, "preset": true, "testEnvironment": true, "transform": true,
	"moduleFileExtensions": true, "coverageDirectory": true, "roots": true,
	"moduleNameMapper": true, "transformIgnorePatterns": true,
}

// carriedJestKeys are the settings a package keeps: they say what its tests
// need (setup files) or how they behave (mock resets, the time limit).
var carriedJestKeys = []string{"setupFiles", "setupFilesAfterEnv", "clearMocks", "resetMocks", "restoreMocks", "testTimeout"}

var (
	// configKey is a top-level key of the object a jest.config exports,
	// indented by two spaces: `  setupFiles: [`, `  "roots": [`.
	configKey = regexp.MustCompile(`(?m)^ {2}['"]?([A-Za-z]+)['"]?\s*:`)
	// arrayOf finds the array a key holds.
	arrayOf = func(key string) *regexp.Regexp {
		return regexp.MustCompile(key + `['"]?\s*:\s*\[([^\]]*)\]`)
	}
	// quoted is one quoted string.
	quoted = regexp.MustCompile(`['"]([^'"]+)['"]`)
	// resolved is require.resolve('<path>').
	resolved = regexp.MustCompile(`require\.resolve\(\s*['"]([^'"]+)['"]\s*\)`)
	// presetPath is the preset a jest.config names.
	presetPath = regexp.MustCompile(`preset['"]?\s*:\s*['"]([^'"]+)['"]`)
	// scalarOf finds a true, false or number value of a key.
	scalarOf = func(key string) *regexp.Regexp {
		return regexp.MustCompile(key + `['"]?\s*:\s*(true|false|\d+)`)
	}
	// testEnvironment is the environment a jest.config names.
	testEnvironment = regexp.MustCompile(`testEnvironment['"]?\s*:\s*['"]([^'"]+)['"]`)
	// mapperEntry is one entry of a moduleNameMapper.
	mapperEntry = regexp.MustCompile(`['"]([^'"]+)['"]\s*:\s*['"]`)
)

// carryJest reads the jest.config of a package (text, the file at projectDir)
// and returns the settings the package keeps, laid over JestOptions. The
// setup files of the preset it names come first, as Jest runs them. It
// returns the keys it cannot carry, so the caller refuses the move.
func carryJest(projectDir, text string) (options map[string]any, unknown []string) {
	options = JestOptions()
	for _, m := range configKey.FindAllStringSubmatch(text, -1) {
		key := m[1]
		if !replacedJestKeys[key] && !contains(carriedJestKeys, key) {
			unknown = append(unknown, key)
		}
	}
	if m := testEnvironment.FindStringSubmatch(text); m != nil && m[1] != "node" {
		unknown = append(unknown, "testEnvironment "+m[1]+" (the default runs the tests in node)")
	}
	if m := arrayOf("moduleNameMapper").FindStringSubmatch(text); m == nil {
		if block := regexp.MustCompile(`moduleNameMapper['"]?\s*:\s*\{([^}]*)\}`).FindStringSubmatch(text); block != nil {
			for _, e := range mapperEntry.FindAllStringSubmatch(block[1], -1) {
				if e[1] != `^(\\.{1,2}/.*)\\.js$` && e[1] != `^(\.{1,2}/.*)\.js$` {
					unknown = append(unknown, "moduleNameMapper "+e[1])
				}
			}
		}
	}
	var presetSetup map[string][]string
	if m := presetPath.FindStringSubmatch(text); m != nil && strings.HasPrefix(m[1], ".") {
		presetSetup = presetSetupFiles(projectDir, m[1])
	}
	for _, key := range carriedJestKeys {
		var values []any
		for _, f := range presetSetup[key] {
			values = append(values, f)
		}
		if m := arrayOf(key).FindStringSubmatch(text); m != nil {
			for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
				values = append(values, q[1])
			}
		}
		if len(values) > 0 {
			options[key] = values
			continue
		}
		if m := scalarOf(key).FindStringSubmatch(text); m != nil {
			switch m[1] {
			case "true":
				options[key] = true
			case "false":
				options[key] = false
			default:
				var n float64
				_, _ = fmt.Sscan(m[1], &n)
				options[key] = n
			}
		}
	}
	sort.Strings(unknown)
	return options, unknown
}

// presetSetupFiles are the setup files a local preset (../../jest.preset.js)
// adds, as paths from the package's <rootDir>.
func presetSetupFiles(projectDir, preset string) map[string][]string {
	file := filepath.Join(projectDir, filepath.FromSlash(preset))
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	presetDir := path.Dir(filepath.ToSlash(preset))
	for _, key := range []string{"setupFiles", "setupFilesAfterEnv"} {
		m := arrayOf(key).FindStringSubmatch(string(raw))
		if m == nil {
			continue
		}
		for _, r := range resolved.FindAllStringSubmatch(m[1], -1) {
			out[key] = append(out[key], "<rootDir>/"+path.Join(presetDir, r[1]))
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
