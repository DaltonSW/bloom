// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"cmp"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// columns are the widths of the parts of a row before its content, worked
// out once a layout.
type columns struct {
	lead, check, indent, branch int
}

func (m *Model) columns(st *Styles) columns {
	var c columns
	c.lead = lipgloss.Width(st.Lead)
	switch m.mode {
	case SelectMultiple:
		if w := max(lipgloss.Width(st.Check), lipgloss.Width(st.Uncheck)); w > 0 {
			c.check = w + 1
		}
	case SelectSingle:
		if w := lipgloss.Width(st.Chosen); w > 0 {
			c.check = w + 1
		}
	case SelectNone:
	}
	if !m.flat {
		c.indent = lipgloss.Width(st.Indent)
		c.branch = max(lipgloss.Width(st.Expanded), lipgloss.Width(st.Collapsed)) + 1
	}
	return c
}

// Layout implements [bloom.Child]: the rows in sight, scrolled to keep the
// cursor in sight, and the scrollbar beside them. It doesn't change the
// collection; the handlers it makes do, when they run.
func (m *Model) Layout(ctx bloom.Context) bloom.Child {
	st := m.st()
	var body bloom.Child
	if n := m.count(); n == 0 {
		body = bloom.Text(strings.Repeat(" ", st.Pad+lipgloss.Width(st.Lead)) + m.empty).Style(st.Note).Truncate()
	} else {
		cols := m.columns(&st)
		step := cmp.Or(m.wheelStep, ctx.WheelStep())
		focused := m.focusedIn(ctx)
		list := bloom.List(n, func(j int) bloom.Child { return m.rowNode(ctx, &st, cols, j, focused) }).
			ID(m.listID).Offset(m.offsetIn(ctx.Frame())).Gap(st.Gap).
			On(on.Scroll(func(_, dy int) tea.Cmd {
				m.sync(ctx.Frame())
				return m.wheel(dy, step)
			}))
		if m.drag {
			list = list.On(on.Drag(func(e on.Event) tea.Cmd { return m.dragged(ctx, e) }))
		}
		if !m.loose && m.cur >= 0 {
			list = list.Keep(m.cur)
		}
		body = list
		if !m.noScrollbar {
			body = bloom.Row(bloom.Fill(list), bloom.Fixed(1, m.scrollbar(ctx, &st)))
		}
	}
	node := bloom.Box(lipgloss.NewStyle(), body).ID(m.id).Keys(m.handlers(ctx.Frame)...)
	// A click on it focuses it, with the model's focus: the Root moves that
	// as the button goes down.
	if m.focus != nil {
		node = node.Focusable()
	}
	return node
}

// Scrollbar returns the collection's scrollbar, for placing somewhere other
// than beside the rows, such as on the edge of a box around it, with
// [Model.HideScrollbar]; ctx is the context of the layout it's placed in.
// Dragging it takes the cursor along to the edge it scrolls toward, or for
// a [Model.Free] collection, leaves the cursor where it is.
func (m *Model) Scrollbar(ctx bloom.Context) bloom.ScrollbarNode {
	st := m.st()
	return m.scrollbar(ctx, &st)
}

func (m *Model) scrollbar(ctx bloom.Context, st *Styles) bloom.ScrollbarNode {
	return bloom.ScrollbarOf(m.listID).Style(st.Scrollbar).HoverStyle(st.ScrollbarHover).
		OnScroll(func(top int) tea.Cmd {
			m.sync(ctx.Frame())
			return m.scrollTo(top)
		})
}

// offsetIn is the first row to scroll from, with f the frame on screen.
func (m *Model) offsetIn(f *bloom.Frame) int {
	if m.loose || m.pinned {
		return m.off
	}
	if f != nil {
		if v, ok := f.List(m.listID); ok {
			return v.First
		}
	}
	return m.offset()
}

// focusedIn reports whether the collection is drawn focused, laid out in
// ctx: as it has the model's focus, or without it, as Focus and Blur set it,
// and the focus reaches it, as it does keys (see [bloom.Context.Focus]).
func (m *Model) focusedIn(ctx bloom.Context) bool {
	focused := m.Focused()
	if in, ok := ctx.Focus(); ok && m.focus == nil {
		focused = focused && in
	}
	return focused
}

