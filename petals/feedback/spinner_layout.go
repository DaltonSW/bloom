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

// Layout implements [bloom.Child]. The spinner is one line at its natural
// size: the glyph, the label, then the time spent. If the label doesn't fit,
// it's cut with "…", and its full text is in a tooltip. Until its
// [Spinner.Delay] has passed, the spinner takes no space at all.
func (s *Spinner) Layout(ctx bloom.Context) bloom.Child {
	el := s.Elapsed()
	st := s.styles.In(ctx)
	level := motion(st.Motion)
	if s.spinning && el < s.delay {
		// It's laid out but still hidden, so ask for a beat when its
		// delay ends.
		s.metronome().laidOut(s.delay - el)
		return nil
	}
	// Draw the motion at moved, the start of the current step. The next
	// beat comes when the next step starts. Draw the time spent at el, the
	// actual time. It changes with a step, or when the spinner is drawn for
	// another reason.
	moved := el
	if s.spinning {
		var lasts time.Duration
		lasts, moved = s.step(&st, level, el)
		s.metronome().laidOut(lasts)
	}
	sw := st.Spin.Width()
	enter := s.entering(&st, level, moved, sw)

	parts := make([]bloom.Child, 0, 4)
	// The glyph and the time keep their width. The label is cut first.
	glyph := s.glyph(&st, level, moved, sw, enter)
	parts = append(parts, bloom.Auto(bloom.Text(glyph).NoWrap()).Min(ansi.StringWidth(glyph)))
	if s.label != "" {
		label := st.Label.Render(s.label)
		switch {
		case enter != nil:
			label = arriving(&st, s.label, sw, enter)
		case s.spinning && level == anim.Full && st.Shimmer > 0:
			// The shimmer starts once the spinner shows and has filled in.
			// It uses el, not moved, so that it slides smoothly rather than
			// in the spin's steps.
			label = shimmer(&st, s.label, max(el-s.delay-st.Entrance, 0))
		}
		node := bloom.Auto(bloom.Text(label).Truncate())
		if st.Ellipsis && s.spinning {
			// The dots keep the same width as they count, so what follows
			// them doesn't move.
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
	// Rows and columns stretch what's in them across their direction.
	// Nesting the row in a column keeps the spinner at its natural size
	// both ways.
	return bloom.Column(bloom.Auto(bloom.Row(parts...).Gap(st.Gap)))
}

// dotEvery is how long each step of the ellipsis shows.
const dotEvery = 400 * time.Millisecond

// pace returns how often what the spinner draws changes at el, apart from
// its shimmer. The first of these that applies decides:
//
//   - A spin that turns changes with each of its frames.
//   - A gradient that flows, an entrance under way, or a glyph that breathes
//     because motion is reduced changes 15 times a second.
//   - The ellipsis changes with each dot it adds.
//   - The time changes each second.
//
// It returns 0 if nothing changes.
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

// step returns how long what the spinner draws at el stays the same, and the
// time to draw its motion at. el is past the delay. lasts is 0 if the
// drawing changes only when something else does. at is el moved back to the
// start of the current step.
//
// Steps come at the spinner's pace. Steps shorter than a second follow the
// clock, so spinners of the same pace change together. Longer ones count
// from the spinner's start, so its time changes on whole seconds.
//
// The shimmer slides instead of moving in steps, so while there is one,
// lasts is at most the time it takes to move one cell.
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
		// The band crosses the label plus its own width, because it starts
		// and ends out of sight.
		cell := st.Shimmer / time.Duration(ansi.StringWidth(ansi.Strip(s.label))+max(st.ShimmerWidth, 1))
		if lasts == 0 || cell < lasts {
			lasts = cell
		}
	}
	return lasts, at
}

// ellipsis returns the dots after the label, padded to three cells. With
// full motion, there's one more dot every 400ms, from none to three.
// Otherwise it returns "…".
func ellipsis(level anim.MotionLevel, el time.Duration) string {
	if level != anim.Full {
		return "…"
	}
	return [...]string{"   ", ".  ", ".. ", "..."}[int(el/dotEvery)%4]
}

// entering returns a function that reports whether part i of the spinner has
// come in, for use during its [SpinnerStyles.Entrance]. The entrance runs
// from when the spinner first shows. Parts 0 to sw-1 are the cells of the
// spin, which is sw cells wide, and the parts after them are the characters
// of the label.
//
// Parts come in one at a time in a random order. The order is shuffled from
// the start time, so it's the same each time the spinner is drawn. entering
// returns nil if there's no entrance, or once it's over.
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

