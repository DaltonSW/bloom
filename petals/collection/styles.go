// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Styles is how a collection's rows look, around what [Model.Render]
// draws in them. Build them from a theme with [DefaultStyles] or
// [StylesFor].
type Styles struct {
	// Item is a row's fill, and Hover a row's under the pointer. Cursor is
	// the fill of the row under the cursor while the collection has focus,
	// and CursorHover of that row under the pointer; CursorBlurred is the
	// cursor's row while it doesn't have focus, and CursorBlurredHover that
	// row under the pointer.
	Item, Hover                       lipgloss.Style
	Cursor, CursorHover               lipgloss.Style
	CursorBlurred, CursorBlurredHover lipgloss.Style

	// Text is what's drawn on a row, and CursorText on the cursor's row
	// while the collection has focus. A row's text is drawn onto its fill
	// (see [style.Onto]), so a fill that is only an attribute, such as
	// reverse video with no color, carries to its text. A row shown only
	// as the ancestor of a filter's match is drawn in Muted.
	Text, CursorText RowText

	// Lead goes at the left edge of the cursor's row, in LeadStyle, or in
	// LeadBlurred while the collection doesn't have focus, and as many
	// spaces go on other rows. Empty is no lead. LeadTail goes under it,
	// down the rest of a row taller than a line, as wide as it is: a bar
	// goes on, and an arrow doesn't.
	Lead, LeadTail         string
	LeadStyle, LeadBlurred lipgloss.Style

	// Check goes before a marked row of a multiple selection, in
	// CheckStyle, Partial before a branch with only some of what's inside
	// it marked, also in CheckStyle, and Uncheck before a row that isn't
	// marked, in UncheckStyle; Chosen goes before the selected row of a
	// single selection, in CheckStyle, and as many spaces before the others.
	// An empty one shows no column for them. On the cursor's row while the
	// collection has focus, they're in CursorCheckStyle.
	Check, Partial, Uncheck, Chosen            string
	CheckStyle, UncheckStyle, CursorCheckStyle lipgloss.Style

	// Indent is repeated once for each ancestor of a row of a tree.
	// Expanded goes before a branch that shows its children, Collapsed
	// before one that doesn't, in BranchStyle, or CursorBranchStyle on the
	// cursor's row while the collection has focus, and as many spaces go
	// before a leaf.
	Indent, Expanded, Collapsed    string
	BranchStyle, CursorBranchStyle lipgloss.Style
	// Guide draws a tree's lines in the indent, in GuideStyle, from each
	// row to its parent, such as [GuideLines]. Empty draws none, only the
	// indent.
	Guide      Guide
	GuideStyle lipgloss.Style

	// Locked goes before the reason an item is disabled.
	Locked string

	// Heading is an inert row with text, such as a section's title, and
	// Separator one without, a line of SeparatorChar across the row.
	Heading, Separator lipgloss.Style
	SeparatorChar      string

	// Gap is how many blank lines go between rows, and Pad how many cells
	// pad a row's content on either side: its density.
	Gap, Pad int

	// Note is the text shown when there are no rows.
	Note lipgloss.Style

	// Drop is the line that shows where items dragged would go, of
	// SeparatorChar, and DropInto the fill of a branch they'd go into (see
	// [Model.Movable]).
	Drop, DropInto lipgloss.Style

	// Scrollbar is how the scrollbar looks, and ScrollbarHover how it looks
	// under the pointer.
	Scrollbar, ScrollbarHover bloom.ScrollbarStyle
}

// Guide is how a tree's lines are drawn in the indent, each part as wide as
// [Styles] Indent.
type Guide struct {
	// Pipe goes where the line of an ancestor with siblings after it passes
	// a row. Tee goes before a row with siblings after it, and Elbow before
	// the last of them.
	Pipe, Tee, Elbow string
	// Leaf goes in a leaf's arrow's place, below the top level, carrying
	// Tee or Elbow on to its text.
	Leaf string
}

var (
	// GuideLines draws a tree's lines square: │ ├─ └─.
	GuideLines = Guide{Pipe: "│ ", Tee: "├─", Elbow: "└─", Leaf: "─"}
	// GuideRounded draws a tree's lines with a rounded last corner: │ ├─ ╰─.
	GuideRounded = Guide{Pipe: "│ ", Tee: "├─", Elbow: "╰─", Leaf: "─"}
)

// RowText is the text drawn on a row.
type RowText struct {
	// Text is an item's text, and Muted text beside it, such as a detail.
	Text, Muted lipgloss.Style
	// Disabled is a disabled item, and Danger one that destroys something.
	Disabled, Danger lipgloss.Style
	// Match is the letters a filter matched.
	Match lipgloss.Style
}

// Onto returns t drawn onto fill.
func (t RowText) Onto(fill lipgloss.Style) RowText {
	return RowText{
		Text:     style.Onto(t.Text, fill),
		Muted:    style.Onto(t.Muted, fill),
		Disabled: style.Onto(t.Disabled, fill),
		Danger:   style.Onto(t.Danger, fill),
		Match:    style.Onto(t.Match, fill),
	}
}

// Look is how a collection marks the row under its cursor.
type Look uint8

