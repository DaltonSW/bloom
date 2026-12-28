// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep/snapshot"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// anchorScene returns a tree for a 30×10 screen, with a 4×1 node "a" at 10,3
// and layers over it.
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
		// On the left or right side, the layer lines up with the node's top
		// or bottom. The node is one row tall, like the layer.
		{Right, End, image.Rect(14, 3, 16, 4)},
		// A layer at a corner ignores the alignment.
		{BottomRight, End, image.Rect(14, 4, 16, 5)},
	}
	for _, tt := range tests {
		r := New()
		r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", tt.side).AnchorAlign(tt.align)))
		expectRect(t, r.Frame(), "l", tt.want)
	}

	// Stretch makes the layer at least as long as the side. It never makes
	// the layer shorter.
	r := New()
	r.Render(30, 10, anchorScene(Layer(Text("longer")).ID("l").AnchorTo("a", Bottom).AnchorAlign(Stretch)))
	expectRect(t, r.Frame(), "l", image.Rect(10, 4, 16, 5))
}

func TestAnchorIn(t *testing.T) {
	t.Parallel()

	// The layer is anchored to the cell at column 2 of the node, like a
	// popup at the cursor of a field.
	r := New()
	r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", Bottom).AnchorIn(image.Rect(2, 0, 3, 1))))
	expectRect(t, r.Frame(), "l", image.Rect(12, 4, 14, 5))

	// An empty rectangle is the point at the top-left corner of its cell. A
	// layer at BottomRight has its top-left corner on that point. Near the
	// screen's bottom right, the layer flips to TopLeft and has its
	// bottom-right corner on the point.
	point := image.Rectangle{Min: image.Pt(1, 0), Max: image.Pt(1, 0)}
	r.Render(30, 10, anchorScene(Layer(Text("LL")).ID("l").AnchorTo("a", BottomRight).AnchorIn(point)))
	expectRect(t, r.Frame(), "l", image.Rect(11, 3, 13, 4))
	corner := Overlay(
		Column(Fixed(8, nil), Fixed(1, Row(Fixed(26, nil), Fixed(4, Text("bbbb").ID("b"))))),
		Layer(Text("LLLL\nLL\nLL")).ID("l").AnchorTo("b", BottomRight).AnchorIn(point.Add(image.Pt(1, 0))),
	)
	r.Render(30, 10, corner)
	expectRect(t, r.Frame(), "l", image.Rect(24, 5, 28, 8))

	// The layer follows a cell of a node in a scroll. It is hidden once that
	// cell is scrolled out of sight, even though part of the node is still
	// in sight.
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

// TestAnchorShrinksToRoom checks a layer that fits on neither side of its
// node. It goes on the side with more room and shrinks to fit there, so a
// list in a scroll shows fewer rows. The layer's content reads the
// smaller size.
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

	// There are 6 rows below the node, which is at row 3, and 3 rows
	// above it.
	r := New()
	got := ansi.Strip(r.Render(30, 10, anchorScene(Layer(list).ID("l").AnchorTo("a", Top))))
	expectRect(t, r.Frame(), "l", image.Rect(10, 4, 16, 10))
	if height != 6 {
		t.Errorf("the list read a height of %d, want 6", height)
	}
	if !strings.Contains(got, "row 05") || strings.Contains(got, "row 06") {
		t.Errorf("the list did not show its first 6 rows:\n%s", got)
	}

	// A layer with a fixed height also gets no bigger than its room.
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
		// Short content keeps its natural size. Long text wraps to the
		// width, and a list is no taller than the height.
		{"short", Layer(Text("short")).Max(12, 3), image.Rect(12, 4, 17, 5)},
		{"wraps", Layer(long).Max(12, 0), image.Rect(9, 3, 21, 7)},
		{"list", Layer(Scroll(Column(rows...), 0)).Max(0, 4), image.Rect(12, 3, 18, 7)},
		// Max limits a fixed size, and the layer still shrinks to its room.
		{"size", Layer(Text("x")).Size(20, 2).Max(8, 0), image.Rect(11, 4, 19, 6)},
		{"room", Layer(Scroll(Column(rows...), 0)).AnchorTo("a", Bottom).Max(0, 8), image.Rect(10, 4, 16, 10)},
		// Stretch makes the layer as long as the side, but no longer
		// than Max.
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

// TestArrow checks the arrows of anchored layers against steep snapshots.
// Run it with UPDATE_SNAPSHOTS=true to write the snapshots again.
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
	// layer returns the card, 13×3, on the given side of "a", lined up by
	// align, moved by x, y, and with arrow a.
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
		// Near the bottom, the layer flips above the node, and the tee is on
		// its other edge.
		{"tee above", 4, at(6, 3), layer(Bottom, Center, 0, 0, tee)},
		{"tee right", 4, at(0, 1), layer(Right, Center, 0, 0, tee)},
		{"tee left", 4, at(14, 1), layer(Left, Center, 0, 0, tee)},
		// The node is beside the layer's corner, so the tee goes in the
		// next cell.
		{"tee corner", 4, at(0, 0), layer(Bottom, Start, 0, 0, tee)},

		// Across a gap, the stem joins the arrow to the node. It runs in the
		// arrow's row or column, over what is beneath.
		{"stem below", 5, at(6, 0), layer(Bottom, Center, 0, 1, stem)},
		{"stem right", 5, at(0, 1), layer(Right, Center, 2, 0, stem)},
		// The arrow is kept off the layer's corner, so it isn't in line with
		// the node and has no stem.
		{"stem corner", 5, at(0, 0), layer(Bottom, Start, 0, 1, stem)},

		// With Outside, the glyph is in the gap next to the node, and the
		// layer's edge stays whole. The stem fills the rest of the gap.
		{"outside below", 7, at(6, 0), layer(Bottom, Center, 0, 1, tri)},
		{"outside below stem", 7, at(6, 0), layer(Bottom, Center, 0, 2, triStem)},
		{"outside below no stem", 7, at(6, 0), layer(Bottom, Center, 0, 2, tri)},
		{"outside above", 7, at(6, 4), layer(Top, Center, 0, -1, tri)},
		{"outside right stem", 7, at(0, 1), layer(Right, Center, 2, 0, triStem)},
		{"outside left", 7, at(16, 1), layer(Left, Center, -1, 0, tri)},
		// Without a gap, or when kept off the layer's corner, the arrow is
		// on the edge.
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
		// There is no room beside a node that fills the screen, so the layer
		// covers it.
		Overlay(Text("x").ID("a"), Layer(card).Size(13, 3).AnchorTo("a", Bottom).Arrow(tee)),
	} {
		if got := ansi.Strip(Render(20, 4, scene)); strings.ContainsAny(got, "┴┬┤├") {
			t.Errorf("drew an arrow:\n%s", got)
		}
	}
}

