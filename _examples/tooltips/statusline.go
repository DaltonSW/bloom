// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/bloom"
)

// statusline is the line at the bottom, with the keys, from their bindings:
// a TooltipSink while tooltips go there, and a hint otherwise.
type statusline struct {
	st        *styles
	keys      *keys
	focusKeys bloom.FocusKeyMap // the root's, for the hint
	sink      bool              // tooltips go to the status line
}

func (s statusline) Layout(bloom.Context) bloom.Child {
	where := "float"
	hint := "hover an icon, or press " + s.focusKeys.Next.HelpKey()
	var left bloom.Child = bloom.Text(hint).Style(s.st.statusMuted).Truncate()
	if s.sink {
		where = "sink"
		left = bloom.TooltipSink().Style(s.st.statusBar)
	}
	keys := fmt.Sprintf("tips: %s (%s) · %s %s", where, s.keys.Tips.HelpKey(), s.keys.Quit.HelpKey(), s.keys.Quit.Label)
	return bloom.Row(bloom.Fill(left), bloom.Text(keys).Style(s.st.hint))
}
