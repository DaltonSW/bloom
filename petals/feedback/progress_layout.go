// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// minBar is the fewest cells a bar that fills its room keeps, as its
// readouts give way.
const minBar = 4

// Layout implements [bloom.Child]: the bar, filling the room it's given,
// or as wide as [Progress.Width] sets, then the readouts, on one line. A
// segmented bar of a whole total is no wider than its segments. As room
// runs short, the rate and the times give way first.
func (p *Progress) Layout(ctx bloom.Context) bloom.Child {
	st := p.styles.In(ctx)
	level := motion(st.Motion)
	el := p.Elapsed()

	inside, within := "", Readout(0)
	if st.Inside && st.Bar.Gap <= 0 && p.Known() {
		switch {
		case p.readouts&Percent != 0:
			inside, within = strings.TrimSpace(p.percent()), Percent
		case p.readouts&Count != 0:
			inside, within = strings.TrimSpace(p.count()), Count
		}
		if p.width > 0 && p.width < ansi.StringWidth(inside) {
			inside, within = "", 0 // it doesn't fit: it's drawn after the bar
		}
	}

	parts := make([]bloom.Child, 0, 6)
	bar := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := ctx.Width()
		if p.ticking(&st) {
			p.metronome().laidOut(p.lasts(&st, level, el, w))
		}
		return bloom.Text(p.draw(&st, level, el, w, inside)).NoWrap()
	})
	// Drawn inside, the readout keeps its room in the bar.
	switch slot := bloom.Fill(bar).Min(max(minBar, ansi.StringWidth(inside))); {
	case p.width > 0:
		parts = append(parts, bloom.Fixed(p.width, bar))
	case st.Bar.Gap > 0 && p.Known() && p.steps() > 0:
		// A segment for each step, and no wider.
		parts = append(parts, slot.Max(p.steps()*(1+st.Bar.Gap)-st.Bar.Gap))
	default:
		parts = append(parts, slot)
	}

	// What's drawn inside isn't drawn again after it.
	add := func(r Readout, text string, s lipgloss.Style, collapse bool) {
		if p.readouts&r == 0 || r == within || text == "" {
			return
		}
		n := bloom.Auto(bloom.Text(s.Render(text)).NoWrap()).Min(ansi.StringWidth(text))
		if collapse {
			n = n.Collapsible(1)
		}
		parts = append(parts, n)
	}
	pct := st.Percent
	if f := p.Fraction(); st.TintPercent && p.Known() {
		pct = pct.Foreground(st.fillAt(f, f))
	}
	if p.Known() {
		add(Percent, p.percent(), pct, false)
	}
	add(Count, p.count(), pct, false)
	if p.readouts&Rate != 0 {
		r, ok := p.Rate()
		text := "–/s"
		if ok {
			text = p.unit(r) + "/s"
		}
		add(Rate, text, st.Detail, true)
	}
	if !p.started.IsZero() {
		add(Elapsed, formatElapsed(el), st.Detail, true)
	}
	if p.Known() {
		text := "eta –"
		if d, ok := p.ETA(); ok {
			text = "eta " + formatETA(d)
		}
		add(ETA, text, st.Detail, true)
	}
	return bloom.Row(parts...).Gap(st.Gap)
}

// percent is how much is done, as " 62%", whole, and 100% only once it's
// all done, padded to the width of "100%", so what follows holds still.
func (p *Progress) percent() string {
	// Nudged, as 0.29*100 is just under 29.
	pct := int(math.Floor(p.Fraction()*100 + 1e-9))
	if p.Done() {
		pct = 100
	} else {
		pct = min(pct, 99) // the nudge can't round it up to all done
	}
	s := strconv.Itoa(pct) + "%"
	return strings.Repeat(" ", 4-len(s)) + s
}

// count is how much is done of the total, as "7/10", padded to the width
// of the total done, so what follows holds still, or how much is done
// alone while the total isn't known.
func (p *Progress) count() string {
	if !p.Known() {
		return p.unit(p.value)
	}
	total := p.unit(p.total)
	done := p.unit(p.value)
	return strings.Repeat(" ", max(ansi.StringWidth(total)-ansi.StringWidth(done), 0)) + done + "/" + total
}

