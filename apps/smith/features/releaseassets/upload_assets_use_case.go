package releaseassets

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/monosmith-app/monosmith/apps/smith/features/projectgraph"
	"github.com/monosmith-app/monosmith/apps/smith/features/release"
	"github.com/monosmith-app/monosmith/apps/smith/features/releasetable"
	"github.com/monosmith-app/monosmith/apps/smith/features/session"
	"github.com/monosmith-app/monosmith/apps/smith/features/taskrun"
	"github.com/monosmith-app/monosmith/apps/smith/shared/problem"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// Request says what to build and upload.
type Request struct {
	// Platform is the one this machine is a runner of. Default: this machine's.
	Platform string
	// Project limits the run to one project. Default: every project that has
	// a build command and was released at HEAD.
	Project string
	// Tag, when set (project@version), builds that project's files and uploads
	// them to the GitHub Release of that existing tag, replacing files of the
	// same name. Default: the tags that point at HEAD.
	Tag string
	// Source says which code a Tag that is not at HEAD builds: SourceCurrent
	// (the checkout, named with the tag's version) or SourceTag (the tag's own
	// commit, in a temporary worktree). Empty asks a terminal and refuses
	// without one. It needs Tag.
	Source string
	// Terminal says a person can answer a question on In.
	Terminal bool
	// In is where the answer to the source question is read from.
	In io.Reader
	// Prepare, when set, runs in the tag's worktree before the build (smith ci
	// assets passes the install there). It is not used for SourceCurrent.
	Prepare func(ctx context.Context, s *session.Session) error
	Out     io.Writer
}

// Result is what Run did.
type Result struct {
	// Built are the projects whose files it uploaded.
	Built []string
	// Skipped is the one line that says why it built nothing, or empty.
	Skipped string
}

// nothingReleased is the line of a run that finds no release of its own.
const nothingReleased = "nothing released, skipping: no project with release files was released by this commit"

// Run builds, for the platform, every project released at HEAD whose release
// has a build command, and uploads its files to the project's GitHub Release.
// With req.Tag it does the same for that one existing tag, from the code that
// req.Source names. A run that finds no release exits without error, with Skipped set.
func Run(ctx context.Context, s *session.Session, req Request) (Result, error) {
	platform := req.Platform
	if platform == "" {
		platform = releasetable.HostCommandPlatform()
	}
	if !slices.Contains(releasetable.CommandPlatforms, platform) {
		return Result{}, problem.New(fmt.Sprintf("%q is not a platform smith builds release files for", platform),
			"smith release assets --platform "+strings.Join(releasetable.CommandPlatforms, " | "))
	}
	if req.Source == SourceUndecided {
		req.Source = ""
	}
	if err := checkSource(req.Source); err != nil {
		return Result{}, err
	}
	if req.Source != "" && req.Tag == "" {
		return Result{}, problem.New("--source needs --tag", "add --tag project@version, or leave --source out")
	}
	head, err := s.Git.RevParse("HEAD")
	if err != nil {
		return Result{}, err
	}
	type target struct {
		p       *projectgraph.Project
		tag     string
		version string
	}
	var targets []target
	if req.Tag != "" {
		p, version := projectOfTag(s.Graph.Projects, req.Tag)
		if p == nil {
			return Result{}, problem.New(fmt.Sprintf("no project with release files releases the tag %q", req.Tag),
				"use project@version of a project that has a build in its release table")
		}
		commit, err := s.Git.RevParse("refs/tags/" + req.Tag + "^{commit}")
		if err != nil {
			return Result{}, problem.New(fmt.Sprintf("the tag %q is not in this checkout", req.Tag), "git fetch --tags, then run it again")
		}
		if commit != head {
			source, err := chooseSource(req.Source, req.Tag, version, req.Terminal, req.In, req.Out)
			if err != nil {
				return Result{}, err
			}
			if source == SourceTag {
				if err := runFromTag(ctx, s, req, p.Name, platform, req.Tag, commit); err != nil {
					return Result{}, err
				}
				return Result{Built: []string{p.Name}}, nil
			}
			fmt.Fprintf(req.Out, "%s is not at HEAD: building the current checkout, with the version %s\n", req.Tag, version)
		}
		targets = append(targets, target{p, req.Tag, version})
	} else {
		for _, p := range s.Graph.Projects {
			if !release.BuildsAssetsFromCommand(p) || (req.Project != "" && p.Name != req.Project) {
				continue
			}
			if tag, version := release.TaggedAt(s, p, head); tag != "" {
				targets = append(targets, target{p, tag, version})
			}
		}
		if len(targets) == 0 {
			fmt.Fprintln(req.Out, nothingReleased)
			return Result{Skipped: nothingReleased}, nil
		}
	}
	var res Result
	for _, t := range targets {
		p := t.p
		if !slices.Contains(p.Release.Platforms, platform) {
			fmt.Fprintf(req.Out, "%s has no %s build: its platforms are %s\n", p.Name, platform, strings.Join(p.Release.Platforms, ", "))
			continue
		}
		fmt.Fprintf(req.Out, "building %s %s for %s: %s\n", p.Name, t.version, platform, p.Release.Build)
		n, err := buildAndUpload(ctx, s, req, p, platform, t.tag, t.version)
		if err != nil {
			return res, err
		}
		fmt.Fprintf(req.Out, "uploaded %d file(s) to %s\n", n, t.tag)
		res.Built = append(res.Built, p.Name)
	}
	if len(res.Built) == 0 {
		res.Skipped = "nothing to build on " + platform
		fmt.Fprintln(req.Out, res.Skipped)
	}
	return res, nil
}

