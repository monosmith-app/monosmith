package scaffolding

import "testing"

func TestWithAliasRewriteFollowsEachBuildWithTscAlias(t *testing.T) {
	got, deps := WithAliasRewrite(map[string]string{
		"build":     "tsc -p tsconfig.build.json --outDir ../../dist/apps/fn && smith func assemble",
		"typecheck": "tsc -p tsconfig.json --noEmit",
		"watch":     "tsc -p tsconfig.build.json --watch --preserveWatchOutput",
	})
	if got["build"] != "tsc -p tsconfig.build.json --outDir ../../dist/apps/fn && tsc-alias -p tsconfig.build.json --outDir ../../dist/apps/fn && smith func assemble" {
		t.Errorf("build: %s", got["build"])
	}
	if got["typecheck"] != "tsc -p tsconfig.json --noEmit" {
		t.Errorf("a type check writes nothing, so it keeps its command: %s", got["typecheck"])
	}
	if got["watch"] != "run-p watch:tsc watch:alias" || got["watch:alias"] != "tsc-alias -p tsconfig.build.json --watch" {
		t.Errorf("watch runs tsc-alias in watch mode beside tsc: %v", got)
	}
	if deps["tsc-alias"] == "" || deps["npm-run-all2"] == "" {
		t.Errorf("the scripts need tsc-alias and run-p: %v", deps)
	}
}

func TestWithAliasRewriteLeavesScriptsWithNoBuild(t *testing.T) {
	in := map[string]string{"typecheck": "tsc -p tsconfig.json --noEmit", "test": "vitest run"}
	if _, deps := WithAliasRewrite(in); deps != nil {
		t.Errorf("no tsc build, no packages: %v", deps)
	}
}
