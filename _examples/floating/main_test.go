// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"testing"
	"time"

	"bloomfx.dev/bloom/_examples/internal/demo"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/effects"
	"getsteep.dev/steep/reel/vt"
)

func TestFloating(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("floating", 64, 20, effects.Mouse(), effects.Keys(time.Second))...)
	h.Wait("Floating placement").Sleep(demo.Hold(600 * time.Millisecond))

	// The toolbar's buttons are on row 2. Each card opens below its button,
	// and a click on the next button closes the open card.
	h.LeftClick(3, 2).Wait("against its button").Sleep(demo.Hold(900 * time.Millisecond))
	h.LeftClick(20, 2).WaitNot("against its button").Wait("a cell away").Sleep(demo.Hold(900 * time.Millisecond))
	// The triangle is in the gap, outside the card's box.
	h.LeftClick(39, 2).WaitNot("a cell away").Wait("in the gap")
	h.Mouse(vt.MouseMotion, vt.MouseUnknown, 30, 12).Sleep(demo.Hold(1200 * time.Millisecond))
	// At the right edge, the card is shifted left to stay on screen. Its
	// arrow and the arrow's stem still point at its button.
	h.LeftClick(60, 2).WaitNot("in the gap").Wait("pointing at its button")
	// Move the pointer off the button, so that it doesn't cover the arrow.
	h.Mouse(vt.MouseMotion, vt.MouseUnknown, 44, 9).Sleep(demo.Hold(1400 * time.Millisecond))
	h.Key("esc").WaitNot("pointing at its button").Wait("closed: escape").Sleep(demo.Hold(600 * time.Millisecond))

	// Task 05 is on row 9. Its menu opens beside it, follows it as the list
	// scrolls, and closes once the task scrolls out of sight.
	h.LeftClick(4, 9).Wait("Mark done").Sleep(demo.Hold(700 * time.Millisecond))
	for range 5 {
		h.Wheel(vt.MouseWheelDown, 10, 10).Sleep(demo.Hold(300 * time.Millisecond))
	}
	h.Wait("closed: anchor gone").WaitNot("Mark done").Sleep(demo.Hold(700 * time.Millisecond))
	for range 5 {
		h.Wheel(vt.MouseWheelUp, 10, 10).Sleep(demo.Hold(120 * time.Millisecond))
	}

	// A click on the command line, on row 18, focuses it. Its completions
	// open above the cursor, and follow the cursor while typing.
	h.LeftClick(5, 18).Sleep(demo.Hold(300 * time.Millisecond))
	h.Type("/c", reel.Delay(demo.Hold(150*time.Millisecond))).Wait("/clear").Sleep(demo.Hold(600 * time.Millisecond))
	h.Key("down").Sleep(demo.Hold(300 * time.Millisecond))
	h.Key("down").Sleep(demo.Hold(300 * time.Millisecond))
	h.Key("tab").Wait("completed /config").WaitNot("/clear").Sleep(demo.Hold(800 * time.Millisecond))

	// With every command matching, the completions show 8 of them, their
	// Max, and scroll with the highlighted one.
	for range len("/config") {
		h.Key("backspace")
	}
	h.Type("/").Wait("/doctor").Sleep(demo.Hold(600 * time.Millisecond))
	for range 18 {
		h.Key("down").Sleep(demo.Hold(80 * time.Millisecond))
	}
	h.Wait("/release").WaitSettle()
	h.AssertSnapshot()
	h.Key("esc").WaitNot("/release").Wait("closed: escape").Sleep(demo.Hold(800 * time.Millisecond))

	h.Key("ctrl+c")
	h.WaitFinished()
}
