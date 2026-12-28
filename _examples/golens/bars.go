// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"slices"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// topbar shows the path to the selected function, and the project's module.
func (m *model) topbar() bloom.Child {
	right := m.st.muted.Render(m.prog.module) + "  " + m.st.accent.Render("Go Lens")
	room := m.ui.Size().W - lipgloss.Width(right) - 3
	sep := m.st.faint.Render(" › ")

	var parts []string
	width := 0
	for k := m.depth(); k >= 0; k-- {
		name := m.nodeAt(k).name
		w := ansi.StringWidth(name) + 3
		if width+w > room && len(parts) > 0 {
			parts = append(parts, m.st.faint.Render("…"))
			break
		}
		width += w
		if k == m.depth() {
			parts = append(parts, m.st.bright.Render(name))
		} else {
			parts = append(parts, m.st.muted.Render(name))
		}
	}
	slices.Reverse(parts)
	return bloom.Row(
		bloom.Fill(bloom.Text(" "+strings.Join(parts, sep)).Truncate()),
		bloom.Text(right+" "),
	)
}

// barStyles returns the footers' styles, which separate hints with faint
// dots.
func (m *model) barStyles(sc style.Scope) help.BarStyles {
	st := help.DefaultBarStyles(sc)
	st.Bar, st.Sep = st.Bar.PaddingLeft(1), "  ·  "
	return st
}

// annotate adjusts the quit hint in the footers. While the code view shows,
// it makes the hint secondary, which leaves it out of the footer. While
// search shows, it shows only ctrl+c, because q types into the query.
func (m *model) annotate(h *help.Hint) {
	if h.ID != m.keys.app.Quit.ID {
		return
	}
	h.Secondary = m.code.Visible()
	if m.search.Visible() {
		h.Help = "ctrl+c"
	}
}
