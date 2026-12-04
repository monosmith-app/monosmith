package scaffold

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

// dottedPattern is namePattern with dots between words as well: ms.teams.bot.
var dottedPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-.][a-z0-9]+)*$`)

// dotLanguages are the languages whose project names may hold dots: an npm
// package name and a .NET project name take them. A Go package, a Python
// import, a Rust crate and a Dart package cannot.
var dotLanguages = map[string]bool{"node": true, "dotnet": true}

// DotsAllowed reports whether a language's project names may hold dots.
//
// Parameters: language is the plugin name ("node", "dotnet", "go").
// Returns: true for Node and .NET.
func DotsAllowed(language string) bool { return dotLanguages[language] }

// ValidateShape accepts a name that some language takes: kebab-case words,
// joined by dashes or dots. It is the check before the language is known;
// ValidateNameIn decides once it is.
//
// Parameters: kind names the thing in the message; name is the name.
// Returns: an error that says the rule, or nil.
func ValidateShape(kind, name string) error {
	if len(name) > 50 || !dottedPattern.MatchString(name) {
		return fmt.Errorf("%s name %q must be lowercase letters and digits with words joined by single hyphens (or dots, in Node and .NET), starting with a letter (e.g. web-app)", kind, name)
	}
	return nil
}

// ValidateNameIn is the rule for a project of a language: dots are allowed
// where the language's names take them (DotsAllowed), and refused elsewhere
// with the dashed name to use instead.
//
// Parameters: kind names the thing in the message; language is the plugin
// name; name is the name.
// Returns: an error that says the rule, or nil.
func ValidateNameIn(kind, language, name string) error {
	if DotsAllowed(language) || !strings.Contains(name, ".") {
		if DotsAllowed(language) {
			return ValidateShape(kind, name)
		}
		return ValidateName(kind, name)
	}
	if ValidateShape(kind, name) != nil {
		return ValidateName(kind, name)
	}
	return fmt.Errorf("%s name %q has dots, which a %s project cannot use (its name is also an import or package name there): use %q", kind, name, language, strings.ReplaceAll(name, ".", "-"))
}

// ValidateName accepts kebab-case names that are valid as a directory, an npm
// package name, a Go path element and (with - → _) a Python import name.
func ValidateName(kind, name string) error {
	if len(name) > 50 || !namePattern.MatchString(name) {
		return fmt.Errorf("%s name %q must be lowercase letters and digits with words joined by single hyphens, starting with a letter (e.g. web-app)", kind, name)
	}
	return nil
}

// SplitKind reads a combined kind ("node-app", "python-package") as a kind
// and a language.
func SplitKind(kind string) (string, string, bool) {
	i := strings.LastIndex(kind, "-")
	if i <= 0 {
		return kind, "", false
	}
	switch k := protocol.ProjectKind(kind[i+1:]); k {
	case protocol.ProjectApp, protocol.ProjectLib, protocol.ProjectPackage:
		return string(k), kind[:i], true
	}
	return kind, "", false
}
