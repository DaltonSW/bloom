// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"math"
	"strings"

	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/internal/linebuf"
	"bloomfx.dev/bloom/internal/same"
	"bloomfx.dev/bloom/internal/textfit"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// TextNode is a string, optionally styled. Build one with [Text].
type TextNode struct {
	meta

	s        string
	style    lipgloss.Style
	styled   bool
	truncate bool
	nowrap   bool
	trusted  bool
}

// Text returns a node showing s, a string that may hold ANSI styles and
// hyperlinks. A line wider than the node is given wraps onto the lines
// after it, at a space where it can and mid-word where a word is too long,
// and the node is measured that many lines tall. [TextNode.NoWrap] cuts it
// off at the edge instead, and [TextNode.Truncate] keeps it to one line, cut
// with "…". Escape sequences meant for the
// terminal rather than for drawing text, such as images, are dropped unless
// the text is [TextNode.Trusted].
func Text(s string) TextNode { return TextNode{s: s} }

// String returns the text as it was given to [Text], with any ANSI styles in
// it, on one line if it is [TextNode.Truncate]d. The node's own style is not
// applied, and nothing is wrapped or cut, as that takes the size it is drawn
// at.
func (n TextNode) String() string { return n.s }

// Trusted keeps the escape sequences in the text that are written to the
// terminal as they are rather than drawn: APC, DCS, SOS and PM commands,
// such as images drawn with the Kitty graphics protocol or sixel. They are
// dropped otherwise, as text from outside the program, such as a log or a
// file, could hold any of them, to delete images, query the terminal, and
// such. Mark text trusted only when the program made all of it.
func (n TextNode) Trusted() TextNode { n.trusted = true; return n }

// Style renders the text with style at the size the node is given, so a
// background fills the node, and long lines wrap to its width less the
// style's padding and borders. A width or height set on style itself is
// kept.
func (n TextNode) Style(style lipgloss.Style) TextNode {
	n.style, n.styled = style, true
	return n
}

// Truncate shows one line, replacing newlines with spaces and cutting text
// that does not fit with "…". Padding and borders count against its width.
// With tooltips on (see [WithTooltips]), text that was cut shows the rest of
// it as its tooltip, unless it has NoTooltip, and [Frame.Truncated] reports
// whether it was cut.
func (n TextNode) Truncate() TextNode {
	n.s, n.truncate, n.nowrap = textfit.OneLine(n.s), true, false
	return n
}

// NoWrap keeps each line whole rather than wrapping it, cutting off what
// does not fit at the edge of the node, less a style's padding and borders,
// for text laid out in columns of its own, such as a table or ASCII art. The
// node is measured at its lines' natural width, and as many lines tall as
// it has. It does nothing to text that is [TextNode.Truncate]d, which is
// kept to one line already.
func (n TextNode) NoWrap() TextNode { n.nowrap = !n.truncate; return n }

// MarqueeNode is a line of text that scrolls when it does not fit. Build one
// with [Marquee].
type MarqueeNode struct {
	meta

	s, gap string
	phase  float64
	style  lipgloss.Style
	styled bool
}

// Marquee returns a single line showing s, a string that may hold ANSI
// styles and whose newlines are shown as spaces. Text that fits its width is
// shown as it is, at its natural width, so the node shrinks in a [Fill] slot.
// Text that does not fit is cut off with "…" while phase is 0, and otherwise
// scrolls: phase from 0 to 1 moves it one full loop, the text and the gap
// after it, wrapping around seamlessly. A phase outside that range wraps.
//
// Show a marquee at phase 0 until something, such as focus, gives it a
// phase to scroll with. A looping Sequence from package anim can drive it:
//
//	anim.NewSequence(0, anim.Jump(0), anim.To(1, anim.Duration(8*time.Second), anim.Ease(anim.Linear)))
func Marquee(s string, phase float64) MarqueeNode {
	if math.IsNaN(phase) || math.IsInf(phase, 0) {
		phase = 0
	}
	if strings.ContainsAny(s, "\r\n") {
		s = textfit.OneLine(s)
	}
	return MarqueeNode{s: s, gap: "   ", phase: phase}
}

// String returns the text as it was given to [Marquee], with any ANSI styles
// in it and its newlines as spaces, wherever it is scrolled to.
func (n MarqueeNode) String() string { return n.s }