// lasts is how long what the bar draws, w cells wide, at el, stays as it
// is: until the sweep or the glint moves a cell, or with motion reduced, a
// step of the sweep's breath, or until the time shown next changes.
func (p *Progress) lasts(st *ProgressStyles, level anim.MotionLevel, el time.Duration, w int) time.Duration {
	var d time.Duration
	if p.readouts&(Rate|Elapsed|ETA) != 0 {
		d = time.Second - el%time.Second
	}
	var step time.Duration
	switch {
	case p.glints(st):
		step = st.Glint / time.Duration(max(glintTravel(st, w), 1))
	case p.Known() || st.Sweep <= 0:
	case level == anim.Full:
		c, bw := sweepCells(st, w)
		step = st.Sweep / time.Duration(max(c+bw, 1))
	case level == anim.Reduced && st.Blend:
		step = time.Second / 15
	}
	if step > 0 && (d == 0 || step < d) {
		d = step
	}
	return d
}

// draw draws the bar w cells wide, with text over its middle, if any.
func (p *Progress) draw(st *ProgressStyles, level anim.MotionLevel, el time.Duration, w int, text string) string {
	if w <= 0 {
		return ""
	}
	pt := painter{}
	switch {
	case !p.Known():
		p.drawSweep(&pt, st, level, el, w)
	case st.Bar.Gap > 0:
		drawSegments(&pt, st, p.shown(), w, p.steps())
	default:
		var glint func(x float64) float64
		if p.glints(st) {
			glint = glintAt(st, el, w)
		}
		drawBar(&pt, st, p.shown(), w, text, glint)
	}
	return pt.String()
}

// steps is how many steps the total has, for a segment each: a whole
// total of 2 or more, or 0 for as many segments as fit.
func (p *Progress) steps() int {
	if p.total >= 2 && p.total == math.Trunc(p.total) && p.total < 1<<16 {
		return int(p.total)
	}
	return 0
}

// The kinds of a painter's runs: what a cell is part of.
const (
	runFill = iota + 1
	runTrack
	runInsideFill
	runInsideTrack
	runGlint
)

// ink is what a cell is drawn in, for a painter to tell runs apart: what
// it's part of, and its colors, where they're its own.
type ink struct {
	kind   int
	fg, bg color.Color
}

func (a ink) is(b ink) bool {
	return a.kind == b.kind && sameColor(a.fg, b.fg) && sameColor(a.bg, b.bg)
}

// sameColor reports whether a and b are the same color, or both none.
func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return channels(a) == channels(b)
}

// painter draws a line of cells, each run of cells in one ink rendered at
// once, rather than a cell at a time.
type painter struct {
	sb, run strings.Builder
	in      ink
	st      lipgloss.Style
	gap     int // blank cells before the next cell
}

// put adds g, drawn in st, which is in: cells of the same ink next to each
// other are one run.
func (pt *painter) put(in ink, st lipgloss.Style, g string) {
	if pt.run.Len() == 0 || !in.is(pt.in) {
		pt.flush()
		pt.in, pt.st = in, st
	}
	if pt.gap > 0 {
		// Between cells of one run, the gap is drawn in its style, which
		// shows nothing on a blank, as long as it has no background.
		b := &pt.run
		if pt.run.Len() == 0 || style.HasColor(st.GetBackground()) {
			pt.flush()
			b = &pt.sb
		}
		b.WriteString(strings.Repeat(" ", pt.gap))
		pt.gap = 0
	}
	pt.run.WriteString(g)
}

// skip leaves n cells blank.
func (pt *painter) skip(n int) { pt.gap += max(n, 0) }

func (pt *painter) flush() {
	if pt.run.Len() > 0 {
		pt.sb.WriteString(pt.st.Render(pt.run.String()))
		pt.run.Reset()
	}
}

func (pt *painter) String() string {
	pt.flush()
	if pt.gap > 0 {
		pt.sb.WriteString(strings.Repeat(" ", pt.gap))
		pt.gap = 0
	}
	return pt.sb.String()
}

// paint returns base in ink in: its colors, where it has its own.
func paint(base lipgloss.Style, in ink) lipgloss.Style {
	if in.fg != nil {
		base = base.Foreground(in.fg)
	}
	if in.bg != nil {
		base = base.Background(in.bg)
	}
	return base
}

