// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"time"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"
	"bloomfx.dev/petals/input"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Look is how a table marks the row under its cursor.
type Look = collection.Look

const (
	// Bar shades the cursor's row softly, with a bar at its left edge.
	Bar = collection.Bar
	// Inverted fills the cursor's row solidly in the primary tone.
	Inverted = collection.Inverted
	// Arrow points at the cursor's row, without shading it.
	Arrow = collection.Arrow
)

// Density is how much room a table's rows take.
type Density = collection.Density

const (
	// Compact puts rows one under the other.
	Compact = collection.Compact
	// Comfortable puts a blank line between rows, and more room either side
	// of each value.
	Comfortable = collection.Comfortable
)

// Styles is how a table looks. Build them from a theme with [DefaultStyles]
// or [StylesFor], and change them with [Zebra], [Ruled], [Borderless] and
// [Boxed].
type Styles struct {
	// Rows is how the rows look: their fills, the text on them, the cursor's
	// lead, the selection's checks, the headings of groups, with Expanded or
	// Collapsed before each, and the scrollbar. The table draws the lead and the checks in a gutter of its
	// own, left of the cells, so the header and the footer line up with
	// them.
	Rows collection.Styles

	// Stripe is the fill of every other row, for zebra rows; none, by
	// default. The cursor's row, and one under the pointer, take their own.
	Stripe lipgloss.Style

	// Pad is how many cells pad each value on either side, and Separator
	// what goes between columns, in SeparatorStyle: none, by default, or a
	// line in a ruled table.
	Pad            int
	Separator      string
	SeparatorStyle lipgloss.Style

	// Header is a column's title, HeaderSorted the title of the column the
	// rows are sorted by, with SortAsc or SortDesc after it, and HeaderHover
	// a title that sorts under the pointer.
	Header, HeaderSorted, HeaderHover lipgloss.Style
	SortAsc, SortDesc                 string
	// Rule is repeated across the table under the header and over the
	// footer, in RuleStyle, with RuleCross where it meets a Separator, and
	// RuleFoot where a Separator meets it from above, over the footer.
	// Empty draws none.
	Rule, RuleCross, RuleFoot string
	RuleStyle                 lipgloss.Style
	// Join joins the rules and the lines between columns to the border of a
	// Frame they meet, with glyphs that match the border: off, by default.
	Join bool
	// Handle is the edge of a column that resizes it, as it's drawn under
	// the pointer and while dragged, in HandleStyle.
	Handle      string
	HandleStyle lipgloss.Style
	// More marks the side columns are scrolled off, MoreLeft and MoreRight,
	// in MoreStyle.
	MoreLeft, MoreRight string
	MoreStyle           lipgloss.Style

	// Cell is the fill of the cell under a cell cursor while the table has
	// focus, and CellText the text on it; CellBlurred is that cell's fill
	// while it doesn't.
	Cell, CellBlurred lipgloss.Style
	CellText          collection.RowText

	// Detail is the box around what a row opens to show, as [Model.Detail]
	// draws it, from under the row's arrow, which is Rows' Expanded or
	// Collapsed, to the table's right edge: a line down its left, by default,
	// with what's in it in line with the first column.
	Detail lipgloss.Style

	// Tone is a cell's text in a tone, as [Column.Tone] gives it, and
	// CursorTone one on the cursor's row while the table has focus. Each is
	// drawn onto the row's fill.
	Tone, CursorTone func(t style.Tone) lipgloss.Style

	// Footer is the footer's text, and Skeleton the bars of SkeletonBar
	// that stand in for rows while they're read. With Shimmer, a band of
	// SkeletonShine, in SkeletonShineStyle, sweeps across the bars, taking
	// that long to cross the table: none, by default, as [Shimmering] sets
	// it. It holds still while motion is off (see [bloomfx.dev/bloom/anim.SetMotion]).
	Footer, Skeleton, SkeletonShineStyle lipgloss.Style
	SkeletonBar, SkeletonShine           string
	Shimmer                              time.Duration

	// Filter is how the filter's line looks, and Edit a cell being edited.
	Filter, Edit input.Styles

	// Frame is the box around the table, and FrameFocused the box while it
	// has focus: none, by default. A box with a top border has the title and
	// the count of what's selected on it; otherwise they go on a line above
	// the header, when the table has a title or a multiple selection. One
	// with a right border has the scrollbar on it.
	Frame, FrameFocused lipgloss.Style
	// Title is the table's title, and Count how many rows are selected.
	Title, Count lipgloss.Style

	// Empty says there are no rows, or that the filter matched none, with
	// the query in Query, and Hint, under it, what to do about it.
	Empty, Query, Hint lipgloss.Style
}

