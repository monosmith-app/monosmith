package release

import (
	"fmt"
	"strings"

	"github.com/monosmith-app/monosmith/apps/smith/features/projectgraph"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/integrations/gitclient"
)

// Item is one package's planned release.
type Item struct {
	Project string `json:"project"`
	Plugin  string `json:"plugin"`
	// Current is the last released version ("" when never released).
	Current string `json:"current,omitempty"`
	Next    string `json:"next"`
	Level   string `json:"level"`
	Tag     string `json:"tag"`
	// Reason explains why the package releases.
	Reason  string   `json:"reason"`
	Commits []string `json:"commits,omitempty"`
	Forced  bool     `json:"forced,omitempty"`
	// Manual is true for a release the person forced although no commit releases
	// the package (smith release --bump p=level --force).
	Manual bool `json:"manual,omitempty"`
	// Changes are the releasing commits, for the release notes.
	Changes []Change `json:"changes,omitempty"`
	// APIWarnings say that the commits ask for a smaller bump than the change
	// of the public API needs, and which bump to use (see CheckAPI).
	APIWarnings []string `json:"apiWarnings,omitempty"`
}

// Plan is every package that will release, in dependency order.
type Plan struct {
	Items []Item `json:"items"`
	// Channel names the release channel the plan is for (its publish name, such
	// as "beta"); empty for the stable line.
	Channel string `json:"channel,omitempty"`
	// Unchanged lists packages with nothing to release.
	Unchanged []string `json:"unchanged,omitempty"`
	// NeverReleased lists the unchanged packages that have no release yet: smith
	// refuses to force a bump for them, because there is no version to bump. A
	// version(<name>)[x.y.z] commit sets the first one.
	NeverReleased []string `json:"neverReleased,omitempty"`
	// PreviewOf names the release branch when the plan is a preview: the plan is made
	// on another branch and shows what merging it into that branch would release
	// (see PreviewBase). Empty when the plan is the one of the branch checked out.
	PreviewOf string `json:"previewOf,omitempty"`
	// Held lists the packages the person held back with --hold (and the ones that
	// release only because a held one does): they would have released.
	Held []string `json:"held,omitempty"`
}

// TagPrefix is the release tag prefix of a project.
func TagPrefix(p *projectgraph.Project) string {
	if p.BareTags {
		return ""
	}
	if p.TagPrefix != "" {
		return p.TagPrefix
	}
	return p.Name + "@"
}

// LatestTag returns the highest released version of a project and its tag.
func LatestTag(git *gitclient.Git, p *projectgraph.Project) (Version, string, bool) {
	return latestTagAt(git, p, "")
}

// latestTagAt is LatestTag among the tags that ref contains ("" means every tag).
func latestTagAt(git *gitclient.Git, p *projectgraph.Project, ref string) (Version, string, bool) {
	prefix := TagPrefix(p)
	var tags []string
	if ref == "" {
		tags, _ = git.Tags(prefix)
	} else {
		tags, _ = git.TagsMergedAt(prefix, ref)
	}
	var best Version
	var bestTag string
	found := false
	for _, t := range tags {
		v, err := ParseVersion(strings.TrimPrefix(t, prefix))
		if err != nil || v.Pre != "" {
			continue
		}
		if !found || best.Less(v) {
			best, bestTag, found = v, t, true
		}
	}
	return best, bestTag, found
}

// MakePlan decides each publishable package's next version from the commits
// that touched it since its last tag. A package whose dependency releases is
// released too (at least a patch), so its published range stays correct.
func MakePlan(git *gitclient.Git, graph *projectgraph.Graph) (Plan, error) {
	return MakeChannelPlan(git, graph, nil)
}

// PlanFor plans the release of the branch the session is on (see PlanBranch): a
// channel branch plans prerelease versions of its channel, any other branch
// stable ones.
func PlanFor(s *session.Session) (Plan, error) {
	ch := ChannelOf(s.Config.Release, PlanBranch(s))
	if ch != nil {
		return MakeChannelPlan(s.Git, s.Graph, ch)
	}
	base, branch := PreviewBase(s.Git, s.Config.Release)
	plan, err := makePlan(s.Git, s.Graph, nil, base)
	if err == nil {
		plan.PreviewOf = branch
	}
	return plan, err
}

