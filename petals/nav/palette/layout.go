// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layer returns the palette's layer, for an app that places it itself,
// where [Model.Attach] doesn't fit, while it's open, with its key to open
// from [Model.Handlers]. It's modal, so keys and clicks stop at it, but for
// [key.Binding.Priority] bindings, and a click outside it closes it.
//
//	var layers []bloom.LayerNode
//	if m.palette.IsOpen() {
//		layers = append(layers, m.palette.Layer())
//	}
//	return bloom.Overlay(page, layers...).Keys(m.palette.Handlers()...)
func (m *Model) Layer() bloom.LayerNode {
	// The rows and the query draw with the styles of this layout, built
	// once for it.
	m.drawn = m.st()
	st := &m.drawn
	km := m.km()
	l := bloom.Layer(body{m}).ID(m.id).Modal().
		On(on.ClickOutside(m.clickOutside)).
		Keys(key.Do(km.Close, m.Back))
	var from fx.Direction
	switch st.Shape {
	case Dialog:
		l = l.Anchor(bloom.Center, bloom.Start).Offset(0, st.Top)
	case Sheet:
		l, from = l.Anchor(bloom.Center, bloom.Start), fx.Top
	case Inline:
		l, from = l.Anchor(bloom.Center, bloom.End), fx.Bottom
	}
	if len(st.Backdrop) > 0 {
		l = l.Backdrop(st.Backdrop...)
	}
	effect := func(tr style.Transition) fx.Effect {
		if tr.Move && from != 0 {
			return fx.Slide{From: from}
		}
		return fx.Fade{}
	}
	if st.Open.Enabled() {
		l = l.Enter(st.Open.Options(), effect(st.Open))
	}
	if st.Close.Enabled() {
		l = l.Exit(st.Close.Options(), effect(st.Close))
	}
	return l
}

// body is the palette in its box: the query, the commands, or what says
// none match, and what's around them. It measures to the rows it shows, so
// the palette is no taller than they need.
type body struct{ m *Model }

// Measure implements [bloom.Measurer]: as wide as the styles' Width, for a
// dialog, or the screen, and as tall as the rows, up to the styles' Rows,
// and what's around them.
func (b body) Measure(avail bloom.Size) bloom.Size {
	m := b.m
	st := &m.drawn
	w, tall := avail.W, avail.H
	around := 2 // the query, and the line beside it
	if st.Shape == Dialog {
		// A cell from either edge of the screen, at least.
		w = max(w-2, 1)
		if st.Width > 0 {
			w = min(w, st.Width)
		}
		// All of it on the screen, below where it starts.
		tall = max(tall-st.Top, 1)
		around = dialogAround
		if m.tabbed() {
			around += 2
		}
	}
	h := around + m.rows() + st.Box.GetVerticalFrameSize()
	return bloom.Size{W: w, H: min(h, tall)}
}

// rows is how many lines the commands take, up to the styles' Rows, or
// what says there are none.
func (m *Model) rows() int {
	st := &m.drawn
	rows := max(m.list.Len(), 1)
	if st.Rows > 0 {
		rows = min(rows, st.Rows)
	}
	return rows + st.List.Rows.Gap*(rows-1)
}

// Layout implements [bloom.Child].
func (b body) Layout(ctx bloom.Context) bloom.Child {
	m := b.m
	st := &m.drawn
	// What tab would type.
	m.in.SetSuggestion(m.ghost())
	if st.Shape == Dialog {
		return bloom.Box(st.Box, m.dialog(ctx))
	}

	parts := []bloom.Child{bloom.Fixed(1, m.queryRow()), bloom.Fixed(1, m.rule()), bloom.Fill(m.commands(ctx))}
	side := bloom.Bottom
	if st.Shape == Inline {
		parts[0], parts[2] = parts[2], parts[0]
		side = bloom.Top
	}
	box := bloom.Box(st.Box, bloom.Column(parts...))
	if lv := m.top(); lv != nil && lv.first && len(m.modes) > 0 && m.in.Value() == "" {
		return box.Edge(side, bloom.Start, m.modeHints())
	}
	return box.Edge(side, bloom.End, m.bar)
}

