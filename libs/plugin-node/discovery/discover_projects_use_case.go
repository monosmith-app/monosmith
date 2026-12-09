package discovery

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/monosmith-app/monosmith/libs/plugin-node/electronapp"
	"github.com/monosmith-app/monosmith/libs/plugin-node/pruning"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/projectkind"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/toolrun"
)

// Discover describes the project behind each package.json. The workspace's
// root manifest holds tooling only and is never a project.
func Discover(workspaceRoot string, manifests []string) (protocol.DiscoverResult, error) {
	result := protocol.DiscoverResult{Projects: []protocol.Project{}}
	for _, manifest := range manifests {
		root := path.Dir(manifest)
		if root == "." {
			continue
		}
		p, err := describe(workspaceRoot, root, manifest)
		if err != nil {
			return result, err
		}
		result.Projects = append(result.Projects, p)
	}
	result.SetToolchain(func() string { return toolrun.Toolchain("node", "node", "--version") })
	return result, nil
}

func describe(workspaceRoot, root, manifest string) (protocol.Project, error) {
	raw, err := os.ReadFile(filepath.Join(workspaceRoot, filepath.FromSlash(manifest)))
	if err != nil {
		return protocol.Project{}, err
	}
	var pkg PackageManifest
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return protocol.Project{}, fmt.Errorf("%s: %w", manifest, err)
	}
	fallback := protocol.ProjectPackage
	if pkg.Private {
		fallback = protocol.ProjectLib
	}
	project := protocol.Project{
		Name:        path.Base(root),
		Root:        root,
		Language:    "node",
		Kind:        projectkind.Resolve(pkg.Smith.Kind, root, fallback),
		Version:     pkg.Version,
		Description: strings.TrimSpace(pkg.Description),
		Stack:       pkg.Smith.Stack,
		Tasks:       map[string]protocol.Task{},
		Shape:       ProjectShape(filepath.Join(workspaceRoot, filepath.FromSlash(root)), raw, pkg),
	}
	if pkg.Smith.Native {
		project.Tags = append(project.Tags, NativeTag)
	}
	if pkg.Name != "" {
		project.Exports = []string{pkg.Name}
		project.PackageName = pkg.Name
	}
	imports, err := ScanImports(filepath.Join(workspaceRoot, filepath.FromSlash(root)))
	if err != nil {
		return project, err
	}
	project.Imports = mergeDeclared(imports, pkg)
	for script, command := range pkg.Scripts {
		if IsPlaceholderScript(command) {
			// npm init's "no test specified" only fails: the project has no tests.
			continue
		}
		project.Tasks[script] = TaskFor(script, root, pkg.Scripts)
	}
	if lint, ok := InferredLintTask(filepath.Join(workspaceRoot, filepath.FromSlash(root)), pkg); ok {
		project.Tasks["lint"] = lint
	}
	// A Node project, app or library, builds inside its own folder (ADR 0102,
	// ADR 0116): its build task caches the folder the build writes there, dist
	// by default.
	if build, ok := project.Tasks["build"]; ok && !BuildsLikeApp(project.Kind, pkg.Engines.VSCode != "") && root != "." {
		build.Outputs = []string{"dist"}
		build.Description = "Compile into dist/ inside the project"
		if _, outDir, found := LocateOutDir(filepath.Join(workspaceRoot, filepath.FromSlash(root))); found && path.Clean(filepath.ToSlash(outDir)) != "." {
			build.Outputs = []string{path.Clean(filepath.ToSlash(outDir))}
		}
		project.Tasks["build"] = build
	}
	// An Electron app packs in its work folder and ships into its shipped
	// folder (ADR 0092).
	if setup := electronapp.Detect(filepath.Join(workspaceRoot, filepath.FromSlash(root))); setup.Tool != electronapp.None {
		electronapp.ApplyTasks(project.Tasks, root, setup, pkg.Scripts)
	}
	// An app, or a VS Code extension, is packed into dist/drop: the
	// deliverable smith ci pack keeps (a .vsix for an extension).
	if _, own := pkg.Scripts["package"]; !own && (project.Kind == protocol.ProjectApp || pkg.Engines.VSCode != "") {
		project.Tasks["package"] = PackageTask(root, pkg.Scripts)
	}
	// A function app packs with smith func package: cached, after its builds,
	// and checked in verify without installing.
	if script, own := pkg.Scripts["package"]; own && project.Kind == protocol.ProjectApp && FunctionPackage(script) {
		ApplyFunctionPackage(project.Tasks, root, pkg.Scripts)
	}
	// An app that builds can be deployed from its build directory alone.
	if _, own := pkg.Scripts[pruning.Task]; !own && project.Kind == protocol.ProjectApp {
		if _, builds := pkg.Scripts["build"]; builds {
			project.Tasks[pruning.Task] = PruneTask(root)
		}
	}
	// What a published package imports is resolved where it is installed.
	if _, own := pkg.Scripts[DepsCheckTask]; !own && project.Kind == protocol.ProjectPackage {
		AddDepsCheck(&project)
	}
	return project, nil
}

// mergeDeclared adds the manifest's declared dependencies to the scanned
// imports, so a dependency used only by configuration still forms an edge.
func mergeDeclared(imports []string, pkg PackageManifest) []string {
	seen := map[string]bool{}
	for _, name := range imports {
		seen[name] = true
	}
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies, pkg.OptionalDependencies} {
		for name := range deps {
			seen[name] = true
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
