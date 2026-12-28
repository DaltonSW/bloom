// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"cmp"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Sizes are the room a view of the program's puts around the table's values,
// in cells, for [Model.Parts] to place the columns with. The zero Sizes puts
// the columns side by side, as wide as the layout.
type Sizes struct {
	// Width is how wide the rows are, such as what's left inside a border
	// the view draws around them. Zero is as wide as the layout.
	Width int
	// Gutter is the room left of the first column, such as for a mark on the
	// cursor's row, Gap the room between columns, and Pad the room either
	// side of each value, inside its column.
	Gutter, Gap, Pad int
	// Sort is the room beside the title of a column that can be sorted by,
	// for a mark that says it is.
	Sort int
	// RowGap is how many lines go between rows.
	RowGap int
	// Stacked is for a view that doesn't put a row's values side by side, such
	// as cards: every column is shown, as wide as its values, none cut, left
	// out or scrolled off to fit the width.
	Stacked bool
}

// Parts are what a table is made of, for a program that draws it its own
// way: the columns as they fit, the rows in sight, each with what's
// happening to it, and the handlers that make them work. The table still
// sorts, filters, groups, selects, scrolls, edits and takes its keys; the
// program lays out what it likes. Get them with [Model.Parts], in each
// layout.
type Parts[T any] struct {
	// Headers are the columns shown, left to right, the pinned first.
	Headers []Header[T]
	// Before and After are set while columns are scrolled off the left and
	// the right, for [Model.ScrollColumns] to scroll back.
	Before, After bool
	// Width is how wide the rows are.
	Width int
	// Focused is set while the table is to be drawn as focused.
	Focused bool

	m   *Model[T]
	ctx bloom.Context
}

// Parts returns the table's parts, for a layout of the program's own in
// place of [Model.Layout], with ctx the context of that layout, and the
// columns placed with the room sz says goes around their values.
//
// Nothing of [Styles] is drawn but its Filter and Edit, by the inputs of
// [Parts.Filter] and [Cell.Input]. Lay a table out one way or the other in a
// frame, not both.
func (m *Model[T]) Parts(ctx bloom.Context, sz Sizes) *Parts[T] {
	m.drawn = m.styles.In(ctx)
	m.sh.Sync()
	m.custom = true
	sz = Sizes{
		Width: max(sz.Width, 0), Gutter: max(sz.Gutter, 0), Gap: max(sz.Gap, 0),
		Pad: max(sz.Pad, 0), Sort: max(sz.Sort, 0), RowGap: max(sz.RowGap, 0), Stacked: sz.Stacked,
	}
	m.settle(sz, cmp.Or(sz.Width, ctx.Width()))
	p := &Parts[T]{
		Before: m.laid.left, After: m.laid.right, Width: m.laid.width, Focused: m.sh.ShownFocused(ctx),
		Headers: make([]Header[T], len(m.laid.cols)), m: m, ctx: ctx,
	}
	for i := range m.laid.cols {
		p.Headers[i] = m.header(&m.laid.cols[i])
	}
	return p
}

// Box returns a box in st around child, what the program made of the parts,
// as the table's node: it has the table's ID, takes its keys while it has
// focus, takes the focus on a click, with [Model.FocusFrom], and scrolls the
// columns with the wheel sideways. Everything of the table goes in it.
func (p *Parts[T]) Box(st lipgloss.Style, child bloom.Child) bloom.BoxNode {
	m, frame := p.m, p.ctx.Frame
	return m.node(m.sh.Node(st, child, m.handlers(frame)), frame)
}

// Rows returns the rows in sight, scrolled to keep the cursor in sight, each
// as row draws it: as wide as the view gives them, and as many lines tall as
// what's drawn, the same for each or not. A click on one, a drag across them
// and the wheel do what they do in the table's own look. It's nil when there
// are none to show: while they're read ([Model.IsLoading]), or none match
// ([Model.Query]).
func (p *Parts[T]) Rows(row func(r Row[T]) bloom.Child) bloom.Child {
	if p.m.rows.Len() == 0 {
		return nil
	}
	p.m.row = row
	return p.m.rows
}

// Filter returns the filter's line, a line tall, drawn in the [Styles]
// Filter, or nil while it doesn't show: while it's closed, with no query. A
// program with a filter of its own turns this one off, with
// [Model.Filterable], and calls [Model.Filter].
func (p *Parts[T]) Filter() bloom.Child { return p.m.sh.FilterLine() }

