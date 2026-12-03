// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"getsteep.dev/steep/snapshot"
)

// The frames are steep's snapshots, in testdata: run the tests with
// UPDATE_SNAPSHOTS=true to write them anew.

// fields lays out a select in each state worth drawing, a row each, in st:
// picked, focused, with nothing picked, clearable, blocked by its status,
// disabled, and required with its error showing.
func fields(st SelectStyles) bloom.Child {
	var f bloom.Focus
	sel := func(label string) *Select[string] {
		s := New(regions()...).Styles(st).Label(label).FocusFrom(&f)
		s.SetValue("eu-west-1")
		return s
	}
	focused := sel("Focused")
	f.Set(focused.ID())
	empty := sel("Empty").Clear()
	required := sel("Required").Clear().Required(true)
	required.Check()
	rows := []bloom.Child{
		sel("Picked"),
		focused,
		empty,
		sel("Clearable").Clearable(true),
		sel("Status").Status(feedback.Denied, "needs a paid plan"),
		sel("Disabled").Disabled(true),
		required,
	}
	for i, r := range rows {
		rows[i] = bloom.Auto(r)
	}
	return bloom.Column(rows...).Gap(1)
}

func TestLooks(t *testing.T) {
	t.Parallel()

	looks := []struct {
		name string
		look Look
	}{{"inset", Inset}, {"boxed", Boxed}, {"underline", Underline}, {"inline", Inline}}
	for name, sc := range depths() {
		for _, look := range looks {
			t.Run(name+"-"+look.name, func(t *testing.T) {
				t.Parallel()
				snapshot.RequireEqual(t, bloom.New().Render(36, 28, fields(SelectStylesFor(sc, look.look))))
			})
		}
	}
}

// opened draws s open in a w×h screen, its field at row y, after keys.
func opened(t *testing.T, s *Select[string], w, h, y int, keys ...string) string {
	t.Helper()
	r := newRig(s, w, h, y)
	r.key("enter")
	for _, k := range keys {
		r.key(k)
	}
	if !s.IsOpen() {
		t.Fatal("menu closed")
	}
	return r.ui.Render(w, h, r.layout())
}

func TestMenu(t *testing.T) {
	t.Parallel()

	for name, sc := range depths() {
		t.Run(name+"-preview", func(t *testing.T) {
			t.Parallel()
			// Moved off the value picked, the field previews Dublin, whose
			// hint shows under the options, and the menu says how to put
			// the value back.
			s := New(regions()...).Styles(DefaultSelectStyles(sc)).Preview(true)
			s.SetValue("eu-central-1")
			snapshot.RequireEqual(t, opened(t, s, 40, 16, 1, "up"))
		})
	}
	t.Run("typed", func(t *testing.T) {
		t.Parallel()
		// What's typed is on the menu's top edge.
		s := New(regions()...)
		s.SetValue("eu-central-1")
		snapshot.RequireEqual(t, opened(t, s, 40, 16, 1, "m"))
	})
	t.Run("above", func(t *testing.T) {
		t.Parallel()
		// With no room below the field, the menu opens above it.
		s := New(regions()...).Styles(SelectStylesFor(style.Default().Scope, Boxed))
		s.SetValue("ap-south-1")
		snapshot.RequireEqual(t, opened(t, s, 40, 16, 12))
	})
	t.Run("narrow", func(t *testing.T) {
		t.Parallel()
		// Too narrow for the details' column, the labels give way to it,
		// and both are cut with "…".
		s := New(regions()...)
		s.SetValue("eu-central-1")
		r := newRig(s, 20, 14, 0)
		r.layoutW = 14
		r.key("enter")
		snapshot.RequireEqual(t, r.ui.Render(20, 14, r.layout()))
	})
	t.Run("scrolls", func(t *testing.T) {
		t.Parallel()
		// More options than the menu shows scroll, with a scrollbar on its
		// right edge, and the cursor in sight.
		s := New(many(30)...)
		s.SetValue("20")
		snapshot.RequireEqual(t, opened(t, s, 30, 14, 1))
	})
	t.Run("scrolls-shaded", func(t *testing.T) {
		t.Parallel()
		// A menu set apart by its shade has no line to put the scrollbar
		// on, so it goes in a column beside the options.
		s := New(many(30)...).Styles(DefaultSelectStyles(depths()["truecolor"]))
		s.SetValue("20")
		snapshot.RequireEqual(t, opened(t, s, 30, 14, 1))
	})
	for name, sc := range depths() {
		t.Run(name+"-no-scrollbar", func(t *testing.T) {
			t.Parallel()
			s := New(many(30)...).Styles(DefaultSelectStyles(sc)).HideScrollbar(true)
			s.SetValue("20")
			snapshot.RequireEqual(t, opened(t, s, 30, 14, 1))
		})
	}
}

// many returns n options, "Option 1" on.
func many(n int) []Option[string] {
	opts := make([]Option[string], n)
	for i := range opts {
		v := strconv.Itoa(i + 1)
		opts[i] = Option[string]{Value: v, Label: "Option " + v}
	}
	return opts
}

func TestMenuLine(t *testing.T) {
	t.Parallel()
	// The menu draws a line only where its shade doesn't set it apart: at
	// 16 colors or none, or drawn on the overlay layer it floats on.
	for name, sc := range depths() {
		want := name != "truecolor"
		if got := DefaultSelectStyles(sc).Menu.GetBorderTopSize() > 0; got != want {
			t.Errorf("%s: menu has a line = %v, want %v", name, got, want)
		}
	}
	over := depths()["truecolor"].Theme().On(style.Overlay)
	if DefaultSelectStyles(over).Menu.GetBorderTopSize() == 0 {
		t.Error("menu on the overlay layer has no line")
	}
}
