package guide

import (
	"strings"
	"testing"
)

func TestTheNameStepTakesDotsInNodeAndOffersDashesInGo(t *testing.T) {
	if got := checkProjectName(map[string][]string{"kind": {"app"}, "lang": {"node"}}, "ms.teams.bot"); got != "" {
		t.Errorf("node takes ms.teams.bot: %q", got)
	}
	got := checkProjectName(map[string][]string{"kind": {"app"}, "lang": {"go"}}, "ms.teams.bot")
	if !strings.Contains(got, "ms-teams-bot") || !strings.Contains(got, "go project name cannot have dots") {
		t.Errorf("go refuses dots and names the dashed name: %q", got)
	}
}
