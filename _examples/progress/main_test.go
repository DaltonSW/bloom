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

// TestProgress plays the tour. The bars move with the clock, so the test
// waits for text to appear rather than comparing whole frames.
func TestProgress(t *testing.T) {
	h := steep.NewHarness(t, newModel(), demo.Options("progress", 80, 24)...)
	t.Cleanup(func() { anim.SetMotion(anim.Full) })
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }

	// The download shows its rate, and the deploy counts its steps. The
	// total of the packages isn't known at first, then is.
	h.Wait("MB/s").Wait("eta ")
	h.Wait("3/10")
	h.Wait("/140")
	// The first bar to finish takes 70 ticks, 14 seconds at best, and each is
	// late on a slow machine.
	h.Wait("100%", steep.WithTimeout(time.Minute))
	beat(1500)

	// With motion reduced, the bars jump to each value. With it off, the
	// sweep is still. The bars then move only on the work's ticks, so the
	// recording has fewer frames and looks slow. The captions explain why.
	h.Key("r").Wait("0/10")
	h.Key("m").Wait("motion: reduced")
	h.Caption("Motion reduced: bars jump, the sweep breathes")
	beat(2000)
	h.Key("m").Wait("motion: off")
	h.Caption("Motion off: bars jump, the sweep is still")
	beat(1500)
	h.Key("m").Wait("motion: full")
	h.EndCaption()
	beat(1000)

	h.Key("q")
	h.WaitFinished()
}
