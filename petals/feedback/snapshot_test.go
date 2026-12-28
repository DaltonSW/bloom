// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"fmt"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep/snapshot"
	"github.com/charmbracelet/x/ansi"
)

// The expected frames are steep snapshots in testdata. To write them again,
// run the tests with UPDATE_SNAPSHOTS=true.

// table draws a row for each status, showing it as a footer's hint and as a
// menu's item in st.
func table(st *Styles) bloom.Child {
	del := key.New("app.delete", "delete", "d")
	rows := make([]bloom.Child, 0, numStatuses)
	for _, s := range Statuses() {
		rows = append(rows, bloom.Fixed(1, bloom.Row(
			bloom.Fixed(12, bloom.Text(s.String()).Truncate()),
			bloom.Fixed(14, st.Hint(del, s, "")),
			bloom.Fill(st.Item("Delete secret", s, "")),
		)))
	}
	return bloom.Column(rows...)
}

func TestLooks(t *testing.T) {
	t.Parallel()

	for _, depth := range []style.Depth{style.Depth16, style.DepthNone} {
		sc := style.New(style.Derive(style.Colors{}, depth)).Scope
		for _, look := range []struct {
			name string
			kbd  func(style.Scope, style.State) key.Kbd
		}{{"bare", key.Bare}, {"chips", key.Chips}, {"brackets", key.Brackets}} {
			for _, w := range []int{44, 30} {
				t.Run(fmt.Sprintf("%s-%s-%d", depth, look.name, w), func(t *testing.T) {
					t.Parallel()
					st := StylesFor(sc, look.kbd)
					snapshot.RequireEqual(t, bloom.Render(w, numStatuses, table(&st)))
				})
			}
		}
	}
}

// The tooltip of a marked hint says why its action can't run. That's the
// app's reason, or else what the status means.
func TestHintTooltip(t *testing.T) {
	t.Parallel()

	st := DefaultStyles(style.Default().Scope)
	del := key.New("app.delete", "delete", "d")
	for _, tc := range []struct {
		st       Status
		why      string
		want     string
		wantNone bool
	}{
		{st: Denied, why: "needs delete on secret/", want: "needs delete on secret/"},
		{st: Unavailable, want: Unavailable.Reason()},
		{st: Allowed, why: "never shown", wantNone: true},
	} {
		t.Run(tc.st.String(), func(t *testing.T) {
			t.Parallel()
			r := bloom.New(bloom.WithTooltips(bloom.Tooltips{}))
			hint := st.Hint(del, tc.st, tc.why).TooltipOpen(true)
			out := ansi.Strip(r.Render(40, 4, bloom.Column(bloom.Fixed(1, hint))))
			if tc.wantNone {
				if strings.Contains(out, tc.why) {
					t.Fatalf("an allowed hint shows a tooltip:\n%s", out)
				}
				return
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("tooltip %q not drawn:\n%s", tc.want, out)
			}
		})
	}
}