// dialogAround is how many lines a dialog has around its commands, but for
// the modes' tabs and the blank line over them: the title, the line under
// it, the query, the line over the keys, the keys, and a blank line on
// either side of the commands.
const dialogAround = 7

// dialog is what's in a [Dialog]'s box. On a screen too short for it all,
// the blank lines go first, then the title, the keys, and the tabs, so
// some of the commands stay in sight, with the query.
func (m *Model) dialog(ctx bloom.Context) bloom.Child {
	blank := func() bloom.Child { return bloom.Fixed(1, nil).Collapsible(1) }
	parts := []bloom.Child{bloom.Fixed(1, m.titleRow()).Collapsible(2)}
	if m.tabbed() {
		parts = append(parts, blank(), bloom.Fixed(1, m.tabs()).Collapsible(6))
	}
	return bloom.Column(append(
		parts,
		bloom.Fixed(1, m.rule()).Collapsible(5),
		bloom.Fixed(1, m.queryRow()),
		blank(),
		bloom.Fill(m.commands(ctx)).Min(min(m.rows(), 4)),
		blank(),
		bloom.Fixed(1, m.rule()).Collapsible(3),
		bloom.Fixed(1, m.bar).Collapsible(4),
	)...)
}

// commands is the rows, with their scrollbar, or what says there are none.
func (m *Model) commands(ctx bloom.Context) bloom.Child {
	st := &m.drawn
	switch {
	case m.list.Len() == 0 && m.loading:
		// The query's row says they're on their way.
		return nil
	case m.list.Len() == 0:
		lead := st.List.Rows.Pad + ansi.StringWidth(st.List.Rows.Lead)
		return bloom.Text(strings.Repeat(" ", lead) + m.empty(m.top())).Style(st.Empty).Truncate()
	}
	return bloom.Row(bloom.Fill(m.list), bloom.Fixed(1, m.list.Scrollbar(ctx)))
}

// rule is a line across the palette.
func (m *Model) rule() bloom.Child {
	st := &m.drawn
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		return bloom.Text(strings.Repeat(st.RuleChar, ctx.Width())).Style(st.Rule).NoWrap()
	})
}

// titleRow is the title of the page on top of a [Dialog], after those
// under it, each a click away. A mode is marked by its tab instead, while
// it's on top.
func (m *Model) titleRow() bloom.Child {
	st := &m.drawn
	stack := m.stack
	if lv := m.top(); lv != nil && lv.prefix != "" {
		stack = stack[:len(stack)-1]
	}
	parts := make([]bloom.Child, 0, 2*len(stack))
	for i, lv := range stack {
		name := lv.page.Title
		if lv.first {
			name = st.Title
		}
		if name == "" {
			continue
		}
		back := on.Click(func() tea.Cmd { return m.backTo(i + 1) })
		if i == len(stack)-1 {
			parts = append(parts, bloom.Auto(bloom.Text(st.TitleStyle.Render(name)).NoWrap().On(back)))
			continue
		}
		parts = append(parts,
			bloom.Auto(bloom.Text(name).Style(st.TitleUnder).NoWrap().On(back)),
			bloom.Auto(bloom.Text(st.TitleSep).Style(st.TitleUnder).NoWrap()))
	}
	return bloom.Row(parts...)
}

// tabbed reports whether a [Dialog] lists the modes as tabs: on its first
// page, and in a mode.
func (m *Model) tabbed() bool {
	lv := m.top()
	return lv != nil && len(m.modes) > 0 && (lv.first || lv.prefix != "" && len(m.stack) == 2)
}