// glintStrength is how far colors in the middle of a glint move toward
// its shine.
const glintStrength = 0.55

// glintTravel is how many cells a glint's band travels each pass, on a bar
// w cells wide: on from before the bar, across it and past it, then a
// third as far again, as a rest between passes.
func glintTravel(st *ProgressStyles, w int) int { return (w + max(st.GlintWidth, 1)) * 3 / 2 }

// glintAt returns how lit a glint makes a place x cells along a bar w cells
// wide, at el, from 0 to 1: a band GlintWidth cells wide, brightest in its
// middle, passing from the left once each Glint.
func glintAt(st *ProgressStyles, el time.Duration, w int) func(x float64) float64 {
	half := float64(max(st.GlintWidth, 1)) / 2
	ph := float64(el%st.Glint) / float64(st.Glint)
	center := ph*float64(glintTravel(st, w)) - half
	return func(x float64) float64 { return smoothstep(1 - math.Abs(x-center)/half) }
}

// glinted is color c, lit by a glint, from 0 to 1, toward st's shine, or
// for lit of 0, c itself.
func (s *ProgressStyles) glinted(c color.Color, lit float64) color.Color {
	if lit <= 0 {
		return c
	}
	shine := s.Shine.GetForeground()
	if !s.Blend {
		if lit >= 0.5 && style.HasColor(shine) {
			return shine
		}
		return c
	}
	return mix(c, shine, lit*glintStrength)
}

// drawBar draws a bar w cells wide, shown of it filled, to a fraction of a
// cell as fine as its partial glyphs, with text over its middle, where it
// fits. Where it has a glint, glint says how lit each place along it is.
func drawBar(pt *painter, st *ProgressStyles, shown float64, w int, text string, glint func(float64) float64) {
	levels := len(st.Bar.Partial) + 1
	units := int(math.Floor(shown*float64(w*levels) + 1e-9))
	full, part := units/levels, units%levels
	track := st.trackColor()
	halves := st.Blend && st.Bar.Half != "" && st.Color != nil

	// colorAt is the fill's color x cells along, lit by the glint.
	colorAt := func(x float64) color.Color {
		c := st.fillAt(shown, x/float64(w))
		if glint != nil {
			c = st.glinted(c, glint(x))
		}
		return c
	}

	tw := ansi.StringWidth(text)
	if tw > w {
		text, tw = "", 0
	}
	from := (w - tw) / 2
	var chars []string
	if text != "" {
		for g := range graphemes(text) {
			chars = append(chars, g)
		}
	}

	x := 0
	for x < w {
		fx := float64(x)
		if text != "" && x >= from && x-from < len(chars) {
			g := chars[x-from]
			if x < full {
				c := colorAt(fx + 0.5)
				pt.put(ink{kind: runInsideFill, fg: c}, onFill(st.InsideFill, c), g)
			} else {
				in := ink{kind: runInsideTrack, bg: track}
				pt.put(in, paint(st.InsideTrack, in), g)
			}
			x += max(ansi.StringWidth(g), 1)
			continue
		}
		switch {
		case x < full && halves:
			// Two colors a cell: the left half, then the right.
			in := ink{kind: runFill, fg: colorAt(fx + 0.25), bg: colorAt(fx + 0.75)}
			g := st.Bar.Half
			if sameColor(in.fg, in.bg) {
				in.bg, g = nil, st.Bar.Full
			}
			pt.put(in, paint(st.Fill, in), g)
		case x < full:
			in := ink{kind: runFill, fg: colorAt(fx + 0.5)}
			pt.put(in, paint(st.Fill, in), st.Bar.Full)
		case x == full && part > 0:
			in := ink{kind: runFill, fg: colorAt(fx + float64(part)/float64(levels)/2), bg: track}
			pt.put(in, paint(st.Fill, in), st.Bar.Partial[part-1])
		case track != nil:
			in := ink{kind: runTrack, bg: track}
			pt.put(in, paint(st.Track, in), " ")
		default:
			pt.put(ink{kind: runTrack}, st.Track, st.Bar.Empty)
		}
		x++
	}
}

