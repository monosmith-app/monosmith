package standardfiles

// The tsconfig files of a project smith writes (the typescript stack).
const (
	TsconfigJSON  = "tsconfig.json"
	TsconfigBuild = "tsconfig.build.json"
)

// BuildTsconfig is the tsconfig.build.json of a project: its tsconfig.json
// without the tests.
//
// Parameters: testSuffix is the workspace's test file suffix ("test", "spec").
// Returns: the file's content.
func BuildTsconfig(testSuffix string) string {
	return `{
  "extends": "./tsconfig.json",
  "exclude": ["src/**/*.` + testSuffix + `.ts"]
}
`
}
