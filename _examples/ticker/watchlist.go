// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// listKeys are the watchlist's bindings, which go on its node.
type listKeys struct {
	Up, Down key.Binding
}

func defaultListKeys() listKeys {
	return listKeys{
		Up:   key.New("watchlist.up", "up", "up").WithHelp("↑").WithGroup("select").WithOrder(-1),
		Down: key.New("watchlist.down", "down", "down").WithHelp("↓").WithGroup("select").WithOrder(-1),
	}
}

var _ = key.Register(defaultListKeys())

type stock struct {
	name   string
	price  float64
	change float64 // percent
}

var stocks = []stock{
	{"ACME Corp", 128.40, 1.2},
	{"Globex International Holdings Group", 412.05, -0.8},
	{"Initech", 33.17, 0.4},
	{"Umbrella Pharmaceuticals and Biotechnology Ltd.", 87.92, -2.6},
	{"Hooli", 215.60, 3.1},
	{"Stark Industries Advanced Research Division", 530.00, 0.0},
	{"Wayne Enterprises", 301.75, 1.9},
	{"Soylent Nutritional Sciences, Incorporated", 19.48, -1.1},
}

// watchlist is a list with a row for each stock, which can be clicked. Long
// names are cut off, except for the selected one, which scrolls.
//
// The model builds a new watchlist each frame, so selected may be out of
// date by the time a key is pressed. The keys therefore call step, which
// starts from the model's current selection.
type watchlist struct {
	st       *styles
	keys     *listKeys
	selected int     // the selected stock, as an index into stocks
	phase    float64 // 0 to 1, how far the selected name has scrolled

	pick func(i int) tea.Cmd  // selects stock i
	step func(by int) tea.Cmd // moves the selection by rows, wrapping around
}

func (l watchlist) Layout(bloom.Context) bloom.Child {
	rows := make([]bloom.Child, 0, len(stocks)+1)
	for i, s := range stocks {
		st, right, phase, up, down := l.st.item, l.st.itemRight, 0.0, l.st.up, l.st.down
		if i == l.selected {
			st, right, phase, up, down = l.st.selected, l.st.selectedRight, l.phase, l.st.upOn, l.st.downOn
		}
		trend := up
		if s.change < 0 {
			trend = down
		}

		price := bloom.Text(fmt.Sprintf("%.2f", s.price)).Style(right)
		change := bloom.Text(fmt.Sprintf("%+.1f%%", s.change)).Style(trend)
		rows = append(rows, bloom.Row(
			bloom.Fill(bloom.Marquee(s.name, phase).Style(st)),
			bloom.Fixed(11, price),
			bloom.Fixed(9, change),
		).On(on.Click(func() tea.Cmd { return l.pick(i) })))
	}
	rows = append(rows, bloom.Space())
	return bloom.Column(rows...).Keys(
		key.Do(l.keys.Up, func() tea.Cmd { return l.step(-1) }),
		key.Do(l.keys.Down, func() tea.Cmd { return l.step(1) }),
	)
}
