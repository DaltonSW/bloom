// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package anchor

import (
	"image"
	"testing"

	"bloomfx.dev/bloom/fx"
)

// area is the 30×10 screen the tests place boxes in.
var area = image.Rect(0, 0, 30, 10)

func TestPlace(t *testing.T) {
	t.Parallel()

	rect := func(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
	tests := []struct {
		name   string
		target image.Rectangle
		w, h   int
		side   fx.Direction
		align  Align
		want   image.Point
		placed fx.Direction
		room   image.Point
	}{
		// Room on the side asked for: no flip.
		{"bottom fits", rect(10, 3, 4, 1), 6, 3, fx.Bottom, Start, image.Pt(10, 4), fx.Bottom, image.Pt(30, 6)},
		{"top fits", rect(10, 5, 4, 1), 6, 3, fx.Top, Start, image.Pt(10, 2), fx.Top, image.Pt(30, 5)},
		{"left fits", rect(10, 3, 4, 1), 6, 3, fx.Left, Start, image.Pt(4, 3), fx.Left, image.Pt(10, 10)},
		{"right fits", rect(10, 3, 4, 1), 6, 3, fx.Right, Start, image.Pt(14, 3), fx.Right, image.Pt(16, 10)},

		// No room: the opposite side.
		{"bottom flips up", rect(10, 8, 4, 1), 6, 3, fx.Bottom, Start, image.Pt(10, 5), fx.Top, image.Pt(30, 8)},
		{"top flips down", rect(10, 1, 4, 1), 6, 3, fx.Top, Start, image.Pt(10, 2), fx.Bottom, image.Pt(30, 8)},
		{"left flips right", rect(3, 3, 4, 1), 6, 3, fx.Left, Start, image.Pt(7, 3), fx.Right, image.Pt(23, 10)},
		{"right flips left", rect(22, 3, 4, 1), 6, 3, fx.Right, Start, image.Pt(16, 3), fx.Left, image.Pt(22, 10)},

		// A corner flips each way on its own.
		{"bottom right flips up", rect(10, 8, 4, 1), 6, 3, fx.BottomRight, Start, image.Pt(14, 5), fx.TopRight, image.Pt(16, 8)},
		{"bottom right flips left", rect(22, 3, 4, 1), 6, 3, fx.BottomRight, Start, image.Pt(16, 4), fx.BottomLeft, image.Pt(22, 6)},
		{"bottom right flips both", rect(22, 8, 4, 1), 6, 3, fx.BottomRight, Start, image.Pt(16, 5), fx.TopLeft, image.Pt(22, 8)},
		{"top left flips both", rect(3, 1, 4, 1), 6, 3, fx.TopLeft, Start, image.Pt(7, 2), fx.BottomRight, image.Pt(23, 8)},

		// Room on neither side: the box goes on the side with more room,
		// preferring the one asked for. The room returned is what it has
		// there.
		{"bottom fits nowhere", rect(10, 4, 4, 1), 6, 6, fx.Bottom, Start, image.Pt(10, 5), fx.Bottom, image.Pt(30, 5)},
		{"top fits nowhere", rect(10, 4, 4, 1), 6, 6, fx.Top, Start, image.Pt(10, 5), fx.Bottom, image.Pt(30, 5)},
		{"top fits nowhere, more room", rect(10, 6, 4, 1), 6, 7, fx.Top, Start, image.Pt(10, 0), fx.Top, image.Pt(30, 6)},
		{"right fits nowhere", rect(12, 3, 4, 1), 15, 3, fx.Right, Start, image.Pt(16, 3), fx.Right, image.Pt(14, 10)},
		{"left fits nowhere, more room right", rect(12, 3, 4, 1), 15, 3, fx.Left, Start, image.Pt(16, 3), fx.Right, image.Pt(14, 10)},
		{"left fits nowhere", rect(14, 3, 4, 1), 15, 3, fx.Left, Start, image.Pt(0, 3), fx.Left, image.Pt(14, 10)},
		{"no room at all", rect(0, 0, 30, 10), 6, 3, fx.Bottom, Start, image.Pt(0, 7), fx.Bottom, image.Pt(30, 10)},

		// Along the side, the box lines up with the node by align, and is
		// shifted to stay inside the area rather than flipped.
		{"bottom shifted left", rect(26, 3, 4, 1), 6, 3, fx.Bottom, Start, image.Pt(24, 4), fx.Bottom, image.Pt(30, 6)},
		{"bottom center", rect(10, 3, 4, 1), 6, 3, fx.Bottom, Center, image.Pt(9, 4), fx.Bottom, image.Pt(30, 6)},
		{"bottom end", rect(10, 3, 4, 1), 6, 3, fx.Bottom, End, image.Pt(8, 4), fx.Bottom, image.Pt(30, 6)},
		{"right end", rect(10, 3, 4, 4), 6, 3, fx.Right, End, image.Pt(14, 4), fx.Right, image.Pt(16, 10)},
		{"end shifted right", rect(1, 3, 2, 1), 6, 3, fx.Bottom, End, image.Pt(0, 4), fx.Bottom, image.Pt(30, 6)},
	}
	for _, tt := range tests {
		at, placed, room := Place(tt.target, area, image.Pt(tt.w, tt.h), tt.side, image.Point{}, tt.align)
		if at != tt.want || placed != tt.placed || room != tt.room {
			t.Errorf("%s: at %v on side %d with room %v, want %v on side %d with room %v", tt.name, at, placed, room, tt.want, tt.placed, tt.room)
		}
	}
}

func TestPlaceMirrorsOffset(t *testing.T) {
	t.Parallel()

	gap, size := image.Pt(0, 1), image.Pt(6, 3)
	tests := []struct {
		name   string
		target image.Rectangle
		want   image.Point
		placed fx.Direction
	}{
		// A gap of one row below the node is kept above it after a flip.
		{"below", image.Rect(10, 2, 14, 3), image.Pt(10, 4), fx.Bottom},
		{"flipped", image.Rect(10, 7, 14, 8), image.Pt(10, 3), fx.Top},
		// The offset counts toward fitting. The box fits below without it.
		{"offset past the edge", image.Rect(10, 6, 14, 7), image.Pt(10, 2), fx.Top},
	}
	for _, tt := range tests {
		at, placed, _ := Place(tt.target, area, size, fx.Bottom, gap, Start)
		if at != tt.want || placed != tt.placed {
			t.Errorf("%s: at %v on side %d, want %v on side %d", tt.name, at, placed, tt.want, tt.placed)
		}
		// On places the box in the same place, given the side Place chose.
		if got := On(tt.target, area, size, fx.Bottom, placed, gap, Start); got != tt.want {
			t.Errorf("%s: On placed it at %v, want %v", tt.name, got, tt.want)
		}
	}

	// On does not flip back a box that no longer fits where it was put.
	if got, want := On(image.Rect(10, 1, 14, 2), area, size, fx.Bottom, fx.Top, gap, Start), image.Pt(10, 0); got != want {
		t.Errorf("On flipped back: at %v, want %v", got, want)
	}
}

func TestArrow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		box, target image.Rectangle
		side        fx.Direction
		at          image.Point
		ok          bool
		stem        image.Rectangle
		tip         image.Point
	}{
		{"below, a row apart", rect(8, 5, 8, 3), rect(10, 3, 4, 1), fx.Bottom, image.Pt(11, 5), true, rect(11, 4, 1, 1), image.Pt(11, 4)},
		{"above, two rows apart", rect(8, 1, 8, 3), rect(10, 6, 4, 1), fx.Top, image.Pt(11, 3), true, rect(11, 4, 1, 2), image.Pt(11, 5)},
		{"right, two columns apart", rect(6, 1, 6, 7), rect(2, 3, 2, 2), fx.Right, image.Pt(6, 3), true, rect(4, 3, 2, 1), image.Pt(4, 3)},
		{"against target", rect(8, 4, 8, 3), rect(10, 3, 4, 1), fx.Bottom, image.Pt(11, 4), true, image.Rectangle{}, image.Point{}},
		{"beside a corner", rect(4, 5, 8, 3), rect(3, 3, 2, 1), fx.Bottom, image.Pt(5, 5), true, image.Rectangle{}, image.Point{}},
		{"past the corner", rect(4, 5, 8, 3), rect(2, 3, 2, 1), fx.Bottom, image.Point{}, false, image.Rectangle{}, image.Point{}},
		{"corner side", rect(14, 4, 8, 3), rect(10, 3, 4, 1), fx.BottomRight, image.Point{}, false, image.Rectangle{}, image.Point{}},
		{"too small", rect(10, 5, 2, 3), rect(10, 3, 4, 1), fx.Bottom, image.Point{}, false, image.Rectangle{}, image.Point{}},
		{"over target", rect(8, 2, 8, 3), rect(10, 3, 4, 1), fx.Bottom, image.Point{}, false, image.Rectangle{}, image.Point{}},
	}
	for _, tt := range tests {
		at, ok := Arrow(tt.box, tt.target, tt.side)
		if at != tt.at || ok != tt.ok {
			t.Errorf("%s: Arrow = %v, %t, want %v, %t", tt.name, at, ok, tt.at, tt.ok)
			continue
		}
		if !ok {
			continue
		}
		stem := Stem(at, tt.target, tt.side)
		if stem != tt.stem {
			t.Errorf("%s: Stem = %v, want %v", tt.name, stem, tt.stem)
		}
		if !stem.Empty() {
			if tip := Tip(stem, tt.side); tip != tt.tip {
				t.Errorf("%s: Tip = %v, want %v", tt.name, tip, tt.tip)
			}
		}
	}
}