// DefaultStyles returns the styles for drawing on sc: the [Bar] look,
// [Compact], with a rule under the header and no lines between columns.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Bar, Compact) }

// StylesFor returns the styles for drawing on sc in look, at density.
func StylesFor(sc style.Scope, look Look, density Density) Styles {
	rows := collection.StylesFor(sc, look, density)
	rows.Check, rows.Uncheck, rows.Partial = "■", "□", "▪"
	sel := sc.Theme().On(style.SelectedRow)
	tone, cursor := sc.ToneText, sel.ToneText

	cell := sc.Tone(style.Primary, style.Solid, style.Idle)
	on := lipgloss.NewStyle().Foreground(cell.GetForeground())
	cellText := collection.RowText{
		Text:     on.Bold(true),
		Muted:    on,
		Disabled: on.Faint(true),
		Danger:   on.Bold(true),
		Match:    on.Bold(true).Underline(true),
	}
	if look == Inverted || !style.HasColor(cell.GetForeground()) {
		// On a solid fill, or with no colors, where a solid cell is the
		// row's own reversed fill, the cell under the cursor is set apart by
		// weight and an underline.
		cell = lipgloss.NewStyle()
		cellText = rows.CursorText
		cellText.Text = cellText.Text.Underline(true)
	}
	switch look {
	case Inverted:
		// On the solid fill, only the fill's own text reads.
		cursor = func(style.Tone) lipgloss.Style { return rows.CursorText.Muted }
	case Arrow:
		cursor = tone
	case Bar:
	}

	fs := input.StylesFor(sc, input.Inline)
	fs.Prefix = sc.ToneText(style.Primary).Bold(true)
	fs.Suffix = sc.Subtle()
	fs.Placeholder = sc.Subtle()

	s := Styles{
		Rows:               rows,
		Pad:                1,
		SeparatorStyle:     sc.Line(),
		Header:             sc.Muted().Bold(true),
		HeaderSorted:       sc.ToneText(style.Primary).Bold(true),
		HeaderHover:        style.Onto(sc.Text().Bold(true), sc.Row(style.Hover)),
		SortAsc:            "▲",
		SortDesc:           "▼",
		Rule:               "─",
		RuleCross:          "┼",
		RuleFoot:           "┴",
		RuleStyle:          sc.Line(),
		Handle:             "┃",
		HandleStyle:        sc.ToneText(style.Primary),
		MoreLeft:           "◂",
		MoreRight:          "▸",
		MoreStyle:          sc.ToneText(style.Primary).Bold(true),
		Cell:               cell,
		CellBlurred:        sc.Row(style.Selected | style.Hover),
		CellText:           cellText,
		Tone:               tone,
		CursorTone:         cursor,
		Footer:             sc.Muted(),
		Skeleton:           sc.Line(),
		SkeletonBar:        "░",
		SkeletonShine:      "▒",
		SkeletonShineStyle: sc.Muted(),
		Filter:             fs,
		Edit:               input.StylesFor(sc, input.Inline),
		Frame:              lipgloss.NewStyle(),
		FrameFocused:       lipgloss.NewStyle(),
		Title:              sc.Heading(),
		Count:              sc.ToneText(style.Primary),
		Empty:              sc.Muted(),
		Query:              sc.Text().Bold(true),
		Hint:               sc.Subtle(),
	}
	if density == Comfortable {
		s.Pad = 2
	}
	s.Detail = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(sc.Line().GetForeground()).Padding(0, s.Pad, 0, max(s.arrowWidth()-1, 0)+s.Pad)
	return s
}

// Zebra returns s with every other row shaded on sc, a step off its layer,
// where shades show; with 16 colors or none, rows aren't shaded.
func Zebra(s Styles, sc style.Scope) Styles {
	up := sc.Layer() + 1
	if up > style.Overlay {
		up = sc.Layer() - 1
	}
	stripe := sc.Theme().On(up).Fill()
	if bg := stripe.GetBackground(); !style.HasColor(bg) || bg == sc.Fill().GetBackground() {
		return s
	}
	s.Stripe = lipgloss.NewStyle().Background(stripe.GetBackground())
	return s
}

