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
	box, _ := m.look(&st, false)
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
	st := m.st()
	// The menu draws with the styles of this layout, built once for it.
	m.drawn = st
	m.km()
	open := m.menu.IsOpen()
	focused := open || drawfocus.Visible(ctx, m.Focused(), m.focus)
	box, labelStyle := m.look(&st, focused)
	ink := inkOf(box)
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
func (m *Select[T]) value(st *Styles, ink lipgloss.Style) bloom.Child {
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

// look returns the box around the value as the select is now, drawn
// focused or not, and the style of its label.
func (m *Select[T]) look(st *Styles, focused bool) (box, label lipgloss.Style) {
	invalid := m.ShowsErr()
	switch {
	case m.disabled:
		return st.Disabled, st.LabelDisabled
	case invalid && focused:
		return st.InvalidFocused, st.LabelInvalid
	case invalid:
		return st.Invalid, st.LabelInvalid
	case focused:
		return st.Focused, st.LabelFocused
	}
	return st.Field, st.Label
}

// inkOf is the colors and attributes of box, without its frame, for what's
// drawn in it.
func inkOf(box lipgloss.Style) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(box.GetForeground()).Background(box.GetBackground()).
		Bold(box.GetBold()).Italic(box.GetItalic()).Faint(box.GetFaint()).
		Underline(box.GetUnderline()).Reverse(box.GetReverse())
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
	rs := &st.List.Rows
	label, detail := m.columns()
	rowW := label
	if detail > 0 {
		rowW += 2 + detail
	}
	chosen := 0
	if w := ansi.StringWidth(rs.Chosen); w > 0 {
		chosen = w + 1
	}
	rowW += ansi.StringWidth(rs.Lead) + 2*rs.Pad + chosen
	if m.wide.group > 0 {
		rowW = max(rowW, ansi.StringWidth(rs.Lead)+rs.Pad+m.wide.group)
	}
	rows := m.list.Len()
	if st.MenuRows > 0 {
		rows = min(rows, st.MenuRows)
	}
	h := rows + rows*rs.Gap - min(rows, 1)*rs.Gap + m.footLines(st)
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
	if n := m.hintLines(st); n > 0 {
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
		bars := st.List.Rows.Scrollbar
		if _, unset := bars.ThumbStyle.GetForeground().(lipgloss.NoColor); unset {
			bars.ThumbStyle = bars.ThumbStyle.Foreground(st.Menu.GetBorderRightForeground())
		}
		node = node.Edge(bloom.Right, bloom.Stretch, m.list.Scrollbar(ctx).Style(bars))
	}
	return node
}

// barBeside reports whether the scrollbar goes in a column beside the
// options, in a menu h rows tall: one without a right border, whose
// options don't all fit.
func (m *Select[T]) barBeside(st *Styles, h int) bool {
	if m.noScrollbar || st.Menu.GetBorderRightSize() > 0 {
		return false
	}
	rows := h - st.Menu.GetVerticalFrameSize() - m.footLines(st)
	rs := &st.List.Rows
	n := m.list.Len()
	return n+(n-1)*rs.Gap > rows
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

// columns returns how wide the options' labels and details are, the
// widest of each, for lining the details up in a column.
func (m *Select[T]) columns() (label, detail int) {
	detail = m.wide.detail
	if m.wide.why > 0 {
		detail = max(detail, ansi.StringWidth(m.drawn.List.Rows.Locked)+m.wide.why)
	}
	return m.wide.label, detail
}

// footLines is how many lines the menu has under the options: the hint's,
// and the line that says how to put the value back.
func (m *Select[T]) footLines(st *Styles) int {
	n := m.hintLines(st)
	if m.restoreLine(st) {
		n++
	}
	return n
}

// hintLines is how many lines the hint of the option under the cursor
// has: the styles' HintLines, while any option has a hint.
func (m *Select[T]) hintLines(st *Styles) int {
	if st.HintLines > 0 && m.wide.hints {
		return st.HintLines
	}
	return 0
}

// restoreLine reports whether the menu has a line of its own for saying
// how to put the value back: one without a bottom border to say it on,
// that previews.
func (m *Select[T]) restoreLine(st *Styles) bool {
	return m.preview && st.Menu.GetBorderBottomSize() == 0 && m.km().Close.Enabled()
}

// hint is the hint of the option under the cursor, in line with the
// options' labels, wrapped at words to the lines it has, the last cut with
// "…" when it doesn't fit, and then shown whole as its tooltip.
func (m *Select[T]) hint(st *Styles) bloom.Child {
	i := m.cursor()
	if i < 0 || m.opts[i].Hint == "" {
		return nil
	}
	text := m.opts[i].Hint
	rs := &st.List.Rows
	pad := ansi.StringWidth(rs.Lead) + rs.Pad
	n := st.HintLines
	return bloom.Row(bloom.Fixed(pad, nil), bloom.Fill(bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := max(ctx.Width()-rs.Pad, 1)
		lines := strings.Split(ansi.Wrap(text, w, ""), "\n")
		if len(lines) <= n {
			return bloom.Text(strings.Join(lines, "\n")).Style(st.Hint).NoWrap()
		}
		lines[n-1] = ansi.Truncate(strings.Join(lines[n-1:], " "), w, "…")
		return bloom.Text(strings.Join(lines[:n], "\n")).Style(st.Hint).NoWrap().Tooltip(text)
	})))
}

// row is an option's row in the menu: its label, and its detail, or why
// it can't be picked, in a column beside it, lined up across the options.
func (m *Select[T]) row(r list.Row) bloom.Child {
	i := index(r.Item.Key)
	if i < 0 {
		return nil
	}
	o := m.opts[i]
	base := r.TextStyle()
	if o.Disabled {
		base = base.Strikethrough(true)
	}
	detail, ds := o.Detail, r.Ink.Muted
	if o.Disabled {
		ds = r.Ink.Disabled
		if o.Why != "" {
			detail = m.drawn.List.Rows.Locked + o.Why
		}
	}
	// The letters typed to find the option under the cursor show on it:
	// as many of its first letters as the prefix found it by.
	label, prefix := o.Label, ""
	if r.Cursor {
		prefix = m.typed.Prefix(m.now())
	}
	if prefix != "" && match.HasPrefixFold(o.Label, prefix) {
		n := utf8.RuneCountInString(prefix)
		pos := make([]int, 0, n)
		for at := range o.Label {
			if len(pos) == n {
				break
			}
			pos = append(pos, at)
		}
		label = match.Highlight(o.Label, pos, base, r.Ink.Match)
	}
	title := bloom.Text(label).Style(base).Truncate()
	if detail == "" {
		return title
	}
	labelW, detailW := m.columns()
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		// The labels keep their column while there's room for the details
		// beside it, and give way to them as there isn't.
		w := min(labelW, max(ctx.Width()-2-detailW, ctx.Width()/2))
		return bloom.Row(
			bloom.Fixed(w, title),
			bloom.Fill(bloom.Text("  "+detail).Style(ds).Truncate()),
		)
	})
}
