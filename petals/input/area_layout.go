// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"strconv"
	"strings"

	"bloomfx.dev/petals/internal/drawfocus"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Layout implements [bloom.Child]: the field, as tall as its text between
// its least and most rows, or as the room it's given, if that's less, with
// its label and counter on its top edge or around it, its scrollbar on its
// right edge or in its last column, and the error under it once it shows.
// It doesn't change the area; the handlers it makes do, when they run. The
// text is a viewport with a caret, which bloom draws the selection of, sets
// from the mouse, scrolls with the wheel, and copies.
func (m *Area) Layout(ctx bloom.Context) bloom.Child {
	st := m.styles.In(ctx)
	focused := drawfocus.Shown(ctx, m.Focused(), m.focus)
	box, ink, labelStyle := st.State(focused, m.ShowsErr(), m.disabled)
	edged := box.GetBorderTopSize() > 0

	// The least rows give way to the room the area is given, down to a row,
	// so that on a short screen it shrinks, its frame whole, and scrolls,
	// rather than being cut off.
	least := m.minRows
	if room := ctx.Height(); room > 0 {
		chrome := box.GetVerticalFrameSize()
		if m.label != "" && !edged {
			chrome++
		}
		if m.ShowsErr() || m.counter && !edged {
			chrome++
		}
		least = min(least, max(room-chrome, 1))
	}
	text := bloom.Column(bloom.Fill(m.text(&st, ink, focused)).Min(least).Max(m.maxRows))
	bars := st.Scrollbar
	if !style.HasColor(bars.ThumbStyle.GetForeground()) {
		bars.ThumbStyle = bars.ThumbStyle.Foreground(box.GetBorderTopForeground())
	}
	bar := bloom.ScrollbarOf(m.TextID()).Style(bars).HoverStyle(st.ScrollbarHover)
	var inner bloom.Child = text
	if !m.noScrollbars && box.GetBorderRightSize() == 0 {
		// Without a right border, the scrollbar takes the last column, in
		// place of a cell of padding where there is one.
		box = box.PaddingRight(max(box.GetPaddingRight()-1, 0))
		inner = bloom.Row(bloom.Fill(text), bloom.Fixed(1, bar))
	}
	field := m.keyed(bloom.Box(box, inner).ID(m.id), func() []key.Handler {
		return m.handlers(ctx.Frame)
	})
	if !m.noScrollbars && box.GetBorderRightSize() > 0 {
		field = field.Edge(bloom.Right, bloom.Stretch, bar)
	}
	if !m.noScrollbars && m.wrap == bloom.WrapNone {
		field = field.Edge(bloom.Bottom, bloom.Stretch, bloom.ScrollbarOf(m.TextID()).Horizontal().
			Style(bars).HoverStyle(st.ScrollbarHover))
	}

	// The counter, and the mark of an error, at the end of the top edge, or
	// under the field.
	type end struct {
		s   string
		sty lipgloss.Style
	}
	ends := make([]end, 0, 2)
	if m.counter {
		s, cs := m.count(&st)
		ends = append(ends, end{s, cs})
	}
	if m.ShowsErr() && st.Mark != "" {
		ends = append(ends, end{st.Mark, st.MarkStyle})
	}
	if edged {
		edge := lipgloss.NewStyle().Background(box.GetBorderTopBackground())
		if m.label != "" {
			field = field.Edge(bloom.Top, bloom.Start, bloom.Text(" "+m.label+" ").Style(style.Onto(labelStyle, edge)).Truncate())
		}
		for i := range ends {
			e := &ends[i]
			field = field.Edge(bloom.Top, bloom.End, bloom.Text(" "+e.s+" ").Style(style.Onto(e.sty, edge)).NoWrap())
		}
		ends = ends[:0]
	}

	// As tall as its text, however much room it's given, or with no most
	// rows, as tall as the room.
	slot := bloom.Auto(field)
	if m.maxRows == 0 {
		slot = bloom.Fill(field)
	}
	parts := make([]bloom.Child, 0, 3)
	if m.label != "" && !edged {
		parts = append(parts, bloom.Text(m.label).Style(labelStyle).Truncate())
	}
	parts = append(parts, slot)
	if m.ShowsErr() || len(ends) > 0 {
		var under bloom.Child = bloom.Space()
		if m.ShowsErr() {
			under = bloom.Fill(bloom.Text(m.err.Error()).Style(st.Error))
		}
		row := []bloom.Child{under}
		for i := range ends {
			row = append(row, bloom.Auto(bloom.Text(ends[i].s).Style(ends[i].sty).NoWrap()))
		}
		parts = append(parts, bloom.Row(row...).Gap(1))
	}
	return bloom.Column(parts...)
}

