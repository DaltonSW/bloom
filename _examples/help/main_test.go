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
	"getsteep.dev/steep/snapshot"
)

func TestHelp(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("help", 100, 20, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }

	// README.md can't be deleted: its hint says so, and why, under the
	// pointer.
	h.Wait("⊘ d delete").Wait("s? share")
	beat(1200)
	h.Locate(reel.Contains("⊘ d delete")).Hover()
	h.Wait("README.md is protected")
	beat(1400)
	h.AssertSnapshot(snapshot.WithSuffix("bar"))

	// go.mod can: the footer follows the cursor.
	h.Key("j").WaitNot("⊘ d delete")
	beat(800)

	// Asked to confirm, the dialog has its own keys on its border, only as
	// wide as they are.
	h.Key("d").Wait("Delete go.mod?").Wait("n cancel")
	beat(1400)
	h.AssertSnapshot(snapshot.WithSuffix("dialog"))
	h.Key("n").WaitNot("Delete go.mod?").Wait("kept go.mod")
	beat(600)

	// Sharing hasn't been checked: tried, it works, and its "?" goes.
	h.Key("s").Wait("shared go.mod").WaitNot("s? share")
	beat(1000)

	// Read-only mode blocks every write, and the footer marks them.
	h.Key("o").Wait("◇ e edit")
	beat(1000)
	h.Key("o").WaitNot("◇ e edit")

	// Narrowed, the least important hints give way first, ending in
	// "? more", which lists them.
	for range 3 {
		h.Key("[")
		beat(700)
	}
	h.Wait("footer 35%").Wait("? more")
	beat(800)

	// ? lists every key, by scope, and closes it again.
	h.Key("?").Wait("Keys").Wait("Files").Wait("App")
	beat(1400)
	h.AssertSnapshot(snapshot.WithSuffix("overlay"))
	h.Key("?").WaitNot("type to filter")
	beat(700)

	// Typing finds a key, and enter runs it.
	h.Key("?").Wait("type to filter")
	beat(500)
	for _, k := range []string{"r", "e", "n"} {
		h.Key(k)
		beat(250)
	}
	h.Wait("rename")
	beat(900)
	h.Key("enter").WaitNot("Keys").Wait("renaming go.mod")
	beat(1000)

	// A click on a hint runs it, as its key does.
	for range 3 {
		h.Key("]")
		beat(300)
	}
	// Hints that come back as the footer widens move the rest along, so the
	// click waits for it to be at its widest.
	h.Wait("footer 100%")
	h.Locate(reel.Contains("y copy path")).LeftClick()
	h.Wait("copied the path of go.mod")
	beat(1000)

	// Space is a leader key: a moment after it, the which-key lists what
	// can follow along the bottom, in groups a key away, and backspace goes
	// back up.
	h.Key("j").Wait("▎ main.go")
	beat(800)
	h.Key("space").Wait("+file").Wait("+toggle")
	beat(2500)
	h.AssertSnapshot(snapshot.WithSuffix("which-key"))
	h.Key("f").Wait("space › f").Wait("copy path")
	beat(2500)
	h.Key("backspace").WaitNot("space › f").Wait("+toggle")
	beat(1500)

	// Its toggles move it by the files, as a popup, where a click opens a
	// group, and another runs an action.
	h.Key("t").Wait("which-key shape")
	beat(2000)
	h.Key("w").Wait("which-key shape: popup")
	beat(1000)
	h.Key("space").Wait("+file")
	beat(2500)
	h.Locate(reel.Contains("+file")).LeftClick()
	h.Wait("space › f").Wait("copy path")
	beat(2000)
	h.Locate(reel.Contains("copy path")).LeftClick()
	h.WaitNot("space › f").Wait("copied the path of main.go")
	beat(1200)

	// Or in columns in the corner, groups first, opened at once with ?.
	h.Key("space").Key("?").Wait("+file")
	beat(600)
	h.Key("t").Wait("which-key shape")
	beat(600)
	h.Key("w").Wait("which-key shape: columns")
	beat(1000)
	h.Key("space").Key("?").Wait("toggle")
	beat(2500)
	h.Key("t").Wait("space › t").Wait("read-only")
	beat(2000)
	h.Key("esc").WaitNot("toggle")
	beat(800)

	// The same footer, in each look.
	for _, look := range []string{"plain", "chips", "powerline"} {
		h.Key("v").Wait("look " + look)
		beat(1100)
	}
	h.WaitSettle()
	h.AssertSnapshot(snapshot.WithSuffix("powerline"))

	h.Key("ctrl+c")
	h.WaitFinished()
}