// Style renders the text with style, at the size the node is given as
// [TextNode.Style] does, so a background fills it. The style's padding and
// borders count against the width the text has to scroll in.
func (n MarqueeNode) Style(style lipgloss.Style) MarqueeNode {
	n.style, n.styled = style, true
	return n
}

// Gap sets what is shown between the end of the text and its start again
// while scrolling, three spaces by default.
func (n MarqueeNode) Gap(s string) MarqueeNode {
	n.gap = s
	return n
}

// Layout implements [Child].
func (n MarqueeNode) Layout(ctx Context) Child {
	inner := textfit.LineWidth(n.style, ctx.Width())
	if inner <= 0 {
		return nil
	}
	m := ctx.WidthMethod()
	w := m.StringWidth(n.s)
	if w <= inner {
		return n.text(n.s)
	}
	if n.phase == 0 {
		return n.text(textfit.Truncate(n.s, inner, m))
	}

	period := w + m.StringWidth(n.gap)
	off := int((n.phase - math.Floor(n.phase)) * float64(period))
	off = min(off, period-1)
	loop := n.s + n.gap + n.s + n.gap // two loops, so a window starting anywhere in the first fits

	// Cut keeps a wide glyph that starts before its left edge, which would
	// push everything after it out of place, so a glyph cut in half at the
	// left is replaced by a space.
	lead := ""
	if m.StringWidth(textfit.Cut(m, loop, 0, off)) < off {
		lead, off = " ", off+1
	}
	return n.text(textfit.Pad(lead+textfit.Cut(m, loop, off, off+inner-len(lead)), inner, m))
}

func (n MarqueeNode) text(s string) TextNode {
	if n.styled {
		return Text(s).Style(n.style)
	}
	return Text(s)
}

// SkeletonNode is a placeholder for content that is still loading. Build one
// with [Skeleton].
type SkeletonNode struct {
	meta

	lines  []int
	style  lipgloss.Style
	styled bool
	phase  float64
}

// Skeleton returns a placeholder for content that is still loading: a bar
// of blocks for each of lines, that many cells wide, with 0 for a blank
// line. Give it a line for each line of the content it stands in for, so
// that nothing moves when the content arrives:
//
//	if !m.loaded {
//		return bloom.Box(card, bloom.Skeleton(8, 0, 5, 11).Shimmer(m.shimmer.Float()))
//	}
//	return bloom.Box(card, bloom.Column(title, bloom.Fixed(1, nil), value, unit))
//
// Bars are cut to the width the skeleton is given. They are drawn in the
// terminal's foreground, faded most of the way into its background, unless
// given a [SkeletonNode.Style].
func Skeleton(lines ...int) SkeletonNode {
	return SkeletonNode{lines: lines}
}

// Style draws the bars with style, whose foreground colors them.
func (n SkeletonNode) Style(style lipgloss.Style) SkeletonNode {
	n.style, n.styled = style, true
	return n
}

// Shimmer sweeps a band of light across the skeleton, as [fx.Shimmer] does,
// at phase from 0 to 1. A looping sequence from package anim can drive it,
// started in Init and stopped once the content arrives:
//
//	shimmer: anim.NewLoop(1400 * time.Millisecond),
//
// For a band of another color or width, draw the skeleton in a [Transition]
// with an [fx.Shimmer] instead.
func (n SkeletonNode) Shimmer(phase float64) SkeletonNode {
	n.phase = phase
	return n
}

// Layout implements [Child].
func (n SkeletonNode) Layout(ctx Context) Child {
	width := textfit.LineWidth(n.style, ctx.Width())
	bar := func(w int) int { return min(max(w, 0), width) }

	size := max(len(n.lines)-1, 0) // the line breaks
	for _, w := range n.lines {
		size += bar(w) * len("█")
	}
	var b strings.Builder
	b.Grow(size)
	for i, w := range n.lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		for range bar(w) {
			b.WriteString("█")
		}
	}

	// The shimmer's band is off the skeleton at phase 0, so it is only drawn
	// once it moves.
	text := Text(b.String())
	switch {
	case !n.styled:
		return Transition(n.phase, text, skeletonBars{})
	case n.phase != 0:
		return Transition(n.phase, text.Style(n.style), fx.Shimmer{})
	default:
		return text.Style(n.style)
	}
}

