// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"fmt"
	"testing"

	"getsteep.dev/steep/snapshot"
)

// The frames are steep's snapshots, in testdata: run the tests with
// UPDATE_SNAPSHOTS=true to write them anew.

var shapes = []struct {
	name  string
	shape Shape
}{{"dialog", Dialog}, {"sheet", Sheet}, {"inline", Inline}}

// The palette open on its first page, with a page of themes and a mode, in
// each shape, wide and narrow.
func TestFrames(t *testing.T) {
	t.Parallel()

	for depth, sc := range depths() {
		for _, sh := range shapes {
			for _, size := range [][2]int{{80, 20}, {44, 14}} {
				t.Run(fmt.Sprintf("%s-%s-%dx%d", depth, sh.name, size[0], size[1]), func(t *testing.T) {
					t.Parallel()
					r := newRigWith(size[0], size[1], StylesFor(sc, sh.shape))
					r.readOnly = true
					r.p.Mode("@", "go to", goTo(r)).Recent(3)
					withTheme(r)
					r.key(":").typing("sidebar").key("enter")
					r.key(":")
					snapshot.RequireEqual(t, r.render())
				})
			}
		}
	}
}

// The palette's states, in a dialog: a query with matches lit and one
// that can't run, a page with its current choice checked, a load on its
// way, and none matching.
func TestStateFrames(t *testing.T) {
	t.Parallel()

	for depth, sc := range depths() {
		for _, tc := range []struct {
			name string
			do   func(r *rig)
		}{
			{"query", func(r *rig) { r.key(":").typing("de") }},
			{"page", func(r *rig) { r.key(":").typing("theme").key("enter").key("down") }},
			{"loading", func(r *rig) { r.hold = true; r.key(":").typing("/") }},
			{"loaded", func(r *rig) { r.key(":").typing("/a") }},
			{"empty", func(r *rig) { r.key(":").typing("zzz") }},
		} {
			t.Run(depth+"-"+tc.name, func(t *testing.T) {
				t.Parallel()
				r := newRigWith(72, 16, StylesFor(sc, Dialog))
				r.readOnly = true
				s := &search{lines: []string{"alpha one", "beta two", "gamma three"}}
				r.p.Mode("/", "search", s.page)
				withTheme(r)
				tc.do(r)
				snapshot.RequireEqual(t, r.render())
			})
		}
	}
}
