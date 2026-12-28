// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig_test

import (
	"fmt"
	"testing"

	"bloomfx.dev/petals/media/fig"
)

// TestStrings checks what each type is written as: for an enum, its first and
// last value, and one past the last.
func TestStrings(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		v    fmt.Stringer
		want string
	}{
		{fig.Text("hi").Wrap(), "hi"},
		{fig.Rules(0), "none"},
		{fig.RuleEqual | fig.RuleHardblank | fig.RuleVEqual | fig.RuleVSuper, "equal|hardblank|v-equal|v-super"},
		{fig.RulePair | 64, "pair|rules(64)"},
		{fig.Random(7), "random(7)"},
		{fig.Order(4), "order(4)"},
		{fig.Forward, "forward"},
		{fig.Inward, "inward"},
		{fig.Merge(0), "merge(0)"},
		{fig.Side(0), "side(0)"},
		{fig.Default, "default"},
		{fig.Universal, "universal"},
		{fig.Universal + 1, "mode(5)"},
		{fig.FontDirection, "font"},
		{fig.RightToLeft, "right-to-left"},
		{fig.RightToLeft + 1, "direction(3)"},
		{fig.Auto, "auto"},
		{fig.Right, "right"},
		{fig.Right + 1, "justify(4)"},
		{fig.LaterOnTop, "later-on-top"},
		{fig.EarlierOnTop, "earlier-on-top"},
		{fig.EarlierOnTop + 1, "stacking(2)"},
		{fig.MergeEqual, "equal"},
		{fig.MergeOverlap, "overlap"},
		{fig.MergeOverlap + 1, "merge(11)"},
		{fig.Earlier, "earlier"},
		{fig.Neither, "neither"},
		{fig.Neither + 1, "side(5)"},
		{fig.KindBlank, "blank"},
		{fig.KindInside, "inside"},
		{fig.KindInside + 1, "kind(5)"},
		{fig.ByColumn, "column"},
		{fig.ByDiagonal, "diagonal"},
		{fig.ByDiagonal + 1, "axis(4)"},
		{fig.ByOccurrence, "occurrence"},
		{fig.ByPosition, "position"},
		{fig.ByPosition + 1, "keying(2)"},
		{fig.Block, "block"},
		{fig.SmallCaps, "small-caps"},
		{fig.SmallCaps + 1, "look(4)"},
		{fig.Steady, "steady"},
		{fig.Flicker, "flicker"},
		{fig.Flicker + 1, "light(4)"},
	} {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("%T: got %q, want %q", tt.v, got, tt.want)
		}
	}
}
