// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the header, the rows in sight, the
// footer, the filter's line while it shows, the title and the count of
// what's selected, and the scrollbar, in the table's frame. It places the
// columns for the width it's given, which the keys then act on.
func (m *Model[T]) Layout(ctx bloom.Context) bloom.Child {
	// The rows draw with the styles of this layout, and the columns placed
	// for it, worked out once for it.
	m.drawn = m.st()
	st := &m.drawn
	sst, k := st.shell(), m.keys.Get().shell()

	// The rows are as wide as the table, short of its frame, and of the
	// scrollbar beside them when the frame has no right border for it.
	w := ctx.Width() - st.Frame.GetHorizontalFrameSize()
	if !m.sh.NoScrollbar && m.rows.Len() > 0 && st.Frame.GetBorderRightSize() == 0 {
		w--
	}
	m.settle(st, max(w, 0))

	around := shell.Around{Head: m.header(st), HeadLines: 1}
	if st.Rule != "" {
		around.Head = bloom.Column(bloom.Fixed(1, around.Head), bloom.Fixed(1, m.rule(st, st.RuleCross)))
		around.HeadLines = 2
	}
	if m.footed() {
		around.Foot, around.FootLines = m.footerLine(st), 1
		if st.Rule != "" {
			around.Foot = bloom.Column(bloom.Fixed(1, m.rule(st, st.RuleFoot)), bloom.Fixed(1, around.Foot))
			around.FootLines = 2
		}
	}
	if m.skeletal() {
		around.Placeholder = m.skeleton(st)
	}
	// The lines between columns run on down under the rows, to the footer.
	if st.sepWidth() > 0 {
		around.Filler = m.filler(st)
	}
	if st.Join {
		around.Joins = m.joins(st)
	}
	// The wheel sideways scrolls the columns; up and down, the rows take it,
	// or it goes on to what the table is in. A right click on none of the
	// table's parts is on the room below the rows.
	return m.sh.Layout(ctx, &sst, &k, m.handlers(ctx.Frame), around).On(
		on.Scroll(func(dx, _ int) tea.Cmd {
			m.sync(ctx.Frame())
			if dx == 0 || !m.scroll(dx) {
				return on.Pass
			}
			return nil
		}),
		m.rightClick(TargetEmpty, "", none, -1),
	)
}

// filler is the lines between columns, carried on down in the room under
// the rows.
func (m *Model[T]) filler(st *Styles) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		line := m.line(st, lipgloss.NewStyle(), nil, func(*slot, int) bloom.Child { return nil })
		lines := make([]bloom.Child, ctx.Height())
		for y := range lines {
			lines[y] = bloom.Fixed(1, line)
		}
		return bloom.Column(lines...)
	})
}

// joins are where the rules and the lines between columns meet the border
// of the table's frame, and the glyphs that join them to it.
func (m *Model[T]) joins(st *Styles) *shell.Joins {
	frame := st.Frame
	j := &shell.Joins{}
	j.Left, j.Right, j.Top, j.Bottom = joins(frame)
	j.UnderHead, j.OverFoot = st.Rule != "", st.Rule != ""
	if sw := st.sepWidth(); sw > 0 {
		for i := 1; i < len(m.laid.cols); i++ {
			j.Columns = append(j.Columns, m.laid.cols[i].x-sw)
		}
	}
	return j
}

// line lays out a line of the table as p places its columns: the gutter,
// then each column's cell, made by cell, with separators between them, in
// fill.
func (m *Model[T]) line(st *Styles, fill lipgloss.Style, gutter bloom.Child, cell func(s *slot, i int) bloom.Child) bloom.FlexNode {
	p := &m.laid
	kids := make([]bloom.Child, 0, 2*len(p.cols)+2)
	if p.gutter > 0 {
		kids = append(kids, bloom.Fixed(p.gutter, gutter))
	}
	sw := st.sepWidth()
	for i := range p.cols {
		s := &p.cols[i]
		if i > 0 && sw > 0 {
			kids = append(kids, bloom.Fixed(sw, bloom.Text(st.Separator).Style(style.Onto(st.SeparatorStyle, fill))))
		}
		kids = append(kids, bloom.Fixed(s.w, cell(s, i)))
	}
	kids = append(kids, bloom.Space())
	return bloom.Row(kids...)
}