// skeletonBars draws an unstyled skeleton's bars, in the terminal's
// foreground, faded most of the way into its background, with the shimmer's
// band at t over them. It is one effect, so they are drawn on one surface.
type skeletonBars struct{}

// Apply implements [fx.Effect].
func (skeletonBars) Apply(s *canvas.Surface, t float64) {
	fx.Dim{Amount: 0.8}.Apply(s, 1)
	fx.Shimmer{}.Apply(s, t)
}

// wraps reports whether text node n, box i, unstyled and set to wrap,
// wraps when drawn w cells wide: whether a line of it is wider than w. A
// cell takes at least a byte, so text no longer than w in bytes, as a label
// tends to be, fits without being measured.
func (e *engine) wraps(i int, n TextNode, w int) bool {
	if n.styled || n.truncate || n.nowrap || w <= 0 || len(n.s) <= w {
		return false
	}
	b := &e.boxes[i]
	if b.textW == 0 {
		b.textW, _ = e.cache.Size(n.s) // laid out without being measured
	}
	return b.textW > w
}

// clipLines returns styled node n with its text as its style renders it
// before wrapping it, as [textfit.StyleText] makes it, and each line cut to
// the room it has inside w cells, or inside the style's own width for a w
// of zero, so that Lip Gloss has nothing to wrap. Lines are measured as Lip
// Gloss measures them, whatever the renderer measures with, as it wraps any
// line it finds wider. An inline style does not wrap, so is not cut.
func clipLines(n TextNode, w int) TextNode {
	n.s, n.style = textfit.StyleText(n.s, n.style)
	if w <= 0 {
		w = unbounded
	}
	room := textfit.LineWidth(n.style, w)
	if len(n.s) <= room || n.style.GetInline() {
		return n // a cell takes at least a byte, so every line fits
	}
	var b strings.Builder
	for i, line := range strings.Split(n.s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(ansi.Truncate(line, room, ""))
	}
	n.s = b.String()
	return n
}

// textOf returns what a text node shows at w×h, or at its natural size for
// a w or h of zero, measuring with method. Lines wider than w wrap, unless
// the node is truncated or does not wrap. A width or height the style sets itself is kept.
// For a truncated node cut to fit, full is the line it was cut from, as its
// style's transform made it; it is empty otherwise.
func textOf(n TextNode, w, h int, method ansi.Method) (out, full string) {
	if n.truncate {
		var inner int
		n, inner = truncLine(n, w)
		if method.StringWidth(n.s) > inner {
			full, n.s = n.s, textfit.Truncate(n.s, inner, method)
		}
	}
	if !n.styled {
		if w > 0 && !n.truncate && !n.nowrap {
			// Unstyled text is drawn as it is, with no style to fill its
			// box, so it is only wrapped, not padded to w×h.
			return linebuf.Wrap(n.s, method, w), full
		}
		return n.s, full // cut off at the edge of its box if too wide
	}
	if n.nowrap {
		n = clipLines(n, w)
	}
	st := n.style
	if w > 0 && st.GetWidth() == 0 {
		st = st.Width(max(w-st.GetHorizontalMargins(), 0))
	}
	if h > 0 && st.GetHeight() == 0 {
		st = st.Height(max(h-st.GetVerticalMargins(), 0))
	}
	return textfit.Render(st, n.s), full
}

// truncLine returns truncated node n as its line is cut, w cells wide or at
// its natural width for a w of zero: for a styled node, with its text as
// its style renders it first, as [textfit.StyleText] makes it, so all of it
// is kept to one line, and the room the line has.
func truncLine(n TextNode, w int) (_ TextNode, room int) {
	if n.styled {
		s, style := textfit.StyleText(n.s, n.style)
		if s != n.s {
			s = textfit.OneLine(s) // what the style added
		}
		n.s, n.style = s, style
	}
	if w <= 0 {
		w = unbounded
	}
	return n, textfit.LineWidth(n.style, w)
}

// cutFrom returns the line truncated node n is cut from when w cells wide,
// or "" when it fits, as [textOf] decides without drawing it.
func cutFrom(n TextNode, w int, method ansi.Method) string {
	n, room := truncLine(n, w)
	if method.StringWidth(n.s) > room {
		return n.s
	}
	return ""
}

