// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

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
func draw(m *Model, w, h, hoverY int) string {
	r := bloom.New()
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
			for _, size := range [][2]int{{32, 8}, {14, 4}} {
				name := fmt.Sprintf("%s-%s-%dx%d", look.name, density.name, size[0], size[1])
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					m := New(fruits()).Styles(StylesFor(sc, look.look, density.density))
					m.Step(2) // onto cherry, past the disabled banana
					snapshot.RequireEqual(t, draw(m, size[0], size[1], 1))
					m.Blur()
					snapshot.RequireEqual(t, draw(m, size[0], size[1], -1), snapshot.WithSuffix("blurred"))
				})
			}
		}
	}
}

func TestStates(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	files := Items{
		{Key: "src", Text: "src", Children: Items{
			{Key: "src/main.go", Text: "main.go"},
			{Key: "src/config.go", Text: "config.go"},
		}},
		{Key: "go.mod", Text: "go.mod"},
		{Key: "LICENSE", Text: "LICENSE", Disabled: true, Reason: "read only"},
		{Key: "rm", Text: "remove everything", Danger: true},
	}
	t.Run("tree", func(t *testing.T) {
		t.Parallel()
		m := New(files).Styles(DefaultStyles(sc)).SetExpanded("src", true)
		snapshot.RequireEqual(t, draw(m, 32, 7, -1))
	})
	t.Run("filter", func(t *testing.T) {
		t.Parallel()
		m := New(files).Styles(DefaultStyles(sc)).Filter("cfg")
		snapshot.RequireEqual(t, draw(m, 32, 4, -1))
	})
	t.Run("multiple", func(t *testing.T) {
		t.Parallel()
		m := New(files).Styles(DefaultStyles(sc)).Selection(SelectMultiple).SetSelected("go.mod", "rm")
		snapshot.RequireEqual(t, draw(m, 32, 5, -1))
	})
	t.Run("single", func(t *testing.T) {
		t.Parallel()
		m := New(files).Styles(DefaultStyles(sc)).Selection(SelectSingle).SetSelected("go.mod")
		snapshot.RequireEqual(t, draw(m, 32, 5, -1))
	})
	t.Run("scrolled", func(t *testing.T) {
		t.Parallel()
		m := New(Strings("one", "two", "three", "four", "five", "six", "seven", "eight")).Styles(DefaultStyles(sc))
		m.End()
		snapshot.RequireEqual(t, draw(m, 16, 4, -1))
	})
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		m := New(files).Styles(DefaultStyles(sc)).Filter("zzz").Empty("no matches")
		snapshot.RequireEqual(t, draw(m, 20, 2, -1))
	})
	t.Run("no-color", func(t *testing.T) {
		t.Parallel()
		m := New(fruits()).Styles(DefaultStyles(style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope))
		m.Step(2)
		snapshot.RequireEqual(t, draw(m, 32, 6, -1))
	})
}