// header is the line of the columns' titles: a click on one sorts by it,
// dragging its right edge resizes it, and the arrows at either end scroll
// the columns sideways.
func (m *Model[T]) header(st *Styles) bloom.Child {
	p := &m.laid
	line := m.titles(st)
	// With room right of the columns, the mark that more are scrolled off
	// that side goes at the right edge.
	if n := len(p.cols); p.right && n > 0 {
		last := &p.cols[n-1]
		if mw := ansi.StringWidth(st.MoreRight); p.width-(last.x+last.w) >= mw {
			return bloom.Row(bloom.Fill(line), bloom.Fixed(mw, m.more(st, st.MoreRight, 1)))
		}
	}
	return line
}

// titles is the line of the columns' titles, on fill.
func (m *Model[T]) titles(st *Styles) bloom.Child {
	p := &m.laid
	return m.line(st, lipgloss.NewStyle(), nil, func(s *slot, i int) bloom.Child {
		c := s.c
		col := &m.cols[c]
		title, hs := col.title, st.Header
		if c == m.sortCol {
			hs = st.HeaderSorted
			if g := pick(m.desc, st.SortDesc, st.SortAsc); g != "" {
				title += " " + g
			}
		}
		hs = hs.Align(col.align)
		text := bloom.Text(title).Style(hs).Truncate()
		if col.compare != nil {
			text = text.HoverStyle(st.HeaderHover.Align(col.align)).On(on.Click(func() tea.Cmd {
				if m.edit != nil {
					return nil
				}
				return m.cycle(c)
			}))
		}
		pad := min(st.Pad, s.w/2)
		menu := m.rightClick(TargetHeader, "", none, c)
		if pad == 0 {
			return bloom.Box(lipgloss.NewStyle(), text).On(menu)
		}
		// The first column scrolled to says there are more before it, and
		// the last there are more after it, and a click on either scrolls.
		var lead, tail bloom.Child
		if p.left && !s.pinned && (i == 0 || p.cols[i-1].pinned) {
			lead = m.more(st, st.MoreLeft, -1)
		}
		if p.right && i == len(p.cols)-1 && p.width-(s.x+s.w) < ansi.StringWidth(st.MoreRight) {
			tail = m.more(st, st.MoreRight, 1)
		} else {
			tail = m.handle(st, c)
		}
		return bloom.Row(bloom.Fixed(pad, lead), bloom.Fill(text), bloom.Fixed(pad, tail)).On(menu)
	})
}

// more is the mark that columns are scrolled off one side, dir -1 for the
// left and 1 for the right, which a click scrolls toward.
func (m *Model[T]) more(st *Styles, glyph string, dir int) bloom.Child {
	return bloom.Text(glyph).Style(st.MoreStyle).On(on.Click(func() tea.Cmd {
		m.scroll(dir)
		return nil
	}))
}

// resizing is a column's edge being dragged, or under the pointer.
type resizing struct {
	// hover is the column whose edge is under the pointer, while hovered, and col
	// the one being dragged, from width from, while active.
	hover, col, from int
	active, hovered  bool
}

// handle is the right edge of column c's title: dragging it resizes the
// column, and a double click gives it back the width of its values.
func (m *Model[T]) handle(st *Styles, c int) bloom.Child {
	shown := (m.resize.hovered && m.resize.hover == c) || (m.resize.active && m.resize.col == c)
	glyph := ""
	if shown {
		glyph = st.Handle
	}
	return bloom.Text(glyph).Style(st.HandleStyle).On(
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
	)
}

// rule is the line under the header, and over the footer, meeting the
// lines between columns with cross.
func (m *Model[T]) rule(st *Styles, cross string) bloom.Child {
	p := &m.laid
	sw := st.sepWidth()
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := ctx.Width()
		cells := make([]string, max(w, 0))
		for x := range cells {
			cells[x] = st.Rule
		}
		if sw > 0 && cross != "" {
			for i := 1; i < len(p.cols); i++ {
				if x := p.cols[i].x - sw; x >= 0 && x < w {
					cells[x] = cross
				}
			}
		}
		return bloom.Text(strings.Join(cells, "")).Style(st.RuleStyle).NoWrap()
	})
}