// Line returns a line of the table, with cell's part of it in each column's
// place, so a header, rows and a footer made with it line up: gutter in the
// room left of the columns, and gap in that between them, either of which can
// be nil. It's as tall as its tallest cell.
func (p *Parts[T]) Line(gutter, gap bloom.Child, cell func(h Header[T]) bloom.Child) bloom.FlexNode {
	return p.m.line(gutter, gap, func(i int) bloom.Child { return cell(p.Headers[i]) })
}

// Header is a column as a layout places it, for its title, its cells and
// its footer.
type Header[T any] struct {
	// Column is the column's index in the columns given, Title its title, and
	// Align where its values go.
	Column int
	Title  string
	Align  lipgloss.Position
	// X is where the column starts, from the rows' left, and Width how wide
	// it is, with the [Sizes] Pad either side of its values in it.
	X, Width int
	// Pinned is set for a column that stays put as the others scroll.
	Pinned bool
	// Sortable is set for a column the rows can be sorted by, Sorted for the
	// one they are, and Desc when that's reversed.
	Sortable, Sorted, Desc bool
	// Current is set for the column of a cell cursor.
	Current bool
	// Edge is set while the column's edge, with [Header.EdgeHandlers], is
	// under the pointer or dragged.
	Edge bool

	m *Model[T]
}

// header is the column s places.
func (m *Model[T]) header(s *slot) Header[T] {
	col := &m.cols[s.c]
	return Header[T]{
		Column: s.c, Title: col.title, Align: col.align, X: s.x, Width: s.w, Pinned: s.pinned,
		Sortable: col.compare != nil, Sorted: s.c == m.sortCol, Desc: s.c == m.sortCol && m.desc,
		Current: m.cursor == CursorCell && s.c == m.col, Edge: m.resize.on(s.c), m: m,
	}
}

// Footer returns the column's footer, from the rows the filter shows, as
// [Column.Footer] has it, and whether it has one.
func (h Header[T]) Footer() (string, bool) {
	if h.m.cols[h.Column].footer == nil {
		return "", false
	}
	return h.m.footValue(h.Column), true
}

// Handlers returns the handlers of the column's title: a click sorts by it,
// if it can be sorted by, and a right click runs [Model.OnContext].
func (h Header[T]) Handlers() []on.Handler {
	m, c := h.m, h.Column
	hs := []on.Handler{m.rightClick(TargetHeader, "", none, c)}
	if h.Sortable {
		hs = append(hs, on.Click(func() tea.Cmd {
			if m.edit != nil {
				return nil
			}
			return m.ToggleSort(c)
		}))
	}
	return hs
}

// EdgeHandlers returns the handlers of the column's right edge, a part of
// its title's line a cell or so wide: dragging it resizes the column, and a
// double click gives it back the width of its values.
func (h Header[T]) EdgeHandlers() []on.Handler {
	m, c := h.m, h.Column
	return []on.Handler{
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				m.resize.hover, m.resize.hovered = c, true
			case m.resize.hover == c:
				m.resize.hovered = false
			}
			return nil
		}),
		on.Drag(func(e on.Event) tea.Cmd {
			if !m.resize.active {
				m.resize.active, m.resize.col, m.resize.from = true, c, m.widthOf(c)
			}
			m.SetWidth(c, max(m.resize.from+e.Screen.X-e.Start.X, 1))
			if e.Done {
				m.resize.active = false
			}
			return nil
		}),
		on.DoubleClick(func() tea.Cmd {
			m.SetWidth(c, 0)
			return nil
		}),
	}
}

// FooterHandlers returns the handlers of the column's footer: a right click
// runs [Model.OnContext].
func (h Header[T]) FooterHandlers() []on.Handler {
	return []on.Handler{h.m.rightClick(TargetFooter, "", none, h.Column)}
}

// Row is a row of a table as it's drawn, for [Parts.Rows]: one of the
// program's, or the heading of a group.
type Row[T any] struct {
	// Row is the program's row, Key its key, and Index where it is in the
	// rows given. A group's heading has none, and an Index of -1.
	Row   T
	Key   string
	Index int
	// At is the row's place among those shown, headings included, from 0,
	// such as for shading every other row.
	At int
	// Group is the row's group, with [Model.GroupBy]. Heading is set for the
	// group's heading, with Size how many rows it has, and Folded while
	// they're hidden.
	Group           string
	Heading, Folded bool
	Size            int
	// Cursor is set for the row under the cursor, Selected for a selected
	// row, or the heading of a group with every row selected, and Partial for
	// one with only some. Hovered is set while the pointer is over the row,
	// and Focused while the table has focus.
	Cursor, Selected, Partial, Hovered, Focused bool
	// Openable is set for a row with details to open, with [Model.Detail],
	// and Open while it's open.
	Openable, Open bool

	m   *Model[T]
	cr  *collection.Row
	ent entry
}

