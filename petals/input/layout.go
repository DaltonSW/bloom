// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// field returns the box around the text as the input is now, and the style
// of its label.
func (m *Text) field(st *Styles) (box, label lipgloss.Style) {
	invalid, focused := m.ShowsErr(), m.Focused()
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

// Layout implements [bloom.Child]: the field, with its label before it or
// on its top edge, and the error under it once it shows. It doesn't change
// the input; the handlers it makes do, when they run. The text is a
// viewport of one line with a caret, which bloom draws the selection of,
// sets from the mouse, and copies.
func (m *Text) Layout(ctx bloom.Context) bloom.Child {
	st := m.st()
	box, labelStyle := m.field(&st)
	ink := inkOf(box)
	edged := box.GetBorderTopSize() > 0
	km := m.km()

	// What sits either side of the text keeps a space toward it, drawn in
	// the field's ink, so a field whose well is an underline is underlined
	// across. In a field too narrow for them all, those of least use are
	// dropped first, rather than squeezing the text out.
	parts := make([]bloom.Child, 0, 7)
	side := func(t bloom.TextNode, s string, sty lipgloss.Style, priority int) bloom.SlotNode {
		t = t.Style(style.Onto(sty, ink)).NoWrap()
		return bloom.Auto(t).Min(ansi.StringWidth(s)).Collapsible(priority)
	}
	if m.prefix != "" {
		s := m.prefix + " "
		parts = append(parts, side(bloom.Text(s), s, st.Prefix, 4))
	}
	parts = append(parts, bloom.Fill(m.text(&st, ink)).Min(minText))
	if st.AcceptHint && km.Accept.Enabled() && m.Ghost() != "" {
		s := " " + st.Hint.Binding(km.Accept)
		parts = append(parts, side(bloom.Text(s).On(on.Click(func() tea.Cmd { return m.accept(ctx.Frame) })), s, lipgloss.NewStyle(), 1))
	}
	if m.clearable && !m.disabled && !m.ed.Empty() && st.Clear != "" {
		s := " " + st.Clear
		parts = append(parts, side(bloom.Text(s).HoverStyle(style.Onto(st.ClearHover, ink)).
			On(on.Click(func() tea.Cmd { return m.clear(ctx.Frame) })), s, st.ClearStyle, 5))
	}
	if m.suffix != "" {
		s := " " + m.suffix
		parts = append(parts, side(bloom.Text(s), s, st.Suffix, 2))
	}
	if m.counter && !edged {
		s, cs := m.count(&st)
		s = " " + s
		parts = append(parts, side(bloom.Text(s), s, cs, 3))
	}
	if m.ShowsErr() && st.Mark != "" {
		s := " " + st.Mark
		parts = append(parts, side(bloom.Text(s), s, st.MarkStyle, 6))
	}

	field := bloom.Box(box, bloom.Row(parts...)).ID(m.id)
	switch {
	case m.disabled:
	case m.focus != nil:
		// A click on it focuses it, with the model's focus: the Root moves
		// that as the button goes down, and gives it keys while it has it.
		field = field.Keys(m.handlers(ctx.Frame)...).Focusable()
	case m.focused:
		// Without the model's focus, the node can't take it, so it takes
		// keys wherever the focus is: only while the input is focused.
		field = field.Keys(m.handlers(ctx.Frame)...)
	}
	if edged {
		edge := lipgloss.NewStyle().Background(box.GetBorderTopBackground())
		if m.label != "" {
			field = field.Edge(bloom.Top, bloom.Start, bloom.Text(" "+m.label+" ").Style(style.Onto(labelStyle, edge)).Truncate())
		}
		if m.counter {
			s, cs := m.count(&st)
			field = field.Edge(bloom.Top, bloom.End, bloom.Text(" "+s+" ").Style(style.Onto(cs, edge)).NoWrap())
		}
	}

	// At its own height, however much room it's given, with the error
	// under it.
	var out bloom.Child = bloom.Column(bloom.Auto(field))
	if m.ShowsErr() {
		out = bloom.Column(bloom.Auto(field), bloom.Auto(bloom.Text(m.err.Error()).Style(st.Error)))
	}
	if m.label != "" && !edged {
		out = bloom.Row(bloom.Auto(bloom.Text(m.label).Style(labelStyle).NoWrap()), bloom.Fill(out)).Gap(1)
	}
	return out
}

// count is the counter, how many characters the value holds, of its
// limit, and its style.
func (m *Text) count(st *Styles) (string, lipgloss.Style) {
	n, limit := m.ed.Count(), m.ed.MaxLen()
	s, cs := strconv.Itoa(n), st.Counter
	if limit > 0 {
		s += "/" + strconv.Itoa(limit)
		if n >= limit {
			cs = st.CounterFull
		}
	}
	return s, cs
}

// minText is the fewest cells the text is given, before what's beside it
// is dropped to make room.
const minText = 6

// text is the value, in a viewport scrolled sideways to keep the caret in
// sight, with the placeholder while it's empty, or the ghost text after it.
func (m *Text) text(st *Styles, ink lipgloss.Style) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		pos := m.scrolled(ctx.Width())
		vp := bloom.Viewport(m.ed.Buffer()).ID(m.textID()).At(pos).Style(ink).
			OnScroll(func(p bloom.ViewportPos) tea.Cmd { m.pos = p; return nil })
		focused := m.Focused()
		cur := st.Cursor
		if !m.disabled {
			vp = vp.Caret(m.ed.Caret()).OnCaret(func(bloom.Range) tea.Cmd {
				// Without the model's focus, which the Root moves on a
				// click, a click on the text focuses the input itself.
				if m.focus == nil {
					m.focused = true
				}
				return nil
			})
			if focused {
				vp = vp.Cursor(&cur)
			}
		}

		s, sty := m.placeholder, st.Placeholder
		if !m.ed.Empty() {
			s, sty = m.Ghost(), st.Ghost
		}
		x := ansi.StringWidth(m.ed.Line(0)) - pos.X
		w := ctx.Width()
		if s == "" || x < 0 || x >= w {
			return vp
		}
		// A layer covers what's under it, rather than taking the field's
		// background as a node in it does, so it takes the field's own. The
		// caret, at the end of the value, is on its first cell, which it
		// covers, so it draws the cursor.
		node := bloom.Text(ansi.Truncate(s, w-x, "…")).Style(style.Onto(sty, ink)).NoWrap()
		if focused && m.ed.AtEnd() {
			c := cur
			c.X, c.Y = 0, 0
			node = node.Cursor(&c)
		}
		var layer bloom.Child = node
		if m.Ghost() != "" {
			layer = node.On(on.Click(func() tea.Cmd { return m.accept(ctx.Frame) }))
		}
		return bloom.Overlay(vp, bloom.Layer(layer).Anchor(bloom.Start, bloom.Start).Offset(x, 0))
	})
}

// scrolled is where the text is scrolled to, w cells wide: where it was
// left, moved as little as it takes for the caret to be in sight, and no
// further than the end of the text, as after the value is set or the field
// resized.
func (m *Text) scrolled(w int) bloom.ViewportPos {
	pos := m.pos
	line := m.ed.Line(0)
	end := ansi.StringWidth(line) + 1 // and the caret's cell past it
	caret := ansi.StringWidth(line[:min(m.ed.Cursor().Col, len(line))])
	w = max(w, 1)
	switch {
	case end <= w:
		pos.X = 0
	case caret < pos.X:
		pos.X = caret
	case caret >= pos.X+w:
		pos.X = caret - w + 1
	}
	pos.X = min(pos.X, max(end-w, 0))
	return pos
}
