// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"testing"
	"time"

	"bloomfx.dev/bloom/_examples/internal/demo"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel/effects"
	"getsteep.dev/steep/reel/vt"
	"getsteep.dev/steep/snapshot"
)

func TestFeedback(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("feedback", 100, 22, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }
	h.Wait("One mark, wherever it shows").Wait("⊘ delete")
	beat(1200)
	h.AssertSnapshot(snapshot.WithSuffix("marks"))

	// Down the menu to delete, which answers enter by saying why it can't.
	for range 3 {
		h.Key("j")
		beat(250)
	}
	h.Key("enter").Wait("can't delete: Your token needs delete on secret/app/db")
	beat(1200)

	// Rotate hasn't been checked: tried, it runs, and its "?" goes.
	h.Key("r").Wait("rotated: the server allowed it").WaitNot("r?")
	beat(1200)

	// The delete button is on row 13: its tooltip says why it can't run.
	h.Mouse(vt.MouseMotion, vt.MouseUnknown, 13, 13).Wait("Your token needs delete on secret/app/db")
	beat(1400)
	h.LeftClick(13, 13).Wait("can't delete")
	h.Mouse(vt.MouseMotion, vt.MouseUnknown, 60, 15)
	beat(600)

	// Read-only mode blocks every write, whatever the server allows.
	h.Key("o").Wait("read-only mode on").Wait("◇ edit")
	beat(1200)
	h.Key("e").Wait("can't edit: Read-only mode is on")
	beat(1200)

	// The marks are the same whichever way keys are drawn.
	h.Key("v").Wait("keys chips")
	beat(1200)
	h.Key("v").Wait("keys brackets").Wait("[c]")
	beat(1200)
	h.WaitSettle()
	h.AssertSnapshot(snapshot.WithSuffix("read-only"))

	h.Key("ctrl+c")
	h.WaitFinished()
}
