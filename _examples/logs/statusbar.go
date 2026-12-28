// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/help"
)

// statusbar is the two lines under the log. The first shows what happened
// last, or the query while it is typed, with the log's scroll position on the
// right. The second shows the keys. The model builds a statusbar for each
// frame, from its own state and the log's.
type statusbar struct {
	st        *styles
	status    string
	searching bool               // whether the query is being typed
	query     bloom.Child        // the input the query is typed into
	view      bloom.ViewportView // the log's viewport, in the frame on screen
	lines     int                // how many lines the log has
	paused    bool
	bar       *help.Bar // the key hints, on the last line
}

func (s statusbar) Layout(bloom.Context) bloom.Child {
	left := bloom.Child(bloom.Text(" " + s.status).Style(s.st.status).Truncate())
	if s.searching {
		left = bloom.Row(bloom.Text(" "), bloom.Fill(s.query))
	}
	where := fmt.Sprintf("line %d of %d · %d%% ", s.view.First+1, s.lines, int(s.view.Percent()*100))
	switch {
	case s.paused:
		where += "· paused "
	case s.view.Pos.AtEnd():
		where += "· following "
	}
	return bloom.Column(
		bloom.Row(
			bloom.Fill(left),
			bloom.Text(where).Style(s.st.hint),
		),
		s.bar,
	)
}
