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
	"getsteep.dev/steep/reel"
)

// TestToasts plays the tour. The toasts count down with the clock, so the
// test waits for text to appear rather than comparing whole frames.
func TestToasts(t *testing.T) {
	m := newModel()
	h := steep.NewHarness(t, m, demo.Options("toasts", 100, 30)...)
	t.Cleanup(func() { anim.SetMotion(anim.Full) })
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }

	h.Wait("Welcome to the toasts").Wait("README.md")
	beat(800)

	// Show toasts in several tones. The newest is nearest the edge.
	for _, k := range []struct{ key, text string }{
		{"1", "Build cache warmed"},
		{"2", "Deployed web-api"},
		{"3", "Disk almost full"},
	} {
		h.Key(k.key).Wait(k.text)
		beat(500)
	}

	// A connection that keeps dropping counts up on one toast.
	h.Key("l").Wait("Connection lost")
	beat(300)
	h.Key("l").Key("l").Wait("Connection lost ×3")
	beat(800)

	// Deleting a file shows a toast with an Undo action, whose key works
	// wherever the focus is.
	h.Key("d").Wait("Moved README.md to the trash").WaitNot("  README.md")
	beat(800)
	h.Key("u").Wait("Restored README.md").Wait("  README.md")
	beat(800)

	// A release publishes behind a spinner, which the result replaces.
	h.Key("p").Wait("Publishing release")
	beat(600)
	h.Wait("Published v2.1.0").WaitNot("Publishing release")
	beat(800)

	// With the keyboard, move into the toasts, go up one, dismiss it, and go
	// back out.
	h.Caption("alt+t: the toasts take the focus, and their time stands still")
	h.Key("d").Wait("Moved README.md")
	h.Key("alt+t").Wait("x dismiss")
	beat(800)
	h.Key("up")
	beat(500)
	h.Key("x").WaitNot("Published v2.1.0")
	beat(600)
	h.Key("esc").WaitNot("x dismiss")
	h.EndCaption()
	beat(500)

	// The pointer over the stack also pauses the countdowns, and shows an ×
	// on each toast.
	h.Locate(reel.Contains("Moved README.md")).Hover()
	beat(1500)
	h.Wait("Moved README.md")
	h.Locate(reel.Contains("files")).Hover()

	// A burst pushes out the oldest toasts, but keeps the one with an action.
	h.Key("backspace").WaitNot("Moved README.md")
	h.Key("b").Wait("Deployed worker").WaitNot("Deployed web-api").Wait("Couldn't deploy billing")
	beat(1500)
	h.Key("backspace").WaitNot("Deployed worker")

	// With the queue on, the rest wait, and come in as others go.
	h.Key("w").Wait("Queue on")
	beat(800)
	h.Key("b").Wait("+4 more").Wait("Couldn't deploy billing")
	beat(1200)
	h.Key("r").Wait("Deployed auth").WaitNot("Couldn't deploy billing")
	beat(600)
	h.Key("alt+t").Wait("x dismiss")
	h.Key("x").Wait("Deployed search").Wait("+3 more")
	beat(600)
	h.Key("x").Wait("Deployed mailer").Wait("+2 more")
	beat(600)
	h.Key("esc").WaitNot("x dismiss")
	h.Key("backspace").WaitNot("more")
	h.Key("w").Wait("Queue off")
	beat(500)

	// Show the other looks, then another corner.
	h.Key("v").Wait("Drawn as a bar")
	h.Key("2").Wait("Deployed web-api")
	beat(1200)
	h.Key("v").Wait("Drawn as a pill")
	h.Key("4").Wait("Couldn't reach the registry")
	beat(1500)
	h.Key("c").Wait("Stacked top right")
	h.Key("1").Wait("Build cache warmed")
	beat(1200)

	h.Key("backspace").WaitNot("Build cache warmed")
	beat(400)
	h.Key("q")
	h.WaitFinished()
}
