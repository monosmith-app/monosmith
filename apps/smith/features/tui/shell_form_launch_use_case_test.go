package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/apps/smith/features/clicontract"
	"github.com/monosmith-app/monosmith/apps/smith/features/doctor"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/commands"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/doctorview"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/guide"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/projectlist"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/runner"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/sources"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// withCheckForms gives the lab the forms smith builds from the commands for
// smith boundaries and smith slices check, as tui_handler does.
func (l *lab) withCheckForms() *lab {
	sh := l.sh()
	sh.guide = sh.guide.
		WithAction(guide.FormFor(clicontract.CommandDescription{Name: "boundaries", Description: "Check which projects depend on which against your rules",
			Options: []clicontract.OptionDescription{{Name: "json", TakesValue: "none"}}}, []string{"boundaries"}, "boundaries")).
		WithAction(guide.FormFor(clicontract.CommandDescription{Name: "check", Description: "Check that files are role-named",
			Arguments: []clicontract.ArgumentDescription{{Name: "project directory", Required: true, Variadic: true}},
			Options:   []clicontract.OptionDescription{{Name: "lang", TakesValue: "required"}}}, []string{"slices", "check"}, "slices check"))
	l.m = sh
	return l
}

func boundaryResult() doctorview.Result {
	return doctorview.Result{Report: doctor.Report{Failed: 1, Passed: 1, Findings: []doctor.Finding{
		{Finding: protocol.Finding{Check: doctor.BoundaryRulesCheck, Problem: "web -> admin: ui must not use server", Area: "dependencies"}, Source: "smith"},
		{Finding: protocol.Finding{Check: "git is installed", OK: true}, Source: "smith"},
	}}}
}

func TestABoundaryFindingHasAButtonThatRunsSmithBoundariesNow(t *testing.T) {
	l := newLab(t, true, 140, 34).withCheckForms()
	l.keys("4")
	l.send(boundaryResult())
	l.has("Run this check now")
	l.runDetailAction("Run this check now")
	if got := l.lastStarted(); got != "boundaries" {
		t.Fatalf("the button started %q, not smith boundaries", got)
	}
}

// withProjectTasks gives the first sample project extra tasks.
func (l *lab) withProjectTasks(tasks ...string) *lab {
	projects := slices.Clone(sampleProjects)
	projects[0].Tasks = slices.Clone(projects[0].Tasks)
	for _, t := range tasks {
		projects[0].Tasks = append(projects[0].Tasks, projectlist.Task{Name: t})
	}
	sh := l.sh()
	sh.list = projectlist.New(projects)
	l.m = sh
	return l
}

// toDoctorExtra moves the Doctor cursor to the check doctor does not run that
// has the title.
func (l *lab) toDoctorExtra(title string) {
	l.t.Helper()
	for range 12 {
		if e, ok := l.sh().doctor.SelectedExtra(); ok && e.Title == title {
			return
		}
		l.keys("down")
	}
	l.t.Fatalf("the keys never reach the %q row", title)
}

func TestEnterOnTheVerifyRowRunsSmithVerifyWithNoQuestion(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.keys("4")
	l.send(boundaryResult())
	l.has("Checks doctor does not run itself", "Verify the workspace as CI does", "Enter runs smith verify")
	l.toDoctorExtra("Verify the workspace as CI does")
	l.keys("enter")
	if got := l.lastStarted(); got != "verify" {
		t.Fatalf("Enter started %q, not smith verify", got)
	}
}

func TestEnterOnTheSliceCheckRowRunsTheTaskOfEveryProjectWithNoQuestion(t *testing.T) {
	l := newLab(t, true, 140, 34).withCheckForms().withProjectTasks("slice-check")
	l.keys("4")
	l.send(boundaryResult())
	l.has("Checks doctor does not run itself", "Vertical-slice layout", "Enter runs slice-check")
	l.toDoctorExtra("Vertical-slice layout")
	l.has("Doctor does not run this check itself", "Run this check now")
	l.keys("enter")
	if l.sh().tab == commands.TabGuide {
		t.Fatal("Enter opened a form; the check needs no question")
	}
	if got := l.lastStarted(); got != "run slice-check" {
		t.Fatalf("Enter started %q, not the slice-check task of every project", got)
	}
}

