// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"testing"
	"time"

	"bloomfx.dev/bloom/_examples/internal/demo"
	"bloomfx.dev/bloom/anim"
	"getsteep.dev/steep"
)

// TestDisplay plays the tour. The displays move with the clock, so the test
// waits for text to appear rather than comparing whole frames.
func TestDisplay(t *testing.T) {
	m := newModel()
	h := steep.NewHarness(t, m, demo.Options("fig-display", 100, 32)...)
	t.Cleanup(func() { anim.SetMotion(anim.Full) })
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }

	// The title is revealed, then shines, while the clock ticks past the
	// hour. The word steps down to spaced letters and to plain text.
	h.Wait("block · shine · motion: full").Wait("B L O O M").Wait("30 cells")
	beat(5000)

	h.Key("l").Wait("· flicker ·")
	beat(2600)
	for _, look := range []string{"segment", "outline"} {
		h.Key("v").Wait(look + " ·")
		beat(300)
	}
	h.Key("r")
	beat(2000)
	h.Key("l").Wait("· steady ·")
	h.Key("l").Wait("· wave ·")
	beat(2800)
	h.Key("v").Wait("small-caps ·")
	beat(1200)
	h.Key("v").Wait("block ·")
	beat(2500)

	h.Key("m").Wait("motion: reduced")
	h.Caption("Motion reduced: digits fade, the light is still")
	h.Key("r")
	beat(2500)
	h.Key("m").Wait("motion: off")
	h.Caption("Motion off: digits just change")
	beat(2200)
	h.Key("m").Wait("motion: full")
	h.EndCaption()
	beat(1500)

	h.Key("q")
	h.WaitFinished()
	if !m.title.Started() {
		t.Error("the title's light didn't start again with full motion")
	}
}
