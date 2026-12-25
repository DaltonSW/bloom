// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"strconv"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/input"
	"charm.land/lipgloss/v2"
)

// Look is how a tree marks the row under its cursor.
type Look = collection.Look

const (
	// Bar shades the cursor's row softly, with a bar at its left edge.
	Bar = collection.Bar
	// Inverted fills the cursor's row solidly in the primary tone.
	Inverted = collection.Inverted
	// Arrow points at the cursor's row, without shading it.
	Arrow = collection.Arrow
)

// Density is how much room a tree's rows take.
type Density = collection.Density

const (
	// Compact puts rows one under the other.
	Compact = collection.Compact
	// Comfortable puts a blank line between rows, and more room either side
	// of their content.
	Comfortable = collection.Comfortable
)

// Guides is how a tree draws the way its rows hang from their parents.
type Guides uint8

const (
	// Square draws lines from each row to its parent, │ ├─ └─, and an
	// arrow on each branch.
	Square Guides = iota
	// Rounded draws the lines with a rounded last corner, │ ├─ ╰─.
	Rounded
	// ArrowsOnly draws no lines, only the indent and an arrow on each
	// branch, ▸ or ▾.
	ArrowsOnly
	// IndentOnly draws only the indent: no lines, and no arrows, so a
	// branch is told by its text, in bold.
	IndentOnly
)

var guidesNames = [...]string{"square", "rounded", "arrows-only", "indent-only"}

// String returns the guides' name, such as "rounded".
func (g Guides) String() string {
	if int(g) < len(guidesNames) {
		return guidesNames[g]
	}
	return "guides(" + strconv.Itoa(int(g)) + ")"
}

// Styles is how a tree looks. Build them from a theme with [DefaultStyles]
// or [StylesFor].
type Styles struct {
	// Rows is how the rows look: their fills, the cursor's lead, the
	// selection's checks, the indent, the guides and arrows, the line that
	// shows where items dragged go, and the scrollbar. An item's text is
	// drawn in its Text styles, and its detail and hint in Muted.
	Rows collection.Styles

	// Icon is an item's icon in its tone, and CursorIcon one on the
	// cursor's row while the tree has focus. Each is drawn onto the row's
	// fill.
	Icon, CursorIcon func(tone style.Tone) lipgloss.Style
	// BoldBranches draws the text of branches in bold.
	BoldBranches bool

	// Spinner is the spin in a branch's arrow's place while its children
	// are read, in Loading, which the note after its text is drawn in too.
	Spinner feedback.Spin
	Loading lipgloss.Style
	// FailedMark goes in a branch's arrow's place when its children
	// couldn't be read, in Failed, which tints its text too; why goes after
	// it, and how to try again in Hint.
	FailedMark string
	Failed     lipgloss.Style
	// Marked is how many items are marked inside a collapsed branch, in a
	// multiple selection.
	Marked lipgloss.Style

	// Filter is how the filter's line looks.
	Filter input.Styles

	// Frame is the box around the tree, and FrameFocused the box while it
	// has focus: none, by default. A box with a top border has the title and
	// the count of what's selected on it; otherwise they go on a line above
	// the rows, when the tree has a title or a multiple selection. One with
	// a right border has the scrollbar on it, whose thumb, with no color of
	// its own, takes the border's.
	Frame, FrameFocused lipgloss.Style
	// Title is the tree's title, and Count how many items are selected.
	Title, Count lipgloss.Style

	// Empty says there are no items, or that the filter matched none, with
	// the query in Query, and Hint, under it, what to do about it.
	Empty, Query, Hint lipgloss.Style
}

// DefaultStyles returns the styles for drawing on sc: [Square] guides, the
// [Bar] look, [Compact].
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Square, Bar, Compact) }

// StylesFor returns the styles for drawing on sc with guides, in look, at
// density.
func StylesFor(sc style.Scope, guides Guides, look Look, density Density) Styles {
	rows := collection.StylesFor(sc, look, density)
	rows.Check, rows.Partial, rows.Uncheck = "■", "▣", "□"
	switch guides {
	case Square:
		rows.Guide = collection.GuideLines
	case Rounded:
		rows.Guide = collection.GuideRounded
	case IndentOnly:
		rows.Expanded, rows.Collapsed = "", ""
	case ArrowsOnly:
	}

	sel := sc.Theme().On(style.SelectedRow)
	icon := func(t style.Tone) lipgloss.Style {
		if t == style.Neutral {
			return sc.Muted()
		}
		return sc.ToneText(t)
	}
	cursor := func(t style.Tone) lipgloss.Style {
		if t == style.Neutral {
			return sel.Muted()
		}
		return sel.ToneText(t)
	}
	switch look {
	case Inverted:
		// On the solid fill, only the fill's own text reads.
		cursor = func(style.Tone) lipgloss.Style { return rows.CursorText.Muted }
	case Arrow:
		cursor = icon
	case Bar:
	}

	fs := input.StylesFor(sc, input.Inline)
	fs.Prefix = sc.ToneText(style.Primary).Bold(true)
	fs.Suffix = sc.Subtle()
	fs.Placeholder = sc.Subtle()

	return Styles{
		Rows:         rows,
		Icon:         icon,
		CursorIcon:   cursor,
		BoldBranches: true,
		Spinner:      feedback.Dots,
		Loading:      sc.ToneText(style.Info),
		FailedMark:   "✗",
		Failed:       sc.ToneText(style.Danger),
		Marked:       sc.ToneText(style.Primary),
		Filter:       fs,
		Frame:        lipgloss.NewStyle(),
		FrameFocused: lipgloss.NewStyle(),
		Title:        sc.Heading(),
		Count:        sc.ToneText(style.Primary),
		Empty:        sc.Muted(),
		Query:        sc.Text().Bold(true),
		Hint:         sc.Subtle(),
	}
}

// Boxed returns s with the tree in a box drawn on sc, its line brighter
// while the tree has focus, its title and count on the box's top border,
// and its scrollbar on the right one, in the line's color.
func Boxed(s Styles, sc style.Scope) Styles {
	s.Frame, s.FrameFocused = sc.Frame(style.Neutral, style.Idle), sc.Frame(style.Neutral, style.Focus)
	s.Rows.Scrollbar.ThumbStyle = s.Rows.Scrollbar.ThumbStyle.UnsetForeground()
	return s
}

// shell is what the frame around the rows is drawn with, of s.
func (s *Styles) shell() shell.Styles {
	return shell.Styles{
		Rows: &s.Rows, Frame: s.Frame, FrameFocused: s.FrameFocused, Title: s.Title, Count: s.Count,
		Empty: s.Empty, Query: s.Query, Hint: s.Hint,
	}
}