// MakeChannelPlan is MakePlan for a release channel (nil: stable releases).
// On a channel the next version is the channel's counter, raised once whatever
// the commits ask for, and the commits counted are those since the channel's
// last release, or since the last stable release when it has none.
func MakeChannelPlan(git *gitclient.Git, graph *projectgraph.Graph, ch *Channel) (Plan, error) {
	return makePlan(git, graph, ch, "")
}

// makePlan is MakeChannelPlan, optionally from another branch: with base set (a
// ref of the release branch, see PreviewBase) each package's last release is the
// highest tag the base contains, or any tag when it has none, and the commits
// counted are those of HEAD and of the base since that tag.
func makePlan(git *gitclient.Git, graph *projectgraph.Graph, ch *Channel, base string) (Plan, error) {
	order, err := graph.Order()
	if err != nil {
		return Plan{}, err
	}
	var plan Plan
	if ch != nil {
		plan.Channel = ch.Tag
	}
	git = git.WithRefCache()
	// First every project's last release, then one read of the history that
	// answers for all of them.
	type lastRelease struct {
		latest              Version
		tag                 string
		released, onChannel bool
		// A channel that numbers from the next version keeps the stable
		// release in latest/tag and its own latest release here.
		channelLatest Version
		channelTag    string
	}
	last := map[string]lastRelease{}
	var tags []string
	for _, name := range order {
		p := graph.Get(name)
		if !p.Releases() || (ch != nil && p.Release != nil && p.Release.Channels != nil && !*p.Release.Channels) {
			continue
		}
		latest, tag, released := latestTagAt(git, p, base)
		if base != "" && !released {
			latest, tag, released = LatestTag(git, p)
		}
		onChannel := false
		var channelLatest Version
		var channelTag string
		if ch != nil {
			if v, t, ok := latestChannelTag(git, p, *ch); ok {
				onChannel = true
				if ch.FromNext() {
					channelLatest, channelTag = v, t
				} else {
					latest, tag, released = v, t, true
				}
			}
		}
		last[name] = lastRelease{latest, tag, released, onChannel, channelLatest, channelTag}
		tags = append(tags, tag)
	}
	// The index reads the history of HEAD only: a preview asks git for the union.
	var index *commitIndex
	if base == "" {
		index = newCommitIndex(git, tags)
	}
	releasing := map[string]string{}
	for _, name := range order {
		l, ok := last[name]
		if !ok {
			continue
		}
		p := graph.Get(name)
		latest, tag, released, onChannel := l.latest, l.tag, l.released, l.onChannel
		current := latest
		if !released {
			current = Version{}
			if v, err := ParseVersion(p.Version); err == nil {
				current = v
			}
		}
		var raw []gitclient.Commit
		if index.answers(tag) {
			raw = index.log(tag, SourceRoots(graph, p))
		} else if raw, err = logSince(git, base, tag, SourceRoots(graph, p)...); err != nil {
			return Plan{}, err
		}
		if !released {
			first, err := firstReleaseCommits(index, git, base)
			if err != nil {
				return Plan{}, err
			}
			raw = append(raw, first...)
		}
		var commits []Commit
		var subjects []string
		var changes []Change
		for _, c := range raw {
			pc := ParseCommit(c.Hash, c.Subject, c.Body)
			commits = append(commits, pc)
			if LevelOf(pc) != None {
				subjects = append(subjects, c.Subject)
				changes = append(changes, Change{Type: pc.Type, Scopes: pc.Scopes, Description: pc.Description, Breaking: pc.Breaking, BreakingNote: pc.BreakingNote, Hash: pc.Hash, Author: c.Author})
			}
		}
		level := LevelOfAll(commits)
		reason := fmt.Sprintf("%d releasing commit(s)", len(subjects))
		fromDependency := false
		if level == None {
			for _, d := range p.Deps {
				if releasing[d] != "" {
					level, reason, fromDependency = Patch, "dependency "+d+" "+releasing[d], true
					break
				}
			}
		}
		item := Item{Project: name, Plugin: p.Plugin, Commits: subjects, Changes: changes, Reason: reason, Level: level.String()}
		if released {
			item.Current = latest.String()
		}
		forced, err := directiveFrom(index, git, base, tag, name)
		if err != nil {
			return Plan{}, err
		}
		next := current.Bump(level)
		if ch != nil && !ch.FromNext() {
			next = ch.Next(latest, onChannel)
		}
		if ch != nil && ch.FromNext() && level != None {
			target := next
			next = ch.NextFrom(target, l.channelLatest, onChannel)
			if onChannel && SameRelease(target, l.channelLatest) {
				item.Current = l.channelLatest.String()
				if !fromDependency {
					// The channel already released this target: release again
					// only for releasing commits since its latest prerelease.
					since, err := logSince(git, base, l.channelTag, SourceRoots(graph, p)...)
					if err != nil {
						return Plan{}, err
					}
					var newer []Commit
					for _, c := range since {
						newer = append(newer, ParseCommit(c.Hash, c.Subject, c.Body))
					}
					if LevelOfAll(newer) == None {
						level = None
					}
				}
			}
		}
		if forced != "" {
			v, err := ParseVersion(forced)
			if err != nil {
				return Plan{}, fmt.Errorf("version(%s)[%s]: %w", name, forced, err)
			}
			next, item.Forced, item.Reason, item.Level = v, true, "forced by version("+name+")["+forced+"]", "forced"
		} else if level == None {
			plan.Unchanged = append(plan.Unchanged, name)
			if !released {
				plan.NeverReleased = append(plan.NeverReleased, name)
			}
			continue
		}
		if released && !latest.Less(next) {
			return Plan{}, fmt.Errorf("%s: next version %s is not above the released %s", name, next, latest)
		}
		item.Next = next.String()
		item.Tag = TagPrefix(p) + item.Next
		plan.Items = append(plan.Items, item)
		releasing[name] = item.Next
	}
	return plan, nil
}

