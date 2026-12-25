// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"cmp"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Column is a column of a table of rows of type T: its header and its cells,
// from one definition, so the two can't drift. Make one with [NewColumn],
// and configure it with its methods, each of which returns the column
// changed.
type Column[T any] struct {
	title string
	value func(row T) string
	align lipgloss.Position

	width, min, max, grow, collapse int
	pinned                          bool

	compare  func(a, b T) int
	tone     func(row T) style.Tone
	render   func(c Cell[T]) bloom.Child
	footer   func(rows []T) string
	editable bool
	validate func(value string) error
}

// NewColumn returns a column titled title, whose cell in a row shows what
// value returns for it: plain text, without styles, which is also what the
// table's filter matches.
func NewColumn[T any](title string, value func(row T) string) Column[T] {
	return Column[T]{title: title, value: value}
}

// Title returns the column's title.
func (c Column[T]) Title() string { return c.title }

// Align sets where values go in their cells, and the title in the header:
// [lipgloss.Left], the default, [lipgloss.Center], or [lipgloss.Right], as
// numbers usually go.
func (c Column[T]) Align(pos lipgloss.Position) Column[T] { c.align = pos; return c }

// Width fixes the column at n cells, its padding not counted, rather than
// the width of its widest value. Dragging its edge, or [Model.SetWidth],
// still changes it.
func (c Column[T]) Width(n int) Column[T] { c.width = max(n, 0); return c }

// Min lets the column shrink to n cells, its padding not counted, as the
// table narrows, cutting its values with "…". Without it, the column shrinks
// no narrower than its title, or than its widest value when that's narrower.
func (c Column[T]) Min(n int) Column[T] { c.min = max(n, 0); return c }

// Max caps the column at n cells, its padding not counted.
func (c Column[T]) Max(n int) Column[T] { c.max = max(n, 0); return c }

// Grow sets the column's share of the room left once every column has its
// width, relative to the other columns' shares. The default is none.
func (c Column[T]) Grow(weight int) Column[T] { c.grow = max(weight, 0); return c }

// Collapse lets the column be left out when the table is too narrow for
// every column at its narrowest, the columns of the lowest priority first,
// and of those the last first. Zero, the default, never leaves it out: once
// the columns that can't be left out don't fit, the table scrolls them
// sideways instead.
func (c Column[T]) Collapse(priority int) Column[T] { c.collapse = max(priority, 0); return c }

// Pin keeps the column in sight at the table's left edge, before the
// columns that aren't pinned, while the table scrolls sideways.
func (c Column[T]) Pin() Column[T] { c.pinned = true; return c }

// Sort lets the table be sorted by the column, ordering rows as compare
// does: a click on its title, or [KeyMap] Sort, sorts by it, and again, the
// other way.
func (c Column[T]) Sort(compare func(a, b T) int) Column[T] { c.compare = compare; return c }

// Sortable lets the table be sorted by the column's values, as text.
func (c Column[T]) Sortable() Column[T] {
	value := c.value
	return c.Sort(func(a, b T) int { return strings.Compare(value(a), value(b)) })
}

// Tone sets the tone of the cell of a row, such as success for a service
// that's running and danger for one that's down: its text is drawn in that
// tone's color. [style.Neutral] draws it muted.
func (c Column[T]) Tone(fn func(row T) style.Tone) Column[T] { c.tone = fn; return c }

// Render sets fn to draw the column's cells, in place of the value's text,
// such as a bar of how much of something is used. Its value is still what
// the filter matches, sorting by text sorts by, and the column is measured
// by.
func (c Column[T]) Render(fn func(c Cell[T]) bloom.Child) Column[T] { c.render = fn; return c }

// Footer sets fn to give the column's cell in the table's footer, from the
// rows shown, in their order, such as a sum or an average. The first column
// shown says how many rows there are, unless it has one of its own.
func (c Column[T]) Footer(fn func(rows []T) string) Column[T] { c.footer = fn; return c }

// Editable lets the column's cells be edited in place, as [KeyMap] Edit, or
// a double click on one, starts: enter commits what's typed, sending an
// [EditMsg] for the program to change the row, and esc puts it back.
// validate, unless it's nil, checks what's typed before it's committed,
// and what it reports shows beside the cell, as its tooltip.
func (c Column[T]) Editable(validate func(value string) error) Column[T] {
	c.editable, c.validate = true, validate
	return c
}

// Cell is a cell of a table as it's drawn, for [Column.Render], and for a
// view of the program's, from [Row.Cell].
type Cell[T any] struct {
	// Row is the cell's row, Key its key, and Column the index of its
	// column, in the order the columns were given.
	Row    T
	Key    string
	Column int
	// Value is the column's value for the row, and Matches where the filter
	// matched it, as byte offsets into it, for [collection.Highlight].
	Value   string
	Matches []int
	// Width is how many cells wide it's drawn, its padding not counted, or 0 in
	// a column that isn't shown.
	Width int
	// Cursor is set for a cell on the cursor's row, and Current for the cell
	// under the cursor itself, with a cell cursor. Focused is set while the
	// table has focus, Selected for a marked row, and Hovered while the
	// pointer is over the row.
	Cursor, Current, Focused, Selected, Hovered bool
	// Ink is the styles of text drawn on the cell, onto its fill. It's empty
	// in a view of the program's, which sets it for [Cell.Content].
	Ink collection.RowText

	m   *Model[T]
	ent entry
}

// trackFor is the column's sizing, at natural, the width of its widest
// value, and with its user's width, when it isn't 0, pad cells either side.
func (c *Column[T]) trackFor(natural, user, pad int) (basis, lo, hi int) {
	w := natural
	if c.width > 0 {
		w = c.width
	}
	if c.max > 0 {
		w = min(w, c.max)
	}
	if user > 0 {
		return user + 2*pad, user + 2*pad, user + 2*pad
	}
	lo = w
	switch {
	case c.min > 0:
		lo = min(c.min, w)
	case c.width == 0:
		lo = min(w, max(ansi.StringWidth(c.title), 3))
	}
	hi = 0
	if c.max > 0 {
		hi = c.max + 2*pad
	}
	if c.width > 0 {
		hi = cmp.Or(hi, w+2*pad)
		if c.grow > 0 {
			hi = 0
		}
	}
	return w + 2*pad, lo + 2*pad, hi
}
