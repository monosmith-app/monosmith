package doctorfix

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// keptCopy is the name of the copy a fix keeps of a file it replaces:
// <file>.pre-smith, or <file>.pre-smith-2 and up when an earlier copy is there.
var keptCopy = regexp.MustCompile(`\.pre-smith(-\d+)?$`)

// KeptCopies lists the copies of replaced files that a fix wrote and that are
// on disk: the old files the person may want to compare, then delete.
//
// Parameters: root is the workspace root; fix is the fix that was applied.
// Returns: the copies, as paths from root with forward slashes.
func KeptCopies(root string, fix protocol.Fix) []string {
	var out []string
	for _, f := range fix.Files {
		if f.Delete || !keptCopy.MatchString(f.Path) {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f.Path))); err == nil {
			out = append(out, filepath.ToSlash(f.Path))
		}
	}
	return out
}

// DeleteCopies deletes kept copies. A path that is not a kept copy
// (<file>.pre-smith) is refused, so nothing else can be deleted by mistake.
//
// Parameters: root is the workspace root; paths are the copies from root.
// Returns: an error when a path is not a kept copy or cannot be deleted.
func DeleteCopies(root string, paths []string) error {
	for _, p := range paths {
		if !keptCopy.MatchString(p) {
			return fmt.Errorf("%s is not a copy kept by smith (<file>.pre-smith)", p)
		}
		abs, err := inside(root, p)
		if err != nil {
			return err
		}
		if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// offerCopyRemoval tells the person which old files the fixes kept. In a
// terminal it asks whether to delete them (the default keeps them); with --yes
// or without a terminal it keeps them and says how to delete them.
func offerCopyRemoval(o Options, in *bufio.Reader, res *Result) {
	if len(res.Copies) == 0 {
		return
	}
	fmt.Fprintf(o.Out, "\nsmith kept your old files beside the new ones:\n  %s\n", strings.Join(res.Copies, "\n  "))
	if !o.Interactive || o.Yes {
		fmt.Fprintln(o.Out, "Compare them with the new files, then delete them. Do not commit them.")
		return
	}
	if !confirm(in, o.Out, "Delete them? Compare them with the new files first.") {
		fmt.Fprintln(o.Out, "Kept them. Delete them when you no longer need them, and do not commit them.")
		return
	}
	if err := DeleteCopies(o.Root, res.Copies); err != nil {
		fmt.Fprintf(o.Out, "Could not delete them: %v\n", err)
		return
	}
	fmt.Fprintln(o.Out, "Deleted them.")
	res.Copies = nil
}
