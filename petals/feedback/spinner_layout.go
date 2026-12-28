// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the glyph, then the label, cut with "…"
// where it doesn't fit, its whole text in its tooltip, then the time spent,
// on one line, at its own size. Before its [Spinner.Delay] is up, it's
// nothing at all.
func (s *Spinner) Layout(ctx bloom.Context) bloom.Child {
	el := s.Elapsed()
	st := s.styles.In(ctx)
	level := motion(st.Motion)
	if s.spinning && el < s.delay {
		// Laid out, it's about to be drawn, once its delay is up.
		s.metronome().laidOut(s.delay - el)
		return nil
	}
	// Its motion is drawn as at the start of the step it's in, and its
	// metronome beats as the next begins. Its time is as it is: it changes
	// on the next step, or as it's drawn for another reason.
	moved := el
	if s.spinning {
		var lasts time.Duration
		lasts, moved = s.step(&st, level, el)
		s.metronome().laidOut(lasts)
	}
	sw := st.Spin.Width()
	enter := s.entering(&st, level, moved, sw)

	parts := make([]bloom.Child, 0, 4)
	// The glyph and the time keep their room: the label gives way first.
	glyph := s.glyph(&st, level, moved, sw, enter)
	parts = append(parts, bloom.Auto(bloom.Text(glyph).NoWrap()).Min(ansi.StringWidth(glyph)))
	if s.label != "" {
		label := st.Label.Render(s.label)
		switch {
		case enter != nil:
			label = arriving(&st, s.label, sw, enter)
		case s.spinning && level == anim.Full && st.Shimmer > 0:
			// From the left, once the spinner shows and has come in.
			// It slides as it's drawn, rather than in steps.
			label = shimmer(&st, s.label, max(el-s.delay-st.Entrance, 0))
		}
		node := bloom.Auto(bloom.Text(label).Truncate())
		if st.Ellipsis && s.spinning {
			// The dots keep their room as they count, so what follows
			// holds still.
			node = bloom.Auto(bloom.Row(node, bloom.Fixed(3, bloom.Text(st.Dull.Render(ellipsis(level, moved))).NoWrap())))
		}
		parts = append(parts, node)
	}
	if s.after >= 0 && el >= s.after && !s.started.IsZero() {
		t := st.Elapsed
		if s.slowAfter > 0 && el > s.slowAfter {
			t = st.Slow
		}
		at := formatElapsed(el)
		parts = append(parts, bloom.Auto(bloom.Text(t.Render(at)).NoWrap()).Min(len(at)))
	}
	// At its own size both ways, as rows and columns stretch what's in
	// them the other way.
	return bloom.Column(bloom.Auto(bloom.Row(parts...).Gap(st.Gap)))
}

// dotEvery is how long each step of the ellipsis' count shows.
const dotEvery = 400 * time.Millisecond

// pace is how often what the spinner draws changes, at el, but for its
// shimmer: with each frame of its spin, while it turns; 15 times a second
// while only its gradient's flow or its entrance moves, or with motion
// reduced, while it breathes; as its dots count; or each second, for its
// time. It's 0 where nothing changes.
func (s *Spinner) pace(st *SpinnerStyles, level anim.MotionLevel, el time.Duration) time.Duration {
	label := s.label != ""
	switch {
	case level == anim.Full && st.Spin.Len() > 1 && st.Spin.Every > 0:
		return st.Spin.Every
	case level == anim.Full && (len(st.Gradient) > 1 && st.Flow > 0 || el-s.delay < st.Entrance),
		level == anim.Reduced && st.Blend:
		return time.Second / 15
	case level == anim.Full && label && st.Ellipsis:
		return dotEvery
	case s.after >= 0:
		return time.Second
	}
	return 0
}

