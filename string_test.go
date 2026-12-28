// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"fmt"
	"testing"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/flex"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"charm.land/lipgloss/v2"
)

// TestStrings checks the string form of each type. For an enum, it checks
// the first and last values, and one past the last.
func TestStrings(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		v    fmt.Stringer
		want string
	}{
		{Text("a\x1b[1mb\nc"), "a\x1b[1mb\nc"},
		{Text("a\nb").Truncate().Style(lipgloss.NewStyle().Bold(true).Width(1)), "a b"},
		{Marquee("a\nb", 0.5).Gap(" - "), "a b"},
		{Size{W: 80, H: 24}, "80x24"},
		{Pos{Line: 3, Col: 14}, "3:14"},
		{Range{Anchor: Pos{Line: 3, Col: 14}, Head: Pos{Line: 1}}, "3:14-1:0"},
		{Range{Anchor: Pos{Line: 1}, Head: Pos{Line: 1}, EndOfRow: true}, "1:0 end-of-row"},
		{ViewportPos{Line: 120, Row: 2, X: 3}, "120:2:3"},
		{ViewportEnd, "end"},
		{Stretch, "stretch"},
		{End, "end"},
		{End + 1, "align(4)"},
		{WrapNone, "none"},
		{WrapChars, "chars"},
		{WrapChars + 1, "wrap(3)"},
		{TipDefault, "default"},
		{TipOff, "off"},
		{TipOff + 1, "tip(6)"},
		{Direction(0), "default"},
		{BottomRight, "bottom-right"},
		{BottomRight + 1, "direction(9)"},
		{flex.Start, "start"},
		{flex.SpaceEvenly, "space-evenly"},
		{flex.SpaceEvenly + 1, "justify(6)"},
		{flex.ShrinkByBasis, "by-basis"},
		{flex.ShrinkFromEnd, "from-end"},
		{flex.ShrinkFromEnd + 1, "shrinking(2)"},
		{anim.Full, "full"},
		{anim.Off, "off"},
		{anim.Off + 1, "motion(3)"},
		{on.Kind(0), "kind(0)"},
		{on.KindClick, "click"},
		{on.KindMouse, "mouse"},
		{on.KindMouse + 1, "kind(12)"},
		{key.NoMatch, "none"},
		{key.Full, "full"},
		{key.Full + 1, "match(3)"},
		{key.CaptureNone, "none"},
		{key.CaptureAll, "all"},
		{key.CaptureAll + 1, "capture(3)"},
	} {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("%T: got %q, want %q", tt.v, got, tt.want)
		}
	}
}
