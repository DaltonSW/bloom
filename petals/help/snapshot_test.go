// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"fmt"
	"testing"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep/snapshot"
)

// The frames are steep snapshots, stored in testdata. To rewrite them, run
// the tests with UPDATE_SNAPSHOTS=true.

// depths returns the color depths that frames are drawn in: a true color
// theme with its own colors, the terminal's 16 colors, and no color.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).On(style.Surface),
		"16":      style.New(style.Derive(style.Colors{}, style.Depth16)).Scope,
		"nocolor": style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope,
	}
}

var looks = []struct {
	name string
	look Look
}{{"dots", Dots}, {"plain", Plain}, {"chips", Chips}, {"powerline", Powerline}}

func TestLooks(t *testing.T) {
	t.Parallel()

	for depth, sc := range depths() {
		for _, look := range looks {
			for _, w := range []int{100, 48} {
				t.Run(fmt.Sprintf("%s-%s-%d", depth, look.name, w), func(t *testing.T) {
					t.Parallel()
					a := newTestApp(sc, look.look)
					a.annotate(denyDelete)
					snapshot.RequireEqual(t, a.render(w, 3))
				})
			}
		}
	}
}

func TestOverlayFrames(t *testing.T) {
	t.Parallel()

	for depth, sc := range depths() {
		for _, tc := range []struct {
			name   string
			w, h   int
			filter string
		}{
			{name: "wide", w: 72, h: 16},
			{name: "narrow", w: 32, h: 16},
			{name: "filtered", w: 72, h: 16, filter: "de"},
		} {
			t.Run(depth+"-"+tc.name, func(t *testing.T) {
				t.Parallel()
				a := newTestApp(sc, Dots)
				a.annotate(denyDelete)
				a.render(tc.w, tc.h)
				a.run(a.press("?"))
				for _, r := range tc.filter {
					a.render(tc.w, tc.h)
					a.run(a.press(string(r)))
				}
				snapshot.RequireEqual(t, a.render(tc.w, tc.h))
			})
		}
	}
}
