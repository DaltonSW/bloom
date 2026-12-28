// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"strconv"

	"bloomfx.dev/petals/collection/list"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the field, a text input's, with the menu
// floating from it while it's open. A button going down on the field opens
// the menu. It doesn't change the combo; the handlers it makes do, when
// they run.
func (m *Combo[T]) Layout(ctx bloom.Context) bloom.Child {
	// The menu and the input draw with the styles of this layout, built
	// once for it.
	m.drawn = m.styles.In(ctx)
	m.in.Intercept(m.handlers()...)
	// The menu may have closed since the ghost text was set, such as on a
	// click outside it.
	m.ghost()
	// The button goes down before the Root moves the focus to the field,
	// which the menu gives it back to as it closes.
	field := bloom.Box(lipgloss.NewStyle(), m.in).On(on.Down(func() tea.Cmd {
		if m.in.IsDisabled() {
			return nil
		}
		return tea.Batch(m.Focus(), m.Open())
	}))
	return m.menu.Attach(field, comboBody[T]{m})
}

// comboBody is the open menu: the options matching what's typed, and
// their scrollbar, the hint of the one under the cursor, or what says none
// match. It measures to the rows it shows, so the menu is no bigger than
// they need, and its float no bigger than the room it has.
type comboBody[T comparable] struct{ m *Combo[T] }

// Measure implements [bloom.Measurer]: as wide as the widest row, the
// list's marks, and a scrollbar beside them included, and as tall as the
// rows, up to the styles' MenuRows, and the hint's lines.
func (b comboBody[T]) Measure(avail bloom.Size) bloom.Size {
	m := b.m
	st := &m.drawn
	w, h := m.wide.rowWidth(&st.List), 1
	// What a row has besides its text: its lead, padding, and check.
	marks := (&widths{}).rowWidth(&st.List)
	if n := m.list.Len(); n > 0 {
		rows := n
		if st.MenuRows > 0 {
			rows = min(rows, st.MenuRows)
		}
		h = rowsTall(rows, st.List.Rows.Gap) + m.wide.hintLines(&st.MenuStyles)
		if m.loading {
			w = max(w, marks+ansi.StringWidth(m.spinner.Text())+2)
		}
		if t := m.createText(); t != "" {
			w = max(w, marks+ansi.StringWidth(t))
		}
		if m.loadErr != nil {
			w = max(w, marks+ansi.StringWidth(m.loadErr.Error()))
		}
	} else {
		w = max(w, ansi.StringWidth(m.empty)+2)
	}
	w += st.Menu.GetHorizontalFrameSize()
	h = min(h+st.Menu.GetVerticalFrameSize(), avail.H)
	if m.barBeside(st, h) {
		w++
	}
	return bloom.Size{W: min(w, avail.W), H: h}
}

// Layout implements [bloom.Child].
func (b comboBody[T]) Layout(ctx bloom.Context) bloom.Child {
	m := b.m
	st := &m.drawn
	if m.list.Len() == 0 {
		return bloom.Box(st.Menu, bloom.Text(" "+m.empty).Style(st.Empty).Truncate())
	}
	var options bloom.Child = m.list
	if m.barBeside(st, ctx.Height()) {
		options = bloom.Row(bloom.Fill(m.list), bloom.Fixed(1, m.list.Scrollbar(ctx)))
	}
	parts := []bloom.Child{bloom.Fill(options)}
	if n := m.wide.hintLines(&st.MenuStyles); n > 0 {
		var hint bloom.Child
		if o := m.option(m.cursor()); o != nil {
			hint = hintLine(o.Hint, &st.List, st.Hint, n)
		}
		parts = append(parts, bloom.Fixed(n, hint))
	}
	node := bloom.Box(st.Menu, bloom.Column(parts...))
	if st.Menu.GetBorderRightSize() > 0 {
		node = menuScrollbar(node, ctx, m.list, &st.MenuStyles)
	}
	return node
}

// barBeside reports whether the scrollbar goes in a column beside the
// options, in a menu of st, h rows tall.
func (m *Combo[T]) barBeside(st *ComboStyles, h int) bool {
	return barBeside(&st.MenuStyles, m.list.Len(), h, m.wide.hintLines(&st.MenuStyles))
}

// createText is the text of the row that creates what's typed, or empty
// without one.
func (m *Combo[T]) createText() string {
	if m.creates == "" {
		return ""
	}
	return m.drawn.CreateMark + " Create " + strconv.Quote(m.creates)
}

// row is a row of the menu: an option, its label lit up where it matched
// what's typed, the row that creates an option of what's typed, or the one
// that says more are on their way.
func (m *Combo[T]) row(r list.Row) bloom.Child {
	st := &m.drawn
	switch r.Item.Key {
	case keyLoading:
		return m.spinner
	case keyFailed:
		return bloom.Text(r.Item.Title).Style(style.Onto(st.Failed, r.TextStyle())).Truncate()
	case keyCreate:
		base := r.TextStyle()
		s := style.Onto(st.Create, base).Render(st.CreateMark+" Create ") +
			style.Onto(st.CreateText, base).Render(strconv.Quote(r.Item.Title))
		return bloom.Text(s).Style(base).Truncate()
	}
	o := m.option(r.Item.Key)
	if o == nil {
		return nil
	}
	return optionRow(o, r, m.lit(o.Label), &m.wide, st.List.Rows.Locked)
}
