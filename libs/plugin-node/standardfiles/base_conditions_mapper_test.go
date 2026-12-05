package standardfiles

import "testing"

func TestAnOwnSourceConditionKeepsSmithsConditionOut(t *testing.T) {
	pkg := `{"exports": {".": {"@org/source": "./src/index.ts", "types": "./dist/src/index.d.ts", "default": "./dist/index.js"}}}`
	if got, ok := SourceExports([]byte(pkg), "./src/index.ts"); ok {
		t.Errorf("a package with its own source condition must keep its exports: %s", got)
	}
	base := `{"compilerOptions": {"moduleResolution": "bundler", "customConditions": ["@org/source"]}}`
	if got, ok := BaseCompilerOptions([]byte(base)); ok {
		t.Errorf("a base with its own source condition must keep its conditions: %s", got)
	}
	plain := `{"exports": {".": {"types": "./dist/index.d.ts", "default": "./dist/index.js"}}}`
	if _, ok := SourceExports([]byte(plain), "./src/index.ts"); !ok {
		t.Error("a package without a source condition still gets smith's")
	}
}
