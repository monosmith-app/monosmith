package tooling

import (
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func TestStandardGivesTheSetupsConfigScriptsAndFields(t *testing.T) {
	var asked protocol.GenerateParams
	c := &Toolchain{Name: "jest", Setup: func(_ string, gp protocol.GenerateParams) Setup {
		asked = gp
		return Setup{
			RootFiles: map[string]string{"jest.preset.js": "module.exports = {}\n"},
			Files: map[string]string{
				"jest.config.cts":    "module.exports = {}\n",
				"tsconfig.spec.json": "{}\n",
				"src/a.spec.ts":      "test\n",
			},
			Scripts: map[string]string{"test": "jest"},
			Fields:  map[string]any{"jest": map[string]any{"rootDir": "<rootDir>/src"}},
		}
	}}
	params := protocol.StandardParams{
		Projects: []protocol.Project{{Name: "core", Kind: protocol.ProjectLib, Root: "libs/core", Settings: map[string]map[string]any{"jest": {"coverage": true}}}},
		Choices:  map[string][]string{"core": {"jest"}},
	}
	res, err := c.Standard(params)
	if err != nil {
		t.Fatal(err)
	}
	if asked.Directory != "libs/core" || len(asked.Choices) != 1 || asked.Settings["coverage"] != true {
		t.Errorf("the setup is asked for the project with its choices and settings: %+v", asked)
	}
	var files []string
	var keys *protocol.StandardFileContent
	for i, f := range res.Files {
		if f.Mode == protocol.StandardKeys {
			keys = &res.Files[i]
			continue
		}
		files = append(files, f.Path)
	}
	if len(files) != 2 || files[0] != "libs/core/jest.config.cts" || files[1] != "libs/core/tsconfig.spec.json" {
		t.Errorf("only the config files in the project's folder, no sources or root files: %v", files)
	}
	if res.Files[1].Format != "json" || res.Files[0].Format != "" {
		t.Errorf("a JSON config is compared as JSON: %+v", res.Files)
	}
	if len(res.Scripts) != 1 || res.Scripts[0].Path != "libs/core/package.json" || res.Scripts[0].Scripts["test"] != "jest" {
		t.Errorf("the scripts go to the project's package.json: %+v", res.Scripts)
	}
	if keys == nil || keys.Path != "libs/core/package.json" || string(keys.Keys["jest"]) == "" {
		t.Fatalf("the fields are keys of the project's package.json: %+v", keys)
	}
}

func TestStandardOfASetupWithNothingIsEmpty(t *testing.T) {
	c := &Toolchain{Name: "eslint", Setup: func(string, protocol.GenerateParams) Setup { return Setup{} }}
	res, err := c.Standard(protocol.StandardParams{Projects: []protocol.Project{{Name: "web", Root: "apps/web"}}})
	if err != nil || len(res.Files) != 0 || len(res.Scripts) != 0 {
		t.Fatalf("no setup, no standard: %+v %v", res, err)
	}
}
