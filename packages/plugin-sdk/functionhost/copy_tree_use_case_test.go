package functionhost

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyTreeLeavesOutBuildInfoAndDependencies(t *testing.T) {
	from, to := t.TempDir(), filepath.Join(t.TempDir(), "out")
	for _, name := range []string{"functions.js", ".tsbuildinfo", "node_modules/a/index.js"} {
		p := filepath.Join(from, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := copyTree(from, to); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(to, "functions.js")); err != nil {
		t.Errorf("the code is copied: %v", err)
	}
	for _, name := range []string{".tsbuildinfo", "node_modules"} {
		if _, err := os.Stat(filepath.Join(to, name)); err == nil {
			t.Errorf("%s is left out", name)
		}
	}
}