// rowOf is the row shown as cr and e.
func (m *Model[T]) rowOf(cr *collection.Row, e entry) Row[T] {
	r := Row[T]{
		Index: -1, At: cr.At, Group: e.group, Cursor: cr.Cursor, Selected: cr.Selected,
		Partial: cr.Partial, Hovered: cr.Hovered, Focused: cr.Focused, m: m, cr: cr, ent: e,
	}
	if e.row < 0 {
		r.Heading, r.Size, r.Folded = true, e.size, !cr.Expanded
		return r
	}
	r.Row, r.Key, r.Index = m.data[e.row], cr.Key, e.row
	r.Openable = m.openable(e)
	r.Open = r.Openable && m.open[r.Key]
	return r
}

// Detail returns what [Model.Detail] draws for the row, for a view to put
// where it likes, or nil while it isn't open.
func (r Row[T]) Detail() bloom.Child {
	if !r.Open {
		return nil
	}
	return r.m.detail(r.Row)
}

// OpenHandlers returns the handlers of what opens the row, such as an arrow:
// a click opens it, or closes it. They're none for a row that isn't
// Openable.
func (r Row[T]) OpenHandlers() []on.Handler {
	if !r.Openable {
		return nil
	}
	return r.m.openHandlers(r.Key)
}

// Cell returns the row's cell in column c, an index into the columns given,
// whether the column is shown or not. It's empty for a group's heading.
func (r Row[T]) Cell(c int) Cell[T] {
	if r.Heading || c < 0 || c >= len(r.m.cols) {
		return Cell[T]{Column: c}
	}
	w := 0
	if s := r.m.laid.find(c); s != nil {
		w = s.w
	}
	return r.m.cellOf(r.cr, r.ent, c, w)
}

// Handlers returns the handlers of the cell, for the node a view draws it
// in. With a cell cursor, a click moves the cursor to it, a double click
// edits it, if it can be, and a right click runs [Model.OnContext]; while
// it's edited, a click elsewhere commits it. With a row cursor there are
// none: the row takes its clicks.
func (c Cell[T]) Handlers() []on.Handler {
	if c.m == nil {
		return nil
	}
	return c.m.cellHandlers(&c)
}

// cellHandlers are [Cell.Handlers] of c.
func (m *Model[T]) cellHandlers(c *Cell[T]) []on.Handler {
	if m.inputOf(c) != nil {
		return []on.Handler{on.ClickOutside(m.CommitEdit)}
	}
	if m.cursor != CursorCell {
		return nil
	}
	k, col := c.Key, c.Column
	return []on.Handler{
		on.ClickAt(func(e on.Event) tea.Cmd { return m.clickCell(k, col, e) }),
		on.DoubleClick(func() tea.Cmd {
			if !m.cols[col].editable {
				return on.Pass
			}
			m.col = col
			if !m.rows.SetCursor(k) {
				return nil
			}
			return m.Edit()
		}),
		m.rightClick(TargetCell, k, c.ent, col),
	}
}

// Input returns the input the cell is edited in, for a view to draw in its
// place, or nil while it isn't edited. Its Err is what's wrong with what's
// typed, to show while its ShowsErr is set.
func (c Cell[T]) Input() *input.Text {
	if c.m == nil {
		return nil
	}
	return c.m.inputOf(&c)
}

// inputOf is [Cell.Input] of c.
func (m *Model[T]) inputOf(c *Cell[T]) *input.Text {
	if m.edit == nil || m.edit.key != c.Key || m.edit.col != c.Column {
		return nil
	}
	return m.edit.in
}

// Tone returns the cell's tone, as [Column.Tone] has it, and whether the
// column sets one.
func (c Cell[T]) Tone() (style.Tone, bool) {
	if c.m == nil || c.m.cols[c.Column].tone == nil {
		return style.Neutral, false
	}
	return c.m.cols[c.Column].tone(c.Row), true
}

