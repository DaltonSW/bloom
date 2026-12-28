// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

//go:generate go run ./internal/gen

import (
	"image"
	"slices"
	"strconv"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/flex"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/internal/textfit"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// sizing is how a slot takes part in sharing a row's or column's main axis.
type sizing uint8

const (
	sizeAuto sizing = iota
	sizeFixed
	sizeFill
	sizePercent
)

// layoutAnimation is the animation of a slot or layer when layout changes,
// with the options of its values. Nodes keep a pointer to one, nil unless
// Animate was called, as Animate with no options has no options to tell.
type layoutAnimation struct{ opts []anim.Option }

// SlotNode places a child in a [Row] or [Column] with a sizing rule. Build
// one with [Fixed], [Fill], [Grow], [Percent], or [Auto]. A child given to
// a row or column directly is placed as with [Auto].
//
// Outside a row, column, or [Grid], such as in a [List] item or a [Box], a
// slot's sizing rule does nothing: it takes the space its parent gives it and
// passes it to its child. That makes Auto(child) a way to give any child an
// ID, focus, mouse handlers, or a tooltip without changing how it is laid
// out.
type SlotNode struct {
	meta

	child     Child
	sizing    sizing
	n         int // cells for Fixed, weight for Fill, percent for Percent
	min, max  int
	collapse  int
	align     Align
	aligned   bool
	animation *layoutAnimation
	moves     []fx.Effect
}

// Fixed places child at exactly n cells on the main axis. A nil child is
// empty space, such as Fixed(1, nil) for a blank line in a column; [Space]
// is empty space that grows to fill instead.
func Fixed(n int, child Child) SlotNode { return SlotNode{child: child, sizing: sizeFixed, n: n} }

// Fill places child in an equal share of the space left by its siblings.
func Fill(child Child) SlotNode { return Grow(1, child) }

// Grow places child in a share of the space left by its siblings, weighted
// against the other growing children's weights.
func Grow(weight int, child Child) SlotNode {
	return SlotNode{child: child, sizing: sizeFill, n: weight}
}

// Percent places child at p percent of its container's main axis. It can
// shrink when space runs short, as an [Auto] slot does.
func Percent(p int, child Child) SlotNode {
	return SlotNode{child: child, sizing: sizePercent, n: p}
}

// Auto places child at its natural size. It can shrink when space runs
// short, down to its Min, which is zero unless set: in a row, with the
// others, in proportion to their sizes, each keeping a cell while they all
// can, and in a column, the last first, so that a column too short for its
// children cuts off the last of them rather than any from the middle. When
// a row's children cannot each keep a cell, the last are cut off too.
func Auto(child Child) SlotNode { return SlotNode{child: child} }

// Space is an empty slot that fills the space left by its siblings.
func Space() SlotNode { return Fill(nil) }

// Min sets the smallest size the slot shrinks to on the main axis.
func (n SlotNode) Min(cells int) SlotNode { n.min = cells; return n }

// Max sets the largest size the slot grows to on the main axis.
func (n SlotNode) Max(cells int) SlotNode { n.max = cells; return n }

// Collapsible lets the slot be dropped, with the gap beside it, when its
// container cannot fit the minimum sizes of all its children, or for a
// column, the natural sizes of those it would cut off. Slots with the lowest
// priority are dropped first.
func (n SlotNode) Collapsible(priority int) SlotNode { n.collapse = max(priority, 1); return n }

// Align overrides the container's cross-axis alignment for this slot.
func (n SlotNode) Align(a Align) SlotNode { n.align, n.aligned = a, true; return n }

// Animate smoothly moves and resizes the slot when layout changes, reflowing
// its child at each intermediate size. It needs an ID and a retained [Root];
// without either it does nothing. Zero-size slots animate closed; collapsed
// slots and removed nodes disappear immediately. Options default to [anim.NewValue]
// and are captured when it starts animating. A slot drawn without Animate on
// the last frame glides from where it was then. Root controls the clock and FPS.
func (n SlotNode) Animate(opts ...anim.Option) SlotNode {
	n.animation = &layoutAnimation{opts: opts}
	return n
}

// MoveWith has [SlotNode.Animate] move the slot with effects rather than by
// gliding: when layout changes where it goes, it snaps there, and effects
// are applied to its cells as its animation runs from 0 to 1, with
// [canvas.Surface.From] where it was. Its cells may be drawn anywhere
// between the two, over the rest of its container, such as by [fx.Fly],
// which flies them over. A slot still gliding, such as one that was a
// dragged layer with the same ID, finishes its glide first. It does nothing
// without Animate.
func (n SlotNode) MoveWith(effects ...fx.Effect) SlotNode {
	n.moves = effects
	return n
}

// natural reports whether the slot starts at its child's natural size: an
// Auto slot, or a Percent slot in a container of unbounded size, as when a
// layout is drawn at its natural size, which has no size to take a percentage
// of.
func (n SlotNode) natural(avail int) bool {
	return n.sizing == sizeAuto || (n.sizing == sizePercent && avail >= unbounded)
}

// track returns the flex track for the slot, given its natural main-axis size
// and the container's main-axis size.
func (n SlotNode) track(natural, avail int) flex.Track {
	var t flex.Track
	switch {
	case n.natural(avail):
		t = flex.Auto(natural)
	case n.sizing == sizeFixed:
		t = flex.Fixed(n.n)
	case n.sizing == sizeFill:
		t = flex.Fill(n.n)
	default: // sizePercent
		t = flex.Auto(avail * n.n / 100)
	}
	t.Min = max(t.Min, n.min)
	if n.max > 0 {
		t.Max = n.max
	}
	t.Collapse = n.collapse
	return t
}

// FlexNode lays children out in a row or column. Build one with [Row] or
// [Column].
type FlexNode struct {
	meta

	children []Child
	vertical bool
	gap      int
	justify  flex.Justify
	align    Align
}

// Row lays children out left to right.
func Row(children ...Child) FlexNode { return FlexNode{children: children} }

// Column lays children out top to bottom.
func Column(children ...Child) FlexNode { return FlexNode{children: children, vertical: true} }

// Gap puts n cells between children.
func (n FlexNode) Gap(cells int) FlexNode { n.gap = cells; return n }

// Justify sets where children go on the main axis when none of them grow.
func (n FlexNode) Justify(j flex.Justify) FlexNode { n.justify = j; return n }

// Align sets where children go on the cross axis. The default is
// [Stretch].
func (n FlexNode) Align(a Align) FlexNode { n.align = a; return n }

// GridNode lays children out in equal-width columns. Build one with [Grid].
type GridNode struct {
	meta

	children         []Child
	cols, gapX, gapY int
}

// Grid fills cols columns row by row; cols below one means one column.
// A short last row keeps the column widths. Each row is as tall as its
// tallest cell; rows share extra height equally, and give up height in
// proportion to their own when short of it.
// A slot child sizes its content horizontally within its cell.
func Grid(cols int, children ...Child) GridNode {
	return GridNode{cols: max(cols, 1), children: children}
}

// Gap sets the horizontal and vertical space between cells.
func (n GridNode) Gap(x, y int) GridNode {
	n.gapX, n.gapY = max(x, 0), max(y, 0)
	return n
}

// WrapNode flows children at their natural sizes onto successive lines.
// Build one with [Wrap].
type WrapNode struct {
	meta

	children   []Child
	gapX, gapY int
}

// Wrap places children left to right, starting a new line when the next
// child does not fit. Each line is as tall as its tallest child. An overwide
// child gets a line of its own, clipped to the container. Slot sizing rules
// do not apply: every child keeps its natural size.
func Wrap(children ...Child) WrapNode { return WrapNode{children: children} }

// Gap sets the horizontal space between children and vertical space between lines.
func (n WrapNode) Gap(x, y int) WrapNode {
	n.gapX, n.gapY = max(x, 0), max(y, 0)
	return n
}

// BoxNode draws a Lip Gloss style's frame, its margins, border, padding, and
// background, around a child. Build one with [Box].
type BoxNode struct {
	meta

	style    lipgloss.Style
	child    Child
	edges    []boxEdge
	borderT  float64
	borderFx []fx.Effect
}

// boxEdge is a child drawn over a side of a box's border, at an end or in
// the middle, or at a cell of its own along the side when exact.
type boxEdge struct {
	side  Direction
	align Align
	child Child
	at    int
	exact bool
}

// Box draws style's frame around child, which gets the space inside it. A box
// given less space than its frame takes is not drawn, rather than drawn
// broken.
func Box(st lipgloss.Style, child Child) BoxNode { return BoxNode{style: st, child: child} }

// Theme has the components in the box draw with sc, the styles of the layer
// the box is, as [Context.Theme] returns them, such as a list on a panel,
// whose rows are then shaded from the panel rather than the page:
//
//	panel := m.ui.Theme().On(style.Surface)
//	bloom.Box(panel.Fill().Padding(1, 2), m.list).Theme(panel)
func (n BoxNode) Theme(sc style.Scope) BoxNode {
	n.theme = sc
	return n
}

// Edge draws child over side of the box's border, such as a title or a
// counter on the top border, or a [Scrollbar] on the right one, without
// taking space from what is inside. side is [Top], [Bottom], [Left], or
// [Right]; a corner shows nothing. On the top and bottom, children are one
// row tall and kept a cell from the corners; on the left and right, they are
// one column wide, and a [Text] runs down the side, a character to a row.
// Children at [Start] and [End] are placed from that end inward, in the
// order given, and children at [Center] share the middle of what is left. A
// [Stretch] child takes all of what is left. Children are given no more room
// than is left, one cell apart, and one with no room is not shown. A side
// without a border shows none.
func (n BoxNode) Edge(side Direction, align Align, child Child) BoxNode {
	return n.edge(boxEdge{side: side, align: align, child: child})
}

// EdgeAt draws child over side of the box's border at cell at along it,
// counted from the top or left end of the side, where 0 is the corner, or
// back from the other end when negative, where -1 is the far corner. Use it
// to join lines drawn inside the box to its border, such as a ┬ where a
// column separator meets the top, or a ├ in place of a corner where boxes
// stack. The child is given the room from at to the end of the side, one
// row tall on the top and bottom, or one column wide on the left and right,
// where a [Text] runs down the side as with [BoxNode.Edge]. Children placed
// with EdgeAt take no room from those placed with Edge, and are drawn with
// them in the order given, so a later child is drawn over an earlier one. A
// cell outside the side, or a side without a border, shows nothing.
func (n BoxNode) EdgeAt(side Direction, at int, child Child) BoxNode {
	return n.edge(boxEdge{side: side, child: child, at: at, exact: true})
}

// edge adds e to the box's edges, with a Text on the left or right run down
// the side.
func (n BoxNode) edge(e boxEdge) BoxNode {
	if e.child == nil || absent(e.child) {
		return n
	}
	if t, ok := e.child.(TextNode); ok && (e.side == Left || e.side == Right) {
		t.s, t.truncate = textfit.Stack(t.s), false
		e.child = t
	}
	n.edges = append(slices.Clip(n.edges), e)
	return n
}

// BorderFx applies effects to the box's frame for progress t, its border,
// padding, and background, but not what is inside it or on its edges. The
// effects of package [fx] made for borders, such as [fx.Chase], change only
// the border's cells. Effects that move cells do not move the frame.
func (n BoxNode) BorderFx(t float64, effects ...fx.Effect) BoxNode {
	n.borderT, n.borderFx = t, effects
	return n
}

// bordered returns the part of r, a rectangle the box was given, inside its
// margins, whose outer cells are its border.
func (n BoxNode) bordered(r image.Rectangle) image.Rectangle {
	s := n.style
	return image.Rect(r.Min.X+s.GetMarginLeft(), r.Min.Y+s.GetMarginTop(),
		r.Max.X-s.GetMarginRight(), r.Max.Y-s.GetMarginBottom()).Intersect(r)
}

// frame is the cells a Lip Gloss style's frame takes.
type frame struct {
	l, t, r, b     int // margins, border, and padding on each side
	mx, my         int // margins alone, across and down
	bl, bt, br, bb int // the border alone on each side
}

// frameOf returns the cells style's frame takes. Lip Gloss works out border
// sizes from the border's glyphs each time it is asked, so the layout keeps
// this for each box rather than asking again.
func frameOf(s lipgloss.Style) frame {
	f := frame{
		mx: s.GetHorizontalMargins(), my: s.GetVerticalMargins(),
		bl: s.GetBorderLeftSize(), bt: s.GetBorderTopSize(),
		br: s.GetBorderRightSize(), bb: s.GetBorderBottomSize(),
	}
	f.l = s.GetMarginLeft() + f.bl + s.GetPaddingLeft()
	f.t = s.GetMarginTop() + f.bt + s.GetPaddingTop()
	f.r = s.GetMarginRight() + f.br + s.GetPaddingRight()
	f.b = s.GetMarginBottom() + f.bb + s.GetPaddingBottom()
	return f
}

// Centered places child at its natural size in the middle of the space it is
// given.
func Centered(child Child) CenterNode { return CenterNode{child: child} }

// CenterNode places a child in its middle. Build one with [Centered].
type CenterNode struct {
	meta

	child Child
}

// ScrollNode shows part of a child bigger than the space it is given. Build
// one with [Scroll].
type ScrollNode struct {
	meta

	child      Child
	x, y       int
	horizontal bool
}

// Scroll gives child as much height as it wants and shows it from row
// offset, clipped to the space the scroll is given. The child is measured
// and drawn whole, so content far larger than the screen, such as a long
// log, is best windowed by the component itself. The focus moves to the
// nodes in it that it scrolled out of sight too, which [Frame.Reveal]
// finds the offset to show.
func Scroll(child Child, offset int) ScrollNode {
	return ScrollNode{child: child, y: max(offset, 0)}
}

// X scrolls the child sideways too: it gets as much width as it wants, such
// as for lines that should not wrap, and is shown from column offset.
// Without it, the child gets the scroll's width.
func (n ScrollNode) X(offset int) ScrollNode {
	n.x, n.horizontal = max(offset, 0), true
	return n
}

// content returns the space the child of a scroll w cells wide is measured
// in: unbounded down, and across too when it scrolls sideways.
func (n ScrollNode) content(w int) Size {
	if n.horizontal {
		w = unbounded
	}
	return Size{W: w, H: unbounded}
}

// Transition draws child with effects applied to its cells for progress t,
// from 0, as it starts to enter, to 1, when it is fully shown. See
// [fx.Effect].
func Transition(t float64, child Child, effects ...fx.Effect) TransitionNode {
	return TransitionNode{child: child, t: t, effects: effects}
}

// TransitionNode draws a child with effects. Build one with [Transition] or
// [Present].
type TransitionNode struct {
	meta

	child   Child
	t       float64
	effects []fx.Effect
	leaving bool // drawn by a presence animating out, so it takes no input
}

// Present draws child with p's progress while visible. When hidden, child
// is absent, taking neither space nor a gap in its container. While p
// animates out, child is still drawn but takes no input: its mouse handlers
// do not run, and its nodes cannot be focused, selected, or show tooltips.
func Present(p anim.Presence, child Child, effects ...fx.Effect) TransitionNode {
	if !p.Visible() {
		return TransitionNode{child: absentNode{}}
	}
	n := Transition(p.Progress(), child, effects...)
	n.leaving = !p.Shown()
	return n
}

type absentNode struct{}

func (n absentNode) Layout(Context) Child { return n }

// absent distinguishes a hidden presence from an empty slot, which still
// takes space. Slots and single-child wrappers preserve absence.
func absent(c Child) bool {
	switch n := c.(type) {
	case absentNode:
		return true
	case SlotNode:
		return absent(n.child)
	case TransitionNode:
		return absent(n.child)
	case CenterNode:
		return absent(n.child)
	case ScrollNode:
		return absent(n.child)
	case LayerNode:
		return n.absent
	}
	return false
}

// DrawableNode draws a [uv.Drawable] onto the cells it is given. Build one
// with [Drawable].
type DrawableNode struct {
	meta

	d uv.Drawable
}

// Drawable returns a node that draws d directly onto the cells it is given,
// clipped to them. Its natural size is zero unless d implements [Measurer].
func Drawable(d uv.Drawable) DrawableNode { return DrawableNode{d: d} }

// Viewer is a component drawn from a string, such as a Bubbles component.
// Place one in a layout with [View].
type Viewer interface {
	View() string
}

// ViewNode draws a [Viewer] from its View string. Build one with [View].
type ViewNode struct {
	v Viewer
}

// View returns a node that draws v, a component such as a Bubbles one, from
// its View string, which is called at most once a frame, and only when the
// node is measured or drawn. The node is as big as the string, clipped to
// the space it is given, and its lines are not wrapped.
//
// Pass a pointer to a component kept in a model, such as &m.input, so that
// it is not copied each frame. A v that is also a [Child] is still drawn from
// its View, so a component can lay itself out as a View of itself; place it
// directly to have it laid out.
//
// v is checked for the interfaces a component that draws its own cells can
// implement: [Measurer], [TextSource], [TextMap], and [Editable].
//
// A view is drawn as it is, with any commands in it that are written to the
// terminal rather than drawn, such as images, which [Text] and [Viewport]
// drop unless they are trusted. A component that shows text from outside the
// program, such as a file, should clean it with
// [bloomfx.dev/bloom/canvas.Sanitize] first.
func View(v Viewer) ViewNode { return ViewNode{v: v} }

// Layout implements [Child], returning the node itself.
func (n ViewNode) Layout(Context) Child { return n }

// MinSizeNode draws its child only when it is given at least a minimum size,
// and a note saying the space is too small otherwise. Build one with
// [MinSize].
type MinSizeNode struct {
	meta

	child Child
	min   Size
}

// MinSize draws child when it is given at least w×h cells, and in a smaller
// space draws a line in its middle, faded toward the terminal's background,
// saying the window is too small and what it needs, such as "window too
// small, min 80x24", or only "window too small" where the rest does not fit.
// A w or h of zero or less has no minimum on that axis.
//
// Where it fits, its natural size is at least w×h, so in a slot sized by its
// content, or drawn at its natural height as [Root.Render] does for a
// height of zero, it is given its minimum. Wrap the root of a model's layout
// in it for an application that cannot be used below some size:
//
//	func (m *model) View() tea.View {
//		return m.ui.View(bloom.MinSize(80, 24, m.layout()))
//	}
//
// While the note is drawn the child is not laid out, so its nodes are not in
// the frame: their mouse handlers do not run and [Focus] skips them. Keys
// still reach the model, which can compare its own size with the minimum to
// ignore them.
func MinSize(w, h int, child Child) MinSizeNode {
	return MinSizeNode{child: child, min: Size{W: max(w, 0), H: max(h, 0)}}
}

// Layout implements [Child], returning the child, or the note when the
// space is too small. It reads only the sizes it has a minimum for, so the
// child is laid out again only when one of those changes.
func (n MinSizeNode) Layout(ctx Context) Child {
	var size Size
	if n.min.W > 0 {
		size.W = ctx.Width()
	}
	if n.min.H > 0 {
		size.H = ctx.Height()
	}
	if !n.tooSmall(size) {
		return n.child
	}
	return Centered(Transition(1, Text(n.note(ctx.Width())).Truncate(), tooSmallFade))
}

// tooSmall reports whether size is below the minimum on either axis.
func (n MinSizeNode) tooSmall(size Size) bool {
	return (n.min.W > 0 && size.W < n.min.W) || (n.min.H > 0 && size.H < n.min.H)
}

// tooSmallFade moves the note's text toward the terminal's background, so it
// sits quietly on an otherwise empty screen.
var tooSmallFade = fx.Dim{Amount: 0.5}

// note is the line drawn when the space is too small, w cells wide: what the
// window needs, or only that it is too small where that does not fit.
func (n MinSizeNode) note(w int) string {
	const short = "window too small"
	var need string
	switch {
	case n.min.H == 0:
		need = strconv.Itoa(n.min.W) + "w"
	case n.min.W == 0:
		need = strconv.Itoa(n.min.H) + "h"
	default:
		need = strconv.Itoa(n.min.W) + "x" + strconv.Itoa(n.min.H)
	}
	// The note is ASCII, so its length is its width.
	if full := short + ", min " + need; len(full) <= w {
		return full
	}
	return short
}
