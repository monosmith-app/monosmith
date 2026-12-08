package standardize

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/features/taskrun"
)

// checkTasks are the tasks that show whether a standardized project still
// compiles, builds and passes its tests, in the order they run.
var checkTasks = []string{"typecheck", "build", "test"}

// Verify runs the typecheck, the build and the tests of the projects whose
// files changed, without the cache, so an option the project needed shows now
// and not in CI.
//
// Parameters: ctx stops the run; s is the session; projects are the changed
// projects; out gets what ran and, on a failure, the tasks' output.
// Errors: a task fails, or cannot run.
func Verify(ctx context.Context, s *session.Session, projects []string, out io.Writer) error {
	var tasks []string
	for _, task := range checkTasks {
		for _, name := range projects {
			if p := s.Graph.Get(name); p != nil {
				if _, ok := p.Tasks[task]; ok {
					tasks = append(tasks, task)
					break
				}
			}
		}
	}
	if len(tasks) == 0 || len(projects) == 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	run := "smith run " + strings.Join(tasks, " ") + " -p " + strings.Join(projects, ",")
	fmt.Fprintf(out, "Verifying: %s\n", run)
	var log bytes.Buffer
	summary, err := taskrun.RunInWorkspace(ctx, s, taskrun.Request{Tasks: tasks, Projects: projects, NoCache: true, Out: &log})
	if err == nil && summary.OK() {
		fmt.Fprintf(out, "Verified: %s passed in %s\n", strings.Join(tasks, " and "), summary.Duration.Round(100*time.Millisecond))
		return nil
	}
	fmt.Fprintln(out, strings.TrimRight(log.String(), "\n"))
	if err != nil {
		return fmt.Errorf("the standardized projects could not be verified: %w", err)
	}
	return fmt.Errorf("a standardized project fails its %s: fix the project to fit the standard, or set the option it needs by hand under [projects.<name>.config.\"<file>\"] in smith.toml and run smith standardize again; smith undo puts the files back", strings.Join(tasks, " or "))
}
