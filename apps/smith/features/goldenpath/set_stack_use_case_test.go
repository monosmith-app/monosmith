//go:build e2e

package goldenpath

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSetStackGivesAnExistingProjectTheStackOfItsChoices adds a Node app with
// the default stack, then gives it the stack of an Azure function app with
// smith stack set: the stack is declared once, recorded for the project, and
// reused by a second project with the same choices. smith standardize then
// gives the app the package script that packs it with host.json.
func TestSetStackGivesAnExistingProjectTheStackOfItsChoices(t *testing.T) {
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm is not installed")
	}
	base := t.TempDir()
	w := &workspace{t: t, bin: buildSmith(t, base), dir: base, env: identity()}
	w.smith(true, "new", "stackset", "--ci", "github")
	w.dir = filepath.Join(base, "stackset")
	w.smith(true, "add", "app", "api", "--lang", "node")
	w.smith(true, "add", "app", "worker", "--lang", "node")

	with := "azure-functions,http-trigger,node24,eslint,jest"
	if out := w.smith(false, "stack", "set", "api", "--with", "react,vue"); !strings.Contains(out, "react and vue are both on the framework axis: keep one") {
		t.Fatalf("a refused selection says why:\n%s", out)
	}
	out := w.smith(true, "stack", "set", "api", "--with", with, "--dry-run")
	if !strings.Contains(out, "Dry run: nothing was changed.") || strings.Contains(w.read("smith.toml"), "[projects.api]") {
		t.Fatalf("--dry-run changes nothing:\n%s", out)
	}
	out = w.smith(true, "stack", "set", "api", "--with", with, "--yes")
	toml := w.read("smith.toml")
	name := strings.ReplaceAll(with, ",", "-")
	if !strings.Contains(toml, "[stacks."+name+"]") || !strings.Contains(toml, `stack = "`+name+`"`) || !strings.Contains(out, "smith standardize api") {
		t.Fatalf("the stack is declared and recorded:\n%s\nsmith.toml:\n%s", out, toml)
	}
	out = w.smith(true, "stack", "set", "worker", "--with", with, "--yes")
	if strings.Count(w.read("smith.toml"), "[stacks.") != strings.Count(toml, "[stacks.") || strings.Contains(out, "declares") {
		t.Fatalf("a second project with the same choices reuses the stack:\n%s", out)
	}
	if out = w.smith(true, "stack", "set", "api", "--with", with, "--yes"); !strings.Contains(out, "nothing to change") {
		t.Fatalf("setting the same stack again changes nothing:\n%s", out)
	}
	w.smith(true, "standardize", "api", "--yes")
	if pkg := w.read("apps/api/package.json"); !strings.Contains(pkg, `"package": "smith func package --with-dependencies"`) {
		t.Fatalf("standardize gives the function app its package script:\n%s", pkg)
	}
}