// sizeProbe records the sizes it is laid out at. It shows a long line, which
// wraps, above a last row.
type sizeProbe struct {
	sizes *[]Size
}

func (p sizeProbe) Layout(ctx Context) Child {
	*p.sizes = append(*p.sizes, ctx.Size())
	return Box(rounded, Column(Text(strings.Repeat("word ", 20)), Text("LAST")))
}

func TestLayerFixedWidthFitsHeight(t *testing.T) {
	t.Parallel()
	base := Text(strings.Repeat(strings.Repeat(".", 120)+"\n", 20))
	tests := []struct {
		name  string
		w     int
		want  image.Rectangle
		width int
	}{
		// 100 cells of text wrap to 3 rows in 38, plus "LAST" and borders.
		{"fixed width", 40, image.Rect(40, 7, 80, 13), 40},
		// A width larger than the screen is clamped to it before the height
		// is measured.
		{"clamped width", 200, image.Rect(0, 8, 120, 12), 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var sizes []Size
			f := Solve(120, 20, Overlay(base, Layer(sizeProbe{sizes: &sizes}).Size(tt.w, 0).ID("l")))
			expectRect(t, f, "l", tt.want)
			if len(sizes) == 0 || slices.ContainsFunc(sizes, func(s Size) bool { return s.W != tt.width }) {
				t.Fatalf("laid out at %v; want only width %d", sizes, tt.width)
			}
			if got := Render(120, 20, Overlay(base, Layer(sizeProbe{sizes: &sizes}).Size(tt.w, 0))); !strings.Contains(got, "LAST") {
				t.Fatalf("last row cut off:\n%s", got)
			}
		})
	}
}