func TestAWorkspaceWithGoAndNodeChecksTheLayoutWithBothTasks(t *testing.T) {
	// The first sample project is node: its lint carries the ESLint slice rules.
	l := newLab(t, true, 140, 34).withProjectTasks("slice-check", "lint")
	l.keys("4")
	l.send(boundaryResult())
	l.has("Enter runs slice-check and lint")
	l.toDoctorExtra("Vertical-slice layout")
	l.clickText("Run this check now")
	if got := l.lastStarted(); got != "run slice-check lint" {
		t.Fatalf("the button started %q: the Node packages need lint, the checker refuses node", got)
	}
}

func TestANodeOnlyWorkspaceChecksTheLayoutWithLint(t *testing.T) {
	l := newLab(t, true, 140, 34).withProjectTasks("lint")
	l.keys("4")
	l.send(boundaryResult())
	l.toDoctorExtra("Vertical-slice layout")
	l.keys("enter")
	if got := l.lastStarted(); got != "run lint" {
		t.Fatalf("Enter started %q, not lint", got)
	}
}

func TestWithoutSliceCheckOrLintDoctorListsOnlyVerifyAsAnExtraCheck(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.keys("4")
	l.send(boundaryResult())
	l.has("Checks doctor does not run itself", "Verify the workspace as CI does")
	l.hasNot("Vertical-slice layout")
}

func TestAFindingAboutAFileHasAWhyButtonThatOpensTheWhyFormForIt(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.keys("4")
	for range 10 {
		if f, ok := l.sh().doctor.Selected(); ok && f.Check == "Docker registries of web agree" {
			break
		}
		l.keys("down")
	}
	l.has("Why is apps/web/Dockerfile here?")
	l.runDetailAction("Why is apps/web/Dockerfile here?")
	if l.sh().guide.Title() != "Why is this here?" {
		t.Fatalf("the button opened %q", l.sh().guide.Title())
	}
	l.has("apps/web/Dockerfile")
	l.keys("enter")
	if got := l.lastStarted(); got != "why apps/web/Dockerfile" {
		t.Fatalf("the form ran %q", got)
	}
}

func TestAFindingAboutNoFileHasNoWhyButton(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.keys("4")
	if f, ok := l.sh().doctor.Selected(); !ok || f.Check != "go.work lists every module" {
		t.Fatalf("the cursor starts on %q", f.Check)
	}
	l.hasNot("Why is ")
}

func TestWOnATaskThatRanOpensWhyMissForItAndOnACachedOneSaysWhyNot(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.next = &scripted{lines: []string{"kit:build ▶ go build", "kit:build ✓ 1s", "web:build ✓ from cache"}}
	l.keys("b")
	if !l.runPanelHasKeys() {
		t.Fatal("the run panel does not have the keyboard")
	}
	l.keys("down", "down") // web:build, from the cache: the tree lists kit, then web
	if l.sh().runSel != "web:build" {
		t.Fatalf("selected %q", l.sh().runSel)
	}
	l.keys("w")
	l.has("came from the cache")
	if l.sh().tab == commands.TabGuide {
		t.Fatal("w opened a form for a task that did not run")
	}
	l.keys("up")
	l.keys("w")
	if l.sh().guide.Title() != "Why would a task run again?" {
		t.Fatalf("w opened %q", l.sh().guide.Title())
	}
	l.has("kit:build")
	l.keys("enter")
	if got := l.lastStarted(); got != "why-miss kit:build" {
		t.Fatalf("the form ran %q", got)
	}
}