// content is the content of a row of the collection: the gutter, with the
// cursor's lead and the selection's check, and the row's cells.
func (m *Model[T]) content(cr collection.Row) bloom.Child {
	e, ok := m.entryOf(cr.Source, cr.Index)
	if !ok {
		return nil
	}
	st := &m.drawn
	if e.row < 0 {
		return m.heading(st, &cr, e)
	}
	row := m.data[e.row]
	fill, ink := cr.Fill, cr.Ink
	striped := !cr.Cursor && !cr.Hovered && cr.At%2 == 1 && style.HasColor(st.Stripe.GetBackground())
	if striped {
		fill = st.Stripe
		ink = st.Rows.Text.Onto(fill)
	}
	node := m.line(st, fill, m.gutter(st, &cr, fill), func(s *slot, _ int) bloom.Child {
		return m.cell(st, &cr, e, row, s, fill, ink)
	})
	node = node.On(m.rightClick(TargetRow, cr.Key, e, -1))
	if striped {
		return bloom.Box(fill, node)
	}
	return node
}

// heading is the heading of group e, shown as r: the gutter, the arrow that
// says whether it's folded, its name and how many rows it has. A click
// folds it, or shows its rows.
func (m *Model[T]) heading(st *Styles, r *collection.Row, e entry) bloom.Child {
	fill := r.Fill
	ts := style.Onto(st.Rows.Heading, fill)
	if r.Cursor && r.Focused {
		ts = r.Ink.Text.Bold(true)
	}
	arrow := pick(r.Expanded, st.Rows.Expanded, st.Rows.Collapsed)
	if arrow != "" {
		arrow += " "
	}
	g, k := e.group, r.Key
	text := bloom.Text(arrow + e.group + " · " + strconv.Itoa(e.size)).Style(ts).Truncate()
	kids := []bloom.Child{bloom.Fixed(m.laid.gutter, m.gutter(st, r, fill)), bloom.Fixed(min(st.Pad, 1), nil), bloom.Fill(text)}
	return bloom.Box(fill, bloom.Row(kids...)).On(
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
	)
}

// gutter is the gutter of row r, on fill: the cursor's lead, and the
// selection's check.
func (m *Model[T]) gutter(st *Styles, r *collection.Row, fill lipgloss.Style) bloom.Child {
	rs := &st.Rows
	parts := make([]bloom.Child, 0, 2)
	if w := ansi.StringWidth(rs.Lead); w > 0 {
		var lead bloom.Child
		if r.Cursor {
			// A fill of reverse video, as with 16 colors, would turn the
			// lead into a block, so it's drawn beside the fill rather than on
			// it.
			under := fill
			if fill.GetReverse() {
				under = lipgloss.NewStyle()
			}
			lead = bloom.Text(rs.Lead).Style(style.Onto(pick(r.Focused, rs.LeadStyle, rs.LeadBlurred), under))
		}
		parts = append(parts, bloom.Fixed(w, lead))
	}
	if cw := st.gutterWidth(m.mode) - ansi.StringWidth(rs.Lead); cw > 0 {
		glyph, cs := rs.Chosen, rs.CheckStyle
		switch {
		case m.mode == SelectMultiple && r.Selected:
			glyph = rs.Check
		case m.mode == SelectMultiple && r.Partial && rs.Partial != "":
			glyph = rs.Partial
		case m.mode == SelectMultiple:
			glyph, cs = rs.Uncheck, rs.UncheckStyle
		case !r.Selected:
			glyph = ""
		}
		if r.Cursor && r.Focused {
			cs = rs.CursorCheckStyle
		}
		parts = append(parts, bloom.Fixed(cw, bloom.Text(glyph).Style(style.Onto(cs, fill))))
	}
	return bloom.Row(parts...)
}