func TestLayerFixedHeightMeasuresAtHeight(t *testing.T) {
	t.Parallel()
	var sizes []Size
	f := Solve(120, 20, Overlay(Text("base"), Layer(sizeProbe{sizes: &sizes}).Size(0, 3).ID("l")))
	if r, ok := f.Rect("l"); !ok || r.Dy() != 3 {
		t.Fatalf("layer at %v, in the frame %v; want 3 rows", r, ok)
	}
	if len(sizes) == 0 || slices.ContainsFunc(sizes, func(s Size) bool { return s.H != 3 }) {
		t.Fatalf("laid out at %v; want only height 3", sizes)
	}
}

// TestLayerPlace checks layers placed at rectangles of their overlay. One of
// them was anchored to a node first, which Place undoes.
func TestLayerPlace(t *testing.T) {
	t.Parallel()
	r := New()
	r.Render(20, 10, Overlay(Text("base").ID("base"),
		Layer(Text("window")).ID("window").Place(image.Rect(3, 2, 13, 6)),
		Layer(Text("moved")).ID("moved").AnchorTo("base", Bottom).Place(image.Rect(-2, 8, 6, 12)),
		Layer(Text("natural")).ID("natural").Place(image.Rect(1, 1, 1, 1)),
	))
	expectRect(t, r.Frame(), "window", image.Rect(3, 2, 13, 6))
	expectRect(t, r.Frame(), "moved", image.Rect(-2, 8, 6, 12))
	expectRect(t, r.Frame(), "natural", image.Rect(1, 1, 8, 2))
}

// TestAnchorToEmptyID checks a layer anchored to the empty ID, for example
// to the focus while nothing is focused. The layer is hidden, as for any
// node that is not on screen. It is not placed as if it had no anchor.
func TestAnchorToEmptyID(t *testing.T) {
	t.Parallel()

	got := Debug(10, 3, Overlay(Text("base"), Layer(Text("pop")).AnchorTo("", Bottom)))
	if !strings.Contains(got, "Layer hidden") {
		t.Fatalf("the layer anchored to the empty ID was shown:\n%s", got)
	}
}

func TestAnchorToDirections(t *testing.T) {
	t.Parallel()

	// The anchor is 4×1 at 10,3, and the layer 2×1.
	tests := []struct {
		side Direction
		want image.Point
	}{
		{0, image.Pt(10, 4)}, // the default is Bottom
		{Bottom, image.Pt(10, 4)},
		{Top, image.Pt(10, 2)},
		{Left, image.Pt(8, 3)},
		{Right, image.Pt(14, 3)},
		{TopLeft, image.Pt(8, 2)},
		{TopRight, image.Pt(14, 2)},
		{BottomLeft, image.Pt(8, 4)},
		{BottomRight, image.Pt(14, 4)},
	}
	for _, tt := range tests {
		r := New()
		r.Render(30, 10, Overlay(
			Column(Fixed(3, nil), Fixed(1, Row(Fixed(10, nil), Fixed(4, Text("anch")).ID("a")))),
			Layer(Text("LL")).Size(2, 1).ID("l").AnchorTo("a", tt.side),
		))
		want := image.Rectangle{Min: tt.want, Max: tt.want.Add(image.Pt(2, 1))}
		if got, ok := r.Frame().Rect("l"); !ok || got != want {
			t.Errorf("side %d: layer at %v (%v), want %v", tt.side, got, ok, tt.want)
		}
	}
}

