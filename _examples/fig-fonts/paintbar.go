// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// paintBar is the row under the stage that lists the paints.
type paintBar struct {
	st    *styles
	paint int // the paint in use, as an index into st.paints

	pick func(i int) tea.Cmd // uses paint i
}

func (b paintBar) Layout(bloom.Context) bloom.Child {
	return bloom.Row(bloom.Text("paint").Style(b.st.paintLabel), bloom.Fill(b.chips()))
}

// chips returns the names of the paints, with the one in use highlighted. A
// click on a name picks that paint.
func (b paintBar) chips() bloom.Child {
	chips := make([]bloom.Child, len(b.st.paints))
	for i, p := range b.st.paints {
		st := b.st.chip
		if i == b.paint {
			st = b.st.chipOn
		}
		chips[i] = bloom.Text(p.name).Style(st).On(on.Click(func() tea.Cmd { return b.pick(i) }))
	}
	return bloom.Wrap(chips...).Gap(1, 0)
}
