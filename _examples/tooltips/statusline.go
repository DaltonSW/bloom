// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/help"
)

// statusline is the line at the bottom: a TooltipSink while tooltips go
// there, and a hint otherwise, and the keys, from their bindings.
type statusline struct {
	st        *styles
	bar       *help.Bar
	focusKeys bloom.FocusKeyMap // the root's, for the hint
	sink      bool              // tooltips go to the status line
}

func (s statusline) Layout(bloom.Context) bloom.Child {
	hint := "hover an icon, or press " + s.focusKeys.Next.HelpKey()
	var left bloom.Child = bloom.Text(hint).Style(s.st.statusMuted).Truncate()
	if s.sink {
		left = bloom.TooltipSink().Style(s.st.statusBar)
	}
	return bloom.Row(bloom.Fill(left), s.bar)
}