// field returns a one-row overlay with a three-row menu anchored below its
// input. The menu floats if float is true.
func field(float bool) Child {
	menu := Layer(Text("m1\nm2\nm3")).ID("menu").AnchorTo("input", Bottom)
	if float {
		menu = menu.Float()
	}
	return Overlay(Text("input").ID("input"), menu)
}

func TestFloatPastItsOverlay(t *testing.T) {
	t.Parallel()

	tree := func(float bool) Child {
		return Column(Fixed(1, field(float)), Text("one"), Text("two"), Text("three"), Text("four"))
	}

	// Without Float, the menu stays inside its overlay, so it has one row,
	// over the input.
	f := Solve(10, 5, tree(false))
	expectRect(t, f, "menu", image.Rect(0, 0, 2, 1))

	f = Solve(10, 5, tree(true))
	expectRect(t, f, "menu", image.Rect(0, 1, 2, 4))
	// The menu covers what is under it, like any layer.
	want := strings.Join([]string{"input", "m1e", "m2o", "m3ree", "four"}, "\n")
	if got := trimLines(ansi.Strip(Render(10, 5, tree(true)))); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	// The menu flips when it doesn't fit the screen, whatever its
	// overlay's size.
	f = Solve(10, 5, Column(Fixed(4, nil), Fixed(1, field(true))))
	expectRect(t, f, "menu", image.Rect(0, 1, 2, 4))

	if got := Debug(10, 5, tree(true)); !strings.Contains(got, `Layer id="menu" 0,1 2x3 anchorTo="input"/bottom float`) {
		t.Fatalf("debug tree does not show the menu floating:\n%s", got)
	}
}

// dialogTree returns a modal dialog with a field whose menu floats past the
// dialog's bottom edge. A toast declared after the dialog covers the menu.
func dialogTree(l *log, effects bool) Child {
	menu := Layer(Column(
		Text("opt1").ID("opt1").Focusable().On(on.Click(l.add("opt1"))),
		Text("opt2").ID("opt2").Focusable(),
		Text("opt3").ID("opt3").Focusable(),
	)).ID("menu").AnchorTo("input", Bottom).Float().On(on.ClickOutside(l.add("close menu")))
	body := Overlay(Column(Text("title"), Text("input").ID("input").Focusable()), menu)
	dialog := Layer(Box(rounded, body)).ID("dialog").Modal().Anchor(Start, Start).
		On(on.ClickOutside(l.add("close dialog")))
	if effects {
		dialog = dialog.Transition(1, fx.Dim{})
	}
	toast := Layer(Text("TOAST")).Anchor(Start, Start).Offset(3, 5)
	return Overlay(Text(strings.Repeat("base\n", 8)), dialog, toast)
}

func TestFloatInDialog(t *testing.T) {
	t.Parallel()

	for _, effects := range []bool{false, true} {
		var l log
		r := New()
		got := trimLines(ansi.Strip(r.Render(10, 8, dialogTree(&l, effects))))
		// The dialog's box is rows 0 to 3. The menu covers the box's bottom
		// edge and the base below it. The toast, declared after the dialog,
		// covers the menu.
		want := strings.Join([]string{
			"╭─────╮",
			"│title│",
			"│input│",
			"╰opt1─╯",
			"bopt2",
			"bopTOAST",
			"base",
			"base",
		}, "\n")
		if got != want {
			t.Fatalf("effects %v: got:\n%s\nwant:\n%s", effects, got, want)
		}

		f := r.Frame()
		expectRect(t, f, "menu", image.Rect(1, 3, 5, 6))
		if hit := f.Hit(2, 5); len(hit) < 3 || hit[0] != "dialog" || hit[len(hit)-1] != "opt3" {
			t.Fatalf("effects %v: hit %v under the menu, outside the dialog", effects, hit)
		}

		// A click on the menu counts as inside the dialog, even outside the
		// dialog's box.
		r.ClickAt(2, 3)
		expect(t, &l, "opt1")
		// A click on the base closes both the dialog and the menu.
		r.ClickAt(8, 6)
		expect(t, &l, "close dialog", "close menu")

		// Focus inside the dialog's scope reaches the menu.
		var focus Focus
		focus.Push("dialog")
		var order []string
		for range 4 {
			focus.Next(f)
			order = append(order, string(focus.Current()))
		}
		if want := []string{"input", "opt1", "opt2", "opt3"}; strings.Join(order, ",") != strings.Join(want, ",") {
			t.Fatalf("effects %v: focus went %v, want %v", effects, order, want)
		}
	}
}

