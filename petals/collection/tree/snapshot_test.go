// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"errors"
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

// project returns a tree with items in many states: expanded branches, a
// branch that's loading, one that failed to load, icons in tones, details
// and hints.
func project() *Model {
	m := New(Items{
		{Key: "bloom", Text: "bloom/", Children: Items{
			{Key: "layer", Text: "layer/", Children: Items{
				{Key: "layer.go", Text: "layer.go", Hint: "4.1K"},
				{Key: "stack.go", Text: "stack.go", Hint: "2.0K"},
			}},
			{Key: "focus", Text: "focus/", Detail: "(3)", Children: Items{{Key: "focus.go", Text: "focus.go"}}},
			{Key: "cmd", Text: "cmd/", Lazy: true},
			{Key: "vendor", Text: "vendor/", Lazy: true},
		}},
		{Key: "api-1", Text: "api-1", Icon: "●", Tone: style.Success},
		{Key: "api-2", Text: "api-2", Icon: "▲", Tone: style.Warning, Danger: true},
	})
	m.SetExpanded("bloom", true).SetExpanded("layer", true).SetExpanded("cmd", true)
	m.reads["cmd"] = readState{}
	m.Loaded("vendor", errors.New("permission denied"))
	m.SetCursor("layer.go")
	return m
}

func TestLooks(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope // the terminal's own 16 colors
	guides := []struct {
		name   string
		guides Guides
	}{{"square", Square}, {"rounded", Rounded}, {"arrows", ArrowsOnly}, {"indent", IndentOnly}}
	looks := []struct {
		name string
		look Look
	}{{"bar", Bar}, {"inverted", Inverted}, {"arrow", Arrow}}
	for _, g := range guides {
		for _, look := range looks {
			for _, size := range [][2]int{{40, 10}, {16, 5}} {
				name := fmt.Sprintf("%s-%s-%dx%d", g.name, look.name, size[0], size[1])
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					m := project().Styles(StylesFor(sc, g.guides, look.look, Compact))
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
	t.Run("filtering", func(t *testing.T) {
		t.Parallel()
		m := New(files()).Boxed(true).Title("Files").OpenFilter().Filter("gen")
		snapshot.RequireEqual(t, draw(m, 40, 7, -1))
	})
	t.Run("marked", func(t *testing.T) {
		t.Parallel()
		m := New(files()).Styles(StylesFor(sc, Rounded, Bar, Compact)).Selection(SelectMultiple).
			SetSelected("src/main.go", "src/gen/types.go", "go.mod")
		m.SetExpanded("src", true)
		snapshot.RequireEqual(t, draw(m, 40, 7, -1))
	})
	t.Run("comfortable", func(t *testing.T) {
		t.Parallel()
		m := project().Styles(StylesFor(sc, Square, Bar, Comfortable))
		snapshot.RequireEqual(t, draw(m, 40, 12, -1))
	})
	t.Run("no-match", func(t *testing.T) {
		t.Parallel()
		m := New(files()).Boxed(true).Title("Files").NoMatch("No files match").Filter("zzq")
		snapshot.RequireEqual(t, draw(m, 40, 6, -1))
	})
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		m := New(nil).Styles(DefaultStyles(sc)).Empty("No files yet", "a adds one")
		snapshot.RequireEqual(t, draw(m, 30, 3, -1))
	})
	t.Run("narrow", func(t *testing.T) {
		t.Parallel()
		// The detail is cut first, then the text. The hint keeps its space.
		m := project().Styles(DefaultStyles(sc))
		snapshot.RequireEqual(t, draw(m, 18, 9, -1))
	})
	t.Run("no-color", func(t *testing.T) {
		t.Parallel()
		none := style.New(style.Derive(style.Colors{}, style.DepthNone))
		m := project().Boxed(true).Title("Project").Selection(SelectMultiple).
			SetSelected("stack.go")
		snapshot.RequireEqual(t, drawOn(none, m, 40, 12, -1))
	})
}
