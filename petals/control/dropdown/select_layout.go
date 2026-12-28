// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"strings"
	"unicode/utf8"

	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/drawfocus"
	"bloomfx.dev/petals/internal/match"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Measure implements [bloom.Measurer]: as wide as the widest option, or
// the placeholder, with what sits beside it in the field, and the label
// before it, and as tall as the field, and its error under it. Placed in a
// slot of its own size, the field stays put as the value changes.
func (m *Select[T]) Measure(avail bloom.Size) bloom.Size {
	st := m.st()
	box, _, _ := st.State(false, m.ShowsErr(), m.disabled)
	w := max(ansi.StringWidth(m.placeholder), m.wide.label) + box.GetHorizontalFrameSize()
	// What sits beside the value, each a space from it, as Layout draws it.
	beside := func(s string) {
		if n := ansi.StringWidth(s); n > 0 {
			w += 1 + n
		}
	}
	if m.clearable {
		beside(st.Clear)
	}
	if m.ShowsErr() {
		beside(st.Mark)
	}
	beside(strings.TrimSpace(st.Marks.Mark(m.status).Prefix))
	if m.status.Runs() {
		arrow := st.Arrow
		if ansi.StringWidth(st.ArrowOpen) > ansi.StringWidth(arrow) {
			arrow = st.ArrowOpen
		}
		beside(arrow)
	}
	if m.label != "" && box.GetBorderTopSize() == 0 {
		w += ansi.StringWidth(m.label) + 1
	}
	h := 1 + box.GetVerticalFrameSize()
	if m.ShowsErr() {
		h++
	}
	return bloom.Size{W: min(w, avail.W), H: min(h, avail.H)}
}

// Layout implements [bloom.Child]: the field, with its label before it or
// on its top edge, the error under it once it shows, and the menu floating
// from it while it's open. It doesn't change the select; the handlers it
// makes do, when they run.
func (m *Select[T]) Layout(ctx bloom.Context) bloom.Child {
	st := m.styles.In(ctx)
	// The menu draws with the styles of this layout, built once for it.
	m.drawn = st
	m.km()
	open := m.menu.IsOpen()
	focused := open || drawfocus.Visible(ctx, m.Focused(), m.focus)
	box, ink, labelStyle := st.State(focused, m.ShowsErr(), m.disabled)
	edged := box.GetBorderTopSize() > 0

	// What sits beside the value keeps a space toward it, drawn in the
	// field's ink, so a field whose well is an underline is underlined
	// across.
	parts := make([]bloom.Child, 0, 5)
	side := func(t bloom.TextNode, s string, sty lipgloss.Style) bloom.SlotNode {
		return bloom.Auto(t.Style(style.Onto(sty, ink)).NoWrap()).Min(ansi.StringWidth(s))
	}
	parts = append(parts, bloom.Fill(m.value(&st, ink)))
	if m.clearable && m.chosen >= 0 && m.opens() && !open && st.Clear != "" {
		s := " " + st.Clear
		parts = append(parts, side(bloom.Text(s).HoverStyle(style.Onto(st.ClearHover, ink)).
			On(on.Click(m.clear)), s, st.ClearStyle))
	}
	if m.ShowsErr() && st.Mark != "" {
		s := " " + st.Mark
		parts = append(parts, side(bloom.Text(s), s, st.MarkStyle))
	}
	mk := st.Marks.Mark(m.status)
	if mark := strings.TrimSpace(mk.Prefix); mark != "" {
		s := " " + mark
		parts = append(parts, side(bloom.Text(s), s, mk.PrefixStyle))
	}
	if m.status.Runs() {
		arrow := st.Arrow
		if open {
			arrow = st.ArrowOpen
		}
		if arrow != "" {
			s := " " + arrow
			parts = append(parts, side(bloom.Text(s), s, st.ArrowStyle))
		}
	}

	tip := feedback.Tip(m.status, m.why)
	field := bloom.Box(box, bloom.Row(parts...)).ID(m.id).Tooltip(tip).TooltipOpen(tip != "" && m.pinned())
	switch {
	case m.disabled:
	case m.focus != nil:
		// A click focuses it, with the model's focus: the Root moves that
		// as the button goes down, and gives it keys while it has it.
		field = field.On(on.Click(m.toggle)).Keys(m.handlers()...).Focusable()
	case m.focused:
		// Without the model's focus, the node can't take it, so it takes
		// keys wherever the focus is: only while the select is focused.
		field = field.On(on.Click(m.toggle)).Keys(m.handlers()...)
	default:
		field = field.On(on.Click(func() tea.Cmd { m.focused = true; return m.toggle() }))
	}
	if edged && m.label != "" {
		edge := lipgloss.NewStyle().Background(box.GetBorderTopBackground())
		field = field.Edge(bloom.Top, bloom.Start, bloom.Text(" "+m.label+" ").Style(style.Onto(labelStyle, edge)).Truncate())
	}

	// The menu floats from the field, in an overlay of their own, which a
	// click on neither closes the menu from.
	out := m.menu.Attach(field, menuBody[T]{m})
	if m.ShowsErr() {
		out = bloom.Column(bloom.Auto(out), bloom.Auto(bloom.Text(m.Err().Error()).Style(st.Error)))
	} else {
		out = bloom.Column(bloom.Auto(out))
	}
	if m.label != "" && !edged {
		out = bloom.Row(bloom.Auto(bloom.Text(m.label).Style(labelStyle).NoWrap()), bloom.Fill(out)).Gap(1)
	}
	return out
}