// tabs lists the first page and the modes, each a click away, the one open
// marked. Where they don't fit, the others are their prefixes alone.
func (m *Model) tabs() bloom.Child {
	st := &m.drawn
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		all := append([]mode{{name: st.ModeAll}}, m.modes...)
		width := 0
		for _, md := range all {
			width += ansi.StringWidth(strings.TrimSpace(md.prefix+" "+md.name)) + 2
		}
		parts := make([]bloom.Child, 0, len(all))
		for _, md := range all {
			open := md.prefix == m.top().prefix
			prefix, name := md.prefix, capitalize(md.name)
			if width > ctx.Width() && !open && prefix != "" {
				name = ""
			}
			ps, ns := st.ModePrefix, st.ModeName
			if open {
				ps, ns = st.ModeOpen, st.ModeOpen
			}
			s := ns.Render(" ")
			if prefix != "" {
				s += ps.Render(prefix) + ns.Render(" ")
			}
			if name != "" {
				s += ns.Render(name + " ")
			}
			parts = append(parts, bloom.Auto(bloom.Text(s).NoWrap().
				On(on.Click(func() tea.Cmd { return m.switchMode(md.prefix) }))))
		}
		return bloom.Row(parts...)
	})
}

// empty is what the page lv says when no command matches the query.
func (m *Model) empty(lv *level) string {
	if lv != nil && lv.page.Empty != "" {
		return lv.page.Empty
	}
	return "No matches"
}

// queryRow is the prompt, the crumbs of the pages open, but in a [Dialog],
// and the query.
func (m *Model) queryRow() bloom.Child {
	st := &m.drawn
	fill := lipgloss.NewStyle()
	if bg := st.Input.Field.GetBackground(); style.HasColor(bg) {
		fill = fill.Background(bg)
	}
	parts := make([]bloom.Child, 0, len(m.stack)+3)
	text := func(s string, sty lipgloss.Style) bloom.SlotNode {
		return bloom.Fixed(ansi.StringWidth(s), bloom.Text(s).Style(style.Onto(sty, fill)).NoWrap())
	}
	prompt, crumbs := st.Prompt, m.stack
	if st.Shape == Dialog {
		// Its title and tabs say which page this is.
		crumbs = nil
		if lv := m.top(); lv != nil && lv.prefix != "" {
			prompt = lv.prefix
		}
	} else {
		parts = append(parts, text(" ", fill))
	}
	if prompt != "" {
		parts = append(parts, text(prompt+" ", st.PromptStyle))
	}
	for i, lv := range crumbs {
		name := lv.page.Title
		if lv.prefix != "" {
			name = lv.prefix
		}
		if name == "" {
			continue
		}
		crumb := st.Crumb.Render(name)
		w := ansi.StringWidth(crumb)
		// A click on a crumb goes back to its page.
		node := bloom.Text(crumb).NoWrap().On(on.Click(func() tea.Cmd { return m.backTo(i + 1) }))
		parts = append(parts, bloom.Fixed(w, node).Collapsible(1), text(st.CrumbSep, st.PromptStyle))
	}
	parts = append(parts, bloom.Fill(m.in))
	if m.loading {
		// More are on their way.
		parts = append(parts, text(" ", fill), bloom.Auto(m.spinner).Collapsible(2))
	}
	parts = append(parts, text(" ", fill))
	return bloom.Row(parts...)
}

// modeHints lists the modes on the edge of a [Sheet] or [Inline], each a
// click away from opening.
func (m *Model) modeHints() bloom.Child {
	st := &m.drawn
	edge := lipgloss.NewStyle()
	if bg := st.Box.GetBorderTopBackground(); style.HasColor(bg) {
		edge = edge.Background(bg)
	}
	parts := make([]bloom.Child, 0, 2*len(m.modes)+1)
	parts = append(parts, bloom.Text(" ").Style(edge))
	for i, md := range m.modes {
		s := style.Onto(st.ModePrefix, edge).Render(md.prefix) + style.Onto(st.ModeName, edge).Render(" "+md.name)
		if i < len(m.modes)-1 {
			s += style.Onto(st.ModeName, edge).Render(st.ModeSep)
		} else {
			s += edge.Render(" ")
		}
		parts = append(parts, bloom.Auto(bloom.Text(s).NoWrap().On(on.Click(func() tea.Cmd { return m.switchMode(md.prefix) }))))
	}
	return bloom.Row(parts...)
}
