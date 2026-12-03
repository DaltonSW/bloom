// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"strconv"

	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/internal/drawfocus"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the filter's line while it shows, the
// rows in sight, or what to do when there are none, the title and the count
// of what's selected, and the scrollbar, in the tree's frame.
func (m *Model) Layout(ctx bloom.Context) bloom.Child {
	st := m.st()
	// The rows draw with the styles of this layout, built once for it. The
	// rows and the filter look focused while the focus reaches them, inside
	// the tree's node, as it does their keys.
	m.drawn = st
	// The rows' keys follow the user's keymap as it changes.
	if m.rowKeys.Sync() {
		m.applyKeys()
	}
	focused := drawfocus.Shown(ctx, m.Focused(), m.focus)

	frame := st.Frame
	if focused {
		frame = st.FrameFocused
	}
	edged := frame.GetBorderTop()
	title, count := m.title, m.count()

	parts := make([]bloom.Child, 0, 3)
	if !edged && (title != "" || m.mode == SelectMultiple) {
		parts = append(parts, bloom.Fixed(1, bloom.Row(
			bloom.Fill(bloom.Text(title).Style(st.Title).Truncate()),
			bloom.Auto(bloom.Text(count).Style(st.Count)),
		).Gap(1)))
	}
	if m.filterable && (m.filtering || m.Query() != "") {
		// A press on the filter's line opens it for typing.
		line := bloom.Auto(m.filter).On(on.Down(func() tea.Cmd { m.OpenFilter(); return nil }))
		parts = append(parts, bloom.Fixed(1, line))
	}
	// The scrollbar goes on the frame's right border, or without one, in a
	// column beside the rows.
	bar := !m.noScrollbar && m.rows.Len() > 0
	edgeBar := bar && frame.GetBorderRightSize() > 0
	var body bloom.Child = m.rows
	switch {
	case m.rows.Len() == 0:
		body = m.emptyView(&st)
	case bar && !edgeBar:
		body = bloom.Row(bloom.Fill(m.rows), bloom.Fixed(1, m.scrollbar(ctx, st.Rows.Scrollbar, nil)))
	}
	parts = append(parts, bloom.Fill(body))

	node := bloom.Box(frame, bloom.Column(parts...)).ID(m.id).Keys(m.handlers()...)
	if edged {
		edge := lipgloss.NewStyle().Background(frame.GetBorderTopBackground())
		if title != "" {
			node = node.Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(style.Onto(st.Title, edge)).Truncate())
		}
		if count != "" {
			node = node.Edge(bloom.Top, bloom.End, bloom.Text(" "+count+" ").Style(style.Onto(st.Count, edge)).NoWrap())
		}
	}
	if edgeBar {
		node = node.Edge(bloom.Right, bloom.Stretch, m.scrollbar(ctx, st.Rows.Scrollbar, &frame))
	}
	// A click on it focuses it, with the model's focus: the Root moves that
	// as the button goes down.
	if m.focus != nil {
		node = node.Focusable()
	}
	return node
}

// Scrollbar returns the tree's scrollbar, for placing somewhere other than
// where the tree puts it, with [Model.HideScrollbar], such as on the edge of
// a box of the program's around it; ctx is the context of the layout it's
// placed in. Dragging it takes the cursor along, unless [Model.Free].
func (m *Model) Scrollbar(ctx bloom.Context) bloom.ScrollbarNode {
	return m.scrollbar(ctx, m.st().Rows.Scrollbar, nil)
}

// scrollbar is the rows' scrollbar in bars, laid out in ctx; on frame's right
// border, when it's given, a thumb with no color of its own takes the
// border's, so it reads as part of it.
func (m *Model) scrollbar(ctx bloom.Context, bars bloom.ScrollbarStyle, frame *lipgloss.Style) bloom.ScrollbarNode {
	if _, unset := bars.ThumbStyle.GetForeground().(lipgloss.NoColor); unset && frame != nil {
		bars.ThumbStyle = bars.ThumbStyle.Foreground(frame.GetBorderRightForeground())
	}
	return m.rows.Scrollbar(ctx).Style(bars)
}

// count is how many items are selected, in a multiple selection with any.
func (m *Model) count() string {
	n := m.rows.SelectedLen()
	if m.mode != SelectMultiple || n == 0 {
		return ""
	}
	return strconv.Itoa(n) + " selected"
}

