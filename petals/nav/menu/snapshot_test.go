// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package menu

import (
	"slices"
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/feedback"
	"getsteep.dev/steep/snapshot"
)

// The expected frames are steep snapshots in testdata. To write them again,
// run the tests with UPDATE_SNAPSHOTS=true.

func TestLooks(t *testing.T) {
	t.Parallel()

	for name, sc := range depths() {
		for _, tt := range []struct {
			name string
			st   Styles
		}{
			{"bar", StylesFor(sc, Bar, Borderless, false)},
			{"inverted", StylesFor(sc, Inverted, Borderless, false)},
			{"arrow", StylesFor(sc, Arrow, Borderless, false)},
			{"bar-compact", StylesFor(sc, Bar, Borderless, true)},
			{"bordered", StylesFor(sc, Bar, Bordered, false)},
			{"bordered-compact", StylesFor(sc, Inverted, Bordered, true)},
		} {
			t.Run(name+"-"+tt.name, func(t *testing.T) {
				t.Parallel()
				// The highlight is in the submenu, so the item it opened from
				// is marked more softly.
				r := newRig(New(fileItems()...).Styles(tt.st), 56, 13)
				r.openAt(1, 0).keys("s", "right", "m")
				snapshot.RequireEqual(t, r.render(), snapshot.WithSpinners(true))
			})
		}
	}
}

func TestFrames(t *testing.T) {
	t.Parallel()

	many := make([]Item, 30)
	for i := range many {
		many[i].Label = "Item " + strconv.Itoa(i+1)
	}
	borderless := StylesFor(depths()["truecolor"], Bar, Borderless, false)
	apart := borderless
	apart.SubGap = 1
	nested := slices.Clone(many)
	nested[1].Items = many[:3]

	for _, tt := range []struct {
		name string
		m    *Model
		w, h int
		x, y int
		keys []string
	}{
		{"icons", New(
			Heading("File"),
			Item{Label: "Open", Icon: "»"},
			Item{Label: "Pinned", Icon: "◆", Kind: Check, On: true},
			Item{Label: "Rename", Status: feedback.Denied, Why: "needs write"},
			Separator(),
			Item{Label: "Delete", Danger: true},
		), 40, 10, 2, 1, []string{"up"}},
		// There's no room to the right or below, so the menu opens to the
		// left and above, and its submenu to the left too.
		{"corner", New(fileItems()...), 60, 16, 58, 15, []string{"s", "right"}},
		{"corner-borderless", New(fileItems()...).Styles(borderless), 60, 16, 58, 15, []string{"s", "right"}},
		{"gap", New(fileItems()...).Styles(apart), 60, 16, 0, 0, []string{"s", "right"}},
		{"scrolls", New(many...), 24, 8, 0, 0, []string{"end", "up"}},
		{"scrolls-borderless", New(many...).Styles(borderless), 24, 8, 0, 0, []string{"end"}},
		// The submenu opens past the scrollbar.
		{"scrolls-submenu", New(nested...).Styles(borderless), 32, 8, 0, 0, []string{"down", "down", "right"}},
		// The reason and the longest label are cut.
		{"narrow", New(
			Item{Label: "Rename", Status: feedback.Denied, Why: "needs write on this directory"},
			Item{Label: "A label too long for this screen"},
		), 24, 6, 0, 0, []string{"down"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(tt.m, tt.w, tt.h).openAt(tt.x, tt.y).keys(tt.keys...)
			snapshot.RequireEqual(t, r.render(), snapshot.WithSpinners(true))
		})
	}
	t.Run("button", func(t *testing.T) {
		t.Parallel()
		r := newRig(New(fileItems()...), 40, 14)
		r.trigger = bloom.Text("[ More ▾ ]")
		snapshot.RequireEqual(t, r.open().render(), snapshot.WithSpinners(true))
	})
}