// onFill returns in, text drawn on a fill, on one of color c in place of
// its own: as its background, or where it's drawn in reverse video, as
// where colors are the terminal's 16, as its foreground, which reverse
// video makes the fill.
func onFill(in lipgloss.Style, c color.Color) lipgloss.Style {
	switch {
	case !style.HasColor(c):
		return in
	case in.GetReverse():
		return in.Foreground(c)
	case style.HasColor(in.GetBackground()):
		return in.Background(c)
	}
	return in
}

// segmentsIn returns how many segments go in w cells, a gap apart: steps,
// where they fit, or as many as fit.
func segmentsIn(w, gap, steps int) int {
	fit := (w + gap) / (1 + gap)
	if steps > 0 && steps <= fit {
		return steps
	}
	return fit
}

// drawSegments draws a bar w cells wide as segments, each lit once its
// share of shown is done.
func drawSegments(pt *painter, st *ProgressStyles, shown float64, w, steps int) {
	gap := st.Bar.Gap
	n := segmentsIn(w, gap, steps)
	lit := int(math.Floor(shown*float64(n) + 1e-9))
	for i := range n {
		if i > 0 {
			pt.skip(gap)
		}
		if i >= lit {
			pt.put(ink{kind: runTrack}, st.Track, st.Bar.Empty)
			continue
		}
		in := ink{kind: runFill, fg: st.fillAt(shown, (float64(i)+0.5)/float64(n))}
		pt.put(in, paint(st.Fill, in), st.Bar.Full)
	}
	pt.skip(w - n*(1+gap) + gap)
}

// sweepCells returns how many cells, or segments, a bar w cells wide
// sweeps across, and how many wide its band is.
func sweepCells(st *ProgressStyles, w int) (c, bw int) {
	c = w
	if st.Bar.Gap > 0 {
		c = segmentsIn(w, st.Bar.Gap, 0)
	}
	bw = min(max(int(math.Round(st.SweepWidth*float64(c))), 1), max(c, 1))
	return c, bw
}

// drawSweep draws a bar w cells wide whose total isn't known: a band of
// light that sweeps across it from the left, its head brightest and its
// tail fading, over [ProgressStyles.Sweep], colored as a full bar is,
// along the band. With motion that isn't full, or before it starts, the
// band stands in the middle, breathing while motion is reduced, where
// colors can be mixed.
func (p *Progress) drawSweep(pt *painter, st *ProgressStyles, level anim.MotionLevel, el time.Duration, w int) {
	c, bw := sweepCells(st, w)
	sweeps := level == anim.Full && !p.started.IsZero() && st.Sweep > 0
	head := float64(el%max(st.Sweep, 1)) / float64(max(st.Sweep, 1)) * float64(c+bw)
	breath := 1.0
	if !sweeps {
		// Standing still, the band is lit evenly, in the middle.
		head = float64(c+bw) / 2
		if level == anim.Reduced && st.Blend && !p.started.IsZero() {
			breath = breathAt(el, 0.4)
		}
	}
	track := st.Track.GetForeground()
	filled := st.trackColor()
	if st.Bar.Gap > 0 {
		filled = nil
	}
	for x := range c {
		if x > 0 {
			pt.skip(st.Bar.Gap)
		}
		lit := 0.0
		if d := head - (float64(x) + 0.5); d >= 0 && d < float64(bw) {
			lit = breath
			if sweeps {
				lit *= 1 - d/float64(bw)
			}
		}
		fill := st.fillAt(1, lit)
		var in ink
		g := st.Bar.Full
		switch {
		case st.Blend && lit > 0:
			in = ink{kind: runFill, fg: mix(track, fill, lit), bg: filled}
		case !st.Blend && lit >= 0.4:
			in = ink{kind: runFill, fg: fill}
		case filled != nil:
			in, g = ink{kind: runTrack, bg: filled}, " "
		default:
			in, g = ink{kind: runTrack}, st.Bar.Empty
		}
		base := st.Fill
		if in.kind == runTrack {
			base = st.Track
		}
		if !style.HasColor(in.fg) {
			in.fg = nil
		}
		pt.put(in, paint(base, in), g)
	}
	pt.skip(w - c*(1+st.Bar.Gap) + st.Bar.Gap)
}
