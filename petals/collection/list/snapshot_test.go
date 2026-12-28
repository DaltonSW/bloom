// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"fmt"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep/snapshot"
)

// The expected frames are steep snapshots in testdata. To rewrite them, run
// the tests with UPDATE_SNAPSHOTS=true.

// draw draws m at w×h in a Root. The pointer hovers the row at hoverY,
// unless hoverY is negative.
func draw(m *Model, w, h, hoverY int) string { return drawOn(style.Default(), m, w, h, hoverY) }

// drawOn is like draw, with theme t.
func drawOn(t *style.Theme, m *Model, w, h, hoverY int) string {
	r := bloom.New(bloom.WithTheme(t))
	r.Render(w, h, m)
	if hoverY >= 0 {
		r.Update(tea.MouseMotionMsg{X: w / 2, Y: hoverY})
	}
	return r.Render(w, h, m)
}

func TestLooks(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope // the terminal's own 16 colors
	for _, look := range []struct {
		name string
		look Look
	}{{"bar", Bar}, {"inverted", Inverted}, {"arrow", Arrow}} {
		for _, density := range []struct {
			name    string
			density Density
		}{{"compact", Compact}, {"comfortable", Comfortable}} {
			for _, lines := range []int{1, 2} {
				for _, size := range [][2]int{{40, 12}, {18, 5}} {
					name := fmt.Sprintf("%s-%s-%dline-%dx%d", look.name, density.name, lines, size[0], size[1])
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						m := New(services()).Styles(StylesFor(sc, look.look, density.density)).DetailLines(lines - 1)
						m.Collection().Step(1) // onto apps-router, with its badge
						snapshot.RequireEqual(t, draw(m, size[0], size[1], 1))
						m.Blur()
						snapshot.RequireEqual(t, draw(m, size[0], size[1], -1), snapshot.WithSuffix("blurred"))
					})
				}
			}
		}
	}
}

func TestStates(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	t.Run("filtering", func(t *testing.T) {
		t.Parallel()
		m := New(services()).Boxed(true).Title("Services").Selection(SelectMultiple).
			SetSelected("gw", "router").OpenFilter().Filter("ap")
		snapshot.RequireEqual(t, draw(m, 40, 9, -1))
	})
	t.Run("no-match", func(t *testing.T) {
		t.Parallel()
		m := New(services()).Boxed(true).Title("Services").NoMatch("No services match").Filter("zzq")
		snapshot.RequireEqual(t, draw(m, 40, 6, -1))
	})
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		m := New(nil).Styles(DefaultStyles(sc)).Empty("No services yet", "a adds one")
		snapshot.RequireEqual(t, draw(m, 30, 3, -1))
	})
	t.Run("title", func(t *testing.T) {
		t.Parallel()
		// Without a frame, the title and the count go on a line of their own.
		m := New(services()).Styles(DefaultStyles(sc)).Title("Services").Selection(SelectMultiple).SetSelected("gw")
		snapshot.RequireEqual(t, draw(m, 40, 7, -1))
	})
	t.Run("single", func(t *testing.T) {
		t.Parallel()
		m := New(services()).Styles(DefaultStyles(sc)).Selection(SelectSingle).SetSelected("ledger")
		snapshot.RequireEqual(t, draw(m, 40, 5, -1))
	})
	t.Run("narrow", func(t *testing.T) {
		t.Parallel()
		// The detail is cut first, then the title. The hint keeps its space.
		m := New(services()).Styles(DefaultStyles(sc))
		snapshot.RequireEqual(t, draw(m, 22, 4, -1))
	})
	t.Run("detail-lines", func(t *testing.T) {
		t.Parallel()
		// The detail is wrapped under the title to at most two lines, and
		// the rest is cut.
		m := New(Items{
			{Key: "n", Title: "notifier", Hint: "v2.1.0", Detail: "degraded: three of five replicas ready, two crash looping on a missing secret"},
			{Key: "s", Title: "search-index", Detail: "ok"},
			{Key: "w", Title: "web"},
		}).Styles(DefaultStyles(sc)).DetailLines(2)
		snapshot.RequireEqual(t, draw(m, 32, 6, -1))
	})
	t.Run("no-color", func(t *testing.T) {
		t.Parallel()
		none := style.New(style.Derive(style.Colors{}, style.DepthNone))
		m := New(services()).Boxed(true).Title("Services").
			Selection(SelectMultiple).SetSelected("gw").Filter("a")
		snapshot.RequireEqual(t, drawOn(none, m, 40, 9, -1))
	})
}
