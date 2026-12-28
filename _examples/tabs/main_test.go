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

func TestTabs(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("tabs", 80, 22, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }
	// settle waits for the indicator to finish gliding, before a snapshot.
	settle := func() { h.Sleep(300 * time.Millisecond) }
	h.Wait("compact pill").Wait("showing services")
	beat(700)
	settle()
	h.AssertSnapshot(snapshot.WithSuffix("looks"))

	// In each look, the arrows switch tabs while the tabs have focus, and so
	// does a click.
	h.Key("tab")
	beat(300)
	h.Key("right").Wait("pill: deploys")
	beat(400)
	h.Key("right").Wait("pill: logs")
	beat(400)
	// The compact pill makes room for the active tab, and the others
	// stay put.
	h.Key("tab")
	beat(300)
	for _, want := range []string{"deploys", "logs", "settings"} {
		h.Key("right").Wait("compact-pill: " + want)
		beat(400)
	}
	h.Locate(reel.Nth(3, reel.Contains("Settings"))).LeftClick().Wait("folder: settings")
	beat(500)
	h.Locate(reel.Nth(4, reel.Contains("Logs"))).LeftClick().Wait("powerline: logs")
	beat(500)
	h.Locate(reel.Nth(5, reel.Contains("Deploys"))).LeftClick().Wait("showing deploys")
	beat(700)

	// ] and the digits switch the page tabs wherever the focus is. The
	// underline glides to the next tab.
	h.Key("]").Wait("page: editor").Wait("main.go")
	beat(700)

	// ctrl+w closes the active file, and ctrl+n opens another. There are
	// more files than fit, so a marker stands for those out of view.
	h.Locate(reel.Contains("README.md")).LeftClick().Wait("file: README.md")
	beat(500)
	h.Key("ctrl+w").Wait("closed: README.md")
	beat(600)
	h.Key("ctrl+n").Wait("opened: untitled-1.go").Wait("‹")
	beat(700)
	h.Locate(reel.Contains("‹")).LeftClick().Wait("file: layout.go")
	beat(700)
	settle()
	h.AssertSnapshot(snapshot.WithSuffix("editor"))

	// In the sidebar, the bar glides down to the chosen tab, and skips a
	// disabled one.
	h.Key("3").Wait("page: sidebar").Wait("General")
	beat(600)
	h.Key("tab")
	beat(300)
	for _, want := range []string{"network", "storage", "billing"} {
		h.Key("down").Wait("settings: " + want)
		beat(450)
	}
	h.Locate(reel.Contains("General")).LeftClick().Wait("settings: general")
	beat(1000)
	settle()
	h.AssertSnapshot(snapshot.WithSuffix("sidebar"))

	h.Key("ctrl+c")
	h.WaitFinished()
}
