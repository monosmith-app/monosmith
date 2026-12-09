package discovery

import "github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"

// VSCodeExtensionStack is the stack of a VS Code extension.
const VSCodeExtensionStack = "vscode-extension"

// BuildsLikeApp reports whether a project builds into the workspace's
// dist/<project dir>: only a VS Code extension, which ships a .vsix packed
// from that folder. Every other Node project, an app included, builds inside
// its own folder, dist by default (ADR 0102, ADR 0116), so Node finds its
// package.json and node_modules from the build as it does from the sources.
//
// Parameters: kind is the project's kind (kept for callers; an app no longer
// changes the answer); extension is true for a VS Code extension
// (package.json engines.vscode, or its stack).
// Returns: true for the workspace's dist.
func BuildsLikeApp(kind protocol.ProjectKind, extension bool) bool {
	_ = kind
	return extension
}
