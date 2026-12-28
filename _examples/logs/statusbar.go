// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/petals/nav"
)

// statusLine fills the line under the log. It shows what happened last, or
// the query while it is typed, with the log's scroll position on the right.
func (m *model) statusLine() *nav.StatusBar {
	left := nav.Segment{Text: m.status, MinWidth: 20, Weight: 2}
	if m.log.query.Focused() {
		left = nav.Segment{Child: m.log.query, MinWidth: 20, Weight: 2}
	}
	view := m.log.view()
	state := "following"
	if m.paused {
		state = "paused"
	}
	return m.line.Left(left).Right(
		nav.Segment{Text: fmt.Sprintf("line %d of %d", view.First+1, m.log.buf.Len()), Weight: 1},
		nav.Segment{Text: fmt.Sprintf("%d%%", int(view.Percent()*100))},
		nav.Segment{Text: state, Hidden: !m.paused && !view.Pos.AtEnd()},
	)
}