// SourceRoots are the directories whose commits release a project: its own
// root and the roots of the internal projects it bundles (dependencies that
// never release on their own), so a fix in a lib releases the app using it.
func SourceRoots(graph *projectgraph.Graph, p *projectgraph.Project) []string {
	roots := []string{p.Root}
	for _, d := range graph.TransitiveDeps(p.Name) {
		if dep := graph.Get(d); dep != nil && !dep.Releases() {
			roots = append(roots, dep.Root)
		}
	}
	return roots
}

// logSince is git.Log(since, paths...), or with base set the union of HEAD and
// base (see gitclient.Git.LogUnion).
func logSince(git *gitclient.Git, base, since string, paths ...string) ([]gitclient.Commit, error) {
	if base == "" {
		return git.Log(since, paths...)
	}
	return git.LogUnion(since, base, paths...)
}

// firstReleaseCommits are the commits whose subject is FirstReleaseMessage,
// anywhere in the repository. Such a commit touches no folder (it is made with
// --allow-empty), so it counts for every package that was never released.
func firstReleaseCommits(index *commitIndex, git *gitclient.Git, base string) ([]gitclient.Commit, error) {
	var all []gitclient.Commit
	if index.answers("") {
		all = index.log("", []string{""})
	} else {
		var err error
		if all, err = logSince(git, base, ""); err != nil {
			return nil, err
		}
	}
	var out []gitclient.Commit
	for _, c := range all {
		if c.Subject == FirstReleaseMessage {
			out = append(out, c)
		}
	}
	return out, nil
}

// directiveFrom is directiveFor answered from the index when it can.
func directiveFrom(index *commitIndex, git *gitclient.Git, base, since, project string) (string, error) {
	if !index.answers(since) {
		return directiveFor(git, base, since, project)
	}
	for _, c := range index.log(since, []string{""}) {
		if d, ok := ParseDirective(c.Subject); ok && d.Project == project {
			return d.Version, nil
		}
	}
	return "", nil
}

// directiveFor finds the newest version(<project>)[x] directive since a tag,
// anywhere in the repository.
func directiveFor(git *gitclient.Git, base, since, project string) (string, error) {
	commits, err := logSince(git, base, since)
	if err != nil {
		return "", err
	}
	for _, c := range commits {
		if d, ok := ParseDirective(c.Subject); ok && d.Project == project {
			return d.Version, nil
		}
	}
	return "", nil
}