// Content returns what [Column.Render] draws for the cell, or nil for a
// column without one, whose cells are their Value. A view of the program's
// sets the cell's Ink, for the styles to draw in, and its Width, before it
// calls it.
func (c Cell[T]) Content() bloom.Child {
	if c.m == nil || c.m.cols[c.Column].render == nil {
		return nil
	}
	return c.m.cols[c.Column].render(c)
}

// cellOf is the cell of column c, w cells wide with its padding, of the row
// shown as r and e.
func (m *Model[T]) cellOf(r *collection.Row, e entry, c, w int) Cell[T] {
	row := m.data[e.row]
	return Cell[T]{
		Row: row, Key: r.Key, Column: c, Value: m.cols[c].value(row), Matches: m.cellMatches(e.row, c, r.Matches),
		Width: max(w-2*min(m.sizes.Pad, w/2), 0), Cursor: r.Cursor, Current: m.cursor == CursorCell && r.Cursor && c == m.col,
		Focused: r.Focused, Selected: r.Selected, Hovered: r.Hovered, Ink: r.Ink, m: m, ent: e,
	}
}

// content is the content of a row of the collection: the program's view of
// it, or the table's own look.
func (m *Model[T]) content(cr collection.Row) bloom.Child {
	e, ok := m.entryOf(cr.Source, cr.Index)
	if !ok {
		return nil
	}
	var node bloom.SlotNode
	if !m.custom {
		node = bloom.Auto(m.drawRow(&cr, e))
	} else {
		drawn := cr // kept by the Row, so cr itself needn't be, in the table's own look
		node = bloom.Auto(m.row(m.rowOf(&drawn, e)))
	}
	if m.onContext != nil {
		node = node.ID(m.rowID(cr.Key)) // for where to open a menu
	}
	if e.row < 0 {
		return node.On(m.headingHandlers(cr.Key, e)...)
	}
	return node.On(m.rightClick(TargetRow, cr.Key, e, -1))
}

// rowID is the ID of the row with key k, its details not included.
func (m *Model[T]) rowID(k string) bloom.ID { return m.sh.ID.Sub("row").Sub(k) }

// rowStyles is the styles the collection draws its rows with: in a view of
// the program's, nothing of its own.
func (m *Model[T]) rowStyles(style.Scope) collection.Styles {
	if m.custom {
		return collection.Styles{Gap: m.sizes.RowGap}
	}
	return m.drawn.collection()
}

// node is the table's node, which frame finds on screen, with the handlers
// of the table as a whole. The wheel sideways scrolls the columns; up and
// down, the rows take it, or it goes on to what the table is in. A right
// click on none of the table's parts is on the room below the rows.
func (m *Model[T]) node(box bloom.BoxNode, frame func() *bloom.Frame) bloom.BoxNode {
	return box.On(
		on.Scroll(func(dx, _ int) tea.Cmd {
			m.sync(frame())
			if dx == 0 || !m.ScrollColumns(dx) {
				return on.Pass
			}
			return nil
		}),
		m.rightClick(TargetEmpty, "", none, -1),
	)
}

// line lays out a line of the table as the columns are placed: the gutter,
// then each column's cell, made by cell from its place among them, with gap
// between them.
func (m *Model[T]) line(gutter, gap bloom.Child, cell func(i int) bloom.Child) bloom.FlexNode {
	p := &m.laid
	kids := make([]bloom.Child, 0, 2*len(p.cols)+2)
	if p.gutter > 0 {
		kids = append(kids, bloom.Fixed(p.gutter, gutter))
	}
	for i := range p.cols {
		if i > 0 && m.sizes.Gap > 0 {
			kids = append(kids, bloom.Fixed(m.sizes.Gap, gap))
		}
		kids = append(kids, bloom.Fixed(p.cols[i].w, cell(i)))
	}
	kids = append(kids, bloom.Space())
	return bloom.Row(kids...)
}

// headingHandlers are the handlers of the heading of group e, with key k: a
// click folds it, or shows its rows.
func (m *Model[T]) headingHandlers(k string, e entry) []on.Handler {
	g := e.group
	return []on.Handler{
		on.Click(func() tea.Cmd {
			if m.edit != nil {
				return nil
			}
			m.rows.SetCursor(k)
			m.Fold(g, !m.folded[g]) // as it is now, not as it was drawn
			return m.moved()
		}),
		// Each click folds it or shows its rows: the second of two isn't
		// also the rows' double click, which would fold it again.
		on.DoubleClick(func() tea.Cmd { return nil }),
		m.rightClick(TargetGroup, k, e, -1),
	}
}
