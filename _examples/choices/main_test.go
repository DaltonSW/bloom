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

func TestChoices(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("choices", 80, 18, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }
	h.Wait("cards").Wait("no limit")
	beat(700)
	h.AssertSnapshot(snapshot.WithSuffix("start"))

	// The schedule has to be answered, and saving says so.
	h.Key("ctrl+s").Wait("can't save: required").Wait("✗ required")
	beat(900)

	// The arrows choose as they move, passing over what can't be chosen,
	// and a letter chooses its option.
	h.Key("up").Wait("strategy: rolling")
	beat(500)
	h.Key("down").Wait("strategy: blue/green")
	beat(500)
	h.Key("r").Wait("strategy: rolling")
	beat(600)

	// The thumb of segments slides along to the option chosen.
	h.Key("tab")
	beat(400)
	h.Key("right").Wait("view: traces")
	beat(500)
	h.Key("end").Wait("view: profiles")
	beat(500)
	h.Key("home").Wait("view: logs")
	beat(600)
	h.Locate(reel.Contains("Traces")).LeftClick().Wait("view: traces")
	beat(600)

	// An option that can't be chosen says why when it's clicked.
	h.Locate(reel.Contains("Hourly")).LeftClick().Wait("Hourly runs need the team plan")
	beat(1200)
	h.AssertSnapshot(snapshot.WithSuffix("why"))
	h.Locate(reel.Contains("Weekly")).LeftClick().Wait("schedule: weekly").WaitNot("✗ required")
	beat(600)

	// A cycle steps through its options, going round, by its arrows too.
	h.Key("tab")
	beat(400)
	h.Key("right").Wait("retention: 90d")
	beat(400)
	h.Key("right").Wait("retention: 1y")
	beat(400)
	h.Key("right").Wait("retention: 7d")
	beat(500)
	h.Locate(reel.Contains("‹")).LeftClick().Wait("retention: 1y")
	beat(600)

	// Cards, across.
	h.Key("tab")
	beat(400)
	h.Key("right").Wait("plan: scale")
	beat(500)
	h.Locate(reel.Contains("Starter")).LeftClick().Wait("plan: starter")
	beat(600)
	h.Key("ctrl+s").Wait("saved")
	beat(1000)
	h.AssertSnapshot(snapshot.WithSuffix("end"))

	h.Key("ctrl+c")
	h.WaitFinished()
}
