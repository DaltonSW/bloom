// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package redraw draws a program's frame again after a while, for the
// petals whose look changes with time and no message of their own, such as
// to stop showing why they can't do what was asked.
package redraw

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// TipFor is how long a petal shows why it can't do what was asked, such
// as a press of a button whose status keeps it from running, or the choice
// of an option that can't be chosen.
const TipFor = 2500 * time.Millisecond

// Msg draws the frame again, as any message does.
type Msg struct{}

// After draws the frame again after d.
func After(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return Msg{} })
}
