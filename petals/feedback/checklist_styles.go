// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// ChecklistLook is how a [Checklist] is laid out, as [ChecklistStylesFor]
// builds its styles.
type ChecklistLook uint8

// Checklist looks.
const (
	// ChecklistPlain lists the steps, each sub-step indented under its
	// step.
	ChecklistPlain ChecklistLook = iota
	// ChecklistTree joins each sub-step to its step with lines, as a tree:
	// ├ and └.
	ChecklistTree
	// ChecklistBoxed puts the steps in a box, with the title and where the
	// whole of it stands on its top border, and shows more of what a
	// running step prints: its last three lines.
	ChecklistBoxed
)

var checklistLookNames = [...]string{"plain", "tree", "boxed"}

// String returns the look's name, such as "boxed".
func (l ChecklistLook) String() string {
	if int(l) < len(checklistLookNames) {
		return checklistLookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// ChecklistGuide is the lines that join a sub-step to its step, in a
// [ChecklistTree], each part as wide as [ChecklistStyles] Indent. Empty
// parts are blanks, as in a [ChecklistPlain].
type ChecklistGuide struct {
	// Pipe goes where the line of a step with more sub-steps after it
	// passes a row, and Tee before a sub-step with more after it, and
	// Elbow before the last.
	Pipe, Tee, Elbow string
}

// ChecklistStyles is how a [Checklist] looks, from [DefaultChecklistStyles]
// or [ChecklistStylesFor].
type ChecklistStyles struct {
	// Spinner is how a running step's mark moves: its spin, colors and
	// motion. Its label and time styles aren't used: those are the
	// checklist's own.
	Spinner SpinnerStyles
	// Pending, Done, Warned, Failed and Skipped are the marks of the steps
	// in those states, such as ○, ✓, !, ✗ and ⊘.
	Pending, Done, Warned, Failed, Skipped OutcomeMark

	// Label is a step's label, and Running, Waiting and Off the label of
	// one that's running, yet to start, or skipped.
	Label, Running, Waiting, Off lipgloss.Style
	// Time is how long a step took.
	Time lipgloss.Style
	// Gap is how many cells there are between a step's mark and its label,
	// and its label and its time.
	Gap int

	// Indent is how far in each level of sub-steps is, and Guide the lines
	// in it, in GuideStyle.
	Indent     string
	Guide      ChecklistGuide
	GuideStyle lipgloss.Style

	// Gutter goes before each line a step printed, such as "│ ", in
	// GutterStyle, and the line in Output. A failed step's lines, and why
	// it failed, are drawn in Error, after the gutter in ErrorGutter, and
	// what a step warned of in Warning, after the gutter in WarnGutter.
	Gutter              string
	GutterStyle, Output lipgloss.Style
	ErrorGutter, Error  lipgloss.Style
	WarnGutter, Warning lipgloss.Style
	// Tail is how many of its last lines a running step shows, and
	// FailTail how many a failed one shows, before why it failed. Open is
	// how many rows tall what a step printed is, at most, once it's
	// expanded, such as by a click on it, scrolling through the rest; 0 is
	// as tall as all of it.
	Tail, FailTail, Open int
	// Scrollbar is the scrollbar beside what an expanded step printed,
	// while there's more than shows, and ScrollbarHover that scrollbar
	// under the pointer.
	Scrollbar, ScrollbarHover bloom.ScrollbarStyle

	// Title is the checklist's title, and Summary where the whole of it
	// stands beside it, in the color of its mark once it's done, warned or
	// failed.
	Title, Summary lipgloss.Style
	// Box, given a border, is drawn around the steps, with the title and
	// where they stand on its top border, and BoxFocused while the
	// checklist has focus.
	Box, BoxFocused lipgloss.Style

	// Cursor is the fill of the step under the cursor while the checklist
	// has focus, and CursorHover that row under the pointer; Hover is
	// another row under the pointer. Text on the cursor's row is drawn in
	// CursorText.
	Cursor, CursorHover, Hover lipgloss.Style
	CursorText                 lipgloss.Style
}

// DefaultChecklistStyles returns the [ChecklistPlain] look, on sc.
func DefaultChecklistStyles(sc style.Scope) ChecklistStyles {
	return ChecklistStylesFor(sc, ChecklistPlain)
}

// ChecklistStylesFor returns look, on sc. Steps are marked:
//
//	○ pending      subtle, its label muted
//	⠹ running      a spinner in the primary tone, its label bold
//	✓ done         the success tone
//	! warned       the warning tone, with what it warned of in it
//	✗ failed       the danger tone, with what it printed in it
//	⊘ skipped      subtle, its label too
//
// Each mark is its own glyph, so a step reads at any depth, with no color.
// The marks are text, not Nerd Font icons, which most fonts have. ⊘ and ○
// are ambiguous in width: a terminal set to draw them two cells wide, as
// for CJK text, misaligns what follows them. Set the marks to the app's
// own, such as those of an icon set, in place of them.
func ChecklistStylesFor(sc style.Scope, look ChecklistLook) ChecklistStyles {
	sel := sc.Theme().On(style.SelectedRow)
	spin := DefaultSpinnerStyles(sc)
	s := ChecklistStyles{
		Spinner:        spin,
		Pending:        OutcomeMark{Glyph: "○", Style: sc.Subtle()},
		Done:           spin.Succeeded,
		Warned:         spin.Warned,
		Failed:         spin.Failed,
		Skipped:        OutcomeMark{Glyph: "⊘", Style: sc.Subtle()},
		Label:          sc.Text(),
		Running:        sc.Text().Bold(true),
		Waiting:        sc.Muted(),
		Off:            sc.Subtle(),
		Time:           sc.Muted(),
		Gap:            1,
		Indent:         "  ",
		GuideStyle:     sc.Line(),
		Gutter:         "│ ",
		GutterStyle:    sc.Line(),
		Output:         sc.Muted(),
		ErrorGutter:    sc.ToneText(style.Danger),
		Error:          sc.ToneText(style.Danger),
		WarnGutter:     sc.ToneText(style.Warning),
		Warning:        sc.ToneText(style.Warning),
		Tail:           1,
		FailTail:       3,
		Open:           12,
		Scrollbar:      bloom.ScrollbarStyle{ThumbStyle: sc.LineStrong()},
		ScrollbarHover: bloom.ScrollbarStyle{ThumbStyle: sc.Text()},
		Title:          sc.Heading(),
		Summary:        sc.Muted(),
		Cursor:         sc.Row(style.Selected | style.Focus),
		CursorHover:    sc.Row(style.Selected | style.Focus | style.Hover),
		Hover:          sc.Row(style.Hover),
		CursorText:     sel.Text(),
	}
	switch look {
	case ChecklistTree:
		s.Guide = ChecklistGuide{Pipe: "│ ", Tee: "├ ", Elbow: "└ "}
	case ChecklistBoxed:
		s.Box = sc.Frame(style.Neutral, style.Idle).Padding(0, 1)
		s.BoxFocused = sc.Frame(style.Neutral, style.Focus).Padding(0, 1)
		s.Tail = 3
	case ChecklistPlain:
	}
	return s
}

// mark returns the mark of a step in state st, which isn't running.
func (s *ChecklistStyles) mark(st StepState) OutcomeMark {
	switch st {
	case StepDone:
		return s.Done
	case StepWarned:
		return s.Warned
	case StepFailed:
		return s.Failed
	case StepSkipped:
		return s.Skipped
	case StepPending, StepRunning:
	}
	return s.Pending
}

// label returns the style of the label of a step in state st.
func (s *ChecklistStyles) label(st StepState) lipgloss.Style {
	switch st {
	case StepRunning:
		return s.Running
	case StepPending:
		return s.Waiting
	case StepSkipped:
		return s.Off
	case StepDone, StepWarned, StepFailed:
	}
	return s.Label
}

// summary returns the style of where the whole checklist stands, st.
func (s *ChecklistStyles) summary(st StepState) lipgloss.Style {
	switch st {
	case StepDone:
		return s.Summary.Foreground(s.Done.Style.GetForeground())
	case StepWarned:
		return s.Summary.Foreground(s.Warned.Style.GetForeground())
	case StepFailed:
		return s.Summary.Foreground(s.Failed.Style.GetForeground())
	case StepPending, StepRunning, StepSkipped:
	}
	return s.Summary
}

// boxed reports whether the steps are drawn in a box.
func (s *ChecklistStyles) boxed() bool { return s.Box.GetBorderTopSize() > 0 }
