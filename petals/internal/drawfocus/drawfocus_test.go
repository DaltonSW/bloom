// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package drawfocus

import (
	"testing"

	"bloomfx.dev/bloom"
	"charm.land/lipgloss/v2"
)

func TestShown(t *testing.T) {
	t.Parallel()

	var focus, shared bloom.Focus
	var got [4]bool
	part := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		got = [4]bool{
			Shown(ctx, true, nil), Shown(ctx, false, nil),
			Shown(ctx, true, &shared), Shown(ctx, false, &shared),
		}
		return bloom.Text("x")
	})
	tree := bloom.Box(lipgloss.NewStyle(), part).ID("pane").Focusable()
	r := bloom.New(bloom.WithFocus(&focus))

	r.Render(4, 1, tree)
	if want := [4]bool{false, false, true, false}; got != want {
		t.Fatalf("pane unfocused: %v, want %v", got, want)
	}
	focus.Set("pane")
	r.Render(4, 1, tree)
	if want := [4]bool{true, false, true, false}; got != want {
		t.Fatalf("pane focused: %v, want %v", got, want)
	}
	// With no node around it that can take the focus, the petal is drawn as
	// it says it is.
	bloom.Render(4, 1, part)
	if want := [4]bool{true, false, true, false}; got != want {
		t.Fatalf("free: %v, want %v", got, want)
	}
}
