// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
	"getsteep.dev/steep/snapshot"
)

// TestChecklistLooks draws the catalog's two checklists, one running and one
// stopped by a failure. It draws them in each look, at each color depth, at
// two widths.
func TestChecklistLooks(t *testing.T) {
	t.Parallel()

	looks := map[string]ChecklistLook{"plain": ChecklistPlain, "tree": ChecklistTree, "boxed": ChecklistBoxed}
	for name, sc := range spinDepths() {
		for lookName, look := range looks {
			for _, w := range []int{44, 26} {
				t.Run(name+"/"+lookName+"/"+strconv.Itoa(w), func(t *testing.T) {
					t.Parallel()
					st := ChecklistStylesFor(sc, look)
					both := bloom.Column(bloom.Auto(ci(st)), bloom.Fixed(1, nil), bloom.Auto(release(st)))
					snapshot.RequireEqual(t, bloom.New().Render(w, 22, both), snapshot.WithSpinners(true))
				})
			}
		}
	}
}

// TestChecklistCursor draws a focused checklist with its cursor on the
// failed step.
func TestChecklistCursor(t *testing.T) {
	t.Parallel()

	for name, sc := range spinDepths() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := release(ChecklistStylesFor(sc, ChecklistBoxed))
			c.Focus()
			c.cursor = 1
			snapshot.RequireEqual(t, bloom.New().Render(36, 8, c))
		})
	}
}

// TestChecklistScrolled draws an expanded step whose output is taller than
// its viewport, scrolled up from the end. It shows the scrollbar, and the
// lines of the tree beside the output.
func TestChecklistScrolled(t *testing.T) {
	t.Parallel()

	for name, sc := range spinDepths() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := expandedList(sc)
			c.steps[1].at = bloom.ViewportPos{Line: 20}
			snapshot.RequireEqual(t, bloom.New().Render(40, 8, c), snapshot.WithSpinners(true))
		})
	}
}
