// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/input"
	"charm.land/lipgloss/v2"
)

// BarStyles is how a [Bar] looks. Build them from a scope with
// [DefaultBarStyles] or [BarStylesFor].
type BarStyles struct {
	// Hints is how the bar draws each hint: its key, its label, and the
	// mark of a [feedback.Status] that can't run, or may not.
	Hints feedback.Styles
	// Bar is the box around the bar's hints, such as a status bar's fill.
	Bar lipgloss.Style
	// Hover is a hint under the pointer, drawn under its key and label.
	Hover lipgloss.Style
	// Sep goes between hints, in SepStyle, such as " · ". Set it to a
	// narrower one, such as " ", for a tighter bar.
	Sep      string
	SepStyle lipgloss.Style
	// KeyJoin goes between the keys of a hint of a [key.Binding.Group], in
	// SepStyle, such as "/" in "n/N match", but where each key is an arrow,
	// as in "↑↓ select".
	KeyJoin string

	// Segment, when it sets a background, draws each hint as a segment of
	// that fill, padded by a cell each side, ended by Arrow in the fill's
	// color, as a powerline does. Sep then goes between segments as it
	// does between hints.
	Segment lipgloss.Style
	Arrow   string

	// More is the label of the hint the bar ends with (see [Bar.More])
	// while some hints don't fit, in place of its own. Without that hint,
	// MoreMark is shown instead, in SepStyle. Either has a tooltip listing
	// the hints left out.
	More, MoreMark string
}

// OverlayStyles is how an [Overlay] looks. Build them from a scope with
// [DefaultOverlayStyles].
type OverlayStyles struct {
	// Box is the box around the overlay, with Title on its top edge, in
	// TitleStyle, and the filter on the same edge at its end.
	Box        lipgloss.Style
	Title      string
	TitleStyle lipgloss.Style
	// Hints draws each row's key and label, and the mark of its status.
	Hints feedback.Styles
	// Header is the name of each scope, above its keys.
	Header lipgloss.Style
	// Match is the letters of a label that the filter matched.
	Match lipgloss.Style
	// Hover is a row under the pointer, which a click runs, and Target the
	// row [KeyMap] Run runs, while the filter has text.
	Hover, Target lipgloss.Style
	// Scrollbar is how the scrollbar looks, on Box's right edge while the
	// keys don't all fit, and ScrollbarHover how it looks under the
	// pointer.
	Scrollbar, ScrollbarHover bloom.ScrollbarStyle
	// Empty is the note shown when the filter matches nothing.
	Empty lipgloss.Style
	// Filter is the filter's input, on Box's top edge, with Placeholder in
	// it while it's empty.
	Filter      input.Styles
	Placeholder string
	// Backdrop is drawn over what's under the overlay, with its transition
	// as its strength, such as [fx.Dim].
	Backdrop []fx.Effect
	// Open is how the overlay comes in, and Close how it goes. The zero
	// value of either is at once.
	Open, Close style.Transition
}

// Look is how a bar's hints are set apart.
type Look uint8

const (
	// Dots splits hints with dimmed dots: "↑/k up · enter open".
	Dots Look = iota
	// Plain splits hints with spaces alone: "↑/k up  enter open".
	Plain
	// Chips draws each key as a keycap (see [key.Chips]), split by spaces.
	Chips
	// Powerline draws each hint as a segment ending in an arrow. The arrow
	// is the powerline glyph U+E0B0, which needs a font that has it, such
	// as a Nerd Font: pick this look where the app knows the font has it,
	// or set [BarStyles.Arrow] to "▌" or "". Where the segment's shade
	// can't show, as with no color, its hints are split as [Plain] ones
	// are.
	Powerline
)

// DefaultBarStyles returns the styles for a bar drawn on sc, in the [Dots]
// look.
func DefaultBarStyles(sc style.Scope) BarStyles { return BarStylesFor(sc, Dots) }

// BarStylesFor returns the styles for a bar drawn on sc in look.
func BarStylesFor(sc style.Scope, look Look) BarStyles {
	s := BarStyles{
		Hints:    feedback.DefaultStyles(sc),
		Hover:    sc.Row(style.Hover),
		SepStyle: sc.Subtle(),
		KeyJoin:  "/",
		More:     "more",
		MoreMark: "…",
	}
	switch look {
	case Dots:
		s.Sep = " · "
	case Plain:
		s.Sep = "  "
	case Chips:
		s.Hints = feedback.StylesFor(sc, key.Chips)
		s.Sep, s.KeyJoin = "  ", ""
	case Powerline:
		s.Sep = " "
		seg := sc.Tone(style.Neutral, style.Soft, style.Idle)
		if !sc.SoftShaded(style.Neutral, style.Idle) {
			seg = sc.Tone(style.Neutral, style.Solid, style.Idle)
		}
		if bg := seg.GetBackground(); !isColor(bg) {
			s.Sep = "  "
			break
		}
		s.Segment, s.Arrow = seg, "\ue0b0"
		// The keys and labels take the segment's own text, which reads on
		// its fill, as the bare keys of a footer do.
		fg := seg.GetForeground()
		s.Hints.Kbd.Key = s.Hints.Kbd.Key.Foreground(fg)
		s.Hints.Label = s.Hints.Label.Foreground(fg)
		s.Hover = sc.Tone(style.Neutral, style.Soft, style.Hover)
	}
	return s
}

// DefaultOverlayStyles returns the styles for an overlay over sc, drawn on
// its theme's [style.Overlay] layer.
func DefaultOverlayStyles(sc style.Scope) OverlayStyles {
	t := sc.Theme()
	sc = t.On(style.Overlay)
	edge := lipgloss.NewStyle()
	if bg := sc.Fill().GetBackground(); isColor(bg) {
		edge = edge.Background(bg)
	}
	filter := input.StylesFor(sc, input.Inline)
	// On the box's edge, the filter takes the edge's fill.
	for _, st := range []*lipgloss.Style{&filter.Field, &filter.Focused, &filter.Invalid, &filter.InvalidFocused, &filter.Disabled} {
		*st = style.Onto(*st, edge)
	}
	return OverlayStyles{
		Box:            sc.Frame(style.Neutral, style.Idle).Padding(0, 1),
		Title:          "Keys",
		TitleStyle:     sc.Heading(),
		Hints:          feedback.DefaultStyles(sc),
		Header:         sc.ToneText(style.Primary).Bold(true),
		Match:          sc.ToneText(style.Warning).Bold(true),
		Hover:          sc.Row(style.Hover),
		Target:         sc.Row(style.Selected | style.Focus),
		Empty:          sc.Subtle().Italic(true),
		Scrollbar:      bloom.ScrollbarStyle{ThumbStyle: sc.LineStrong()},
		ScrollbarHover: bloom.ScrollbarStyle{ThumbStyle: sc.Text()},
		Filter:         filter,
		Placeholder:    "type to filter",
		Backdrop:       []fx.Effect{fx.Dim{Amount: 0.5}},
		Open:           t.Motion(style.MotionPopup),
		Close:          t.Motion(style.MotionClose),
	}
}

// isColor reports whether c is a color, rather than none.
func isColor(c color.Color) bool {
	if c == nil {
		return false
	}
	_, none := c.(lipgloss.NoColor)
	return !none
}
