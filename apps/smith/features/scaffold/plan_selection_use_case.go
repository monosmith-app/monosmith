package scaffold

import (
	"fmt"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/features/stackselect"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/host"
)

// planSelection solves the choices of smith add --with against what the
// loaded plugins offer and settles the stack the project gets: an existing
// stack with the same choices, else a new one named after them. It writes
// nothing. It returns nil when --with is not given.
func planSelection(s *session.Session, opts AddOptions) (*stackselect.Plan, error) {
	if len(opts.With) == 0 {
		return nil, nil
	}
	if opts.Stack != "" {
		return nil, fmt.Errorf("--with names the choices and --stack names a stack: use one or the other")
	}
	if opts.Recipe != nil && len(opts.Recipe.Answers) > 0 {
		return nil, fmt.Errorf("--with names the choices and --choice answers a recipe: use one or the other")
	}
	language := ""
	var asked *host.Client
	if opts.Lang != "" {
		var err error
		if asked, err = s.Plugins.ForLanguage(opts.Lang); err != nil {
			return nil, err
		}
		language = asked.Info.Plugin.Name
	}
	plan, err := stackselect.Settle(s, language, opts.With, false)
	if err != nil {
		return nil, err
	}
	if asked != nil && asked != s.Plugins.Get(plan.Stack.Language) {
		return nil, fmt.Errorf("--lang %s, but the choices %s are for %s projects", opts.Lang, strings.Join(opts.With, ", "), plan.Stack.Language)
	}
	return plan, nil
}