func TestVerifyRunsSmithVerifyAndTheRunPanelListsItsTasks(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.next = &scripted{lines: []string{
		"== Verify ==",
		"kit:lint ▶ golangci-lint run",
		"kit:lint ✓ 1.2s",
		"web:test ▶ vitest run",
		"web:test × exited with code 1",
		"× 1/2 tasks succeeded (0 from cache) in 3.1s",
		"× Verify failed after 3.4s",
	}}
	l.keys("V")
	if got := l.lastStarted(); got != "verify" {
		t.Fatalf("V started %q", got)
	}
	if ids := strings.Join(l.sh().runIDs(), " "); ids != " kit:lint web:test" {
		t.Fatalf("the tree lists %q", ids)
	}
	l.has("lint", "test")
	if c := l.sh().run.Counts(); c.Passed != 1 || c.Failed != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestMakeMyOwnRecipeInAFormOpensTheWriteARecipeForm(t *testing.T) {
	l := newLab(t, true, 140, 34)
	sh := l.sh()
	sh.guide = sh.guide.WithAction(guide.Action{Title: "Add a thing", Steps: []guide.Step{{Key: "how", Prompt: "How?", Options: []guide.Option{
		{Label: "Own recipe", Value: "recipe", Wizard: guide.WizardRecipe},
	}}}})
	l.m = sh
	sh = l.sh()
	cmd := sh.perform(commands.Command{Kind: commands.Guided, Guide: "Add a thing"})
	l.m = sh
	l.drive(cmd)
	l.keys("enter")
	if !slices.ContainsFunc(l.captured, func(argv []string) bool { return strings.Join(argv, " ") == "recipe new --list-levels --json" }) {
		t.Fatalf("the recipe form did not read its levels: %v", l.captured)
	}
}

func TestTheConvertFormAsksTheBuildOutputsAndPassesTheAnswer(t *testing.T) {
	l := newLab(t, false, 120, 30)
	l.capture = func(argv []string) sources.Captured {
		if strings.Join(argv, " ") == "convert --dry-run --json" {
			return sources.Captured{OK: true, Text: "Reading nx.json…\n{\n  \"source\": \"nx\",\n  \"outputChoices\": [{\"project\": \"app\", \"task\": \"build\", \"declared\": [\"dist\", \"dist-dev\"], \"detected\": [\"dist\"]}]\n}"}
		}
		return defaultCapture(argv)
	}
	sh := l.sh()
	// Outside a workspace the shell reads and starts through the same sources.
	sh.sources.Capture = func(_ context.Context, argv []string) sources.Captured {
		l.captured = append(l.captured, argv)
		return l.capture(argv)
	}
	sh.sources.Start = func(argv []string) (runner.Handle, error) {
		l.started = append(l.started, argv)
		return &scripted{exit: runner.Exit{}}, nil
	}
	cmd := sh.perform(commands.Command{Kind: commands.Guided, Guide: guide.ConvertTitle()})
	l.m = sh
	l.drive(cmd)
	// Conservative, then the outputs question with the suggestion first.
	l.keys("enter")
	l.has("Which outputs of app:build", "dist, what the build writes", "dist, dist-dev, as Nx declared them")
	l.keys("down", "enter")
	if got := l.sh().Answers["outputs:app:build"]; len(got) != 0 {
		t.Fatalf("answered before the form ended: %v", got)
	}
	l.keys("enter")
	if got := l.sh().Answers["outputs:app:build"]; len(got) != 1 || got[0] != "declared" {
		t.Fatalf("answers %v", l.sh().Answers)
	}
	all := append(slices.Clone(l.captured), l.started...)
	if !slices.ContainsFunc(all, func(argv []string) bool {
		return slices.Contains(argv, "--outputs") && slices.Contains(argv, "app:build=declared")
	}) {
		t.Fatalf("the command did not get --outputs app:build=declared: captured %v, started %v", l.captured, l.started)
	}
}

func TestADoubleClickOnTheVerifyRowRunsSmithVerify(t *testing.T) {
	l := newLab(t, true, 140, 34)
	l.keys("4")
	l.send(boundaryResult())
	x, y := l.find("Verify the workspace as CI does")
	l.doubleClick(x, y)
	if got := l.lastStarted(); got != "verify" {
		t.Fatalf("a double click started %q, not smith verify", got)
	}
}