// text is the value, in a viewport with its gutters, scrolled to where it
// was left, with the placeholder while it's empty.
func (m *Area) text(st *Styles, ink lipgloss.Style, focused bool) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		vp := bloom.Viewport(m.ed.Buffer()).ID(m.TextID()).At(m.pos).Wrap(m.wrap).Style(ink).WheelStep(m.wheel).
			OnScroll(func(p bloom.ViewportPos) tea.Cmd { m.pos = p; return nil })
		gutter := 0
		if m.numbers {
			w := len(strconv.Itoa(m.ed.Len())) + 1
			vp = vp.Gutter(w, m.lineNumber(st, ink, w, focused))
			gutter += w
		}
		if m.prompt != nil {
			prompt, fn := style.Onto(st.Prompt, ink), m.prompt
			vp = vp.Gutter(m.promptWidth, func(row bloom.GutterRow) string {
				s := fn(row)
				if s == "" {
					return ""
				}
				return prompt.Render(s)
			})
			gutter += m.promptWidth
		}
		cur := st.Cursor
		if !m.disabled {
			vp = vp.Caret(m.ed.Caret()).OnCaret(func(sel bloom.Range) tea.Cmd {
				// The mouse moved the caret: up and down keep to its new
				// column. Without the model's focus, which the Root moves
				// on a click, a click on the text focuses the area itself.
				m.ed.SetRange(sel)
				if m.focus == nil {
					m.focused = true
				}
				return nil
			})
			if focused {
				vp = vp.Cursor(&cur)
			}
		}

		w := ctx.Width() - gutter
		if m.placeholder == "" || !m.ed.Empty() || w <= 0 {
			return vp
		}
		// A layer covers what's under it, rather than taking the field's
		// background as a node in it does, so it takes the field's own. The
		// caret, at the start, is on its first cell, which it covers, so it
		// draws the cursor.
		node := bloom.Text(m.placeholder).Style(style.Onto(st.Placeholder, ink))
		if focused {
			c := cur
			c.X, c.Y = 0, 0
			node = node.Cursor(&c)
		}
		return bloom.Overlay(vp, bloom.Layer(node).Anchor(bloom.Start, bloom.Start).Offset(gutter, 0).
			Max(w, max(ctx.Height(), 1)))
	})
}

// lineNumber returns the gutter of the line numbers, w cells wide, the
// caret's standing out while focused.
func (m *Area) lineNumber(st *Styles, ink lipgloss.Style, w int, focused bool) func(bloom.GutterRow) string {
	number, current := style.Onto(st.LineNumber, ink), style.Onto(st.LineNumberCurrent, ink)
	caret := -1
	if focused {
		caret = m.ed.Cursor().Line
	}
	return func(row bloom.GutterRow) string {
		if row.Line < 0 || row.Continued {
			return ""
		}
		n := strconv.Itoa(row.Line + 1)
		s := strings.Repeat(" ", max(w-1-len(n), 0)) + n + " "
		if row.Line == caret {
			return current.Render(s)
		}
		return number.Render(s)
	}
}
