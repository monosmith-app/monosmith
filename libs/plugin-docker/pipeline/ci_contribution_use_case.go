package pipeline

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/monosmith-app/monosmith/libs/plugin-docker/images"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/toolrun"
)

// shipping are the projects that ship as images.
func shipping(workspaceRoot string, projects []protocol.Project) []protocol.Project {
	var out []protocol.Project
	for _, p := range projects {
		if images.Ships(workspaceRoot, p) {
			out = append(out, p)
		}
	}
	return out
}

// descriptionStep marks that the Docker Hub description step is in the result.
const descriptionStep = "step: docker description"

// setsHubDescription reports whether an app's description_from file or short
// description is sent to a docker.io registry, which smith docker description does after every
// push to the release branch: a docs-only commit releases nothing, so the
// release alone would never send it. The call is an idempotent PATCH, so
// running it on every push needs no record of what was sent.
func setsHubDescription(t images.Target) bool {
	if t.DescriptionFrom == "" && strings.TrimSpace(t.ShortDescription) == "" {
		return false
	}
	for _, r := range t.Registries {
		if images.LoginFor(r.URL) == images.LoginDockerHub {
			return true
		}
	}
	return false
}

// CI returns what pushing the apps' images on release needs: the
// credentials of every registry smith.toml names (GITHUB_TOKEN with
// packages: write for ghcr.io, DOCKERHUB_USERNAME and DOCKERHUB_TOKEN for
// Docker Hub, the variables an entry names), or nothing when no image is
// pushed. An app whose registry smith.toml does not name keeps
// CONTAINER_REGISTRY's optional variables, so a pipeline that sets it still
// pushes. Docker is on GitHub's and Azure's hosted Linux images. Registry
// settings that contradict each other are an error naming the app.
func CI(workspaceRoot string, params protocol.CIParams) (protocol.CIResult, error) {
	var res protocol.CIResult
	seen := map[string]bool{}
	for _, p := range shipping(workspaceRoot, params.Projects) {
		t, err := images.TargetOf(p, func(string) string { return "" })
		if err != nil {
			return res, fmt.Errorf("%s: %w", p.Name, err)
		}
		if setsHubDescription(t) && !seen[descriptionStep] {
			seen[descriptionStep] = true
			res.PostRelease = append(res.PostRelease, protocol.Step{Name: "Docker Hub descriptions", Command: []string{"{smith}", "docker", "description"}})
		}
		if !images.Configured(p) && !images.PushOff(p) {
			t = images.Target{Legacy: true}
		}
		creds, perms := images.Credentials(t)
		for _, c := range creds {
			if !seen[c.Env] {
				seen[c.Env] = true
				res.Credentials = append(res.Credentials, c)
			}
		}
		for _, perm := range perms {
			if !seen[perm] {
				seen[perm] = true
				res.Permissions = append(res.Permissions, perm)
			}
		}
	}
	return res, nil
}

// probeTimeout is how long the daemon probe waits. A Docker Desktop that is
// starting or stuck lets docker version hang: without a limit the plugin waits
// for ever, and when the host stops the plugin the docker process lives on,
// holding the workspace folder (smith try then cannot delete its copy).
const probeTimeout = 15 * time.Second

// probe runs a tool for its output, killed after probeTimeout; tests replace it.
var probe = func(dir string, argv []string) (string, error) {
	out, _, err := toolrun.CaptureTimeout(dir, argv, probeTimeout)
	return out, err
}

// lookPath finds a program on PATH; tests replace it.
var lookPath = exec.LookPath

// engineAnswers reports whether a container engine's daemon (or machine) answers.
func engineAnswers(workspaceRoot, program string) bool {
	_, err := probe(workspaceRoot, []string{program, "version", "--format", "{{.Server.Version}}"})
	return err == nil
}

// engineFinding is the check that the chosen container engine answers. When it
// does not, the remedy names another engine that does, or how to get one.
func engineFinding(workspaceRoot string) protocol.Finding {
	c := containerengine.Resolve(os.Getenv, lookPath)
	f := protocol.Finding{Check: "Container engine " + c.Program + " is running", Area: "toolchain", OK: engineAnswers(workspaceRoot, c.Program)}
	f.Detail = c.String()
	if f.OK {
		return f
	}
	f.Problem = c.Program + " version could not reach a daemon"
	f.Detail = c.String() + ": " + f.Problem
	for _, other := range containerengine.Known {
		if other == c.Program {
			continue
		}
		if _, err := lookPath(other); err == nil && engineAnswers(workspaceRoot, other) {
			f.Remedy = other + " answers: use it with `smith tools engine " + other + "`, or start " + c.Program
			return f
		}
	}
	f.Remedy = "start " + c.Program + ", or install and start Docker, Podman or nerdctl and choose it with `smith tools engine`"
	return f
}

// Doctor checks that the container engine answers when an app ships as an image, and that
// each app's registry settings agree.
func Doctor(workspaceRoot string, params protocol.DoctorParams) protocol.DoctorResult {
	apps := shipping(workspaceRoot, params.Projects)
	if len(apps) == 0 {
		return protocol.DoctorResult{Findings: []protocol.Finding{}}
	}
	findings := []protocol.Finding{engineFinding(workspaceRoot)}
	for _, p := range apps {
		if short, _ := p.Settings["docker"]["short_description"].(string); utf8.RuneCountInString(strings.Join(strings.Fields(short), " ")) > images.ShortDescriptionLimit {
			findings = append(findings, protocol.Finding{
				Check:   "Docker Hub short description of " + p.Name + " fits",
				Project: p.Name,
				Problem: fmt.Sprintf("has a short_description longer than the %d characters Docker Hub takes", images.ShortDescriptionLimit),
				Detail:  fmt.Sprintf("short_description is longer than the %d characters Docker Hub takes and would be cut", images.ShortDescriptionLimit),
				Remedy:  "shorten short_description in [conventions.docker] (or [projects." + p.Name + ".docker]) in smith.toml",
			})
		}
		if _, err := images.TargetOf(p, func(string) string { return "" }); err != nil {
			findings = append(findings, protocol.Finding{
				Check:   "Docker registries of " + p.Name + " agree",
				Project: p.Name,
				Problem: err.Error(),
				Detail:  err.Error(),
				Remedy:  "fix [conventions.docker] (or [projects." + p.Name + ".docker]) in smith.toml",
			})
		}
	}
	return protocol.DoctorResult{Findings: findings}
}
