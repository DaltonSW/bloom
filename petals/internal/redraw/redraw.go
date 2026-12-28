// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package redraw draws a program's frame again after a delay. It is for
// petals whose look changes with time but that have no message of their
// own to cause a redraw, for example to stop showing why they can't do
// what was asked.
package redraw

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// TipFor is how long a petal shows why it can't do what was asked. For
// example, someone pressed a button whose status keeps it from running, or
// chose an option that can't be chosen.
const TipFor = 2500 * time.Millisecond

// Msg causes the frame to be drawn again, as any message does. It
// carries nothing.
type Msg struct{}

// After returns a command that draws the frame again after d.
func After(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return Msg{} })
}
