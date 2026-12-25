// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"strconv"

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

var lookNames = [...]string{"dots", "plain", "chips", "powerline"}

// String returns the look's name, such as "chips".
func (l Look) String() string {
	if int(l) < len(lookNames) {
		return lookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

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
		if bg := seg.GetBackground(); !style.HasColor(bg) {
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
	if bg := sc.Fill().GetBackground(); style.HasColor(bg) {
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

// Shape is where a [WhichKey] goes, and how it lays out its keys.
type Shape uint8

const (
	// Sheet is a sheet across the bottom edge, as wide as the screen, its
	// keys in a grid of as many columns as fit: neovim's which-key, or
	// spacemacs.
	Sheet Shape = iota
	// Popup is a small box of one column, below the node [WhichKey.Near]
	// names, or above it where there's no room, or in the bottom right
	// corner: helix's infobox.
	Popup
	// Columns is a box in the bottom right corner, its keys in short
	// columns, groups first, each marked with an icon: zellij's modes.
	Columns
)

var shapeNames = [...]string{"sheet", "popup", "columns"}

// String returns the shape's name, such as "popup".
func (s Shape) String() string {
	if int(s) < len(shapeNames) {
		return shapeNames[s]
	}
	return "shape(" + strconv.Itoa(int(s)) + ")"
}

// WhichKeyStyles is how a [WhichKey] looks, and where it goes. Build them
// from a scope with [DefaultWhichKeyStyles] or [WhichKeyStylesFor].
type WhichKeyStyles struct {
	// Shape is where the popup goes, and how it lays out its keys.
	Shape Shape
	// Box is the box around the popup, with the keys pressed so far on its
	// top edge, and the sequence keys, such as back, at the end of its
	// bottom edge, or of its top edge where it has no bottom border.
	Box lipgloss.Style
	// Crumb is each key pressed so far, on Box's top edge, with CrumbSep
	// between them, such as " › ", in CrumbSepStyle.
	Crumb         lipgloss.Style
	CrumbSep      string
	CrumbSepStyle lipgloss.Style
	// Hints draws each key and its label, and the mark of a
	// [feedback.Status] that can't run, or may not.
	Hints feedback.Styles
	// Arrow goes between a key and its label, in ArrowStyle, such as
	// " → ".
	Arrow      string
	ArrowStyle lipgloss.Style
	// Group is the label of a key that more keys go on from, after
	// GroupMark, such as "+" in "+git".
	Group     lipgloss.Style
	GroupMark string
	// GroupIcon is the icon of a group without one of its own from
	// [WhichKey.Icon], such as "▸", in IconStyle, in a cell before each
	// key. With neither, there is no such cell.
	GroupIcon string
	IconStyle lipgloss.Style
	// GroupsFirst lists groups before the keys that run something.
	GroupsFirst bool
	// Hover is an entry under the pointer, which a click presses.
	Hover lipgloss.Style
	// Sep goes between the sequence keys' hints, such as " · ", in
	// SepStyle.
	Sep      string
	SepStyle lipgloss.Style
	// More is the note of how many keys didn't fit, such as "+3 more".
	More lipgloss.Style
	// Gap is the cells between columns of keys.
	Gap int
	// Open is how the popup comes in, and Close how it goes. The zero
	// value of either is at once.
	Open, Close style.Transition
}

// DefaultWhichKeyStyles returns the styles for a [Sheet] over sc.
func DefaultWhichKeyStyles(sc style.Scope) WhichKeyStyles { return WhichKeyStylesFor(sc, Sheet) }

// WhichKeyStylesFor returns the styles for a which-key of shape over sc,
// drawn on its theme's [style.Overlay] layer.
func WhichKeyStylesFor(sc style.Scope, shape Shape) WhichKeyStyles {
	t := sc.Theme()
	sc = t.On(style.Overlay)
	s := WhichKeyStyles{
		Shape:         shape,
		Box:           sc.Frame(style.Neutral, style.Idle).Padding(0, 1),
		Crumb:         sc.Heading(),
		CrumbSep:      " › ",
		CrumbSepStyle: sc.Subtle(),
		Hints:         feedback.DefaultStyles(sc),
		Arrow:         " → ",
		ArrowStyle:    sc.Subtle(),
		Group:         sc.ToneText(style.Primary).Bold(true),
		GroupMark:     "+",
		IconStyle:     sc.ToneText(style.Primary),
		Hover:         sc.Row(style.Hover),
		Sep:           " · ",
		SepStyle:      sc.Subtle(),
		More:          sc.Subtle().Italic(true),
		Gap:           3,
		Open:          t.Motion(style.MotionPopup),
		Close:         t.Motion(style.MotionClose),
	}
	// The labels read in the text's own color, as they're what's read.
	s.Hints.Label = sc.Text()
	switch shape {
	case Sheet:
		// Only a line above it, as it runs from edge to edge.
		s.Box = s.Box.BorderLeft(false).BorderRight(false).BorderBottom(false)
	case Popup:
		s.Arrow, s.Gap = "  ", 2
	case Columns:
		s.Arrow, s.GroupMark, s.GroupIcon, s.GroupsFirst = "  ", "", "▸", true
	}
	return s
}
