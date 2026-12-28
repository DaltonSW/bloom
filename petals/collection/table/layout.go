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
	m.drawn, m.custom = m.styles.In(ctx), false
	st := &m.drawn
	sst, k := st.shell(), m.keys.Get().shell()

	// The rows are as wide as the table, short of its frame, and of the
	// scrollbar beside them when the frame has no right border for it.
	w := ctx.Width() - st.Frame.GetHorizontalFrameSize()
	if !m.sh.NoScrollbar && m.rows.Len() > 0 && st.Frame.GetBorderRightSize() == 0 {
		w--
	}
	m.settle(st.sizes(m.mode, m.detail != nil), max(w, 0))

	around := shell.Around{Head: m.titles(st), HeadLines: 1}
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
	return m.node(m.sh.Layout(ctx, &sst, &k, m.handlers(ctx.Frame), around), ctx.Frame)
}

// filler is the lines between columns, carried on down in the room under
// the rows.
func (m *Model[T]) filler(st *Styles) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		line := m.line(nil, m.separator(st, lipgloss.NewStyle()), func(int) bloom.Child { return nil })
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

// separator is the line between columns, on fill, or nil without one.
func (m *Model[T]) separator(st *Styles, fill lipgloss.Style) bloom.Child {
	if m.sizes.Gap == 0 {
		return nil
	}
	return bloom.Text(st.Separator).Style(style.Onto(st.SeparatorStyle, fill))
}