// cell is the cell of row, shown as r and e, in the column s places, on
// fill, its text in ink.
func (m *Model[T]) cell(st *Styles, r *collection.Row, e entry, row T, s *slot, fill lipgloss.Style, ink collection.RowText) bloom.Child {
	c, i := s.c, e.row
	col := &m.cols[c]
	pad := min(st.Pad, s.w/2)
	current := m.cursor == CursorCell && r.Cursor && c == m.col
	if m.edit != nil && m.edit.key == r.Key && m.edit.col == c {
		// The input draws the cell edited, on the row's own fill, a line
		// tall, as rows are: what's wrong with what's typed shows beside it.
		in := m.edit.in
		box := lipgloss.NewStyle().Padding(0, pad).Inherit(fill)
		why := ""
		if err := in.Err(); err != nil && in.ShowsErr() {
			why = err.Error()
		}
		slot := bloom.Fixed(1, bloom.Box(box, in).On(on.ClickOutside(m.commitEdit))).Tooltip(why).TooltipOpen(why != "")
		return bloom.Column(slot)
	}
	if current {
		if r.Focused {
			fill, ink = st.Cell, st.CellText.Onto(st.Cell)
		} else {
			fill, ink = st.CellBlurred, st.Rows.Text.Onto(st.CellBlurred)
		}
	}
	var node bloom.Child
	v := col.value(row)
	if col.render != nil {
		box := lipgloss.NewStyle().Padding(0, pad).Inherit(fill)
		node = bloom.Box(box, col.render(Cell[T]{
			Row: row, Key: r.Key, Column: c, Value: v, Matches: m.cellMatches(i, c, r.Matches),
			Width: max(s.w-2*pad, 0), Cursor: r.Cursor, Current: current, Focused: r.Focused,
			Selected: r.Selected, Hovered: r.Hovered, Ink: ink,
		}))
	} else {
		base := ink.Text
		if col.tone != nil && (!current || !r.Focused) {
			ts := pick(r.Cursor && r.Focused, st.CursorTone, st.Tone)
			if ts != nil {
				base = style.Onto(ts(col.tone(row)), fill)
			}
		}
		text := collection.Highlight(v, m.cellMatches(i, c, r.Matches), base, ink.Match)
		node = bloom.Text(text).Style(base.Padding(0, pad).Align(col.align)).Truncate()
	}
	if m.cursor != CursorCell {
		return node
	}
	k := r.Key
	return bloom.Box(lipgloss.NewStyle(), node).On(
		on.ClickAt(func(e on.Event) tea.Cmd { return m.clickCell(k, c, e) }),
		on.DoubleClick(func() tea.Cmd {
			if !m.cols[c].editable {
				return on.Pass
			}
			m.col = c
			if !m.rows.SetCursor(k) {
				return nil
			}
			return m.Edit()
		}),
		m.rightClick(TargetCell, k, e, c),
	)
}

// clickCell moves a cell cursor to column c of the row with key k, as a
// click on that cell does: along the cursor's row, here, and onto another
// row, by the collection's click, which the event goes on to.
func (m *Model[T]) clickCell(k string, c int, e on.Event) tea.Cmd {
	if e.Msg != nil && e.Msg.Mouse().Mod.Contains(tea.ModShift) {
		return on.Pass // a range of marks, as the collection makes
	}
	was := m.col
	m.col = c
	if r, ok := m.rows.Cursor(); ok && r.Key == k {
		if was == c {
			return on.Pass // as a click on the row: a mark, in a selection
		}
		return m.moved()
	}
	return on.Pass
}

// footed reports whether the table shows its footer.
func (m *Model[T]) footed() bool {
	if m.footer != 0 {
		return m.footer > 0
	}
	for c := range m.cols {
		if m.cols[c].footer != nil {
			return true
		}
	}
	return false
}

// footCache is the footer's values as last worked out, from the rows shown
// then, worked out again only once they change.
type footCache[T any] struct {
	query  string
	rows   []T
	values []string
	done   []bool
}

// footValue is column c's [Column.Footer], of the rows shown, in their
// order, those in folded groups too, without the headings of groups.
func (m *Model[T]) footValue(c int) string {
	fc := &m.foot
	if fc.values == nil || fc.query != m.Query() {
		*fc = footCache[T]{query: m.Query(), values: make([]string, len(m.cols)), done: make([]bool, len(m.cols))}
	}
	if !fc.done[c] {
		if fc.rows == nil {
			fc.rows = m.shownRows()
		}
		fc.values[c], fc.done[c] = m.cols[c].footer(fc.rows), true
	}
	return fc.values[c]
}

// shownRows is the rows the filter shows, or all of them, in the order
// shown, those in folded groups too: the filter shows its matches in them.
func (m *Model[T]) shownRows() []T {
	if m.Query() == "" {
		out := make([]T, 0, len(m.data))
		for _, e := range m.view {
			if e.row >= 0 {
				out = append(out, m.data[e.row])
			}
		}
		return out
	}
	out := make([]T, 0, m.rows.Len())
	for j := range m.rows.Len() {
		r := m.rows.Row(j)
		if e, ok := m.entryOf(r.Source, r.Index); ok && e.row >= 0 {
			out = append(out, m.data[e.row])
		}
	}
	return out
}

