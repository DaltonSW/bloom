// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"testing"
	"time"

	"bloomfx.dev/petals/feedback"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep/snapshot"
)

// The frames are steep's snapshots, in testdata: run the tests with
// UPDATE_SNAPSHOTS=true to write them anew.

// states draws a button in each state worth drawing, a row each, in st.
func states(st Styles) bloom.Child {
	at := time.Unix(0, 0)
	clock := func() time.Time { return at }
	var f bloom.Focus
	btn := func(label string) *Button {
		b := NewButton(label).Styles(st).FocusFrom(&f)
		b.now = clock
		return b
	}
	save := key.New("app.save", "save", "ctrl+s")

	focused := btn("Focused")
	f.Set(focused.ID())
	hovered := btn("Hovered")
	hovered.hovered = true
	pressed := btn("Pressed")
	pressed.down = true
	loading := btn("Loading").Glyph("▶")
	loading.SetLoading(true)
	held := btn("Hold to delete").Hold(time.Second)
	held.startHold(holdMouse)
	at = at.Add(500 * time.Millisecond)

	return bloom.Column(
		bloom.Row(btn("Idle"), hovered, focused, pressed).Gap(1),
		bloom.Row(btn("Run").Glyph("▶").Key(save), btn("Save").Key(save.WithKeys("s")).Mnemonic(true)).Gap(1),
		bloom.Row(btn("Off").Disabled(true), btn("Deploy").Status(feedback.Denied, "no"), btn("Maybe").Key(save).Status(feedback.Unknown, "")).Gap(1),
		bloom.Row(loading, held).Gap(1),
	)
}

func TestVariants(t *testing.T) {
	t.Parallel()

	themes := []struct {
		name string
		sc   style.Scope
	}{
		{"16", style.Default().Scope},
		{"none", style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope},
	}
	for _, th := range themes {
		for _, v := range style.Variants() {
			t.Run(th.name+"-"+v.String(), func(t *testing.T) {
				t.Parallel()
				snapshot.RequireEqual(t, bloom.New().Render(64, 4, states(StylesFor(th.sc, style.Primary, v))))
			})
		}
		t.Run(th.name+"-boxed", func(t *testing.T) {
			t.Parallel()
			snapshot.RequireEqual(t, bloom.New().Render(64, 12, states(BoxedStylesFor(th.sc, style.Primary, style.Outline))))
		})
	}
}

func TestTones(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	rows := make([]bloom.Child, 0, len(style.Variants()))
	for _, v := range style.Variants() {
		var row []bloom.Child
		for _, tn := range style.Tones() {
			row = append(row, NewButton(tn.String()).Styles(StylesFor(sc, tn, v)))
		}
		rows = append(rows, bloom.Row(row...).Gap(1))
	}
	snapshot.RequireEqual(t, bloom.New().Render(80, 5, bloom.Column(rows...)))
}

func TestNarrow(t *testing.T) {
	t.Parallel()

	b := NewButton("Deploy to production").Glyph("▶").Key(key.New("app.deploy", "deploy", "ctrl+d"))
	snapshot.RequireEqual(t, bloom.New().Render(12, 1, b))
}