// pending returns the dots that stand in for a part of the spinner that
// hasn't come in yet, gw cells wide.
func pending(gw int) string { return strings.Repeat("·", max(gw, 1)) }

// arriving draws label during the entrance. Characters that have come in are
// drawn in Label, and each other one is a dim "·". in reports whether a part
// has come in, and from is the part number of the label's first character.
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

// glyph draws the spin, which is sw cells wide, or what replaces it. The
// result is padded so that the label doesn't move when one replaces the
// other. During the entrance, enter reports which cells have come in, and
// the others are drawn as a dim "·".
func (s *Spinner) glyph(st *SpinnerStyles, level anim.MotionLevel, el time.Duration, sw int, enter func(int) bool) string {
	return spinGlyph(st, s.outcome, s.spinning, level, el, sw, enter)
}

// spinGlyph draws the frame of a spin, sw cells wide, that shows after el,
// or what replaces it. A finished spin is replaced by the mark of outcome.
// A spin that isn't spinning, or can't move because of level, is replaced
// by [SpinnerStyles.Still].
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
		// It breathes in place, from dim to lit and back.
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

// cells draws a frame's cells into sb. Each cell is colored by its place in
// the gradient, if there is one, and by how lit it is. If enter is set and
// reports that a cell hasn't come in, the cell is drawn as a dim "·".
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

// stepped returns the style of a cell where colors can't be mixed, by how
// lit it is, from 0 to 1. Below 0.35 it's Dim. Above that it's Glyph, in the
// nearest color of the gradient if there is one, and bold from 0.75.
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

// color returns the color of cell x of w at el. Without a gradient, that's
// Glyph's color. A gradient flows across the cells over Flow, from the first
// color to the last and back.
func (s *SpinnerStyles) color(x, w int, el time.Duration) color.Color {
	n := len(s.Gradient)
	if n < 2 {
		return s.Glyph.GetForeground()
	}
	// As u goes from 0 to 1, the gradient goes from the first color to the
	// last and back, so it loops without a jump. At rest, the cells show
	// half of that, from the first color to the last.
	u := float64(x) / float64(2*max(w-1, 1))
	if s.Flow > 0 {
		ph := float64(el%s.Flow) / float64(s.Flow)
		if s.Reverse {
			ph = -ph
		}
		u += ph
	}
	u -= math.Floor(u)
	pos := u * 2 * float64(n-1) // position along the stops, there and back
	if pos > float64(n-1) {
		pos = 2*float64(n-1) - pos
	}
	return stopAt(s.Gradient, s.Blend, pos)
}

// stopAt returns the color at pos along stops, where pos goes from 0 to the
// last index. It's mixed from the stops on either side of pos, or is the
// nearest one if blend is false.
func stopAt(stops []color.Color, blend bool, pos float64) color.Color {
	if !blend {
		return stops[int(math.Round(pos))]
	}
	i := min(int(pos), len(stops)-2)
	return mix(stops[i], stops[i+1], pos-float64(i))
}

// shimmer draws label in Dull, with a band of light in Shine sweeping across
// it once each st.Shimmer. The band is ShimmerWidth cells wide. It starts
// from the left, or from the right if Reverse is set. Where colors can be
// mixed, the band fades out toward both ends. Otherwise only its middle is
// drawn, in Shine.
func shimmer(st *SpinnerStyles, label string, el time.Duration) string {
	label = ansi.Strip(label)
	width := ansi.StringWidth(label)
	half := float64(max(st.ShimmerWidth, 1)) / 2
	// The middle of the band goes from just before the label to just past
	// it, or the other way if reversed.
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
			// Outside the band, characters are collected into one run of
			// dull text.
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

// smoothstep eases k in and out, after limiting it to between 0 and 1.
func smoothstep(k float64) float64 {
	k = min(max(k, 0), 1)
	return k * k * (3 - 2*k)
}

// mixSteps is how many colors a ramp from one color to another has.
const mixSteps = 32

// ramps caches the ramp between each pair of colors mixed so far, so each is
// computed once. There are few pairs, because the colors come from a theme.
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

// mix returns the color that's t of the way from a to b. If either has no
// color, for example where colors aren't drawn, it returns b.
//
// It mixes with [lipgloss.Blend1D], which follows how colors are perceived.
// The colors between two bright colors therefore stay bright, rather than
// turning a muddy gray.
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
			// Colors of themes no longer in use pile up, so start over.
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
