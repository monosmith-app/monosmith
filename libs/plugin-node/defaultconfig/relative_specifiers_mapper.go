package defaultconfig

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// relativeSpecifier is a relative module specifier after from, import or
	// import(: `from './x'`, `import '../y'`, `import('./z')`.
	relativeSpecifier = regexp.MustCompile(`((?:\bfrom|\bimport)\s*\(?\s*)(['"])(\.{1,2}(?:/[^'"]*)?)(['"])`)
	// jsonImport is a static import of a JSON file without an import attribute.
	jsonImport = regexp.MustCompile(`(?m)^(import\s[^;'"\n]*from\s*(['"])[^'"\n]+\.json['"])(\s*;?)[ \t]*$`)
)

// RewriteSpecifiers gives each relative specifier of a TypeScript source the
// file it names, as nodenext needs: './x' becomes './x.ts', './dir' becomes
// './dir/index.ts', and './x.js' becomes './x.ts' when x.ts exists. A JSON
// import gets the `with { type: 'json' }` attribute nodenext requires. A
// specifier that names no file of the package is left as it is.
//
// Parameters: dir is the absolute folder of the file; src its content.
// Returns: the new content and whether it changed.
func RewriteSpecifiers(dir, src string) (string, bool) {
	out := relativeSpecifier.ReplaceAllStringFunc(src, func(match string) string {
		m := relativeSpecifier.FindStringSubmatch(match)
		if m[2] != m[4] {
			return match
		}
		if spec, ok := fileSpecifier(dir, m[3]); ok {
			return m[1] + m[2] + spec + m[4]
		}
		return match
	})
	out = jsonImport.ReplaceAllString(out, "$1 with { type: 'json' }$3")
	return out, out != src
}

// fileSpecifier is the specifier of the .ts file spec names from dir.
func fileSpecifier(dir, spec string) (string, bool) {
	switch {
	case strings.HasSuffix(spec, ".ts"), strings.HasSuffix(spec, ".json"):
		return spec, false
	case strings.HasSuffix(spec, ".js"):
		stem := strings.TrimSuffix(spec, ".js")
		if isFile(filepath.Join(dir, filepath.FromSlash(stem+".ts"))) {
			return stem + ".ts", true
		}
		return spec, false
	}
	target := filepath.Join(dir, filepath.FromSlash(spec))
	if spec != "." && spec != ".." && !strings.HasSuffix(spec, "/") && isFile(target+".ts") {
		return spec + ".ts", true
	}
	if isFile(filepath.Join(target, "index.ts")) {
		return strings.TrimSuffix(spec, "/") + "/index.ts", true
	}
	return spec, false
}

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
