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
	"getsteep.dev/steep/snapshot"
)

func TestCollection(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("collection", 90, 26, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }
	h.Wait("selection multiple").Wait("archive").Sleep(demo.Hold(900 * time.Millisecond))
	h.AssertSnapshot(snapshot.WithSuffix("tree"))

	// The cursor moves with keys, into a branch and out.
	for _, k := range []string{"j", "j", "j", "j", "l", "j", "j"} {
		h.Key(k)
		beat(220)
	}
	h.Wait("flate").Key("h").Key("h").WaitNot("flate")
	beat(400)

	// Marks, a branch's with everything inside it, and a range of them
	// with shift.
	h.Key("space").Wait("5 selected")
	beat(300)
	h.Key("shift+down").Key("shift+down").Wait("10 selected")
	beat(600)

	// A click moves the cursor and marks; the wheel moves the cursor.
	h.Locate(reel.Contains("embed")).LeftClick().Wait("11 selected")
	beat(500)
	h.Locate(reel.Contains("errors")).Wheel(vt.MouseWheelDown)
	beat(500)

	// The filter matches fuzzily, keeping each match's ancestors. The query
	// and its matches are drawn together, so the waits are for the query:
	// the matches are in the tree before it's typed.
	h.Key("/").Type("htst", reel.Delay(demo.Hold(140*time.Millisecond))).Wait("/ htst")
	beat(900)
	h.AssertSnapshot(snapshot.WithSuffix("filter"))
	h.Key("ctrl+u").Type("cry", reel.Delay(demo.Hold(140*time.Millisecond))).Wait("/ cry")
	beat(700)

	// Down leaves the filter for the list, where a branch that matched
	// expands to show all its children.
	h.Key("down").Key("l").Wait("cipher")
	beat(500)
	h.Key("j").Key("j")
	beat(400)

	// The looks, and a density with room between rows.
	h.Key("v").Wait("look inverted")
	beat(900)
	h.AssertSnapshot(snapshot.WithSuffix("inverted"))
	h.Key("v").Wait("look arrow")
	beat(900)
	h.Key("z").Wait("density comfortable")
	beat(900)
	h.Key("v").Key("z").Wait("look bar").Wait("density compact")

	// One item selected at a time, enter opening it.
	h.Key("s").Wait("selection single")
	h.Key("enter").Wait("opened crypto/cipher")
	beat(900)

	h.Key("q")
	h.WaitFinished()
}
