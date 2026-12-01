// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"fmt"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep/snapshot"
)

// The frames are steep's snapshots, in testdata: run the tests with
// UPDATE_SNAPSHOTS=true to write them anew.

// looks draws tabs of st in each state worth drawing: focused, with the
// pointer over a tab, and with it over a close mark. Tabs that sit on a
// border are on a box's; tabs laid out down are side by side.
func looks(st TabsStyles) bloom.Child {
	focused := NewTabs(sample()...).Styles(st).Select(1)
	focused.Focus()
	focused.hovered = 0
	closing := NewTabs(sample()...).Styles(st).Select(2)
	closing.closeHovered = 3
	switch st.Look {
	case OnBorder:
		box := func(t *Tabs[string]) bloom.Child {
			return bloom.Box(lipgloss.NewStyle().Border(st.Border), bloom.Text("body")).Edge(bloom.Top, bloom.Start, t)
		}
		return bloom.Column(box(focused), box(closing))
	case Vertical:
		return bloom.Row(focused, closing).Gap(2)
	case Underline, Pill, CompactPill, Folder, Powerline:
	}
	return bloom.Column(focused, closing).Gap(1)
}

func TestTabsLooks(t *testing.T) {
	t.Parallel()

	for depth, sc := range depths() {
		for _, look := range TabsLooks() {
			for _, w := range []int{64, 30} {
				t.Run(fmt.Sprintf("%s-%s-%d", depth, look, w), func(t *testing.T) {
					t.Parallel()
					st := TabsStylesFor(sc, look, style.Primary)
					snapshot.RequireEqual(t, bloom.New().Render(w, 6, looks(st)))
				})
			}
		}
	}
}

// With motion off, the indicator is drawn under the active tab, rather
// than on a layer that glides, and looks the same.
func TestTabsStill(t *testing.T) {
	t.Parallel()

	sc := depths()["truecolor"]
	for _, look := range []TabsLook{Underline, Vertical} {
		t.Run(look.String(), func(t *testing.T) {
			t.Parallel()
			st := TabsStylesFor(sc, look, style.Primary)
			moving := bloom.New().Render(64, 6, looks(st))
			if got := bloom.New().Render(64, 6, looks(still(st))); got != moving {
				t.Fatalf("drawn still:\n%s\nwant as it glides to rest:\n%s", got, moving)
			}
		})
	}
}

// A separator between the tabs, as of an editor's files.
func TestTabsSeparator(t *testing.T) {
	t.Parallel()

	st := TabsStylesFor(depths()["16"], Pill, style.Primary)
	st.Separator, st.Gap = "│", 3
	snapshot.RequireEqual(t, bloom.New().Render(64, 1, NewTabs(sample()...).Styles(st)))
}
