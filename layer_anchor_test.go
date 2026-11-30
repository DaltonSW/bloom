// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"getsteep.dev/steep/snapshot"
	"github.com/charmbracelet/x/ansi"
)

// anchorScene is a 30×10 screen with a 4×1 node "a" at 10,3, and layers
// over it.
func anchorScene(layers ...LayerNode) Child {
	return Overlay(
		Column(Fixed(3, nil), Fixed(1, Row(Fixed(10, nil), Fixed(4, Text("anch")).ID("a")))),
		layers...,
	)
}

func TestAnchorAlign(t *testing.T) {
	t.Parallel()

	tests := []struct {
		side  Direction
		align Align
		want  image.Rectangle
	}{
		{Bottom, Start, image.Rect(10, 4, 12, 5)},
		{Bottom, Center, image.Rect(11, 4, 13, 5)},
		{Bottom, End, image.Rect(12, 4, 14, 5)},
		{Bottom, Stretch, image.Rect(10, 4, 14, 5)},
		{Top, End, image.Rect(12, 2, 14, 3)},
		// Along a side on the left or right, the layer lines up with the
		// node's top and bottom, and a 1 row node is as tall as the layer.
		{Right, End, image.Rect(14, 3, 16, 4)},
		// A corner ignores it.
		{BottomRight, End, image.Rect(14, 4, 16, 5)},
	}
	for _, tt := range tests {
		r := New()
		r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", tt.side).AnchorAlign(tt.align)))
		expectRect(t, r.Frame(), "l", tt.want)
	}

	// Stretch makes the layer at least as long as the side, not shorter.
	r := New()
	r.Render(30, 10, anchorScene(Layer(Text("longer")).ID("l").AnchorTo("a", Bottom).AnchorAlign(Stretch)))
	expectRect(t, r.Frame(), "l", image.Rect(10, 4, 16, 5))
}

func TestAnchorIn(t *testing.T) {
	t.Parallel()

	// The cell at column 2 of the node, as the cursor of a field.
	r := New()
	r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", Bottom).AnchorIn(image.Rect(2, 0, 3, 1))))
	expectRect(t, r.Frame(), "l", image.Rect(12, 4, 14, 5))

	// An empty rectangle is the point at the top-left corner of its cell,
	// which a layer at BottomRight has its corner on, and one flipped to
	// TopLeft, near the screen's bottom right, has its own corner beside.
	point := image.Rectangle{Min: image.Pt(1, 0), Max: image.Pt(1, 0)}
	r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", BottomRight).AnchorIn(point)))
	expectRect(t, r.Frame(), "l", image.Rect(11, 3, 13, 4))
	corner := Overlay(
		Column(Fixed(8, nil), Fixed(1, Row(Fixed(26, nil), Fixed(4, Text("bbbb").ID("b"))))),
		Layer(Text("LLLL\nLL\nLL")).ID("l").AnchorTo("b", BottomRight).AnchorIn(point.Add(image.Pt(1, 0))),
	)
	r.Render(30, 10, corner)
	expectRect(t, r.Frame(), "l", image.Rect(24, 5, 28, 8))

	// A cell of a node in a scroll follows it, and the layer is hidden
	// once that cell is scrolled out of sight, though the node is not.
	lines := make([]Child, 6)
	for i := range lines {
		lines[i] = Text(fmt.Sprintf("line %d", i))
	}
	scene := func(offset int) Child {
		return Overlay(
			Column(Fixed(3, Scroll(Column(lines...).ID("text"), offset))),
			Layer(Text("LL")).ID("l").AnchorTo("text", Right).AnchorIn(image.Rect(5, 2, 6, 3)),
		)
	}
	r.Render(30, 10, scene(0))
	expectRect(t, r.Frame(), "l", image.Rect(6, 2, 8, 3))
	r.Render(30, 10, scene(1))
	expectRect(t, r.Frame(), "l", image.Rect(6, 1, 8, 2))
	r.Render(30, 10, scene(3))
	if got, ok := r.Frame().Rect("l"); ok {
		t.Fatalf("layer anchored to a cell scrolled away shown at %v", got)
	}
}

// TestAnchorShrinksToRoom checks that a layer that fits on neither side of
// its node goes on the side with more room, made as big as the room there,
// so a list in a scroll shows less of itself, and that what is in it reads
// that size.
func TestAnchorShrinksToRoom(t *testing.T) {
	t.Parallel()

	rows := make([]Child, 20)
	for i := range rows {
		rows[i] = Text(fmt.Sprintf("row %02d", i))
	}
	var height int
	list := LayoutFunc(func(ctx Context) Child {
		height = ctx.Height()
		return Scroll(Column(rows...), 0)
	})

	// Below the node, at row 3, are 6 rows; above it, 3.
	r := New()
	got := ansi.Strip(r.Render(30, 10, anchorScene(Layer(list).ID("l").AnchorTo("a", Top))))
	expectRect(t, r.Frame(), "l", image.Rect(10, 4, 16, 10))
	if height != 6 {
		t.Errorf("the list read a height of %d, want 6", height)
	}
	if !strings.Contains(got, "row 05") || strings.Contains(got, "row 06") {
		t.Errorf("the list did not show its first 6 rows:\n%s", got)
	}

	// With a fixed height, too, the layer is no bigger than its room.
	r.Render(30, 10, anchorScene(Layer(list).ID("l").Size(0, 8).AnchorTo("a", Bottom)))
	expectRect(t, r.Frame(), "l", image.Rect(10, 4, 16, 10))
}

