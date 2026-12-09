package protocol

import "encoding/json"

// The ways a standard file is applied.
const (
	// StandardFile means the plugin gives the whole file: the host writes it
	// and keeps the file it replaces beside it as <path>.pre-smith.
	StandardFile = "file"
	// StandardKeys means the plugin gives the values of some top-level keys of
	// a JSON or TOML file (a manifest that also holds the dependencies, the
	// name and the version): the host sets those keys and keeps every other
	// key as it is. No copy is kept; the finding and the conversion summary say
	// what the keys held.
	StandardKeys = "keys"
)

// StandardParams asks a plugin for smith's standard version of the
// configuration files of its projects: the files `smith add` writes for a new
// project of the same kind and stack. The standard is smith's opinion, not a
// merge with the project's files: only the keys a plugin names as Recordable
// are kept from them (ADR 0115). The plugin writes nothing: the host compares
// the files with the ones on disk, shows the plan, asks, and writes
// (smith standardize). The host asks a scaffold plugin only about the
// projects whose stack it scaffolds.
type StandardParams struct {
	Projects []Project `json:"projects"`
	// Choices are the choices of each project's stack, by project name: what
	// `smith add` would pass as GenerateParams.Choices.
	Choices map[string][]string `json:"choices,omitempty"`
}

// StandardResult carries the standard of the projects' configuration. A file
// that already is as the plugin gives it is not a difference: the host
// compares.
type StandardResult struct {
	Files []StandardFileContent `json:"files"`
	// Scripts are the package.json scripts the standard sets, project by
	// project. The host sets each one and keeps every other script.
	Scripts []StandardScripts `json:"scripts,omitempty"`
	// Configs name, project by project, the files that are configuration of
	// the project's tools. A file in the project's folder that matches one and
	// that no plugin gives a standard for is removed, its copy kept as
	// <file>.pre-smith.
	Configs []StandardConfigs `json:"configs,omitempty"`
	// DevDependencies are the packages the projects' tools need in a
	// manifest's development dependencies (for Node, the workspace root's
	// package.json). The host adds each one the manifest lacks and keeps every
	// one it has, with its own version.
	DevDependencies []StandardDependencies `json:"devDependencies,omitempty"`
}

// StandardDependencies are the development dependencies one project's tools
// need in a manifest.
type StandardDependencies struct {
	// Project is the project whose tools need the packages.
	Project string `json:"project"`
	// Path is the workspace-relative manifest that lists them, with forward
	// slashes ("package.json").
	Path string `json:"path"`
	// Packages are the package names and the version ranges to add.
	Packages map[string]string `json:"packages"`
}

// StandardScripts are the scripts of one project's manifest.
type StandardScripts struct {
	// Project is the project the scripts belong to.
	Project string `json:"project"`
	// Path is the workspace-relative manifest, with forward slashes
	// ("apps/web/package.json").
	Path string `json:"path"`
	// Scripts are the script names and their commands.
	Scripts map[string]string `json:"scripts"`
}

// StandardConfigs are the configuration files of one project's tools.
type StandardConfigs struct {
	// Project is the project whose folder holds the files.
	Project string `json:"project"`
	// Patterns are file-name patterns (path.Match syntax, "tsconfig*.json")
	// for the files directly in the project's folder.
	Patterns []string `json:"patterns"`
}

// StandardFileContent is smith's standard for one file.
type StandardFileContent struct {
	// Project is the project the file belongs to; empty for a file of the
	// workspace (the root tsconfig.base.json).
	Project string `json:"project,omitempty"`
	// Path is workspace-relative, with forward slashes.
	Path string `json:"path"`
	// Mode is StandardFile or StandardKeys.
	Mode string `json:"mode"`
	// Content is the whole file, for StandardFile.
	Content string `json:"content,omitempty"`
	// Format is "json" or "toml", for StandardKeys. For StandardFile, "json"
	// says the content is a JSON object: the host then merges the options the
	// project records in smith.toml ([projects.<name>.config."<file>"]) and
	// compares by value, not by text (ADR 0115).
	Format string `json:"format,omitempty"`
	// Recordable are the dotted key paths ("compilerOptions.paths") that the
	// project may set itself, for a JSON StandardFile: a value the file has
	// there is recorded in smith.toml and kept. Every other key becomes the
	// standard's.
	Recordable []string `json:"recordable,omitempty"`
	// Table is the TOML table that holds the keys ("tool.pytest.ini_options");
	// empty for the top level and for JSON.
	Table string `json:"table,omitempty"`
	// Keys are the top-level keys to set and their whole values as JSON, for
	// StandardKeys. A key's value replaces the one on disk, so a plugin that
	// adds to an object gives the object with its other members kept. The
	// members of an object value keep the plugin's order, which matters where
	// order is meaning (the conditions of a package.json "exports").
	Keys map[string]json.RawMessage `json:"keys,omitempty"`
	// Reason says in one sentence what the standard gives the team ("Ctrl+click
	// on an import opens the library's source, not its built .d.ts").
	Reason string `json:"reason"`
}
