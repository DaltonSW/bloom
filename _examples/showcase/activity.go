// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"
	"math"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// activity is a bar chart whose bars rise and fall in a loop, colored with a
// gradient through the theme's tones.
type activity struct {
	st   styles
	bars anim.Sequence // the loop that moves the bars
}

// Update advances the bars, and takes the new styles from a themeMsg.
func (a *activity) Update(msg tea.Msg) tea.Cmd {
	if msg, ok := msg.(themeMsg); ok {
		a.st = *msg.st
	}
	return a.bars.Update(msg)
}

// Layout shows the chart under its caption.
func (a *activity) Layout(bloom.Context) bloom.Child {
	return bloom.Column(
		bloom.Text("requests per second").Style(a.st.muted).Truncate(),
		bloom.Fixed(1, nil),
		bloom.Fill(bars{phase: a.bars.Float(), stops: a.st.bars}),
	)
}

// bars draws the chart's bars. It is a component of its own so that its
// Layout learns the size it is given, and draws as many bars as fit.
type bars struct {
	phase float64
	stops []color.Color
}

func (b bars) Layout(ctx bloom.Context) bloom.Child {
	// Each bar is two cells wide, with a cell between them.
	n := max((ctx.Width()+1)/3, 1)
	colors := lipgloss.Blend1D(n, b.stops...)
	cols := make([]bloom.Child, n)
	for i := range n {
		x := float64(i) / float64(n)
		level := 0.55 + 0.3*math.Sin(2*math.Pi*(b.phase+x)) + 0.15*math.Sin(2*math.Pi*(2*b.phase-1.7*x))
		style := lipgloss.NewStyle().Foreground(colors[i])
		cols[i] = bloom.Fixed(2, bloom.Text(bar(level, ctx.Height())).Style(style))
	}
	return bloom.Row(cols...).Gap(1)
}

// eighths holds the blocks that fill a cell from the bottom, in steps of an
// eighth.
var eighths = []rune(" ▁▂▃▄▅▆▇█")

// bar returns a column two cells wide and h cells tall, filled from the
// bottom. level is how much is filled, from 0 to 1, rounded to an eighth of a
// cell.
func bar(level float64, h int) string {
	filled := int(math.Round(min(max(level, 0), 1) * float64(h*8)))
	lines := make([]string, h)
	for y := range h {
		// How much of this line is filled, counting lines from the bottom.
		n := min(max(filled-(h-1-y)*8, 0), 8)
		lines[y] = strings.Repeat(string(eighths[n]), 2)
	}
	return strings.Join(lines, "\n")
}