// value is the label of the option the field shows, or the placeholder,
// cut with "…" where it doesn't fit.
func (m *Select[T]) value(st *SelectStyles, ink lipgloss.Style) bloom.Child {
	i := m.showing()
	if i < 0 {
		return bloom.Text(m.placeholder).Style(style.Onto(st.Placeholder, ink)).Truncate()
	}
	vs := st.Value
	if !m.disabled && !m.status.Runs() {
		vs = st.Struck
	}
	return bloom.Text(m.opts[i].Label).Style(style.Onto(vs, ink)).Truncate()
}

// menuBody is the open menu: the options and their scrollbar, the hint of
// the one under the cursor, what's typed to find one on the menu's top
// edge, and how to put the value back on its bottom edge, or without one,
// on a line under the hint. It measures to the options it shows, so the
// menu is no bigger than they need, and its float no bigger than the room
// it has.
type menuBody[T comparable] struct{ m *Select[T] }

// Measure implements [bloom.Measurer]: as wide as the widest option, its
// detail, the list's marks, and a scrollbar beside them included, and as
// tall as the options, up to the styles' MenuRows, and the hint's lines.
func (b menuBody[T]) Measure(avail bloom.Size) bloom.Size {
	m := b.m
	st := &m.drawn
	rowW := m.wide.rowWidth(&st.List)
	rows := m.list.Len()
	if st.MenuRows > 0 {
		rows = min(rows, st.MenuRows)
	}
	h := rowsTall(rows, st.List.Rows.Gap) + m.footLines(st)
	w := rowW + st.Menu.GetHorizontalFrameSize()
	h += st.Menu.GetVerticalFrameSize()
	h = min(h, avail.H)
	if m.barBeside(st, h) {
		w++
	}
	return bloom.Size{W: min(w, avail.W), H: h}
}