func TestAnchorInsideFloat(t *testing.T) {
	t.Parallel()

	// The submenu is anchored to an item of a menu that floats past its
	// overlay. The submenu finds the item, even though the item is outside
	// that overlay.
	menu := Overlay(
		Text("sub").ID("item"),
		Layer(Text("submenu")).ID("submenu").AnchorTo("item", Right).Float(),
	)
	tree := Column(Fixed(1, Overlay(
		Text("input").ID("input"),
		Layer(Column(Text("first"), menu)).ID("menu").AnchorTo("input", Bottom).Float(),
	)))
	f := Solve(20, 5, tree)
	expectRect(t, f, "item", image.Rect(0, 2, 5, 3))
	expectRect(t, f, "submenu", image.Rect(5, 2, 12, 3))

	// A node in a layer that floats off screen can't be used as an anchor.
	f = Solve(20, 5, Overlay(
		Overlay(Text(""), Layer(Text("item").ID("item")).Anchor(Start, Start).Offset(100, 0).Float()),
		Layer(Text("tip")).ID("tip").AnchorTo("item", Right),
	))
	if r, ok := f.Rect("tip"); ok {
		t.Fatalf("tip at %v, though its anchor is off screen", r)
	}
}

func TestLayerPresence(t *testing.T) {
	t.Parallel()
	p := anim.NewPresence()
	r := New()
	tree := func() Child {
		return Overlay(Text("base").ID("base"), Layer(Text("dialog").ID("child")).ID("layer").Modal().Backdrop(fx.Dim{}).Shadow(1, 1, fx.Dim{}).Presence(p, fx.Fade{}))
	}
	base := r.Render(12, 3, Text("base").ID("base"))
	if got := r.Render(12, 3, tree()); got != base {
		t.Fatalf("hidden layer changed rendering: %q", got)
	}
	for _, id := range []ID{"child", "layer"} {
		if _, ok := r.Frame().Rect(id); ok {
			t.Fatalf("hidden %s has entry", id)
		}
	}
	if hit, _ := r.Frame().hit(image.Pt(1, 1), -1); hit < 0 || r.Frame().entries[hit].id != "base" {
		t.Fatal("hidden layer took hit")
	}
	p.Show()
	r.Render(12, 3, tree())
	if _, ok := r.Frame().Rect("layer"); !ok {
		t.Fatal("visible layer missing")
	}
	p.Hide()
	r.Render(12, 3, tree())
	if _, ok := r.Frame().Rect("layer"); !ok {
		t.Fatal("exiting layer omitted before presence finished")
	}
	p = anim.NewPresence()
	r.Render(12, 3, tree())
	if _, ok := r.Frame().Rect("layer"); ok {
		t.Fatal("hidden layer cached as visible")
	}
}

// progress is an effect that records the progress it was last applied with.
// It holds -1 until it is applied.
type progress struct{ t *float64 }

func newProgress() progress { t := -1.0; return progress{t: &t} }

func (p progress) Apply(_ *canvas.Surface, t float64) { *p.t = t }

func (p progress) take() float64 { t := *p.t; *p.t = -1; return t }

// presenceRoot returns a root with a clock of its own, and a function that
// moves the clock on.
func presenceRoot() (r *Root, wait func(time.Duration)) {
	now := time.Unix(1, 0)
	r = New(WithClock(func() time.Time { return now }))
	return r, func(d time.Duration) { now = now.Add(d) }
}