// buildAndUpload stamps the release's version into the project's version files
// (a Tauri app's tauri.conf.json and Cargo.toml, so the installers carry it),
// runs the build, names and uploads the files, and puts the version files back.
// It returns how many files it uploaded.
func buildAndUpload(ctx context.Context, s *session.Session, req Request, p *projectgraph.Project, platform, tag, version string) (int, error) {
	if stamped := stampVersions(ctx, s, p, version); len(stamped) > 0 {
		defer func() { _ = s.Git.RestoreFiles(stamped...) }()
	}
	env := append(os.Environ(), buildEnv(platform, version, tag)...)
	code, err := taskrun.RunProcess(ctx, taskrun.Spec{Argv: shellArgv(p.Release.Build), Dir: s.Root, Env: env, Out: req.Out})
	if err != nil || code != 0 {
		return 0, problem.New(fmt.Sprintf("the build of %s for %s failed (exit %d): %v", p.Name, platform, code, err),
			"run it yourself from the workspace root: "+p.Release.Build)
	}
	files, skipped, err := assetFiles(os.DirFS(s.Root), s.Root, p.Release.Assets)
	if err != nil {
		return 0, problem.New(fmt.Sprintf("%s for %s: %v", p.Name, platform, err),
			"make build leave the files, or fix assets in [projects."+p.Name+".release]")
	}
	for _, g := range skipped {
		fmt.Fprintf(req.Out, "no file matches %s on %s: skipped\n", g, platform)
	}
	r := p.Release
	product := r.Product
	if product == "" {
		product = p.Name
	}
	if checksums := r.Checksums != nil && *r.Checksums; r.AssetName != "" || checksums {
		names, err := assetNames(files, r.AssetName, product, version, platform)
		if err != nil {
			return 0, problem.New(fmt.Sprintf("%s for %s: %v", p.Name, platform, err), "fix asset_name or assets in [projects."+p.Name+".release]")
		}
		sums := ""
		if checksums {
			sums = fmt.Sprintf("%s-%s-%s.sha256", product, version, platform)
		}
		staging := filepath.Join(s.Root, protocol.BuildDir, "release", p.Name+"-assets", platform)
		if files, err = stageAssets(staging, files, names, sums); err != nil {
			return 0, err
		}
	}
	repo, err := release.Repository(s)
	if err != nil {
		return 0, err
	}
	if err := uploadFiles(ctx, s.Root, repo.String(), tag, files, req.Out); err != nil {
		return 0, err
	}
	return len(files), nil
}

// stampVersions writes version into the project's version files with its
// plugins and returns the files it changed. A plugin that cannot is skipped:
// the build still runs with the versions the checkout holds.
func stampVersions(ctx context.Context, s *session.Session, p *projectgraph.Project, version string) []string {
	var files []string
	var vr protocol.VersionResult
	if ok, err := s.Plugins.CallContext(ctx, p.Plugin, protocol.MethodVersion, protocol.VersionParams{Project: p.Project, Version: version}, &vr, time.Minute); err == nil && ok {
		files = append(files, vr.Files...)
	}
	extra, _ := release.WriteConventionVersions(ctx, s, p, version, false)
	return append(files, extra...)
}

// buildEnv is what smith adds to a build command's environment. The release's
// version is SMITH_RELEASE_VERSION, never SMITH_VERSION: the smith launchers
// read SMITH_VERSION as the smith version to run, so a build that calls smith
// (a Tauri app's default build does) would download a smith of that version.
// Parameters: platform is the CommandPlatforms name; version and tag are the
// release's.
// Returns: the KEY=value entries.
func buildEnv(platform, version, tag string) []string {
	return []string{"SMITH_PLATFORM=" + platform, "SMITH_RELEASE_VERSION=" + version, "SMITH_TAG=" + tag}
}