const (
	// Bar shades the cursor's row softly, with a bar at its left edge.
	Bar Look = iota
	// Inverted fills the cursor's row solidly in the primary tone, as
	// reverse video does.
	Inverted
	// Arrow points at the cursor's row, without shading it.
	Arrow
)

var lookNames = [...]string{"bar", "inverted", "arrow"}

// String returns the look's name, such as "inverted".
func (l Look) String() string {
	if int(l) < len(lookNames) {
		return lookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// Density is how much room a collection's rows take.
type Density uint8

const (
	// Compact puts rows one under the other.
	Compact Density = iota
	// Comfortable puts a blank line between rows, and more room either side
	// of their content.
	Comfortable
)

var densityNames = [...]string{"compact", "comfortable"}

// String returns the density's name, such as "compact".
func (d Density) String() string {
	if int(d) < len(densityNames) {
		return densityNames[d]
	}
	return "density(" + strconv.Itoa(int(d)) + ")"
}

// DefaultStyles returns the styles for drawing on sc: the [Bar] look,
// [Compact].
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Bar, Compact) }

// StylesFor returns the styles for drawing on sc in look, at density.
func StylesFor(sc style.Scope, look Look, density Density) Styles {
	t := sc.Theme()
	text := RowText{
		Text:     sc.Text(),
		Muted:    sc.Muted(),
		Disabled: sc.Subtle(),
		Danger:   sc.ToneText(style.Danger),
		Match:    sc.ToneText(style.Primary).Bold(true),
	}
	sel := t.On(style.SelectedRow)
	cursorText := RowText{
		Text:     sel.Text(),
		Muted:    sel.Muted(),
		Disabled: sel.Subtle(),
		Danger:   sel.ToneText(style.Danger),
		Match:    sel.ToneText(style.Primary).Bold(true).Underline(true),
	}
	cursorCheck := sel.ToneText(style.Primary)
	if cursorText.Text.GetReverse() {
		// Where the row is drawn in reverse video, as with 16 colors, a
		// color of a glyph's own fills its cell, so the check and the
		// letters matched are in the row's own text, marked by weight.
		cursorText.Match = cursorText.Text.Bold(true).Underline(true)
		cursorCheck = cursorText.Text.Bold(true)
	}
	s := Styles{
		Item:               lipgloss.NewStyle(),
		Hover:              sc.Row(style.Hover),
		Cursor:             sc.Row(style.Selected | style.Focus),
		CursorHover:        sc.Row(style.Selected | style.Focus | style.Hover),
		CursorBlurred:      sc.Row(style.Selected),
		CursorBlurredHover: sc.Row(style.Selected | style.Hover),
		Text:               text,
		CursorText:         cursorText,
		Lead:               "▎",
		LeadTail:           "▎",
		LeadStyle:          sc.ToneText(style.Primary),
		LeadBlurred:        sc.Subtle(),
		Check:              "[x]",
		Partial:            "[-]",
		Uncheck:            "[ ]",
		Chosen:             "✓",
		CheckStyle:         sc.ToneText(style.Primary),
		UncheckStyle:       sc.Subtle(),
		CursorCheckStyle:   cursorCheck,
		Indent:             "  ",
		Expanded:           "▾",
		Collapsed:          "▸",
		BranchStyle:        sc.Muted(),
		CursorBranchStyle:  sel.Muted(),
		Locked:             "⊘ ",
		Heading:            sc.Muted().Bold(true),
		Separator:          sc.Line(),
		SeparatorChar:      "─",
		Pad:                1,
		Note:               sc.Subtle().Italic(true),
		GuideStyle:         sc.Line(),
		Drop:               sc.ToneText(style.Primary),
		DropInto:           sc.Tone(style.Primary, style.Soft, style.Idle),
		Scrollbar:          bloom.ScrollbarStyle{ThumbStyle: sc.Line()},
		ScrollbarHover:     bloom.ScrollbarStyle{ThumbStyle: sc.LineStrong()},
	}

	switch look {
	case Inverted:
		// The cursor's row is a solid fill, and everything on it is drawn in
		// the fill's own text, which reads on it at any depth.
		fill := sc.Tone(style.Primary, style.Solid, style.Idle)
		s.Cursor, s.CursorHover = fill, sc.Tone(style.Primary, style.Solid, style.Hover)
		on := lipgloss.NewStyle().Foreground(fill.GetForeground())
		s.CursorText = RowText{
			Text:     on.Bold(true),
			Muted:    on,
			Disabled: on.Faint(true),
			Danger:   on.Bold(true),
			Match:    on.Bold(true).Underline(true),
		}
		s.CursorCheckStyle, s.CursorBranchStyle = on, on
		s.Lead, s.LeadTail = "", ""
	case Arrow:
		// Only the arrow and the text's weight mark the cursor's row; the
		// pointer still shades the row it's over.
		s.Cursor, s.CursorBlurred = s.Item, s.Item
		s.CursorHover, s.CursorBlurredHover = s.Hover, s.Hover
		s.CursorText = text
		s.CursorText.Text = text.Text.Bold(true)
		s.CursorCheckStyle, s.CursorBranchStyle = s.CheckStyle, s.BranchStyle
		s.Lead, s.LeadTail = "›", ""
		s.LeadStyle = s.LeadStyle.Bold(true)
	case Bar:
	}

	if density == Comfortable {
		s.Gap, s.Pad = 1, 2
	}
	return s
}