// footerLine is the footer: each column's [Column.Footer], from the rows
// shown, and in the first column shown without one, how many there are,
// running on over the columns after it without one.
func (m *Model[T]) footerLine(st *Styles) bloom.Child {
	p := &m.laid
	kids := make([]bloom.Child, 0, len(p.cols)+2)
	if p.gutter > 0 {
		kids = append(kids, bloom.Fixed(p.gutter, nil))
	}
	sw := st.sepWidth()
	counted := false
	for i := 0; i < len(p.cols); i++ {
		s := &p.cols[i]
		col := &m.cols[s.c]
		if i > 0 && sw > 0 {
			kids = append(kids, bloom.Fixed(sw, nil))
		}
		pad := min(st.Pad, s.w/2)
		w, text, align := s.w, "", col.align
		switch {
		case col.footer != nil:
			text = m.footValue(s.c)
		case !counted:
			counted, text, align = true, m.count(), lipgloss.Left
			for i+1 < len(p.cols) && m.cols[p.cols[i+1].c].footer == nil {
				i++
				w = p.cols[i].x + p.cols[i].w - s.x
			}
		}
		under := s.c
		if col.footer == nil {
			under = -1 // the count of rows
		}
		cell := bloom.Text(text).Style(st.Footer.Padding(0, pad).Align(align)).Truncate().
			On(m.rightClick(TargetFooter, "", none, under))
		kids = append(kids, bloom.Fixed(w, cell))
	}
	kids = append(kids, bloom.Space())
	return bloom.Row(kids...)
}

// count says how many rows there are, and how many the filter shows.
func (m *Model[T]) count() string {
	if m.skeletal() {
		return "loading…"
	}
	shown, total := m.Matched()
	noun := " rows"
	if total == 1 {
		noun = " row"
	}
	if m.Query() != "" {
		return strconv.Itoa(shown) + " of " + strconv.Itoa(total) + noun
	}
	return strconv.Itoa(total) + noun
}

// shineWidth is how many cells wide the skeleton's shine is.
const shineWidth = 6

// skeleton is rows of bars, the shape of the columns, that stand in for
// rows while they're read: the same each time, with a band of shine sweeping
// across them, at a slant, with the [Styles] Shimmer set.
func (m *Model[T]) skeleton(st *Styles) bloom.Child {
	shine := -1 << 30 // where the band's left edge is, on the first line
	if st.Shimmer > 0 && st.SkeletonShine != "" && m.shimmer.Animating() {
		span := m.laid.width + 2*shineWidth
		at := float64(m.shimmer.Elapsed()%st.Shimmer) / float64(st.Shimmer)
		shine = int(at*float64(span)) - shineWidth
	}
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		h := ctx.Height()
		lines := make([]bloom.Child, 0, h)
		for y := range h {
			lines = append(lines, bloom.Fixed(1, m.line(st, lipgloss.NewStyle(), nil, func(s *slot, _ int) bloom.Child {
				pad := min(st.Pad, s.w/2)
				inner := max(s.w-2*pad, 0)
				// Bars of a few widths, from half the cell to most of it,
				// the same each time.
				bar := max(inner*(5+(y*37+s.c*17)%5)/10, min(inner, 1))
				// The part of the bar the band is over, from its start.
				from := min(max(shine-y-(s.x+pad), 0), bar)
				to := min(max(shine-y+shineWidth-(s.x+pad), 0), bar)
				if from == to {
					return bloom.Text(strings.Repeat(st.SkeletonBar, bar)).Style(st.Skeleton.Padding(0, pad)).NoWrap()
				}
				return bloom.Row(
					bloom.Fixed(pad+from, bloom.Text(strings.Repeat(st.SkeletonBar, from)).Style(st.Skeleton.PaddingLeft(pad)).NoWrap()),
					bloom.Fixed(to-from, bloom.Text(strings.Repeat(st.SkeletonShine, to-from)).Style(st.SkeletonShineStyle).NoWrap()),
					bloom.Fill(bloom.Text(strings.Repeat(st.SkeletonBar, bar-to)).Style(st.Skeleton).NoWrap()),
				)
			})))
		}
		return bloom.Column(lines...)
	})
}

func pick[V any](cond bool, a, b V) V {
	if cond {
		return a
	}
	return b
}
