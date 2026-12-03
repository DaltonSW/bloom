// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"slices"
	"strings"
	"testing"
)

// toggle marks the item with key k, or takes its mark off, as space on it
// does.
func toggle(t *testing.T, m *Model, k string) {
	t.Helper()
	if !m.SetCursor(k) {
		t.Fatalf("%s isn't shown", k)
	}
	m.Toggle()
}

func wantSelected(t *testing.T, m *Model, want ...string) {
	t.Helper()
	if got := m.Selected(); !slices.Equal(got, want) {
		t.Fatalf("selected %q, want %q", got, want)
	}
}

func rowOf(t *testing.T, m *Model, k string) Row {
	t.Helper()
	j := m.find(k)
	if j < 0 {
		t.Fatalf("%s isn't shown", k)
	}
	return m.Row(j)
}

func TestCascade(t *testing.T) {
	t.Parallel()

	m := New(tree()).Selection(SelectMultiple).SetExpanded("src", true)

	// Marking a branch marks everything inside it, shown or not.
	toggle(t, m, "src")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go")
	if r := rowOf(t, m, "src"); !r.Selected || r.Partial || r.Inside != 3 {
		t.Fatalf("src: selected %v, partial %v, inside %d", r.Selected, r.Partial, r.Inside)
	}

	// Taking the mark off one inside takes it off the branches it's in,
	// which show that only some of what's inside them is marked.
	m.SetExpanded("src/util", true)
	toggle(t, m, "src/util/strings.go")
	wantSelected(t, m, "src/main.go")
	if r := rowOf(t, m, "src"); r.Selected || !r.Partial || r.Inside != 1 {
		t.Fatalf("src: selected %v, partial %v, inside %d", r.Selected, r.Partial, r.Inside)
	}
	if r := rowOf(t, m, "src/util"); r.Selected || r.Partial {
		t.Fatalf("src/util: selected %v, partial %v", r.Selected, r.Partial)
	}

	// Marking the rest marks the branches again.
	toggle(t, m, "src/util/strings.go")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go")

	// Taking a branch's mark off takes off everything's inside it.
	toggle(t, m, "src")
	wantSelected(t, m)
	if r := rowOf(t, m, "src"); r.Partial || r.Inside != 0 {
		t.Fatalf("src: partial %v, inside %d", r.Partial, r.Inside)
	}

	// A partly marked branch, marked, is marked whole.
	toggle(t, m, "src/main.go")
	toggle(t, m, "src")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go")
}

func TestCascadeDrawn(t *testing.T) {
	t.Parallel()

	m := New(tree()).Selection(SelectMultiple).HideScrollbar(true).SetExpanded("src", true)
	m.SetSelected("src/main.go")
	got := plain(m, 30, 6)
	for _, want := range []string{"▾ [-] src", "[x] main.go", "▸ [ ] util"} {
		if !strings.Contains(got, want) {
			t.Fatalf("no %q in:\n%s", want, got)
		}
	}
}

func TestCascadeLater(t *testing.T) {
	t.Parallel()

	// A branch marked before its children are known marks them once they
	// are.
	m := New(tree()).Selection(SelectMultiple)
	toggle(t, m, "docs")
	src := tree()
	src[1].Children = Items{{Key: "docs/a.md", Text: "a.md"}, {Key: "docs/b.md", Text: "b.md"}}
	m.SetSource(src)
	wantSelected(t, m, "docs", "docs/a.md", "docs/b.md")
}

func TestCascadeSkipsDisabled(t *testing.T) {
	t.Parallel()

	// What can't be marked isn't, and doesn't keep its branch from being.
	src := Items{{Key: "a", Text: "a", Children: Items{
		{Key: "a/b", Text: "b"},
		{Key: "a/c", Text: "c", Disabled: true},
	}}}
	m := New(src).Selection(SelectMultiple).SetExpanded("a", true)
	toggle(t, m, "a")
	wantSelected(t, m, "a", "a/b")
	toggle(t, m, "a/b")
	wantSelected(t, m)
	toggle(t, m, "a/b")
	wantSelected(t, m, "a", "a/b")
}

func TestCascadeOff(t *testing.T) {
	t.Parallel()

	// Off, each item is marked on its own, and a branch still counts what's
	// marked inside it.
	m := New(tree()).Selection(SelectMultiple).Cascade(false).SetExpanded("src", true)
	toggle(t, m, "src")
	toggle(t, m, "src/main.go")
	wantSelected(t, m, "src", "src/main.go")
	if r := rowOf(t, m, "src"); r.Partial || r.Inside != 1 {
		t.Fatalf("src: partial %v, inside %d", r.Partial, r.Inside)
	}
}

func TestCascadeRanges(t *testing.T) {
	t.Parallel()

	// Marking all, filtered, marks the matches, not the branches shown only
	// for them, which would mark everything inside them.
	m := New(tree()).Selection(SelectMultiple)
	m.Filter("strings")
	m.SelectAll()
	wantSelected(t, m, "src/util", "src/util/strings.go")

	// A range of marks marks what's inside a branch in it.
	m.Filter("").ClearSelection()
	m.SetCursor("src")
	keys(t, m, "shift+down")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go", "docs")
}

func TestMoveMarkedBranch(t *testing.T) {
	t.Parallel()

	// A marked branch moves with what's inside it, not as well as it.
	m := New(tree()).Selection(SelectMultiple).Movable(true)
	toggle(t, m, "src")
	toggle(t, m, "go.mod")
	if got := m.moveKeys("src"); !slices.Equal(got, []string{"src", "go.mod"}) {
		t.Fatalf("moves %q", got)
	}
}
