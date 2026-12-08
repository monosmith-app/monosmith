// Package standardize is `smith standardize`: it brings projects'
// configuration files to smith's standard (ADR 0114). It asks the plugins for
// the standard of each file, records each project's own choices in smith.toml
// ([projects.<name>.config."<file>"]), shows what every file keeps and drops,
// asks once, writes the files (a replaced file kept as <file>.pre-smith), and
// runs the changed projects' typecheck and build. The change is one operation
// that smith undo reverts.
package standardize
