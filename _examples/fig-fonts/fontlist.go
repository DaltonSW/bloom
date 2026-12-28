// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/media/fig/fonts"
	tea "charm.land/bubbletea/v2"
)

// fontList lists the names of the fonts in a frame. It is as tall as the
// space it is given, and scrolls to keep the font shown in the middle. A
// click picks a font, and the wheel steps through them.
type fontList struct {
	st   *styles
	font int // the font shown, as an index into gallery

	pick func(i int) tea.Cmd  // shows font i
	step func(by int) tea.Cmd // shows the font that is by places after the one shown
}

func (l fontList) Layout(bloom.Context) bloom.Child {
	return bloom.Box(l.st.panel, bloom.LayoutFunc(l.names)).
		Edge(bloom.Top, bloom.Start, bloom.Text(" fonts ").Style(l.st.title)).
		Edge(bloom.Bottom, bloom.End, bloom.Text(fmt.Sprintf(" %d/%d ", l.font+1, len(gallery))).Style(l.st.dim)).
		On(on.Scroll(func(_, dy int) tea.Cmd { return l.step(dy) }))
}

// names returns the rows of the list, as many as fit.
func (l fontList) names(ctx bloom.Context) bloom.Child {
	n := min(ctx.Height(), len(gallery))
	first := min(max(l.font-n/2, 0), len(gallery)-n)
	rows := make([]bloom.Child, 0, n)
	for i := first; i < first+n; i++ {
		st, name := l.st.item, fonts.Names[i]
		if i == l.font {
			st, name = l.st.selected, "› "+name
		}
		rows = append(rows, bloom.Text(name).Style(st).Truncate().On(on.Click(func() tea.Cmd {
			return l.pick(i)
		})))
	}
	return bloom.Column(rows...)
}
