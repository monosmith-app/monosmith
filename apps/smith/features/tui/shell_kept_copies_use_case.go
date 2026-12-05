package tui

import (
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/dialog"
	"github.com/monosmith-app/monosmith/apps/smith/features/tui/toast"
	"github.com/monosmith-app/monosmith/libs/words/words"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

// copiesArgv marks the question that offers to delete the old files a fix kept.
const copiesArgv = "delete-kept-copies" // words:literal

// isCopiesDialog is true for the question opened by askDeleteCopies.
func isCopiesDialog(c dialog.Confirm) bool {
	return !c.Info && len(c.Argv) > 1 && c.Argv[0] == copiesArgv
}

// askDeleteCopies tells the person which old files the fix kept as
// <file>.pre-smith and asks whether to delete them. Cancel has the focus, so
// a hurried Enter keeps them.
func (s *Shell) askDeleteCopies(fix protocol.Fix) {
	if s.sources.KeptCopies == nil || s.sources.DeleteCopies == nil {
		return
	}
	copies := s.sources.KeptCopies(fix)
	if len(copies) == 0 {
		return
	}
	c := dialog.NewConfirm(
		words.Say("tui.fix.copies_title"),
		words.Say("tui.fix.copies_why"),
		append([]string{copiesArgv}, copies...),
	).WithDetails(copies).
		WithLine(words.Say("tui.fix.copies_line")).
		WithRunLabel(words.Say("tui.fix.copies_run")).
		FocusCancel().
		Within(s.dialogMargins()).Place(s.w, s.h)
	s.confirm = &c
}

// afterDeleteCopies deletes the kept copies when the person said so.
func (s *Shell) afterDeleteCopies(c dialog.Confirm, out dialog.Outcome) {
	if !out.Confirmed {
		s.say(words.Say("tui.fix.copies_kept"))
		return
	}
	if err := s.sources.DeleteCopies(c.Argv[1:]); err != nil {
		s.notify(words.Say("tui.fix.copies_failed", "err", err.Error()), toast.Error)
		return
	}
	s.notify(words.Say("tui.fix.copies_deleted", "count", len(c.Argv)-1), toast.Success)
}