// rowNode lays out row j, drawn focused when focused is set.
func (m *Model) rowNode(ctx bloom.Context, st *Styles, cols columns, j int, focused bool) bloom.Child {
	if j >= m.count() {
		return nil
	}
	r := m.rowAt(j)
	it := r.src.Item(r.i)
	if r.has(rowInert) {
		return m.inert(st, &it)
	}
	row := m.describe(j, &r, it)
	row.Focused = focused

	fill, ink := st.Item, st.Text
	switch {
	case row.Cursor && row.Focused:
		fill, ink = pick(row.Hovered, st.CursorHover, st.Cursor), st.CursorText
	case row.Cursor:
		fill = pick(row.Hovered, st.CursorBlurredHover, st.CursorBlurred)
	case row.Hovered && !it.Disabled:
		fill = st.Hover
	}
	row.Ink = ink.onto(fill)

	cells := make([]bloom.Child, 0, 7)
	if cols.lead > 0 {
		var lead bloom.Child
		if row.Cursor {
			// A fill of reverse video, as with 16 colors, would turn the
			// lead into a block, so it's drawn beside the fill rather than on
			// it.
			under := fill
			if fill.GetReverse() {
				under = lipgloss.NewStyle()
			}
			lead = leadOf(st.Lead, st.LeadTail, style.Onto(pick(row.Focused, st.LeadStyle, st.LeadBlurred), under))
		}
		cells = append(cells, bloom.Fixed(cols.lead, lead))
	}
	if st.Pad > 0 {
		cells = append(cells, bloom.Fixed(st.Pad, nil))
	}
	if cols.check > 0 {
		cells = append(cells, bloom.Fixed(cols.check, m.check(ctx, st, &row, fill, j)))
	}
	if cols.branch > 0 {
		if row.Depth > 0 {
			cells = append(cells, bloom.Fixed(cols.indent*row.Depth, nil))
		}
		cells = append(cells, bloom.Fixed(cols.branch, m.arrow(ctx, st, &row, fill, j)))
	}
	var content bloom.Child
	if m.render != nil {
		content = m.render(row)
	} else {
		content = m.content(st, &row)
	}
	cells = append(cells, bloom.Fill(content))
	if st.Pad > 0 {
		cells = append(cells, bloom.Fixed(st.Pad, nil))
	}

	k, at := row.Key, j
	handlers := []on.Handler{
		on.ClickAt(func(e on.Event) tea.Cmd { return m.click(ctx, j, k, e) }),
		// By row, as bloom follows a list's rows: when another item comes to
		// the row under the pointer, it's the one hovered.
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				m.hover = at
				if m.held.phase != dragIdle {
					return m.dragOnto(ctx, j, k)
				}
			case m.hover == at:
				m.hover = -1
			}
			return nil
		}),
	}
	if m.drag {
		// Before the drag starts, which is the list's.
		handlers = append(handlers, on.Down(func() tea.Cmd {
			m.held.key, m.held.at = k, at
			return nil
		}))
	}
	if m.doubleClick || m.mode == SelectMultiple {
		handlers = append(handlers, on.DoubleClick(func() tea.Cmd {
			to := m.resolve(j, k)
			if to < 0 {
				return nil
			}
			m.place(to, 1)
			return m.Activate()
		}))
	}
	return bloom.Box(fill, bloom.Row(cells...)).On(handlers...)
}

// leadOf is the cursor's lead, in ls: glyph on the row's first line, and
// tail down the rest of a row of more, as the left border of a box with
// nothing in it, which asks for no height of its own.
func leadOf(glyph, tail string, ls lipgloss.Style) bloom.Child {
	first := bloom.Fixed(1, bloom.Text(glyph).Style(ls))
	if tail == "" {
		return bloom.Column(first)
	}
	b := lipgloss.NewStyle().Border(lipgloss.Border{Left: tail}, false, false, false, true).
		BorderForeground(ls.GetForeground()).BorderBackground(ls.GetBackground())
	return bloom.Column(first, bloom.Fill(bloom.Box(b, nil)))
}

// inert lays out a row that isn't an item: a heading, or a separator.
func (m *Model) inert(st *Styles, it *Item) bloom.Child {
	if it.Text != "" {
		pad := strings.Repeat(" ", st.Pad+lipgloss.Width(st.Lead))
		return bloom.Text(pad + it.Text).Style(st.Heading).Truncate()
	}
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := lipgloss.Width(st.SeparatorChar)
		if w == 0 {
			return nil
		}
		return bloom.Text(strings.Repeat(st.SeparatorChar, max(ctx.Width()/w, 0))).Style(st.Separator)
	})
}

