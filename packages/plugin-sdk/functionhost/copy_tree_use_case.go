package functionhost

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// copyTree copies a file or a folder with everything in it. An entry named
// node_modules is left out, whether a folder or a link to one (the link
// AssembleFunctionApp makes to the project's dependencies), and so is tsc's
// build info (*.tsbuildinfo), which an incremental build writes into the
// build folder and which nothing runs.
func copyTree(from, to string) error {
	return copyTreeSkipping(from, to, func(name string, isDir bool) bool {
		return name == "node_modules" || (!isDir && strings.HasSuffix(name, ".tsbuildinfo"))
	})
}

// copyTreeSkipping is copyTree with the entries that skip names left out: a
// folder it skips is not entered.
func copyTreeSkipping(from, to string, skip func(name string, isDir bool) bool) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		if p != from && skip(d.Name(), d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		return copyFile(p, filepath.Join(to, rel))
	})
}
