// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/help"
)

// statusbar is the two lines under the text. The first shows what happened
// last on the left. On its right are the caret's position, how long the last
// edit took, and whether lines wrap. The second line shows the keys. The
// model builds a statusbar for each frame.
type statusbar struct {
	st     *styles
	status string
	bar    *help.Bar // the key hints, on the last line
	text   *textarea
}

func (s statusbar) Layout(bloom.Context) bloom.Child {
	t := s.text
	head := t.buf.Clamp(t.sel.Head)
	col := utf8.RuneCountInString(t.buf.Text(head.Line)[:head.Col]) + 1
	where := fmt.Sprintf("Ln %s, Col %d", count(head.Line+1), col)
	if !t.sel.Empty() {
		where += fmt.Sprintf(" (%s selected)", count(utf8.RuneCountInString(t.buf.TextIn(t.sel.From(), t.sel.To()))))
	}
	cost := "no edits yet"
	if len(t.undo)+len(t.redo) > 0 {
		cost = "last edit " + t.cost.String()
	}
	right := fmt.Sprintf("%s · %s · %s ", where, cost, map[bool]string{true: "wrap", false: "no wrap"}[t.wrap])
	return bloom.Column(
		bloom.Row(
			bloom.Fill(bloom.Text(" "+s.status).Style(s.st.status).Truncate()),
			bloom.Text(right).Style(s.st.hint),
		),
		s.bar,
	)
}