// step returns how long what the spinner draws at el, past its delay, stays
// as it is, or 0 for until something else changes, and el back at the start
// of the step it's in, to draw its motion as. Its steps come at its pace:
// on the clock, below a second, so spinners of the same pace change
// together, or else from its start, so its time counts whole seconds. Its
// shimmer, which slides, rather than stepping, asks to be drawn again as
// it moves a cell.
func (s *Spinner) step(st *SpinnerStyles, level anim.MotionLevel, el time.Duration) (lasts, at time.Duration) {
	at = el
	if p := s.pace(st, level, el); p > 0 {
		into := el % p
		if p < time.Second {
			into = time.Duration(s.started.Add(el).UnixNano() % int64(p))
		}
		lasts, at = p-into, max(el-into, s.delay)
	}
	if level == anim.Full && s.label != "" && st.Shimmer > 0 && el-s.delay >= st.Entrance {
		// Across the label, and the band's width past each end of it.
		cell := st.Shimmer / time.Duration(ansi.StringWidth(ansi.Strip(s.label))+max(st.ShimmerWidth, 1))
		if lasts == 0 || cell < lasts {
			lasts = cell
		}
	}
	return lasts, at
}

// ellipsis is the dots after the label: counting up, a dot every 400ms,
// with full motion, and "…" otherwise.
func ellipsis(level anim.MotionLevel, el time.Duration) string {
	if level != anim.Full {
		return "…"
	}
	return [...]string{"   ", ".  ", ".. ", "..."}[int(el/dotEvery)%4]
}

// entering returns, while the spinner comes in, over its
// [SpinnerStyles.Entrance] from when it shows, whether part i of it has come
// in: cell i of its spin, or for i past them, a character of its label.
// They come in one at a time, in an order shuffled once for each start, so
// it's the same each time it's drawn. Its spin is sw cells wide. Once it's
// all in, or without an entrance, it returns nil.
func (s *Spinner) entering(st *SpinnerStyles, level anim.MotionLevel, el time.Duration, sw int) func(i int) bool {
	in := el - s.delay
	if st.Entrance <= 0 || level != anim.Full || !s.spinning || in >= st.Entrance {
		return nil
	}
	n := sw
	for range graphemes(ansi.Strip(s.label)) {
		n++
	}
	seed := uint64(s.started.UnixNano())            //nolint:gosec // only bits, for a seed.
	order := rand.New(rand.NewPCG(seed, 0)).Perm(n) //nolint:gosec // a shuffle, not a secret.
	arrived := int(int64(n) * int64(max(in, 0)) / int64(st.Entrance))
	return func(i int) bool { return i >= n || order[i] < arrived }
}

// pending is what stands in for a part of the spinner that hasn't come in
// yet, gw cells wide.
func pending(gw int) string { return strings.Repeat("·", max(gw, 1)) }

// arriving draws label as it comes in: each character that has, in Label,
// and each that hasn't, as a dim "·". Its characters are parts from, on.
func arriving(st *SpinnerStyles, label string, from int, in func(i int) bool) string {
	label = ansi.Strip(label)
	var sb, run strings.Builder
	runIn := true
	flush := func() {
		if run.Len() == 0 {
			return
		}
		if runIn {
			sb.WriteString(st.Label.Render(run.String()))
		} else {
			sb.WriteString(st.Dim.Render(run.String()))
		}
		run.Reset()
	}
	i := from
	for g, gw := range graphemes(label) {
		here := in(i) || g == " "
		i++
		if here != runIn {
			flush()
			runIn = here
		}
		if !here {
			g = pending(gw)
		}
		run.WriteString(g)
	}
	flush()
	return sb.String()
}

// glyph draws the spin, sw cells wide, or what stands in for it, padded to
// the width of the widest of them, so the label holds still as it changes.
// While it comes in, a cell that enter says hasn't stands as a dim "·".
func (s *Spinner) glyph(st *SpinnerStyles, level anim.MotionLevel, el time.Duration, sw int, enter func(int) bool) string {
	return spinGlyph(st, s.outcome, s.spinning, level, el, sw, enter)
}

