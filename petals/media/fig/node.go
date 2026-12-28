// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
)

//go:embed fonts/data/standard.flf.gz
var standardData string

var standard = sync.OnceValue(func() *Font { return Lazy("standard", standardData) })

// Standard returns figlet's standard font. A [TextNode] uses it when no
// other font is set. It is the same *Font that fonts.Standard returns.
func Standard() *Font { return standard() }

// TextNode shows text in a FIGlet font, as a bloom node. Build one with
// [Text]. It implements [bloom.Child] and [bloom.Measurer].
//
// How the node is drawn depends on whether its glyphs move:
//
//   - If they do not, the whole text is drawn as one string. Bloom parses
//     that string once, and does not draw it again while it is unchanged.
//   - If they may move, each glyph is drawn as a transparent
//     [bloom.LayerNode] of its own, over the glyphs before it. Bloom's
//     effects and layout animation then work on single glyphs.
//     [TextNode.Each], [TextNode.Animate], [TextNode.OnGlyph], and a
//     changing [Morph] draw the text this way.
//
// Where glyphs were smushed together, each glyph's layer holds the glyph's
// own strokes. The merged characters are shown only while all the glyphs
// that met there are at rest, so glyphs that move apart never leave holes.
type TextNode struct {
	text     string
	fonts    []*Font
	opts     Options
	paint    Paint
	fallback bloom.Child
	wrap     bool
	id       bloom.ID
	handlers []on.Handler

	each    bool
	t       float64
	effects []fx.Effect
	spread  float64
	order   Order
	anim    []anim.Option
	animate bool
	moves   []fx.Effect
	keying  Keying
	onGlyph func(Glyph) []on.Handler
	morph   *morphState
	enter   []fx.Effect
	leave   []fx.Effect
}

// Text returns a node showing s. It uses figlet's standard font unless
// [TextNode.Font] sets others.
func Text(s string) TextNode { return TextNode{text: s, t: 1, spread: 0.5} }

// String returns the text that was given to [Text]. For the figure drawn
// from the text, use [Figure.String].
func (n TextNode) String() string { return n.text }

// Font sets the fonts the text may be shown in, in order of preference. The
// node uses the first font whose figure fits in the node's space, so a
// header can step down to smaller fonts as space runs short. It skips a font
// that would leave out some of the text's characters because it has no glyph
// for them (see [Font.Has]). If no font is left, it shows
// [TextNode.Fallback].
//
// [Look.Fonts] returns fonts of several sizes that look alike.
func (n TextNode) Font(chain ...*Font) TextNode { n.fonts = chain; return n }

// Options sets how the text is laid out. With [TextNode.Wrap], the node's
// width replaces [Options.Width].
func (n TextNode) Options(o Options) TextNode { n.opts = o; return n }

// Paint sets how the text is colored.
func (n TextNode) Paint(p Paint) TextNode { n.paint = p; return n }

// Fallback sets what is shown when the text can be shown in none of the
// fonts, because it does not fit or they lack some of its characters. The
// default is the plain text on one line, cut off with "…" if it does
// not fit.
func (n TextNode) Fallback(c bloom.Child) TextNode { n.fallback = c; return n }

// Wrap wraps the text at the node's width, as [Options.Width] does. Each
// font is tried with wrapped text before the next font is. A font is still
// skipped if its wrapped text is too tall.
func (n TextNode) Wrap() TextNode { n.wrap = true; return n }

// ID sets the ID that [bloom.Frame.Rect] uses to refer to the node.
// [TextNode.Animate] needs an ID.
//
// The IDs of the glyphs' layers are parts of id, as [bloom.ID.Sub] makes
// them. Each part is named by the glyph's character followed by its number
// from [TextNode.Key]. For example, id.Sub("A0") is the first A when
// matching [ByOccurrence]. Do not give any other node a part of id.
func (n TextNode) ID(id bloom.ID) TextNode { n.id = id; return n }

// On adds mouse handlers to the node. Package on makes the handlers.
func (n TextNode) On(handlers ...on.Handler) TextNode {
	n.handlers = append(slices.Clip(n.handlers), handlers...)
	return n
}

// Each reveals the text glyph by glyph as t runs from 0 to 1. The glyphs
// start one after another, as [TextNode.Spread] sets. Each glyph is drawn
// with effects applied for its own progress, as [bloom.Transition] applies
// them to a node. At a t of 1, the text is drawn whole again.
func (n TextNode) Each(t float64, effects ...fx.Effect) TextNode {
	n.each, n.t, n.effects = true, min(max(t, 0), 1), effects
	return n
}

