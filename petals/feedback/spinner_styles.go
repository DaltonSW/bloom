// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"image/color"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// OutcomeMark is what a finished [Spinner] shows in place of its spin.
type OutcomeMark struct {
	// Glyph is the mark, such as "✓".
	Glyph string
	// Style draws it.
	Style lipgloss.Style
}

// SpinnerStyles is how a [Spinner] looks and moves, from
// [DefaultSpinnerStyles] or [SpinnerStylesFor].
type SpinnerStyles struct {
	// Spin is how the glyph moves.
	Spin Spin
	// Still shows in place of the spin while motion is off, such as "…".
	// While motion is reduced, it breathes instead, fading in and out,
	// where colors can be mixed.
	Still string

	// Glyph draws the spin's cells, fully lit, and Dim them unlit, at 0,
	// such as the end of a trail or a track: a cell is mixed between them
	// by how lit it is. Where colors can't be mixed, a cell is drawn in
	// Dim, Glyph, or Glyph in bold, by how lit it is.
	Glyph, Dim lipgloss.Style
	// Gradient, given two colors or more, colors the spin's cells from the
	// first color to the last across them, and back, in place of Glyph's
	// color. Flow is how long it takes to flow across them and back; zero
	// holds it still. A spin one cell wide shows each of its colors in
	// turn, as it flows.
	Gradient []color.Color
	Flow     time.Duration
	// Blend is whether colors may be mixed, as they can in true color and
	// 256 colors, where none of them is one of the terminal's 16, which are
	// whatever the terminal makes them. Without it, a cell of a gradient
	// takes the nearest of its colors, a cell's light comes in steps, and
	// the label's shimmer is a bold band.
	Blend bool

	// Label draws the label. While it shimmers, it's drawn in Dull, with
	// the band of light at its brightest in Shine.
	Label, Dull, Shine lipgloss.Style
	// Shimmer is how long a band of light takes to sweep across the label,
	// such as 1.6 seconds; zero is no shimmer. ShimmerWidth is how many
	// cells wide the band is.
	Shimmer      time.Duration
	ShimmerWidth int
	// Reverse runs it all backwards: the spin's frames, last to first, so
	// [Dots] turns the other way and a [Wave] travels left, the gradient's
	// flow, and the shimmer, which sweeps from the right.
	Reverse bool

	// Entrance is how long the spinner takes to come in once it shows: each
	// cell of its spin, and each character of its label, stands as a dim
	// "·" until its own moment within it, at random, so it fills in as if
	// tuned in. Zero shows it all at once, as does motion that isn't full.
	// The label's shimmer starts once it's in.
	Entrance time.Duration

	// Ellipsis follows the label with dots that count up, ".", "..",
	// "...", in Dull, or "…" while motion is reduced or off.
	Ellipsis bool

	// Elapsed draws the time spent, and Slow the time once it's past
	// [Spinner.SlowAfter].
	Elapsed, Slow lipgloss.Style
	// Gap is how many cells there are between the glyph, the label and the
	// time.
	Gap int

	// Succeeded, Failed, Warned and Canceled are what shows in place of
	// the spin once the spinner finishes with each [Outcome].
	Succeeded, Failed, Warned, Canceled OutcomeMark

	// Motion is how much the spinner moves: [anim.Full] spins, and
	// [anim.Reduced] and [anim.Off] show Still in place of the spin. The
	// program's level, from [anim.SetMotion], lowers it further.
	Motion anim.MotionLevel
}

// DefaultSpinnerStyles returns [Dots] in the [style.Primary] tone, on sc.
func DefaultSpinnerStyles(sc style.Scope) SpinnerStyles {
	return SpinnerStylesFor(sc, Dots, style.Primary)
}

// SpinnerStylesFor returns spin, on sc, in tones: with one, the spin is in
// its color, and with more, it's colored along a gradient of theirs that
// flows across it, such as [style.Primary] to [style.Secondary]. Where
// colors can't be mixed, as with 16 colors, each cell takes the nearest of
// the tones' colors, and its light comes in steps, bold, plain and dim, so
// a trail still reads without color.
//
// The label is body text, the time muted, and once it's past
// [Spinner.SlowAfter], in the [style.Warning] tone. A finished spinner
// shows ✓, ✗, ! or – in the success, danger, warning or subtle tone. The
// spinner moves as the theme's [style.Theme.MotionLevel] allows.
//
// The label doesn't shimmer: set Shimmer, such as to 1.6 seconds, for it
// to.
func SpinnerStylesFor(sc style.Scope, spin Spin, tones ...style.Tone) SpinnerStyles {
	if len(tones) == 0 {
		tones = []style.Tone{style.Primary}
	}
	t := sc.Theme()
	glyph := sc.ToneText(tones[0])
	s := SpinnerStyles{
		Spin:         spin,
		Still:        "…",
		Glyph:        glyph,
		Dim:          sc.Subtle(),
		Label:        sc.Text(),
		Dull:         sc.Muted(),
		Shine:        sc.Text().Bold(true),
		ShimmerWidth: 6,
		Elapsed:      sc.Muted(),
		Slow:         sc.ToneText(style.Warning),
		Gap:          1,
		Succeeded:    OutcomeMark{Glyph: "✓", Style: sc.ToneText(style.Success).Bold(true)},
		Failed:       OutcomeMark{Glyph: "✗", Style: sc.ToneText(style.Danger).Bold(true)},
		Warned:       OutcomeMark{Glyph: "!", Style: sc.ToneText(style.Warning).Bold(true)},
		Canceled:     OutcomeMark{Glyph: "–", Style: sc.Subtle()},
		Motion:       t.MotionLevel(),
	}
	if len(tones) > 1 {
		s.Gradient = make([]color.Color, len(tones))
		for i, tn := range tones {
			s.Gradient[i] = sc.ToneText(tn).GetForeground()
		}
		s.Flow = 1600 * time.Millisecond
	}
	s.Blend = t.Depth() <= style.Depth256 && mixable(s.Glyph.GetForeground(), s.Dim.GetForeground(),
		s.Dull.GetForeground(), s.Shine.GetForeground()) && mixable(s.Gradient...)
	return s
}

// mixable reports whether each of cs is a color of its own, rather than
// one of the terminal's 16, which is whatever the terminal makes it, so
// can't be mixed with another.
func mixable(cs ...color.Color) bool {
	for _, c := range cs {
		if !style.HasColor(c) {
			return false
		}
		switch c := c.(type) {
		case ansi.BasicColor:
			return false
		case ansi.IndexedColor:
			if c < 16 {
				return false
			}
		}
	}
	return true
}

// mark returns what shows for outcome o.
func (s *SpinnerStyles) mark(o Outcome) OutcomeMark {
	switch o {
	case Succeeded:
		return s.Succeeded
	case Failed:
		return s.Failed
	case Warned:
		return s.Warned
	case Canceled:
		return s.Canceled
	case Running:
	}
	return OutcomeMark{}
}
