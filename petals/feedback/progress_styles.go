// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"image/color"
	"slices"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Bar is what a [Progress] bar is drawn of: a glyph for a cell that's
// done, one for a cell still to do, and glyphs for a cell partly done, so
// its edge moves in steps finer than a cell. Take one of the package's,
// [BlockBar], [LineBar] or [SegmentBar], or make one of your own.
type Bar struct {
	// Full is a cell that's done, such as "█", and Empty one still to do,
	// such as "░". Each is one cell wide.
	Full, Empty string
	// Partial are the glyphs of a cell partly done, from the least done to
	// the most, such as the eighths "▏" to "▉", each one cell wide. A bar
	// with seven moves in eighths of a cell, one with one in halves, and
	// one without any in whole cells.
	Partial []string
	// Half, such as "▌", is a cell that's done drawn as two halves: its
	// left in its foreground, and its right in its background. Given it,
	// where colors can be mixed, a fill whose color changes along the bar,
	// as along a gradient, takes two colors a cell, so it changes twice as
	// smoothly.
	Half string
	// Gap, above zero, draws the bar as segments of one cell, Gap cells
	// apart, each lit once its share is done, without partial cells: one
	// for each step of a [Progress.Total] that's whole, where they fit, or
	// as many as fit.
	Gap int
}

