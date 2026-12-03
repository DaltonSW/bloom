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

// The tour's bars move with the clock, so it waits on what they say rather
// than comparing whole frames.
func TestProgress(t *testing.T) {
	h := steep.NewHarness(t, newModel(), demo.Options("progress", 80, 24)...)
	t.Cleanup(func() { anim.SetMotion(anim.Full) })
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }

	// The download finds its rate, and the deploy its steps, while the
	// total of the packages isn't known, then is.
	h.Wait("MB/s").Wait("eta ")
	h.Wait("3/10")
	h.Wait("/140")
	h.Wait("100%")
	beat(1500)

	// With motion reduced, the bars jump to each value; with it off, the
	// sweep is still. The bars move only on the work's ticks then, so the
	// recording's frames slow down: the captions say why.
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