// spinGlyph draws a spin, sw cells wide, el into it, or what stands in for
// it: outcome's mark once it's finished, or [SpinnerStyles.Still] while it
// isn't spinning, or motion doesn't allow it.
func spinGlyph(st *SpinnerStyles, outcome Outcome, spinning bool, level anim.MotionLevel, el time.Duration, sw int,
	enter func(int) bool,
) string {
	w := max(sw, ansi.StringWidth(st.Still))
	var sb strings.Builder
	switch {
	case outcome != Running:
		m := st.mark(outcome)
		sb.WriteString(m.Style.Render(m.Glyph))
		w = max(w, ansi.StringWidth(m.Glyph))
		padRight(&sb, w-ansi.StringWidth(m.Glyph))
	case spinning && level == anim.Full && st.Spin.Len() > 0:
		i := st.Spin.Index(el)
		if st.Reverse {
			i = st.Spin.Len() - 1 - i
		}
		cells(&sb, st, st.Spin.Frame(i), el, enter)
		padRight(&sb, w-sw)
	case spinning && level == anim.Reduced && st.Blend:
		// A breath: from dim to lit and back, in place.
		lit := breathAt(el, 0.3)
		c := mix(st.Dim.GetForeground(), st.color(0, 1, el), lit)
		sb.WriteString(st.Glyph.Foreground(c).Render(st.Still))
		padRight(&sb, w-ansi.StringWidth(st.Still))
	default:
		sb.WriteString(st.Glyph.Render(st.Still))
		padRight(&sb, w-ansi.StringWidth(st.Still))
	}
	return sb.String()
}

func padRight(sb *strings.Builder, n int) {
	if n > 0 {
		sb.WriteString(strings.Repeat(" ", n))
	}
}

// cells draws a frame's cells into sb, each colored by where it is in the
// gradient, if any, and how lit it is, or as a dim "·", where enter says it
// hasn't come in.
func cells(sb *strings.Builder, st *SpinnerStyles, frame []Cell, el time.Duration, enter func(int) bool) {
	for x, c := range frame {
		if c.Glyph == " " {
			sb.WriteByte(' ')
			continue
		}
		if enter != nil && !enter(x) {
			sb.WriteString(st.Dim.Render(pending(ansi.StringWidth(c.Glyph))))
			continue
		}
		if !st.Blend {
			sb.WriteString(st.stepped(c.Lit, x, len(frame), el).Render(c.Glyph))
			continue
		}
		fg := mix(st.Dim.GetForeground(), st.color(x, len(frame), el), c.Lit)
		sb.WriteString(st.Glyph.Foreground(fg).Render(c.Glyph))
	}
}

// stepped is the style of a cell, by how lit it is, from 0 to 1, where
// colors can't be mixed: Dim, below about a third, Glyph, or in the
// gradient's nearest color, and in bold from three quarters.
func (s *SpinnerStyles) stepped(lit float64, x, w int, el time.Duration) lipgloss.Style {
	if lit < 0.35 {
		return s.Dim
	}
	g := s.Glyph
	if len(s.Gradient) > 1 {
		g = g.Foreground(s.color(x, w, el))
	}
	if lit >= 0.75 {
		g = g.Bold(true)
	}
	return g
}

// color is the color of cell x of w at el: Glyph's, or where it is in the
// gradient, which spans the cells there and back, flowing over Flow.
func (s *SpinnerStyles) color(x, w int, el time.Duration) color.Color {
	n := len(s.Gradient)
	if n < 2 {
		return s.Glyph.GetForeground()
	}
	// The gradient runs from the first color to the last, and back, over
	// u from 0 to 1, so it loops without a seam. The cells show half of
	// it, the first color to the last, at rest.
	u := float64(x) / float64(2*max(w-1, 1))
	if s.Flow > 0 {
		ph := float64(el%s.Flow) / float64(s.Flow)
		if s.Reverse {
			ph = -ph
		}
		u += ph
	}
	u -= math.Floor(u)
	pos := u * 2 * float64(n-1) // along the stops, there and back
	if pos > float64(n-1) {
		pos = 2*float64(n-1) - pos
	}
	return stopAt(s.Gradient, s.Blend, pos)
}