// Layout implements [bloom.Child].
func (b menuBody[T]) Layout(ctx bloom.Context) bloom.Child {
	m := b.m
	st := &m.drawn
	var options bloom.Child = m.list
	if m.barBeside(st, ctx.Height()) {
		options = bloom.Row(bloom.Fill(m.list), bloom.Fixed(1, m.list.Scrollbar(ctx)))
	}
	parts := []bloom.Child{bloom.Fill(options)}
	restore := m.restore()
	edged := st.Menu.GetBorderBottomSize() > 0
	if n := m.wide.hintLines(&st.MenuStyles); n > 0 {
		parts = append(parts, bloom.Fixed(n, m.hint(st)))
	}
	if m.restoreLine(st) {
		// Without a bottom border, how to put the value back goes on a
		// line of its own, under the hint, which stays as the menu's
		// margin while there's nothing to put back.
		var line bloom.Child
		if restore != "" {
			line = bloom.Row(bloom.Fill(nil), bloom.Auto(bloom.Text(restore+" ").Style(st.Restore).Truncate()))
		}
		parts = append(parts, bloom.Fixed(1, line))
	}
	node := bloom.Box(st.Menu, bloom.Column(parts...))
	edge := lipgloss.NewStyle().Background(st.Menu.GetBorderTopBackground())
	if typed := m.typingNow(); typed != "" && st.Menu.GetBorderTopSize() > 0 {
		node = node.Edge(bloom.Top, bloom.Start, bloom.Text(" "+typed+" ").Style(style.Onto(st.Typed, edge)).Truncate())
	}
	if restore != "" && edged {
		bottom := lipgloss.NewStyle().Background(st.Menu.GetBorderBottomBackground())
		node = node.Edge(bloom.Bottom, bloom.End, bloom.Text(" "+restore+" ").Style(style.Onto(st.Restore, bottom)).NoWrap())
	}
	if !m.noScrollbar && st.Menu.GetBorderRightSize() > 0 {
		node = menuScrollbar(node, ctx, m.list, &st.MenuStyles)
	}
	return node
}

// barBeside reports whether the scrollbar goes in a column beside the
// options, in a menu h rows tall.
func (m *Select[T]) barBeside(st *SelectStyles, h int) bool {
	return !m.noScrollbar && barBeside(&st.MenuStyles, m.list.Len(), h, m.footLines(st))
}

// restore is what says how to put the value back, while the field
// previews another option, or empty.
func (m *Select[T]) restore() string {
	if !m.preview || m.showing() == m.chosen {
		return ""
	}
	if b := m.km().Close; b.Enabled() {
		return b.HelpKey() + " restores"
	}
	return ""
}

// footLines is how many lines the menu has under the options: the hint's,
// and the line that says how to put the value back.
func (m *Select[T]) footLines(st *SelectStyles) int {
	n := m.wide.hintLines(&st.MenuStyles)
	if m.restoreLine(st) {
		n++
	}
	return n
}

// restoreLine reports whether the menu has a line of its own for saying
// how to put the value back: one without a bottom border to say it on,
// that previews.
func (m *Select[T]) restoreLine(st *SelectStyles) bool {
	return m.preview && st.Menu.GetBorderBottomSize() == 0 && m.km().Close.Enabled()
}

// hint is the hint of the option under the cursor.
func (m *Select[T]) hint(st *SelectStyles) bloom.Child {
	i := m.cursor()
	if i < 0 {
		return nil
	}
	return hintLine(m.opts[i].Hint, &st.List, st.Hint, st.HintLines)
}

// row is an option's row in the menu: its label, with the letters typed
// to find the option under the cursor on it, and its detail, or why it
// can't be picked, in a column beside it, lined up across the options.
func (m *Select[T]) row(r list.Row) bloom.Child {
	i := index(r.Item.Key)
	if i < 0 {
		return nil
	}
	o := &m.opts[i]
	// As many of its first letters as the prefix found it by.
	var pos []int
	if prefix := m.typed.Prefix(m.now()); r.Cursor && prefix != "" && match.HasPrefixFold(o.Label, prefix) {
		n := utf8.RuneCountInString(prefix)
		pos = make([]int, 0, n)
		for at := range o.Label {
			if len(pos) == n {
				break
			}
			pos = append(pos, at)
		}
	}
	return optionRow(o, r, pos, &m.wide, m.drawn.List.Rows.Locked)
}
