// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"
	"unicode/utf8"

	"bloomfx.dev/petals/nav"
)

// statusLine fills the line under the text. It shows what happened last on
// the left. On its right are the caret's position, how long the last edit
// took, and whether lines wrap.
func (m *model) statusLine() *nav.StatusBar {
	t := &m.text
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
	return m.line.Left(nav.Segment{Text: m.status, MinWidth: 20, Weight: 1}).Right(
		nav.Segment{Text: where, Weight: 2},
		nav.Segment{Text: cost},
		nav.Segment{Text: map[bool]string{true: "wrap", false: "no wrap"}[t.wrap]},
	)
}
