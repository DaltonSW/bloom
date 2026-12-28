// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"fmt"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep/snapshot"
)

// These tests compare frames with steep's snapshots in testdata. Run them
// with UPDATE_SNAPSHOTS=true to write new snapshots.

// draw draws m at w×h in a Root. If hoverY isn't negative, the pointer is
// over the row there.
func draw(m *Model[*svc], w, h, hoverY int) string { return drawOn(style.Default(), m, w, h, hoverY) }

// drawOn is like draw, but in theme t.
func drawOn(t *style.Theme, m *Model[*svc], w, h, hoverY int) string {
	r := bloom.New(bloom.WithTheme(t))
	r.Render(w, h, m)
	if hoverY >= 0 {
		r.Update(tea.MouseMotionMsg{X: w / 2, Y: hoverY})
	}
	return r.Render(w, h, m)
}

func TestLooks(t *testing.T) {
	t.Parallel()

	variants := []struct {
		name string
		set  func(*Model[*svc]) *Model[*svc]
	}{
		{"plain", func(m *Model[*svc]) *Model[*svc] { return m }},
		{"zebra", func(m *Model[*svc]) *Model[*svc] { return m.Zebra(true) }},
		{"ruled", func(m *Model[*svc]) *Model[*svc] { return m.Ruled(true) }},
		{"borderless", func(m *Model[*svc]) *Model[*svc] { return m.Borderless(true) }},
	}
	for _, look := range []struct {
		name string
		look Look
	}{{"bar", Bar}, {"inverted", Inverted}, {"arrow", Arrow}} {
		for _, v := range variants {
			for _, size := range [][2]int{{60, 10}, {26, 6}} {
				name := fmt.Sprintf("%s-%s-%dx%d", look.name, v.name, size[0], size[1])
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					m := v.set(newTable().Look(look.look)).Selection(SelectMultiple).
						SetSelected("auth-service").Footer(true)
					m.Collection().Step(1) // onto auth-service, which is marked
					snapshot.RequireEqual(t, draw(m, size[0], size[1], 4))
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
	t.Run("cell-cursor", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).Cursor(CursorCell).SetCursorColumn(2)
		snapshot.RequireEqual(t, draw(m, 60, 8, -1))
	})
	t.Run("scrolled", func(t *testing.T) {
		t.Parallel()
		// The name stays pinned while the other columns scroll to the cell cursor,
		// and marks show which side has more.
		m := newTable().Styles(DefaultStyles(sc)).Ruled(true).Cursor(CursorCell).SetCursorColumn(4)
		snapshot.RequireEqual(t, draw(m, 26, 8, -1))
	})
	t.Run("sorted", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).SortBy(4, true)
		snapshot.RequireEqual(t, draw(m, 60, 8, -1))
	})
	t.Run("groups", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).GroupBy(func(s *svc) string { return s.Region })
		snapshot.RequireEqual(t, draw(m, 60, 12, -1))
	})
	t.Run("folded", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).Selection(SelectMultiple).Footer(true).
			GroupBy(func(s *svc) string { return s.Region }).Fold("eu-west", true).SetSelected("notifier")
		snapshot.RequireEqual(t, draw(m, 60, 12, -1))
	})
	t.Run("joined", func(t *testing.T) {
		t.Parallel()
		// The lines join the box at the header, at the footer, and between the
		// columns. The lines between columns continue down to the footer.
		m := newTable().Styles(DefaultStyles(sc)).Ruled(true).Zebra(true).Boxed(true).Joined(true).Footer(true)
		snapshot.RequireEqual(t, draw(m, 60, 14, -1))
	})
	t.Run("joined-titled", func(t *testing.T) {
		t.Parallel()
		// The joins leave room around the title and the count on the border.
		m := newTable().Styles(DefaultStyles(sc)).Ruled(true).Boxed(true).Joined(true).Title("Running services").
			Selection(SelectMultiple).SetSelected("notifier").Footer(true)
		snapshot.RequireEqual(t, draw(m, 60, 14, -1))
	})
	t.Run("filter", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).Boxed(true).Title("Services").Footer(true).OpenFilter().Filter("ri")
		snapshot.RequireEqual(t, draw(m, 60, 10, -1))
	})
	t.Run("editing", func(t *testing.T) {
		t.Parallel()
		m := newTable().Styles(DefaultStyles(sc)).Cursor(CursorCell).SetCursorColumn(2)
		m.Edit()
		snapshot.RequireEqual(t, draw(m, 60, 8, -1))
	})
	t.Run("loading", func(t *testing.T) {
		t.Parallel()
		m := New(columns()...).Styles(DefaultStyles(sc)).Boxed(true).Title("Services").Footer(true)
		m.Loading(true)
		snapshot.RequireEqual(t, draw(m, 50, 9, -1))
	})
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		m := New(columns()...).Styles(DefaultStyles(sc)).Empty("No services yet", "a adds one")
		snapshot.RequireEqual(t, draw(m, 50, 5, -1))
	})
	t.Run("no-color", func(t *testing.T) {
		t.Parallel()
		none := style.New(style.Derive(style.Colors{}, style.DepthNone))
		m := newTable().Ruled(true).Zebra(true).Boxed(true).Title("Services").
			Selection(SelectMultiple).SetSelected("api-gateway").Cursor(CursorCell).SetCursorColumn(1).Footer(true)
		snapshot.RequireEqual(t, drawOn(none, m, 60, 12, -1))
	})
}