// Spread sets how the glyphs of [TextNode.Each] are staggered, and the order
// they start in. s is the share of the progress that is spent starting
// glyphs, as in [fx.Stagger]. At 0 they all start at once. At 1 each glyph
// finishes the instant it starts. The default is 0.5, in [Forward] order.
//
// Spread also staggers the glyphs that enter and leave a [Morph].
func (n TextNode) Spread(s float64, order Order) TextNode {
	n.spread, n.order = min(max(s, 0), 1), order
	return n
}

// Animate glides each glyph to its new place when the text changes. It uses
// bloom's layout animation, as [bloom.SlotNode.Animate] does for a slot. It
// needs an ID set with [TextNode.ID] and a retained [bloom.Root].
// [TextNode.Key] decides which glyph of the new text is the same as which
// glyph of the old one.
func (n TextNode) Animate(opts ...anim.Option) TextNode {
	n.animate, n.anim = true, opts
	return n
}

// MoveWith makes [TextNode.Animate] move glyphs with effects, such as
// [fx.Fly], instead of gliding them. It works as
// [bloom.SlotNode.MoveWith] does.
func (n TextNode) MoveWith(effects ...fx.Effect) TextNode { n.moves = effects; return n }

// Key sets how glyphs are matched between the text before and after a
// change. It is used by [TextNode.Animate] and [Morph]. The default
// is [ByOccurrence].
func (n TextNode) Key(k Keying) TextNode { n.keying = k; return n }

// OnGlyph adds mouse handlers to each glyph's layer. fn is called for each
// glyph and returns its handlers. Use it, for example, to shake a letter
// while the pointer is over it. Where glyphs overlap, the one on top gets
// the event.
func (n TextNode) OnGlyph(fn func(g Glyph) []on.Handler) TextNode { n.onGlyph = fn; return n }

// Enter sets the effects for glyphs that enter the text of a [Morph]. They
// are applied as each glyph's progress runs from 0 to 1. The default
// is [fx.Fade].
func (n TextNode) Enter(effects ...fx.Effect) TextNode { n.enter = effects; return n }

// Leave sets the effects for glyphs that leave the text of a [Morph]. They
// are applied as each glyph's progress runs from 1 down to 0. An effect that
// brings a node in from the top, such as fx.Slide{From: bloom.Top},
// therefore takes the glyph out at the top. The default is [fx.Fade].
func (n TextNode) Leave(effects ...fx.Effect) TextNode { n.leave = effects; return n }

// Measure implements [bloom.Measurer].
func (n TextNode) Measure(avail bloom.Size) bloom.Size {
	if _, f, _ := n.pick(avail); f != nil {
		w, h := f.Size()
		return bloom.Size{W: w, H: h}
	}
	fb := n.fallbackChild()
	if m, ok := fb.(bloom.Measurer); ok {
		return m.Measure(avail)
	}
	// Limit the size to avail again. bloom.Measure takes a size of zero to
	// mean unbounded, but here it means there is no room at all.
	s := bloom.Measure(avail.W, avail.H, fb)
	return bloom.Size{W: min(s.W, avail.W), H: min(s.H, avail.H)}
}

// Layout implements [bloom.Child].
func (n TextNode) Layout(ctx bloom.Context) bloom.Child {
	font, f, o := n.pick(ctx.Size())
	if f == nil {
		return n.fallbackChild()
	}
	if n.morph != nil && n.morph.moving() {
		return n.wrapped(n.morphed(f, font.Figure(n.morph.prev, o)))
	}
	if !n.glyphwise() {
		return bloom.Text(f.Render(n.paint)).ID(n.id).On(n.handlers...)
	}
	ts := n.progress(f)
	return n.wrapped(n.glyphs(f, ts, n.restFor(f, func(i int) bool { return ts[i] >= 1 })))
}

// glyphwise reports whether the node is drawn as one layer per glyph.
func (n TextNode) glyphwise() bool {
	return n.each && n.t < 1 || n.animate || n.onGlyph != nil
}

// wrapped gives a tree of layers the node's ID and handlers.
func (n TextNode) wrapped(c bloom.Child) bloom.Child {
	if n.id.IsZero() && len(n.handlers) == 0 {
		return c
	}
	return bloom.Auto(c).ID(n.id).On(n.handlers...)
}

// pick returns the first font that has every character of the text and whose
// figure of it fits avail. It also returns that figure and the options it
// was laid out with. If there is no such font, the font and figure are nil.
func (n TextNode) pick(avail bloom.Size) (*Font, *Figure, Options) {
	chain := n.fonts
	if len(chain) == 0 {
		chain = []*Font{standard()}
	}
	o := n.opts
	if n.wrap {
		o.Width = avail.W
	}
	for _, font := range chain {
		if font == nil {
			continue
		}
		f := font.Figure(n.text, o)
		if w, h := f.Size(); !f.lacks && w <= avail.W && h <= avail.H {
			return font, f, o
		}
	}
	return nil, nil, o
}

func (n TextNode) fallbackChild() bloom.Child {
	if n.fallback != nil {
		return n.fallback
	}
	return bloom.Text(n.text).Truncate()
}