// emptyView says there are no rows, and what to do about it: clear the
// filter, when it matched nothing.
func (m *Model) emptyView(st *Styles) bloom.Child {
	text, hint := bloom.Text(m.empty).Style(st.Empty), m.emptyHint
	if q := m.Query(); q != "" {
		text = bloom.Text(st.Empty.Render(m.noMatch+" ") + st.Query.Render(q))
		hint = ""
		if b := m.keys.Get().Clear; b.Enabled() {
			hint = b.HelpKey() + " clears the filter"
		}
	}
	pad := st.Rows.Pad + lipgloss.Width(st.Rows.Lead)
	lines := []bloom.Child{bloom.Fixed(1, text.Truncate())}
	if hint != "" {
		lines = append(lines, bloom.Auto(bloom.Text(hint).Style(st.Hint)))
	}
	return bloom.Row(bloom.Fixed(pad, nil), bloom.Fill(bloom.Column(lines...)))
}

// Row is a row of a tree as it's drawn, for [Model.Render]: its item, and
// the collection's row, with where it is (Depth, and for guides,
// [collection.Row.Continues]), whether it's a branch and expanded, what's
// happening to it, where the filter matched its text (Matches, for
// [collection.Highlight]), and the styles its text is drawn in (Ink).
type Row struct {
	collection.Row

	// Item is the row's item, as the tree's source has it.
	Item Item
	// Loading is set while a branch's children are read, and Failed is why
	// they couldn't be.
	Loading bool
	Failed  string
}

// content is the content of a row of the collection: the program's, or
// the tree's own.
func (m *Model) content(cr collection.Row) bloom.Child {
	r := Row{Row: cr, Item: item(cr.Source, cr.Index), Loading: m.Loading(cr.Key), Failed: m.Failed(cr.Key)}
	if m.render != nil {
		return m.render(r)
	}
	return m.Content(r)
}

// Content is the content the tree draws in row r without [Model.Render]:
// the item's icon, its text, the letters the filter matched highlighted,
// its detail, or why it's disabled, why its children couldn't be read, or
// that they're loading, how many are marked inside it, and its hint at the
// right edge. A row of the program's own can draw it with more around it.
func (m *Model) Content(r Row) bloom.Child {
	it := r.Item
	st := &m.drawn
	base := r.TextStyle()
	switch {
	case r.Failed != "" && !it.Disabled:
		base = style.Onto(st.Failed, fillOf(r.Row))
	case r.Ancestor && !it.Disabled && !it.Danger:
		base = r.Ink.Muted
	}
	if r.Branch && st.BoldBranches {
		base = base.Bold(true)
	}

	line := make([]bloom.Child, 0, 6)
	if it.Icon != "" {
		is := st.Icon
		if r.Cursor && r.Focused {
			is = st.CursorIcon
		}
		ic := lipgloss.NewStyle()
		switch {
		case reversed(r.Row):
			// In reverse video, a glyph's color would fill its cell.
			ic = r.Ink.Text.Bold(true)
		case is != nil:
			ic = is(it.Tone)
		}
		g := it.Icon + " "
		line = append(line, bloom.Fixed(ansi.StringWidth(g), bloom.Text(g).Style(style.Onto(ic, fillOf(r.Row))).NoWrap()))
	}
	// The text keeps some of its room as the rest gives way.
	text := bloom.Text(collection.Highlight(it.Text, r.Matches, base, r.Ink.Match)).Style(base).Truncate()
	line = append(line, bloom.Auto(text).Min(min(ansi.StringWidth(it.Text), 12)))

	detail, ds := it.Detail, r.Ink.Muted
	switch {
	case it.Disabled:
		ds = r.Ink.Disabled
		if it.Reason != "" {
			detail = st.Rows.Locked + it.Reason
		}
	case r.Loading:
		detail = "loading…"
	case r.Failed != "":
		detail = r.Failed
		if b := m.keys.Get().Retry; b.Enabled() && r.Cursor {
			detail += "  " + b.HelpKey() + " retry"
		}
	}
	if detail != "" {
		line = append(line, bloom.Auto(bloom.Text("  "+detail).Style(ds).Truncate()))
	}
	if r.Inside > 0 && r.Branch && !r.Expanded {
		mk := "  " + strconv.Itoa(r.Inside) + " marked"
		line = append(line, bloom.Fixed(ansi.StringWidth(mk), bloom.Text(mk).Style(style.Onto(st.Marked, fillOf(r.Row))).NoWrap()))
	}
	line = append(line, bloom.Space())
	if it.Hint != "" {
		h := "  " + it.Hint
		line = append(line, bloom.Fixed(ansi.StringWidth(h), bloom.Text(h).Style(r.Ink.Muted).NoWrap()))
	}
	return bloom.Row(line...)
}

// reversed reports whether row r is drawn in reverse video, as the cursor's
// row is with 16 colors, where a glyph's own color fills its cell: its
// glyphs are drawn in its text, by weight.
func reversed(r collection.Row) bool { return r.Cursor && r.Ink.Text.GetReverse() }
