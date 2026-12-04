package scaffold

import (
	"strings"
	"testing"
)

func TestDotsAreAllowedWhereTheLanguageTakesThem(t *testing.T) {
	cases := []struct {
		language, name string
		ok             bool
	}{
		{"node", "ms.teams.bot", true},
		{"dotnet", "contoso.teams.bot", true},
		{"node", "ms-teams-bot", true},
		{"go", "ms.teams.bot", false},
		{"python", "ms.teams.bot", false},
		{"rust", "ms-teams-bot", true},
		{"node", "ms..bot", false},
		{"node", ".bot", false},
		{"node", "Ms.Teams", false},
	}
	for _, c := range cases {
		if err := ValidateNameIn("app", c.language, c.name); (err == nil) != c.ok {
			t.Errorf("%s %q: got %v", c.language, c.name, err)
		}
	}
	err := ValidateNameIn("app", "go", "ms.teams.bot")
	if err == nil || !strings.Contains(err.Error(), `use "ms-teams-bot"`) {
		t.Errorf("the refusal names the dashed name: %v", err)
	}
	if ValidateShape("app", "ms.teams.bot") != nil {
		t.Error("before the language is known, a dotted name passes")
	}
}