func TestLayerEnterExit(t *testing.T) {
	setMotion(t, anim.Full)

	in, out := newProgress(), newProgress()
	r, wait := presenceRoot()
	view := func(open bool, layers ...LayerNode) string {
		if open {
			layers = append(layers, Layer(Text("dialog")).ID("d").Enter(linear, in).Exit(linear, out))
		}
		r.Update("msg") // a frame follows each message
		return r.Render(20, 3, Overlay(Text("base"), layers...))
	}

	// On the first frame, the layer is shown at once.
	view(true)
	if got := in.take(); got != -1 {
		t.Fatalf("entered on the first frame, at %v", got)
	}
	// When the layer is gone from the tree, it is still drawn until its
	// exit ends.
	if s := view(false); !strings.Contains(s, "dialog") {
		t.Fatalf("not drawn as it exits:\n%s", s)
	}
	if got := out.take(); got != 1 {
		t.Fatalf("exiting at %v, want 1", got)
	}
	wait(time.Second / 2)
	view(false)
	if got := out.take(); got != 0.5 {
		t.Fatalf("exiting at %v, want 0.5", got)
	}
	wait(time.Second)
	if s := view(false); strings.Contains(s, "dialog") || out.take() != -1 {
		t.Fatalf("still exiting once out:\n%s", s)
	}
	if r.r.presence.running || r.Update(layoutFrameMsg{root: r}) != nil {
		t.Fatal("asked for a frame once out")
	}

	// When the layer is back in the tree, it enters again, and more frames
	// are asked for.
	view(true)
	if got := in.take(); got != 0 {
		t.Fatalf("entering at %v, want 0", got)
	}
	wait(time.Second / 4)
	view(true)
	if got := in.take(); got != 0.25 {
		t.Fatalf("entering at %v, want 0.25", got)
	}
	if !r.r.presence.running || r.Update(layoutFrameMsg{root: r}) == nil {
		t.Fatal("no frame asked for while entering")
	}

	// A layer removed partway in exits from that point. A layer added back
	// partway out enters from that point.
	view(false)
	if got := out.take(); got != 0.25 {
		t.Fatalf("exiting from %v, want 0.25", got)
	}
	wait(time.Second / 8)
	view(false)
	left := out.take()
	if left >= 0.25 || left <= 0 {
		t.Fatalf("exiting at %v", left)
	}
	view(true)
	if got := in.take(); got != left {
		t.Fatalf("came back from %v, want %v", got, left)
	}
	wait(time.Second)
	view(true)
	view(true)
	if in.take() != -1 || r.r.presence.running {
		t.Fatal("still entering once in")
	}
}

func TestLayerExitPlace(t *testing.T) {
	setMotion(t, anim.Full)

	r, wait := presenceRoot()
	top := Layer(Text("top")).ID("top").Anchor(Start, Start)
	view := func(open bool) string {
		layers := []LayerNode{Layer(Text("under")).Anchor(Start, Start)}
		if open {
			layers = append(layers, Layer(Text("dialog")).ID("d").Anchor(Start, Start).Exit(linear, fx.Fade{}))
		}
		layers = append(layers, top)
		r.Update("msg")
		return r.Render(10, 1, Overlay(Text(""), layers...))
	}
	view(true)
	view(false)
	wait(time.Second / 10)
	// The layer exits in its old place among the layers, beneath the one
	// after it.
	if s := view(false); !strings.HasPrefix(s, "top") {
		t.Fatalf("exiting over the layer after it:\n%s", s)
	}
	if _, ok := r.Frame().Rect("d"); ok {
		t.Fatal("exiting layer is in the frame, to take input")
	}
}

// draws is a drawable that counts how many times it is drawn.
type draws struct{ n *int }

func (d draws) Draw(scr uv.Screen, area image.Rectangle) {
	*d.n++
	uv.NewStyledString("dialog").Draw(scr, area)
}