// stopAt is the color pos along stops, from 0 to the last's index: mixed
// between the stops either side, or where colors can't be mixed, the
// nearest of them.
func stopAt(stops []color.Color, blend bool, pos float64) color.Color {
	if !blend {
		return stops[int(math.Round(pos))]
	}
	i := min(int(pos), len(stops)-2)
	return mix(stops[i], stops[i+1], pos-float64(i))
}

// shimmer draws label in Dull, a band of light ShimmerWidth cells wide in
// Shine sweeping across it once each Shimmer, from the left, or from the
// right, reversed. Where colors can be mixed, the band fades in and out
// along its width; otherwise, its middle is drawn in Shine.
func shimmer(st *SpinnerStyles, label string, el time.Duration) string {
	label = ansi.Strip(label)
	width := ansi.StringWidth(label)
	half := float64(max(st.ShimmerWidth, 1)) / 2
	// The band's middle runs from just before the label to just past it,
	// or back, reversed.
	ph := float64(el%st.Shimmer) / float64(st.Shimmer)
	if st.Reverse {
		ph = 1 - ph
	}
	center := -half + ph*(float64(width)+2*half)

	from, to := st.Dull.GetForeground(), st.Shine.GetForeground()
	var sb, dull strings.Builder
	flush := func() {
		if dull.Len() > 0 {
			sb.WriteString(st.Dull.Render(dull.String()))
			dull.Reset()
		}
	}
	x := 0
	for g, gw := range graphemes(label) {
		k := 1 - math.Abs(float64(x)+float64(gw)/2-center)/half
		x += gw
		f := smoothstep(k)
		if k <= 0 || !st.Blend && f <= 0.5 {
			// Outside the band, the dull text runs on.
			dull.WriteString(g)
			continue
		}
		flush()
		cs := st.Shine
		if st.Blend {
			cs = st.Dull
			if f > 0.5 {
				cs = st.Shine
			}
			cs = cs.Foreground(mix(from, to, f))
		}
		sb.WriteString(cs.Render(g))
	}
	flush()
	return sb.String()
}

// smoothstep eases k, from 0 to 1, in and out.
func smoothstep(k float64) float64 {
	k = min(max(k, 0), 1)
	return k * k * (3 - 2*k)
}

// mixSteps is how many colors there are along the way from one color to
// another, when they're mixed.
const mixSteps = 32

// ramps holds the ways between colors mixed so far, so each is worked out
// once: there are few, from the colors of a theme.
var ramps struct {
	mu sync.Mutex
	m  map[[2]rgba][]color.Color
}

// rgba is a color's channels, as [color.Color.RGBA] returns them.
type rgba [4]uint32

func channels(c color.Color) rgba {
	r, g, b, a := c.RGBA()
	return rgba{r, g, b, a}
}

// mix returns a moved t of the way to b, or b itself where either has no
// color, as where colors aren't drawn. It mixes them with
// [lipgloss.Blend1D], as the eye sees colors, so the way between two bright
// colors stays bright, rather than passing through a muddy gray.
func mix(a, b color.Color, t float64) color.Color {
	if !style.HasColor(a) || !style.HasColor(b) {
		return b
	}
	switch {
	case t <= 0:
		return a
	case t >= 1:
		return b
	}
	key := [2]rgba{channels(a), channels(b)}
	ramps.mu.Lock()
	ramp, ok := ramps.m[key]
	if !ok {
		if len(ramps.m) >= 1024 {
			// Themes come and go: forget the ways between old colors.
			clear(ramps.m)
		}
		if ramps.m == nil {
			ramps.m = make(map[[2]rgba][]color.Color)
		}
		ramp = lipgloss.Blend1D(mixSteps, a, b)
		ramps.m[key] = ramp
	}
	ramps.mu.Unlock()
	return ramp[int(math.Round(t*(mixSteps-1)))]
}
