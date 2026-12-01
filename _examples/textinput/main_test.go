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

func TestTextInput(t *testing.T) {
	t.Parallel()

	h := steep.NewHarness(t, newModel(), demo.Options("textinput", 64, 22, effects.Mouse())...)
	beat := func(ms int) { h.Sleep(demo.Hold(time.Duration(ms) * time.Millisecond)) }
	typed := reel.Delay(demo.Hold(70 * time.Millisecond))
	h.Wait("a kubectl command").Wait("enter a service name")
	beat(700)

	// Ghost text completes the command, and tab takes it.
	// The line at the bottom changes once the input's message comes back,
	// after the frame that shows what was typed.
	h.Type("kubectl ro", typed).Wait("kubectl rollout status deploy/api").Wait("[tab]").
		Wait(`command changed to "kubectl ro"`)
	beat(600)
	h.AssertSnapshot(snapshot.WithSuffix("ghost"))
	h.Key("tab").WaitNot("[tab]").Wait(`command changed to "kubectl rollout status deploy/api"`)
	beat(500)
	h.Key("enter").Wait(`command submitted "kubectl rollout status deploy/api"`)
	beat(600)

	// The port takes only digits, five at most, and checks its range once
	// the focus leaves it.
	h.Key("tab").Type("8o08o00", typed).Wait("80800").Wait("5/5")
	beat(400)
	h.Key("tab").Wait("must be between 1 and 65535")
	beat(800)
	h.AssertSnapshot(snapshot.WithSuffix("invalid"))

	// Back, and the error goes as it's fixed.
	h.Key("shift+tab").Key("backspace").Key("backspace").WaitNot("must be between").Wait("3/5")
	beat(600)

	// The branch clears with a click on ×, and undo brings it back.
	h.Locate(reel.Contains("×")).LeftClick().WaitNot("feat/petals").Wait("0/40")
	beat(500)
	h.Key("ctrl+z").Wait("feat/petals").Wait("11/40")
	beat(500)
	h.Key("esc").WaitNot("feat/petals")
	beat(400)
	h.Type("fix/caret", typed).Wait("fix/caret")
	beat(400)

	// The name lets in only what its pattern matches.
	h.Locate(reel.Contains("enter a service name")).LeftClick()
	h.Type("Api Gateway", typed).Wait("piateway").WaitNot("Api")
	beat(400)
	h.Key("ctrl+w").WaitNot("piateway")
	h.Type("api-gateway", typed).Wait(`name changed to "api-gateway"`)
	beat(800)
	h.AssertSnapshot(snapshot.WithSuffix("done"))

	h.Key("ctrl+c")
	h.WaitFinished()
}