// titles is the line of the columns' titles: a click on one sorts by it,
// dragging its right edge resizes it, and the arrows at either end scroll
// the columns sideways.
func (m *Model[T]) titles(st *Styles) bloom.Child {
	p := &m.laid
	line := m.line(nil, m.separator(st, lipgloss.NewStyle()), func(i int) bloom.Child { return m.title(st, i) })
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

// title is the title of the column placed at i, with its edge.
func (m *Model[T]) title(st *Styles, i int) bloom.Child {
	p := &m.laid
	s := &p.cols[i]
	h := m.header(s)
	title, hs := h.Title, st.Header
	if h.Sorted {
		hs = st.HeaderSorted
		if g := pick(h.Desc, st.SortDesc, st.SortAsc); g != "" {
			title += " " + g
		}
	}
	text := bloom.Text(title).Style(hs.Align(h.Align)).Truncate()
	if h.Sortable {
		text = text.HoverStyle(st.HeaderHover.Align(h.Align))
	}
	text = text.On(h.Handlers()...)
	pad := min(st.Pad, s.w/2)
	if pad == 0 {
		return text
	}
	// The first column scrolled to says there are more before it, and the
	// last there are more after it, and a click on either scrolls.
	var lead, tail bloom.Child
	if p.left && !s.pinned && (i == 0 || p.cols[i-1].pinned) {
		lead = m.more(st, st.MoreLeft, -1)
	}
	if p.right && i == len(p.cols)-1 && p.width-(s.x+s.w) < ansi.StringWidth(st.MoreRight) {
		tail = m.more(st, st.MoreRight, 1)
	} else {
		tail = bloom.Text(pick(h.Edge, st.Handle, "")).Style(st.HandleStyle).On(h.EdgeHandlers()...)
	}
	return bloom.Row(bloom.Fixed(pad, lead), bloom.Fill(text), bloom.Fixed(pad, tail)).
		On(m.rightClick(TargetHeader, "", none, s.c))
}

// more is the mark that columns are scrolled off one side, dir -1 for the
// left and 1 for the right, which a click scrolls toward.
func (m *Model[T]) more(st *Styles, glyph string, dir int) bloom.Child {
	return bloom.Text(glyph).Style(st.MoreStyle).On(on.Click(func() tea.Cmd {
		m.ScrollColumns(dir)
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

// on reports whether column c's edge is dragged, or under the pointer.
func (r *resizing) on(c int) bool {
	return (r.hovered && r.hover == c) || (r.active && r.col == c)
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

// drawRow is the table's own look of the row shown as cr and e: the gutter
// and the row's cells.
func (m *Model[T]) drawRow(cr *collection.Row, e entry) bloom.Child {
	st := &m.drawn
	if e.row < 0 {
		return m.heading(st, cr, e)
	}
	fill, ink := cr.Fill, cr.Ink
	striped := !cr.Cursor && !cr.Hovered && cr.At%2 == 1 && style.HasColor(st.Stripe.GetBackground())
	if striped {
		fill = st.Stripe
		ink = st.Rows.Text.Onto(fill)
	}
	node := m.line(m.gutter(st, cr, e, fill), m.separator(st, fill), func(i int) bloom.Child {
		s := &m.laid.cols[i]
		c := m.cellOf(cr, e, s.c, s.w)
		return m.cell(st, &c, s.w, fill, ink)
	})
	if striped {
		return bloom.Box(fill, node)
	}
	return node
}

// heading is the heading of group e, shown as r: the gutter, the arrow that
// says whether it's folded, its name and how many rows it has.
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
	text := bloom.Text(arrow + e.group + " · " + strconv.Itoa(e.size)).Style(ts).Truncate()
	kids := []bloom.Child{bloom.Fixed(m.laid.gutter, m.gutter(st, r, e, fill)), bloom.Fixed(min(st.Pad, 1), nil), bloom.Fill(text)}
	return bloom.Box(fill, bloom.Row(kids...))
}

// gutter is the gutter of the row shown as r and e, on fill: the cursor's
// lead, the selection's check, and the arrow of a row that opens.
func (m *Model[T]) gutter(st *Styles, r *collection.Row, e entry, fill lipgloss.Style) bloom.Child {
	rs := &st.Rows
	parts := make([]bloom.Child, 0, 3)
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
	if aw := m.laid.gutter - st.gutterWidth(m.mode); aw > 0 {
		var arrow bloom.Child
		if m.openable(e) {
			as := pick(r.Cursor && r.Focused, rs.CursorBranchStyle, rs.BranchStyle)
			arrow = bloom.Text(pick(m.open[r.Key], rs.Expanded, rs.Collapsed)).
				Style(style.Onto(as, fill).Align(lipgloss.Right)).
				On(m.openHandlers(r.Key)...)
		}
		parts = append(parts, bloom.Fixed(aw, arrow))
	}
	return bloom.Row(parts...)
}

// cell is cell c, w cells wide with its padding, on fill, its text in ink.
func (m *Model[T]) cell(st *Styles, c *Cell[T], w int, fill lipgloss.Style, ink collection.RowText) bloom.Child {
	pad := min(st.Pad, w/2)
	if in := m.inputOf(c); in != nil {
		// The input draws the cell edited, on the row's own fill, a line
		// tall, as rows are: what's wrong with what's typed shows beside it.
		box := lipgloss.NewStyle().Padding(0, pad).Inherit(fill)
		why := ""
		if err := in.Err(); err != nil && in.ShowsErr() {
			why = err.Error()
		}
		return bloom.Column(bloom.Fixed(1, bloom.Box(box, in).On(m.cellHandlers(c)...)).Tooltip(why).TooltipOpen(why != ""))
	}
	if c.Current {
		if c.Focused {
			fill, ink = st.Cell, st.CellText.Onto(st.Cell)
		} else {
			fill, ink = st.CellBlurred, st.Rows.Text.Onto(st.CellBlurred)
		}
	}
	var node bloom.Child
	col := &m.cols[c.Column]
	if col.render != nil {
		c.Ink = ink
		node = bloom.Box(lipgloss.NewStyle().Padding(0, pad).Inherit(fill), col.render(*c))
	} else {
		base := ink.Text
		if col.tone != nil && (!c.Current || !c.Focused) {
			if ts := pick(c.Cursor && c.Focused, st.CursorTone, st.Tone); ts != nil {
				base = style.Onto(ts(col.tone(c.Row)), fill)
			}
		}
		text := collection.Highlight(c.Value, c.Matches, base, ink.Match)
		node = bloom.Text(text).Style(base.Padding(0, pad).Align(col.align)).Truncate()
	}
	if hs := m.cellHandlers(c); hs != nil {
		return bloom.Box(lipgloss.NewStyle(), node).On(hs...)
	}
	return node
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
			lines = append(lines, bloom.Fixed(1, m.line(nil, m.separator(st, lipgloss.NewStyle()), func(i int) bloom.Child {
				s := &m.laid.cols[i]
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