func TestLayerExitKeepsCells(t *testing.T) {
	setMotion(t, anim.Full)

	n := 0
	r, wait := presenceRoot()
	view := func(open bool) string {
		var layers []LayerNode
		if open {
			layers = append(layers, Layer(Drawable(draws{&n})).Place(image.Rect(2, 0, 8, 1)).ID("d").Exit(linear, fx.Fade{}))
		}
		r.Update("msg")
		return r.Render(10, 1, Overlay(Text("base......"), layers...))
	}
	view(true)
	drawn := n
	// Once the layer is gone from the tree, its content isn't drawn again.
	// The exit shows what the content last drew.
	if s := view(false); !strings.Contains(ansi.Strip(s), "dialog") {
		t.Fatalf("not drawn as it exits:\n%s", s)
	}
	wait(time.Second / 10)
	view(false)
	if n != drawn {
		t.Fatalf("its child drawn %d more times as it exits", n-drawn)
	}
}

func TestLayerEnterStill(t *testing.T) {
	in := newProgress()
	r, _ := presenceRoot()
	tree := func(open bool) Child {
		var layers []LayerNode
		if open {
			layers = append(layers, Layer(Text("dialog")).ID("d").Enter(linear, in).Exit(linear, in))
		}
		return Overlay(Text("base"), layers...)
	}

	// When no frame is on its way, the layer is shown at once instead of
	// waiting for one.
	r.Render(20, 3, tree(false))
	r.Render(20, 3, tree(true))
	if got := in.take(); got != -1 {
		t.Fatalf("entered at %v with no frame to follow", got)
	}

	// With motion off, the layer doesn't enter or exit either.
	setMotion(t, anim.Off)
	r.Update("msg")
	r.Render(20, 3, tree(false))
	r.Render(20, 3, tree(true))
	if got := in.take(); got != -1 {
		t.Fatalf("entered at %v with motion off", got)
	}
	r.Render(20, 3, tree(false))
	if got := in.take(); got != -1 {
		t.Fatalf("exited at %v with motion off", got)
	}
}

func TestLayerExitAfterPresence(t *testing.T) {
	setMotion(t, anim.Full)

	out := newProgress()
	r, _ := presenceRoot()
	p := anim.NewPresence()
	p.Show()
	p.Hide() // hidden through its own presence
	view := func(layers ...LayerNode) {
		r.Update("msg")
		r.Render(20, 3, Overlay(Text("base"), layers...))
	}
	view(Layer(Text("dialog")).ID("d").Presence(p).Exit(linear, out))
	view()
	if got := out.take(); got != -1 {
		t.Fatalf("exited again at %v once its presence hid it", got)
	}
}

func TestReducedMotion(t *testing.T) {
	setMotion(t, anim.Reduced)

	// With reduced motion, effects that move cells are replaced by a fade.
	r, _ := presenceRoot()
	at := newProgress()
	slid := r.Render(10, 1, Overlay(Text("base"), Layer(Text("dialog")).Anchor(Start, Start).Transition(0, fx.Slide{From: Right}, at)))
	if got := at.take(); got != 0 {
		t.Fatalf("the rest of its effects ran at %v", got)
	}
	faded := r.Render(10, 1, Overlay(Text("base"), Layer(Text("dialog")).Anchor(Start, Start).Transition(0, fx.Fade{})))
	if slid != faded {
		t.Fatalf("slid rather than faded:\n%q\nwant:\n%q", slid, faded)
	}

	// A node with Animate moves to its new place at once instead of gliding.
	now := time.Unix(1, 0)
	r = New(WithClock(func() time.Time { return now }))
	glide := func(x int) Child { return Row(Fixed(x, nil), Fixed(5, Text("x")).ID("x").Animate(linear...)) }
	r.ViewSize(100, 10, glide(0))
	r.ViewSize(100, 10, glide(20))
	expectRect(t, r.Frame(), "x", image.Rect(20, 0, 25, 10))
}

