package convertstandard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/jsondoc"
)

// Detected is the stack a Node project's files show.
type Detected struct {
	// Choices are the choices of the stack, for a project with a framework
	// (azure-functions, node24, eslint, jest); nil for a plain Node project.
	Choices []string
	// Stack is the built-in stack of a plain Node project (node-jest,
	// node-vitest or node-ts); empty when Choices is set.
	Stack string
	// Why names the files and packages that show it, for the person.
	Why string
}

// manifest is what detection reads from a package.json.
type manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Type            string            `json:"type"`
	Engines         struct {
		Node string `json:"node"`
	} `json:"engines"`
}

func (m manifest) has(name string) bool {
	return m.Dependencies[name] != "" || m.DevDependencies[name] != ""
}

// frameworks are the web frameworks smith has a stack for: the package that
// shows one, and the source file extension that shows it in a workspace whose
// packages are all at the root.
var frameworks = []struct{ choice, pkg, ext string }{
	{"react", "react", ".tsx"},
	{"vue", "vue", ".vue"},
	{"svelte", "svelte", ".svelte"},
}

// DetectNode reads a Node project's folder and says which stack it is.
//
// A host.json is an Azure Functions app. A web framework is one the project's
// own package.json names, or, where the packages are all in the root
// package.json (an Nx workspace), one the root names while the project has an
// index.html or a Vite config and source files of that framework. Every other
// project is plain TypeScript on Node.
//
// Parameters: dir is the project's absolute folder; root is the workspace's
// root package.json (nil when there is none); test is the test runner the
// conversion chose, jest or vitest, and anything else means the one the
// project's files show.
// Returns: the stack and what shows it. unfit is empty when smith's standard
// fits the project, and else says why it does not: the project is not
// TypeScript (no tsconfig and no .ts source), or it is CommonJS (its
// package.json does not say "type": "module"). The standard builds ES modules
// with tsc, so it would replace a build that works with one that fails.
func DetectNode(dir string, root []byte, test string) (d Detected, unfit string) {
	if !hasFile(dir, "tsconfig") && !hasSource(filepath.Join(dir, "src"), ".ts") && !hasSource(filepath.Join(dir, "src"), ".tsx") {
		return Detected{}, "not TypeScript"
	}
	if readManifest(filepath.Join(dir, "package.json")).Type != "module" {
		return Detected{}, `CommonJS (no "type": "module" in package.json)`
	}
	return detectTypeScript(dir, root, test), ""
}

// detectTypeScript is DetectNode for a project known to be TypeScript.
func detectTypeScript(dir string, root []byte, test string) Detected {
	own, rootManifest := readManifest(filepath.Join(dir, "package.json")), parseManifest(root)
	var why []string
	if test != "jest" && test != "vitest" {
		test = ""
		// The project's own package or config file wins over the root's packages.
		for _, runner := range []string{"jest", "vitest"} {
			if own.has(runner) || hasFile(dir, runner+".config.") {
				test = runner
				break
			}
		}
		for _, runner := range []string{"jest", "vitest"} {
			if test == "" && rootManifest.has(runner) {
				test = runner
			}
		}
	}
	tools := []string{"eslint"}
	if test != "" {
		tools = append(tools, test)
	}
	if isFile(filepath.Join(dir, "host.json")) {
		runtime := "node24"
		if strings.Contains(own.Engines.Node, "22") {
			runtime = "node22"
		}
		// The trigger shapes only the sample a new app gets; an app that exists
		// keeps its functions, so the suggested one stands in.
		return Detected{Choices: append([]string{"azure-functions", "http-trigger", runtime}, tools...), Why: "host.json"}
	}
	web := isFile(filepath.Join(dir, "index.html")) || hasFile(dir, "vite.config.")
	for _, f := range frameworks {
		switch {
		case own.has(f.pkg):
			why = []string{f.pkg + " in its package.json"}
		case web && rootManifest.has(f.pkg) && hasSource(filepath.Join(dir, "src"), f.ext):
			why = []string{f.pkg + " in the root package.json", f.ext + " files"}
		default:
			continue
		}
		return Detected{Choices: append([]string{f.choice}, tools...), Why: strings.Join(why, ", ")}
	}
	switch test {
	case "jest":
		return Detected{Stack: "node-jest", Why: "TypeScript on Node, tested with Jest"}
	case "vitest":
		return Detected{Stack: "node-vitest", Why: "TypeScript on Node, tested with Vitest"}
	}
	return Detected{Stack: "node-ts", Why: "TypeScript on Node, no test runner found"}
}

func readManifest(file string) manifest {
	raw, _ := os.ReadFile(file)
	return parseManifest(raw)
}

func parseManifest(raw []byte) manifest {
	var m manifest
	_ = json.Unmarshal(jsondoc.StripComments(raw), &m)
	return m
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// hasFile says whether dir holds a file whose name starts with prefix.
func hasFile(dir, prefix string) bool {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix) {
			return true
		}
	}
	return false
}

// hasSource says whether a file with the extension is in dir or below it.
func hasSource(dir, ext string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return filepath.SkipDir
		}
		if d.IsDir() && d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		found = !d.IsDir() && strings.HasSuffix(path, ext)
		return nil
	})
	return found
}