// Ruled returns s with a line between columns, crossing the rule under the
// header.
func Ruled(s Styles) Styles {
	s.Separator = "│"
	return s
}

// Borderless returns s with no lines at all: none under the header, over
// the footer, or between columns.
func Borderless(s Styles) Styles {
	s.Separator, s.Rule, s.RuleCross, s.RuleFoot = "", "", "", ""
	return s
}

// Joined returns s with the rules and the lines between columns joined to
// the border of the box they're in, as [Boxed] draws it: ├ and ┤ where a
// rule meets the sides, ┬ and ┴ where a line between columns meets the top
// and the bottom, in the border's own weight.
func Joined(s Styles) Styles {
	s.Join = true
	return s
}

// Shimmering returns s with a shine sweeping across the skeleton that
// stands in for rows while they're read, as [Model.Loading] draws it.
func Shimmering(s Styles) Styles {
	s.Shimmer = 1600 * time.Millisecond
	return s
}

// Boxed returns s with the table in a box drawn on sc, its line brighter
// while the table has focus, its title and count on the box's top border,
// and its scrollbar on the right one, in the line's color.
func Boxed(s Styles, sc style.Scope) Styles {
	s.Frame, s.FrameFocused = sc.Frame(style.Neutral, style.Idle), sc.Frame(style.Neutral, style.Focus)
	s.Rows.Scrollbar.ThumbStyle = s.Rows.Scrollbar.ThumbStyle.UnsetForeground()
	return s
}

// joins are the glyphs that join the table's light lines to frame's border,
// on its left, right, top and bottom, in the border's weight: light, heavy
// or double.
func joins(frame lipgloss.Style) (left, right, top, bottom string) {
	switch frame.GetBorderStyle().Left {
	case "┃":
		return "┠", "┨", "┯", "┷"
	case "║":
		return "╟", "╢", "╤", "╧"
	}
	return "├", "┤", "┬", "┴"
}

// collection is the styles the collection under the table draws its rows
// with: their fills, with no lead, check or padding of its own, which the
// table draws in its gutter and its cells.
func (s *Styles) collection() collection.Styles {
	c := s.Rows
	c.Lead, c.LeadTail = "", ""
	c.Check, c.Uncheck, c.Partial, c.Chosen = "", "", "", ""
	c.Pad = 0
	// Groups are branches of the collection, whose arrows the table draws,
	// with no indent under them.
	c.Indent, c.Expanded, c.Collapsed, c.Guide = "", "", "", collection.Guide{}
	return c
}

// gutterWidth is how wide the gutter left of the cells is, with mode the
// selection's: the cursor's lead, and the selection's check with a space
// after it.
func (s *Styles) gutterWidth(mode SelectionMode) int {
	w := ansi.StringWidth(s.Rows.Lead)
	switch mode {
	case collection.SelectMultiple:
		if c := max(ansi.StringWidth(s.Rows.Check), ansi.StringWidth(s.Rows.Uncheck)); c > 0 {
			w += c + 1
		}
	case collection.SelectSingle:
		if c := ansi.StringWidth(s.Rows.Chosen); c > 0 {
			w += c + 1
		}
	case collection.SelectNone:
	}
	return w
}

// sizes are the room the table's own look puts around the values, with mode
// the selection's, and opens set when rows open.
func (s *Styles) sizes(mode SelectionMode, opens bool) Sizes {
	sz := Sizes{Gutter: s.gutterWidth(mode), Gap: s.sepWidth(), Pad: s.Pad}
	if aw := s.arrowWidth(); opens && aw > 0 {
		if sz.Gutter == ansi.StringWidth(s.Rows.Lead) {
			sz.Gutter++ // the arrow is apart from the lead, as it is from a check
		}
		sz.Gutter += aw
	}
	if w := max(ansi.StringWidth(s.SortAsc), ansi.StringWidth(s.SortDesc)); w > 0 {
		sz.Sort = 1 + w // a space, and the arrow
	}
	return sz
}

// sepWidth is how wide the line between columns is.
func (s *Styles) sepWidth() int { return ansi.StringWidth(s.Separator) }

// shell is what the frame around the rows is drawn with, of s.
func (s *Styles) shell() shell.Styles {
	return shell.Styles{
		Rows: &s.Rows, Frame: s.Frame, FrameFocused: s.FrameFocused, Title: s.Title, Count: s.Count,
		Empty: s.Empty, Query: s.Query, Hint: s.Hint,
	}
}