// The bars of the package.
var (
	// BlockBar is a bar of full blocks, its edge moving in eighths of a
	// cell, on a shaded track: ████▋░░░░.
	BlockBar = Bar{Full: "█", Empty: "░", Partial: []string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"}, Half: "▌"}
	// LineBar is a thin line gauge: a heavy line on a light one, its edge
	// moving in halves of a cell: ━━━━╾────.
	LineBar = Bar{Full: "━", Empty: "─", Partial: []string{"╾"}}
	// SegmentBar is a row of segments, one for each step where they fit,
	// lit as each is done: ■ ■ ■ □ □. ■ and □ are ambiguous in width: a
	// terminal set to draw them two cells wide, as for CJK text, misaligns
	// what follows them. Set Full and Empty to "▰" and "▱" in place of
	// them, for such a terminal.
	SegmentBar = Bar{Full: "■", Empty: "□", Gap: 1}
)

// ColorFunc colors a [Progress] bar's fill: the color at, from 0 to 1
// along the whole bar, of a bar done, from 0 to 1. Nil is the color of
// [ProgressStyles.Fill]. Build one from a theme's colors with [Gradient],
// [GradientAcross] or [Thresholds], or write one of your own, from
// [style.Scope] roles, rather than colors of its own, so it reads on any
// theme.
type ColorFunc func(done, at float64) color.Color

// Gradient colors a fill from the first of colors to the last, across
// what's done, so the whole of it shows however much is. Where colors
// can't be mixed, such as the terminal's 16, each place takes the nearest
// of them.
func Gradient(colors ...color.Color) ColorFunc {
	along := gradient(colors)
	return func(done, at float64) color.Color {
		if done <= 0 {
			return along(0)
		}
		return along(at / done)
	}
}

// GradientAcross colors a fill from the first of colors to the last, across
// the whole bar, so each place keeps its color, and the last shows only
// once all of it is done, as on a gauge that runs from cool to hot.
func GradientAcross(colors ...color.Color) ColorFunc {
	along := gradient(colors)
	return func(_, at float64) color.Color { return along(at) }
}

// gradient returns the color u of the way along colors, from 0 to 1:
// mixed between the colors either side, or where colors can't be mixed,
// the nearest of them.
func gradient(colors []color.Color) func(u float64) color.Color {
	n := len(colors)
	blend := mixable(colors...)
	return func(u float64) color.Color {
		switch n {
		case 0:
			return nil
		case 1:
			return colors[0]
		}
		return stopAt(colors, blend, min(max(u, 0), 1)*float64(n-1))
	}
}

// Thresholds colors a fill, all of it, by how much is done, for something
// filling up, such as a disk: in the success tone, then the warning tone
// from warn, and the danger tone from danger, as fractions from 0 to 1, on
// sc. Set [ProgressStyles.TintPercent] for the percent to follow it.
func Thresholds(sc style.Scope, warn, danger float64) ColorFunc {
	ok := sc.ToneText(style.Success).GetForeground()
	warning := sc.ToneText(style.Warning).GetForeground()
	bad := sc.ToneText(style.Danger).GetForeground()
	return func(done, _ float64) color.Color {
		switch {
		case done >= danger:
			return bad
		case done >= warn:
			return warning
		}
		return ok
	}
}

// ProgressStyles is how a [Progress] bar looks and moves, from
// [DefaultProgressStyles] or [ProgressStylesFor].
type ProgressStyles struct {
	// Bar is what the bar is drawn of.
	Bar Bar
	// Fill draws the part that's done, and Track the part still to do.
	Fill, Track lipgloss.Style
	// Color, given, colors the fill in place of Fill's color, such as
	// along a [Gradient], or by [Thresholds].
	Color ColorFunc
	// TrackFill draws the track as a fill of Track's color, of blanks, in
	// place of [Bar.Empty], so the partial cell at the edge of the fill
	// runs into it, rather than leaving a sliver of what's under the bar.
	// It needs Track to have a color.
	TrackFill bool
	// Blend is whether colors may be mixed, as they can in true color and
	// 256 colors, where none of them is one of the terminal's 16. Without
	// it, a fill isn't drawn in halves, the sweep of a bar whose total
	// isn't known is drawn in steps, and the glint is drawn in Shine.
	Blend bool

	// Inside draws the percent, or the count, inside the bar, over its
	// middle, rather than after it. InsideFill draws its characters over
	// the fill, on the fill's color, and InsideTrack those over the track.
	Inside                  bool
	InsideFill, InsideTrack lipgloss.Style

	// Percent draws the percent and the count, and Detail the rate and the
	// times. TintPercent draws the percent and the count in the fill's
	// color at its edge, as for [Thresholds], so 95% of a disk reads in
	// the danger tone.
	Percent, Detail lipgloss.Style
	TintPercent     bool
	// Gap is how many cells there are between the bar and each of its
	// readouts.
	Gap int

	// Frequency and Damping are the spring the fill moves on to each new
	// value, as [anim.Spring] takes them. A Frequency of zero jumps to it.
	Frequency, Damping float64
	// Sweep is how long a band of light takes to sweep across the bar
	// while its total isn't known, and SweepWidth how wide the band is, as
	// a fraction of the bar, from 0 to 1.
	Sweep      time.Duration
	SweepWidth float64
	// Glint, above zero, has a band of light pass over the fill, from the
	// left, once each Glint, while there's more to do, to say it's still
	// working. GlintWidth is how many cells wide the band is. Its color is
	// mixed toward Shine's, or where colors can't be mixed, its middle is
	// drawn in Shine.
	Glint      time.Duration
	GlintWidth int
	Shine      lipgloss.Style

	// Motion is how much the bar moves: [anim.Full] springs to each value,
	// sweeps and glints, and [anim.Reduced] and [anim.Off] jump to each
	// value, without a glint, with the sweep standing still in the middle
	// of the bar, breathing while motion is reduced, where colors can be
	// mixed. The program's level, from [anim.SetMotion], lowers it
	// further.
	Motion anim.MotionLevel
}

// DefaultProgressStyles returns a [BlockBar] in the [style.Primary] tone,
// on sc.
func DefaultProgressStyles(sc style.Scope) ProgressStyles {
	return ProgressStylesFor(sc, BlockBar, style.Primary)
}

// ProgressStylesFor returns bar, on sc, in tones: with one, the fill is in
// its color, and with more, it's colored along a [Gradient] of theirs,
// such as [style.Primary] to [style.Secondary]. The track is in the line
// color, and where colors can't be mixed, as with 16 colors, each cell of
// a gradient takes the nearest of the tones' colors. The fill's glyphs set
// it apart from the track without color, as do "█" and "░". Where colors
// can be mixed, a [BlockBar]'s track is a fill ([ProgressStyles.TrackFill]).
//
// The percent and the count are bold, and the rate and the times muted.
// Drawn inside the bar, the percent reads on the first tone's solid fill.
// The fill springs to each value as the theme's [style.Theme.MotionLevel]
// allows, and doesn't glint: see [Progress.Glint].
func ProgressStylesFor(sc style.Scope, bar Bar, tones ...style.Tone) ProgressStyles {
	if len(tones) == 0 {
		tones = []style.Tone{style.Primary}
	}
	t := sc.Theme()
	s := ProgressStyles{
		Bar:         bar,
		Fill:        sc.ToneText(tones[0]),
		Track:       sc.Line(),
		InsideFill:  sc.Tone(tones[0], style.Solid, style.Idle).Bold(true),
		InsideTrack: sc.Text().Bold(true),
		Percent:     sc.Text().Bold(true),
		Detail:      sc.Muted(),
		Gap:         1,
		Frequency:   18,
		Damping:     1,
		Sweep:       1600 * time.Millisecond,
		SweepWidth:  0.3,
		GlintWidth:  8,
		Shine:       sc.Text(),
		Motion:      t.MotionLevel(),
	}
	// The tones' colors, then the track's and the shine's, which blend too.
	colors := toneColors(sc, tones)
	if len(tones) > 1 {
		s.Color = Gradient(colors...)
	}
	colors = append(slices.Clip(colors), s.Track.GetForeground(), s.Shine.GetForeground())
	s.Blend = t.Depth() <= style.Depth256 && mixable(colors...)
	s.TrackFill = s.Blend && bar.Full == BlockBar.Full && bar.Gap <= 0
	return s
}

// toneColors returns the colors of text in each of tones, on sc.
func toneColors(sc style.Scope, tones []style.Tone) []color.Color {
	out := make([]color.Color, len(tones))
	for i, t := range tones {
		out[i] = sc.ToneText(t).GetForeground()
	}
	return out
}

// fillAt is the fill's color at, along the bar, done of it: Color's, or
// without one, Fill's own.
func (s *ProgressStyles) fillAt(done, at float64) color.Color {
	if s.Color == nil {
		return s.Fill.GetForeground()
	}
	return s.Color(done, at)
}

// trackColor is the color the track is filled with, or nil where it isn't
// a fill.
func (s *ProgressStyles) trackColor() color.Color {
	if c := s.Track.GetForeground(); s.TrackFill && style.HasColor(c) {
		return c
	}
	return nil
}
