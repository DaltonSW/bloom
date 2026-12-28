// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"fmt"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep/snapshot"
)

// The expected frames are steep snapshots in testdata. To write them again,
// run the tests with UPDATE_SNAPSHOTS=true.

// gallery shows a toast of each kind on s: one whose second line wraps, an
// error that's counted up, one that's loading, and one with actions. Some of
// their time has run out. If focused is set, the last one has the focus.
func gallery(s *Stack, c *clock, focused bool) *bloom.Root {
	s.Max(0)
	s.Show(Success("Deployed web-api to staging").Detail("v2.14.0 · 3 replicas healthy, 0 restarts"))
	s.Show(Error("Connection lost").Detail("retrying in 5s"))
	s.Show(Error("Connection lost").Detail("retrying in 5s"))
	s.Show(Loading("Publishing release").Detail("uploading 4 of 7 artifacts"))
	s.Show(Neutral("3 files moved to trash").Action("Undo", key.New("t.undo", "undo", "u"), nil))
	c.add(2500 * time.Millisecond)
	f := &bloom.Focus{}
	r := bloom.New(bloom.WithFocus(f))
	s.Focus(f)
	if focused {
		r.Render(1, 1, s.Attach(nil)) // draw a frame for the focus to move in
		s.Enter()
	}
	return r
}

func TestVariants(t *testing.T) {
	t.Parallel()

	for _, depth := range []style.Depth{style.Depth16, style.DepthNone} {
		for _, v := range []Variant{Card, Bar, Pill} {
			for _, w := range []int{60, 40} {
				for _, focused := range []bool{false, true} {
					name := fmt.Sprintf("%s-%s-%d", depth, v, w)
					if focused {
						name += "-focused"
					}
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						c := &clock{t: time.Unix(1_700_000_000, 0)}
						s := New(bloom.New()).Styles(StylesFor(still(depth), v))
						s.now = c.now
						r := gallery(s, c, focused)
						snapshot.RequireEqual(t, r.Render(w, 30, s.Attach(bloom.Text("page"))))
					})
				}
			}
		}
	}
}