// measureText returns the natural size of a text node within avail. Text
// too wide for avail wraps, and is measured wrapped, unless it is
// truncated or does not wrap. A styled node is measured from its style's frame rather than
// rendered, unless it wraps or its style changes it in ways only rendering
// tells.
func (e *engine) measureText(i int, n TextNode, avail Size) Size {
	w, h, tab := e.cache.SizeTab(n.s)
	e.boxes[i].textW = w
	if !n.styled {
		if w > avail.W && avail.W > 0 && !n.truncate && !n.nowrap {
			// Too wide: measured wrapped to the available width.
			return e.rendered(i, n, avail.W).size
		}
		return Size{W: w, H: h}
	}
	// Lip Gloss's Width and Height include padding and borders, not margins.
	st, f := n.style, e.frameOf(i, n.style)
	if sw := st.GetWidth(); sw > 0 {
		w = sw + f.mx
	} else {
		w += f.l + f.r
	}
	h = max(h+f.t+f.b-f.my, st.GetHeight()) + f.my
	// Tabs drawn as spaces, a string the style holds, a transform, and an
	// inline style, which joins the lines of text not truncated to one
	// already, change the text in ways only rendering tells.
	changed := tab && textfit.TabWidth(st) >= 0 || st.GetTransform() != nil || st.Value() != "" || st.GetInline() && !n.truncate
	if (n.truncate || n.nowrap) && !changed {
		// Truncated or unwrapped lines are cut to fit rather than wrapped,
		// so its size follows from the style alone, without rendering a
		// long text.
		if mw := st.GetMaxWidth(); mw > 0 {
			w = min(w, mw)
		}
		if mh := st.GetMaxHeight(); mh > 0 {
			h = min(h, mh)
		}
		if st.GetWidth() == 0 {
			w = min(w, avail.W)
		}
		return Size{W: w, H: h}
	}
	if changed || st.GetWidth() > 0 || st.GetMaxWidth() > 0 || st.GetMaxHeight() > 0 {
		// The style changes the text, or wraps it to a width of its own.
		natural := e.rendered(i, n, 0).size
		w, h = natural.W, natural.H
	}
	if w > avail.W {
		// Too wide: rendered at the available width, where it wraps.
		return e.rendered(i, n, avail.W).size
	}
	return Size{W: w, H: h}
}

// textWidth is a text node's box, and a width it was rendered at, or 0 for
// its natural size.
type textWidth struct{ box, w int }

// textMemo is the size of a text node as rendered at a width in the last
// frame, and for an unstyled node, the text as wrapped to it.
type textMemo struct {
	style            lipgloss.Style
	s                string
	styled, truncate bool
	nowrap           bool
	size             Size
	wrapped          string
}

// rendered returns the memo of text node n, box i, rendered w cells wide,
// or at its natural size for 0. Rendering with Lip Gloss is slow, and a
// long text wrapped to fit, styled or not, takes long enough to wrap that
// doing it every frame would be most of the frame, so it is kept from frame
// to frame while the box shows the same text in the same style, at each
// width that the last frame measured or drew it at: a row can measure a
// child at more than one width in a frame.
func (e *engine) rendered(i int, n TextNode, w int) *textMemo {
	m := e.textMemos.At(textWidth{box: i, w: w})
	e.scratch = n.style
	if v := &m.V; m.OK && v.styled == n.styled && v.truncate == n.truncate && v.nowrap == n.nowrap && v.s == n.s && same.Style(&v.style, &e.scratch) {
		return v
	}
	out, _ := textOf(n, w, 0, e.method)
	sw, sh := e.cache.Size(out)
	m.OK, m.V = true, textMemo{style: n.style, s: n.s, styled: n.styled, truncate: n.truncate, nowrap: n.nowrap, size: Size{W: sw, H: sh}}
	if !n.styled {
		// Kept for drawing it. A styled node is drawn at its height too, so
		// what it was measured as is not what is drawn.
		m.V.wrapped = out
	}
	return &m.V
}

// WidthMethod returns how the renderer laying out with ctx measures text,
// set with [WithWidthMethod], for a component that measures or cuts strings
// itself, as with [ansi.Method.StringWidth] and [ansi.Method.Truncate].
func (ctx Context) WidthMethod() ansi.Method {
	if ctx.wc {
		return ansi.WcWidth
	}
	return ansi.GraphemeWidth
}