func TestTransparentLayer(t *testing.T) {
	t.Parallel()

	base := Text("abcdef\nghijkl")
	plain := lipgloss.NewStyle()
	bg := lipgloss.NewStyle().Background(lipgloss.Color("#202020"))
	tests := []struct {
		name  string
		layer LayerNode
		want  string
	}{
		{"opaque", Layer(Text("X  X\n Y")), "X  Xef\n Y  kl"},
		{"transparent", Layer(Text("X  X\n Y")).Transparent(), "XbcXef\ngYijkl"},
		{"with effects", Layer(Text("X  X\n Y")).Transparent().Transition(1, fx.Fade{}), "XbcXef\ngYijkl"},
		{"background is opaque", Layer(Text(" X").Style(bg)).Transparent(), " Xcdef\nghijkl"},
		{"opaque box", Layer(Row(Text("X ").NoWrap(), Box(plain, Text("  Y\n")).Opaque())).Transparent(), "Xb  Yf\ngh   l"},
		{"opaque box with effects", Layer(Row(Text("X ").NoWrap(), Transition(1, Box(plain, Text("  Y")).Opaque(), fx.Fade{}))).
			Transparent().Transition(1, fx.Fade{}), "Xb  Yf\nghijkl"},
		{"opaque box on its way", Layer(Transition(0.5, Box(plain, Text("Y   ").NoWrap()).Opaque(), fx.Slide{From: fx.Left})).
			Transparent(), "  cdef\nghijkl"},
		{"margins of an opaque box", Layer(Box(plain.MarginLeft(1), Text(" Y")).Opaque()).Transparent(), "a Ydef\nghijkl"},
		{"opaque box in a nested layer", Layer(Overlay(Text("     "),
			Layer(Box(plain, Text("  Y")).Opaque()).Transparent().Anchor(Start, Start))).Transparent(), "  Ydef\nghijkl"},
		{"outline", Layer(Box(plain, Text("X  X"))).Transparent(), "XbcXef\nghijkl"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ansi.Strip(Render(6, 2, Overlay(base, tt.layer.Anchor(Start, Start))))
			if got != tt.want {
				t.Fatalf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestTransparentLayerInTransition(t *testing.T) {
	t.Parallel()

	// During the whole transition, the blank cells of a transparent layer
	// show what is beneath them unchanged, not cells of the transition.
	base := Text("abcdef\nghijkl").Style(lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000")))
	want := Render(6, 2, base)
	for _, e := range []fx.Effect{fx.Fade{}, fx.Slide{From: fx.Bottom}, fx.Wipe{From: fx.Left}} {
		for _, p := range []float64{0.3, 0.7} {
			layer := Layer(Text("      \n      ")).Transparent().Anchor(Start, Start).Transition(p, e)
			if got := Render(6, 2, Overlay(base, layer)); got != want {
				t.Errorf("%T at %v: got\n%q\nwant\n%q", e, p, got, want)
			}
		}
	}

	// The layer's other cells still go through the transition.
	layer := Layer(Text("X  X\n Y")).Transparent().Anchor(Start, Start).Transition(0.7, fx.Fade{})
	if got := ansi.Strip(Render(6, 2, Overlay(base, layer))); got != "XbcXef\ngYijkl" {
		t.Errorf("faded: got\n%s", got)
	}
}

// Making a box opaque leaves no trace in its cells, and keeps their links.
func TestOpaqueBoxLinks(t *testing.T) {
	t.Parallel()

	link := ansi.SetHyperlink("https://example.com", "id=1") + "ab" + ansi.ResetHyperlink()
	tree := func(opaque bool) Child {
		box := Box(lipgloss.NewStyle(), Text(link+" "))
		if opaque {
			box = box.Opaque()
		}
		return Overlay(Space(), Layer(box).Transparent().Anchor(Start, Start))
	}
	want := Render(6, 2, tree(false))
	if !strings.Contains(want, "id=1") {
		t.Fatalf("no link: %q", want)
	}
	if got := Render(6, 2, tree(true)); got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestBackdrop(t *testing.T) {
	t.Parallel()

	base := Text(strings.Repeat("base text \n", 4)).Style(lipgloss.NewStyle().Foreground(lipgloss.Color("#ff8800")))
	tree := Overlay(base,
		Layer(Box(border, Text("vex"))).
			Backdrop(fx.Recolor{Fg: lipgloss.Color("#666666"), Bg: lipgloss.Color("#111111")}).
			Shadow(1, 1, fx.Dim{Amount: 1}),
	)
	snapshot.RequireEqual(t, New().Render(14, 6, tree))
}