// glyphID returns the ID of a glyph's layer. It is the node's ID followed by
// the glyph's key, which is its character and that character's number.
func glyphID(node bloom.ID, key glyphKey) bloom.ID {
	var b [utf8.UTFMax + 20]byte
	part := strconv.AppendInt(utf8.AppendRune(b[:0], key.r), int64(key.n), 10)
	return node + "/" + bloom.ID(part)
}

// glyphs returns f drawn as one layer per glyph. ts is each glyph's
// progress, which its effects are applied for. rest says, for each glyph,
// whether to show the merged characters that it is drawn on top of.
func (n TextNode) glyphs(f *Figure, ts []float64, rest []bool) bloom.Child {
	keys := n.keys(f)
	layers := make([]bloom.LayerNode, 0, len(f.glyphs))
	for _, i := range f.order() {
		var effects []fx.Effect
		t := 1.0
		if n.each {
			t, effects = ts[i], n.effects
		}
		if l, ok := n.layer(f, i, rest[i], keys[i], t, effects); ok {
			layers = append(layers, l)
		}
	}
	return bloom.Overlay(blankBlock(f.Size()), layers...)
}

// layer returns glyph i's layer, at progress t of effects.
func (n TextNode) layer(f *Figure, i int, rest bool, key glyphKey, t float64, effects []fx.Effect) (bloom.LayerNode, bool) {
	s, at := f.layer(i, n.paint, rest)
	if s == "" {
		return bloom.LayerNode{}, false
	}
	l := bloom.Layer(bloom.Text(s)).Anchor(bloom.Start, bloom.Start).Offset(at.X, at.Y).Transparent()
	if len(effects) > 0 {
		l = l.Transition(t, effects...)
	}
	if !n.id.IsZero() {
		l = l.ID(glyphID(n.id, key))
	}
	if n.animate {
		l = l.Animate(n.anim...)
		if len(n.moves) > 0 {
			l = l.MoveWith(n.moves...)
		}
	}
	if n.onGlyph != nil {
		l = l.On(n.onGlyph(f.glyphs[i])...)
	}
	return l, true
}

// restFor returns, for each glyph of f, whether to show the merged
// characters it is drawn on top of. They are shown when the glyph and every
// glyph it met there are at rest. still reports whether glyph i is at rest.
func (n TextNode) restFor(f *Figure, still func(i int) bool) []bool {
	rest := make([]bool, len(f.glyphs))
	for i := range rest {
		rest[i] = still(i)
	}
	for _, s := range f.seams {
		top := s.Later
		if f.stack == EarlierOnTop {
			top = s.Earlier
		}
		if !still(s.Earlier) || !still(s.Later) {
			rest[top] = false
		}
	}
	return rest
}

// progress returns each glyph's progress of [TextNode.Each].
func (n TextNode) progress(f *Figure) []float64 {
	if !n.each || n.t >= 1 {
		ts := make([]float64, len(f.glyphs))
		for i := range ts {
			ts[i] = 1
		}
		return ts
	}
	return n.stagger(f, n.t, func(int) bool { return true })
}

// stagger returns the progress of each glyph of f at an overall progress of
// t. moves reports whether glyph i is animated, and the progress of a glyph
// that is not is -1. Animated glyphs are staggered in the order that
// [TextNode.Spread] sets. A glyph that shows nothing takes no turn, and its
// progress is 1.
func (n TextNode) stagger(f *Figure, t float64, moves func(i int) bool) []float64 {
	ts := make([]float64, len(f.glyphs))
	count := 0
	for i := range ts {
		ts[i] = -1
		if moves(i) {
			ts[i] = 1
			if !f.glyphs[i].Rect.Empty() {
				count++
			}
		}
	}
	ranks, rank := n.order.ranks(count), 0
	for i := range ts {
		if ts[i] >= 0 && !f.glyphs[i].Rect.Empty() {
			ts[i] = n.window(t, ranks[rank], count)
			rank++
		}
	}
	return ts
}

// window returns the progress at t of the part that starts rank-th of count
// parts. It splits t between parts as [fx.Stagger] does.
func (n TextNode) window(t float64, rank, count int) float64 {
	var start float64
	if count > 1 {
		start = n.spread * float64(rank) / float64(count-1)
	}
	end := start + (1 - n.spread)
	if end <= start {
		if t >= start {
			return 1
		}
		return 0
	}
	return min(max((t-start)/(end-start), 0), 1)
}

// blankBlock returns a node of w×h blanks. It gives a figure that is drawn
// as layers its size.
func blankBlock(w, h int) bloom.Child {
	row := strings.Repeat(" ", w)
	rows := make([]string, h)
	for i := range rows {
		rows[i] = row
	}
	return bloom.Text(strings.Join(rows, "\n"))
}
