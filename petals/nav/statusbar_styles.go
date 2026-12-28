// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"image/color"
	"strconv"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// StatusBarLook is how the segments of a [StatusBar] are set apart.
type StatusBarLook uint8

const (
	// StatusFlat draws segments on the bar itself, with a line between them.
	StatusFlat StatusBarLook = iota
	// StatusPowerline draws the segments at the left and right on fills that
	// end in arrows. Those in the center are on the bar itself. The arrows
	// are the powerline glyphs from U+E0B0 to U+E0B3. Terminals such as
	// kitty, WezTerm, foot and Ghostty draw them themselves. Others need a
	// font that has them, or other arrows in [StatusBarStyles], such as "▶"
	// and "◀".
	StatusPowerline
	// StatusPills draws each segment on a fill of its own, a cell apart.
	StatusPills
)

var statusBarLookNames = [...]string{"flat", "powerline", "pills"}

// String returns the look's name, such as "flat".
func (l StatusBarLook) String() string {
	if int(l) < len(statusBarLookNames) {
		return statusBarLookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// StatusBarLooks returns every look, from [StatusFlat] to [StatusPills].
func StatusBarLooks() []StatusBarLook {
	return []StatusBarLook{StatusFlat, StatusPowerline, StatusPills}
}

// SegmentStyle is how a [Segment] looks: Idle at rest, and Hover under the
// pointer if it can be clicked. Both should have the same padding.
type SegmentStyle struct {
	Idle, Hover lipgloss.Style
}

// StatusBarStyles is how a [StatusBar] looks. Make them with
// [StatusBarStylesFor], from a [StatusBarLook].
type StatusBarStyles struct {
	// Bar is the fill behind the segments, and any padding around them.
	Bar lipgloss.Style
	// Layer is the layer that Bar is the fill of. A [Segment.Child] is drawn
	// with the theme's styles for it.
	Layer style.Layer

	// Plain is a segment on the bar itself, Filled is one on a fill, and
	// Badge is a [Segment.Badge]. Each is indexed by the segment's tone, in
	// the order of [style.Tones]. If Filled is empty, only badges are filled.
	Plain, Filled, Badge []SegmentStyle
	// Quiet is a plain neutral segment in the center or at the right, which
	// is less prominent than one at the left.
	Quiet SegmentStyle

	// Sep goes between two segments that are both on the bar itself, such as
	// "│", in SepStyle. Any other two are Gap cells apart.
	Sep      string
	SepStyle lipgloss.Style
	Gap      int

	// ArrowRight and ArrowLeft are drawn where a fill ends, in its color, for
	// a powerline. ThinRight and ThinLeft go between two segments with the
	// same fill, or with none. Each is one cell wide. If ArrowRight or
	// ArrowLeft is empty, no arrows are drawn. With arrows, Sep and Gap aren't
	// used at the left and right.
	ArrowRight, ArrowLeft string
	ThinRight, ThinLeft   string
}

// DefaultStatusBarStyles returns the styles of a [StatusFlat] bar.
func DefaultStatusBarStyles(sc style.Scope) StatusBarStyles {
	return StatusBarStylesFor(sc, StatusFlat)
}

// StatusBarStylesFor returns the styles of a status bar with the given look.
// The bar is on the [style.Surface] layer of the theme of sc.
//
// Where a soft fill can't show, as with 16 colors, only badges are filled,
// and the other segments are set apart by lines or thin arrows. Without
// color, a badge is in reverse video.
func StatusBarStylesFor(sc style.Scope, look StatusBarLook) StatusBarStyles {
	sc = sc.Theme().On(style.Surface)
	pad := func(idle, hover lipgloss.Style) SegmentStyle {
		return SegmentStyle{Idle: idle.Padding(0, 1), Hover: hover.Padding(0, 1)}
	}
	// ghost is text in st that takes the layer's hover shade.
	hover := sc.Tone(style.Neutral, style.Ghost, style.Hover)
	ghost := func(st lipgloss.Style) SegmentStyle { return pad(st, style.Onto(st, hover)) }

	s := StatusBarStyles{
		Bar:      sc.Fill(),
		Layer:    style.Surface,
		Quiet:    pad(sc.Muted(), style.Onto(sc.Text(), hover)),
		SepStyle: sc.Line(),
	}
	filled := look != StatusFlat && sc.SoftShaded(style.Neutral, style.Idle)
	for _, t := range style.Tones() {
		text := sc.ToneText(t)
		if t == style.Neutral {
			text = sc.Text()
		}
		s.Plain = append(s.Plain, ghost(text))
		if filled {
			// Only a badge is bold, so that it stands out from the fills. A
			// neutral fill has body text on it.
			soft := func(st style.State) lipgloss.Style {
				fill := sc.Tone(t, style.Soft, st).Bold(false)
				if t == style.Neutral {
					fill = fill.Foreground(text.GetForeground())
				}
				return fill
			}
			s.Filled = append(s.Filled, pad(soft(style.Idle), soft(style.Hover)))
		}
		s.Badge = append(s.Badge, pad(
			sc.Tone(t, style.Solid, style.Idle).Bold(true),
			sc.Tone(t, style.Solid, style.Hover).Bold(true),
		))
	}
	switch look {
	case StatusFlat:
		s.Sep = "│"
	case StatusPowerline:
		s.ArrowRight, s.ArrowLeft = "\ue0b0", "\ue0b2"
		s.ThinRight, s.ThinLeft = "\ue0b1", "\ue0b3"
	case StatusPills:
		s.Gap = 1
		if !filled {
			s.Sep = "│"
		}
	}
	return s
}

// arrows reports whether the segments in section in are joined by arrows.
func (s *StatusBarStyles) arrows(in section) bool {
	return in != center && s.ArrowRight != "" && s.ArrowLeft != ""
}

// segment returns the style of seg in section in, and whether it has a fill.
func (s *StatusBarStyles) segment(seg *Segment, in section) (st SegmentStyle, filled bool) {
	of := func(tones []SegmentStyle) SegmentStyle {
		if int(seg.Tone) < len(tones) {
			return tones[seg.Tone]
		}
		return SegmentStyle{}
	}
	switch {
	case seg.Badge:
		return of(s.Badge), true
	// The center of a powerline is on the bar itself.
	case len(s.Filled) > 0 && seg.Text != "" && (in != center || !s.arrows(left)):
		return of(s.Filled), true
	case seg.Tone == style.Neutral && in != left:
		return s.Quiet, false
	}
	return of(s.Plain), false
}

// fillOf returns the color that fills the cells of st. In reverse video, that
// is its text color.
func fillOf(st lipgloss.Style) color.Color {
	if st.GetReverse() {
		return st.GetForeground()
	}
	return st.GetBackground()
}

// sameColor reports whether a and b look the same.
func sameColor(a, b color.Color) bool {
	if !style.HasColor(a) || !style.HasColor(b) {
		return style.HasColor(a) == style.HasColor(b)
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