// check is the selection's check on row j, which toggles it when clicked.
func (m *Model) check(ctx bloom.Context, st *Styles, r *Row, fill lipgloss.Style, j int) bloom.Child {
	glyph := st.Chosen
	switch {
	case m.mode == SelectMultiple && r.Selected:
		glyph = st.Check
	case m.mode == SelectMultiple:
		glyph = st.Uncheck
	case !r.Selected:
		return nil
	}
	cs := st.CheckStyle
	switch {
	case r.Item.Disabled:
		cs = st.Text.Disabled
	case r.Cursor && r.Focused:
		cs = st.CursorCheckStyle
	case m.mode == SelectMultiple && !r.Selected:
		cs = st.UncheckStyle
	}
	cs = style.Onto(cs, fill)
	k := r.Key
	return bloom.Text(glyph).Style(cs).On(on.Click(func() tea.Cmd {
		cmd, ok := m.target(ctx, j, k, nil)
		if !ok {
			return cmd
		}
		return tea.Batch(cmd, m.Toggle())
	}))
}

// arrow is the arrow of a branch on row j, which expands or collapses it
// when clicked, or the space for it on a leaf.
func (m *Model) arrow(ctx bloom.Context, st *Styles, r *Row, fill lipgloss.Style, j int) bloom.Child {
	if !r.Branch {
		return nil
	}
	glyph := pick(r.Expanded, st.Expanded, st.Collapsed)
	bs := pick(r.Cursor && r.Focused, st.CursorBranchStyle, st.BranchStyle)
	k := r.Key
	return bloom.Text(glyph).Style(style.Onto(bs, fill)).On(on.Click(func() tea.Cmd {
		cmd, ok := m.target(ctx, j, k, nil)
		if !ok {
			return cmd
		}
		return tea.Batch(cmd, m.toggleExpand(m.cur))
	}))
}

// content is a row's content without [Model.Render]: the item's text, its
// matches highlighted, and why it's disabled.
func (m *Model) content(st *Styles, r *Row) bloom.Child {
	base := r.TextStyle()
	if r.Ancestor && !r.Item.Disabled && !r.Item.Danger {
		base = r.Ink.Muted
	}
	text := bloom.Text(Highlight(r.Item.Text, r.Matches, base, r.Ink.Match)).Style(base).Truncate()
	if !r.Item.Disabled || r.Item.Reason == "" {
		return text
	}
	reason := bloom.Text("  " + st.Locked + r.Item.Reason).Style(r.Ink.Muted).Truncate()
	return bloom.Row(bloom.Auto(text), bloom.Auto(reason), bloom.Space())
}

// resolve is the row of the item with key k, which was on row j when the
// rows were laid out, or -1 when it's gone or the cursor passes over it, so
// a click acts on the item clicked or on none.
func (m *Model) resolve(j int, k string) int {
	if j < 0 || j >= m.count() || m.keyAt(j) != k {
		j = m.find(k)
	}
	if j < 0 || m.skip(j) {
		return -1
	}
	return j
}

// click handles a click on row j, of the item with key k: it moves the
// cursor there, and activates the item, or in a
// selection, selects it; with shift, in a multiple selection, it marks
// every row from where marking started.
func (m *Model) click(ctx bloom.Context, j int, k string, e on.Event) tea.Cmd {
	if m.mode == SelectMultiple && e.Msg != nil && e.Msg.Mouse().Mod.Contains(tea.ModShift) {
		cmd, _ := m.target(ctx, j, k, func(at int) tea.Cmd {
			return m.extend(func() tea.Cmd { return m.MoveTo(at, 1) })
		})
		return cmd
	}
	cmd, ok := m.target(ctx, j, k, nil)
	switch {
	case !ok:
		return cmd
	case m.mode == SelectMultiple, m.doubleClick && m.mode == SelectSingle:
		return tea.Batch(cmd, m.Toggle())
	case m.doubleClick:
		return cmd
	}
	return tea.Batch(cmd, m.Activate())
}

// target moves the cursor, with move, or onto the row, to the item with
// key k, which was on row j when the rows were laid out. It reports whether
// the cursor is on that item after, since the hook moving runs can change
// the rows, so a click acts only on the item clicked.
func (m *Model) target(ctx bloom.Context, j int, k string, move func(at int) tea.Cmd) (tea.Cmd, bool) {
	m.sync(ctx.Frame())
	at := m.resolve(j, k)
	if at < 0 {
		return nil, false
	}
	if move == nil {
		move = func(at int) tea.Cmd { return m.MoveTo(at, 1) }
	}
	cmd := move(at)
	return cmd, m.cur >= 0 && m.cur < m.count() && m.keyAt(m.cur) == k
}

func pick[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
