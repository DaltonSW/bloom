// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"slices"
	"strings"
	"testing"
)

// toggle marks the item with key k, or takes its mark off, as pressing space
// on it does.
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

	// Taking the mark off an item takes it off the branches it's in. They
	// then show that only some of what's inside them is marked.
	m.SetExpanded("src/util", true)
	toggle(t, m, "src/util/strings.go")
	wantSelected(t, m, "src/main.go")
	if r := rowOf(t, m, "src"); r.Selected || !r.Partial || r.Inside != 1 {
		t.Fatalf("src: selected %v, partial %v, inside %d", r.Selected, r.Partial, r.Inside)
	}
	if r := rowOf(t, m, "src/util"); r.Selected || r.Partial {
		t.Fatalf("src/util: selected %v, partial %v", r.Selected, r.Partial)
	}

	// Once everything inside is marked again, so are the branches.
	toggle(t, m, "src/util/strings.go")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go")

	// Taking a branch's mark off takes the marks off everything inside it.
	toggle(t, m, "src")
	wantSelected(t, m)
	if r := rowOf(t, m, "src"); r.Partial || r.Inside != 0 {
		t.Fatalf("src: partial %v, inside %d", r.Partial, r.Inside)
	}

	// Marking a partly marked branch marks everything inside it.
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

	// If a branch is marked before its children are known, they are marked
	// once they are.
	m := New(tree()).Selection(SelectMultiple)
	toggle(t, m, "docs")
	src := tree()
	src[1].Children = Items{{Key: "docs/a.md", Text: "a.md"}, {Key: "docs/b.md", Text: "b.md"}}
	m.SetSource(src)
	wantSelected(t, m, "docs", "docs/a.md", "docs/b.md")
}

func TestCascadeSkipsDisabled(t *testing.T) {
	t.Parallel()

	// An item that can't be marked stays unmarked, and doesn't stop its
	// branch from being marked.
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

	// With Cascade off, each item is marked on its own. A branch still
	// counts what's marked inside it.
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

	// With a filter, marking all marks the matches. It leaves out branches
	// shown only for a match, because marking them would mark everything
	// inside them.
	m := New(tree()).Selection(SelectMultiple)
	m.Filter("strings")
	m.SelectAll()
	wantSelected(t, m, "src/util", "src/util/strings.go")

	// A range that includes a branch marks what's inside the branch too.
	m.Filter("").ClearSelection()
	m.SetCursor("src")
	keys(t, m, "shift+down")
	wantSelected(t, m, "src", "src/main.go", "src/util", "src/util/strings.go", "docs")
}

func TestMoveMarkedBranch(t *testing.T) {
	t.Parallel()

	// A marked branch takes what's inside it along, so only the branch's key
	// is moved.
	m := New(tree()).Selection(SelectMultiple).Movable(true)
	toggle(t, m, "src")
	toggle(t, m, "go.mod")
	if got := m.moveKeys("src"); !slices.Equal(got, []string{"src", "go.mod"}) {
		t.Fatalf("moves %q", got)
	}
}
