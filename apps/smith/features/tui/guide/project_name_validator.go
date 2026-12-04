package guide

import (
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/scaffold"
	"github.com/monosmith-app/monosmith/libs/words/words"
)

// checkProjectName is the live check of the name step of Add a project: the
// rule is the one `smith add` enforces, said in plain words.
func checkProjectName(answers map[string][]string, name string) string {
	kind, lang := first(answers, "kind"), first(answers, "lang")
	if scaffold.ValidateNameIn(kind, lang, name) == nil {
		return ""
	}
	if strings.Contains(name, ".") && !scaffold.DotsAllowed(lang) && scaffold.ValidateShape(kind, name) == nil {
		return words.Say("guide.project_name.no_dots", "language", lang, "example", strings.ReplaceAll(name, ".", "-"))
	}
	if scaffold.DotsAllowed(lang) {
		return words.Say("guide.project_name.example_dots", "example", exampleName(kind))
	}
	return words.Say("guide.project_name.example", "example", exampleName(kind))
}

// checkWorkspaceName is the live check of the name step of Create a workspace:
// the rule and the words are those of Add a project, so a bad name is refused
// on the spot and not after the last question.
func checkWorkspaceName(_ map[string][]string, name string) string {
	if scaffold.ValidateName("workspace", name) == nil {
		return ""
	}
	return words.Say("guide.project_name.example", "example", exampleName("workspace"))
}

// nameRule explains why a name has the shape smith asks for.
func nameRule() string { return words.Say("guide.project_name.rule") }