func TestLayerMax(t *testing.T) {
	t.Parallel()

	long := Text("a much longer line of text that wraps")
	rows := make([]Child, 20)
	for i := range rows {
		rows[i] = Text(fmt.Sprintf("row %02d", i))
	}
	tests := []struct {
		name  string
		layer LayerNode
		want  image.Rectangle
	}{
		// Short content stays its natural size; long text wraps to the
		// width, and a list is no taller than the height.
		{"short", Layer(Text("short")).Max(12, 3), image.Rect(12, 4, 17, 5)},
		{"wraps", Layer(long).Max(12, 0), image.Rect(9, 3, 21, 7)},
		{"list", Layer(Scroll(Column(rows...), 0)).Max(0, 4), image.Rect(12, 3, 18, 7)},
		// It limits a fixed size, and the room still shrinks it.
		{"size", Layer(Text("x")).Size(20, 2).Max(8, 0), image.Rect(11, 4, 19, 6)},
		{"room", Layer(Scroll(Column(rows...), 0)).AnchorTo("a", Bottom).Max(0, 8), image.Rect(10, 4, 16, 10)},
		// Stretch makes it as long as the side, but no longer than the max.
		{"stretch", Layer(Text("ab")).AnchorTo("a", Bottom).AnchorAlign(Stretch).Max(3, 0), image.Rect(10, 4, 13, 5)},
		// Zero or less is no limit.
		{"none", Layer(Text("short")).Max(-1, 0), image.Rect(12, 4, 17, 5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := New()
			r.Render(30, 10, anchorScene(tt.layer.ID("l")))
			expectRect(t, r.Frame(), "l", tt.want)
		})
	}
}

// TestArrow checks the arrows of anchored layers against steep snapshots:
// run with UPDATE_SNAPSHOTS=true to write them anew.
func TestArrow(t *testing.T) {
	t.Parallel()

	tee := Arrow{Up: "┴", Down: "┬", Left: "┤", Right: "├"}
	stem := tee
	stem.Vertical, stem.Horizontal = "│", "─"
	tri := Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
	triStem := tri
	triStem.Vertical, triStem.Horizontal = "│", "─"
	card := Box(rounded, Text("card body"))
	// at is a 1×1 node "a" at x, y.
	at := func(x, y int) Child {
		return Column(Fixed(y, nil), Fixed(1, Row(Fixed(x, nil), Fixed(1, Text("x").ID("a")))))
	}
	// layer is the card, 13×3, against side of "a", lined up by align, moved
	// by x, y, with arrow a.
	layer := func(side Direction, align Align, x, y int, a Arrow) LayerNode {
		return Layer(card).Size(13, 3).AnchorTo("a", side).AnchorAlign(align).Offset(x, y).Arrow(a)
	}
	tests := []struct {
		name  string
		h     int
		base  Child
		layer LayerNode
	}{
		// A tee on the edge facing the node joins the border.
		{"tee below", 4, at(6, 0), layer(Bottom, Center, 0, 0, tee)},
		// Flipped above the node, near the bottom, on the other edge.
		{"tee above", 4, at(6, 3), layer(Bottom, Center, 0, 0, tee)},
		{"tee right", 4, at(0, 1), layer(Right, Center, 0, 0, tee)},
		{"tee left", 4, at(14, 1), layer(Left, Center, 0, 0, tee)},
		// Beside the layer's corner, in the next cell.
		{"tee corner", 4, at(0, 0), layer(Bottom, Start, 0, 0, tee)},

		// Across a gap, the stem joins the arrow to the node, in its row or
		// column, over what is beneath.
		{"stem below", 5, at(6, 0), layer(Bottom, Center, 0, 1, stem)},
		{"stem right", 5, at(0, 1), layer(Right, Center, 2, 0, stem)},
		// Kept off the layer's corner, the arrow isn't beside the node: no
		// stem.
		{"stem corner", 5, at(0, 0), layer(Bottom, Start, 0, 1, stem)},

		// Outside, the glyph is in the gap next to the node, the edge is
		// whole, and the stem fills the rest of the gap.
		{"outside below", 7, at(6, 0), layer(Bottom, Center, 0, 1, tri)},
		{"outside below stem", 7, at(6, 0), layer(Bottom, Center, 0, 2, triStem)},
		{"outside below no stem", 7, at(6, 0), layer(Bottom, Center, 0, 2, tri)},
		{"outside above", 7, at(6, 4), layer(Top, Center, 0, -1, tri)},
		{"outside right stem", 7, at(0, 1), layer(Right, Center, 2, 0, triStem)},
		{"outside left", 7, at(16, 1), layer(Left, Center, -1, 0, tri)},
		// With no gap, or kept off the layer's corner, it's on the edge.
		{"outside flush", 7, at(6, 0), layer(Bottom, Center, 0, 0, tri)},
		{"outside corner", 7, at(0, 0), layer(Bottom, Start, 0, 1, tri)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			snapshot.RequireEqual(t, Render(20, tt.h, Overlay(tt.base, tt.layer)), snapshot.WithANSI(false))
		})
	}

	// A layer at a corner of its node, or one covering it, draws no arrow.
	for _, scene := range []Child{
		Overlay(at(6, 1), Layer(card).Size(13, 3).AnchorTo("a", BottomRight).Arrow(tee)),
		// No room beside a node filling the screen: over it.
		Overlay(Text("x").ID("a"), Layer(card).Size(13, 3).AnchorTo("a", Bottom).Arrow(tee)),
	} {
		if got := ansi.Strip(Render(20, 4, scene)); strings.ContainsAny(got, "┴┬┤├") {
			t.Errorf("drew an arrow:\n%s", got)
		}
	}
}
