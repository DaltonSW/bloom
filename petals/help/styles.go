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

// BarStyles is how a [Bar] looks. Make them from a scope with
// [DefaultBarStyles] or [BarStylesFor].
type BarStyles struct {
	// Hints is the style of each hint: its key, its label, and the mark of a
	// [feedback.Status] that can't run or might not.
	Hints feedback.Styles
	// Bar is the box around the bar's hints, such as a status bar's fill.
	Bar lipgloss.Style
	// Hover is the style of a hint under the pointer, drawn behind its key
	// and label.
	Hover lipgloss.Style
	// Sep goes between hints, in SepStyle, such as " · ". For a tighter bar,
	// set a narrower one, such as " ".
	Sep      string
	SepStyle lipgloss.Style
	// KeyJoin goes between the keys of a [key.Binding.Group]'s hint, in
	// SepStyle, such as "/" in "n/N match". It isn't used if every key is an
	// arrow, as in "↑↓ select".
	KeyJoin string

	// Segment draws each hint as a segment, as in a powerline, if it sets
	// a background. The segment is that fill, with a cell of padding on
	// each side, and ends with Arrow in the fill's color. Sep still goes
	// between segments.
	Segment lipgloss.Style
	Arrow   string

	// More replaces the label of the hint the bar ends with (see [Bar.More])
	// while some hints don't fit. If the bar has no such hint, MoreMark is
	// shown instead, in SepStyle. Either has a tooltip that lists the hints
	// left out.
	More, MoreMark string
}

// OverlayStyles is how an [Overlay] looks. Make them from a scope with
// [DefaultOverlayStyles].
type OverlayStyles struct {
	// Box is the box around the overlay. Title is at the start of its top
	// edge, in TitleStyle, and the filter is at the end of the same edge.
	Box        lipgloss.Style
	Title      string
	TitleStyle lipgloss.Style
	// Hints is the style of each row's key and label, and of the mark of
	// its status.
	Hints feedback.Styles
	// Header is the style of each scope's name, above its keys.
	Header lipgloss.Style
	// Match is the style of the letters in a label that the filter matched.
	Match lipgloss.Style
	// Hover is the style of a row under the pointer, which a click runs.
	// Target is the style of the row that [KeyMap] Run runs while the filter
	// has text.
	Hover, Target lipgloss.Style
	// Scrollbar is the style of the scrollbar, and ScrollbarHover is its
	// style under the pointer. The scrollbar is on Box's right edge while
	// the keys don't all fit.
	Scrollbar, ScrollbarHover bloom.ScrollbarStyle
	// Empty is the style of the note shown when the filter matches nothing.
	Empty lipgloss.Style
	// Filter is the style of the filter's input, on Box's top edge.
	// Placeholder is shown in it while it's empty.
	Filter      input.Styles
	Placeholder string
	// Backdrop is the effects drawn over what's under the overlay, such as
	// [fx.Dim]. Their strength follows the overlay's transition.
	Backdrop []fx.Effect
	// Open is how the overlay appears, and Close is how it goes. The zero
	// value of either is instant.
	Open, Close style.Transition
}

// Look is how a bar's hints are set apart.
type Look uint8

const (
	// Dots separates hints with dimmed dots: "↑/k up · enter open".
	Dots Look = iota
	// Plain separates hints with only spaces: "↑/k up  enter open".
	Plain
	// Chips draws each key as a keycap (see [key.Chips]), and separates
	// hints with spaces.
	Chips
	// Powerline draws each hint as a segment that ends in an arrow. The
	// arrow is the powerline glyph U+E0B0, which needs a font that has it,
	// such as a Nerd Font. Use this look if the app knows that the font has
	// the glyph, or set [BarStyles.Arrow] to "▌" or "". If the segment's
	// shade can't show, as with no color, hints are separated as in [Plain].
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

// DefaultBarStyles returns the styles for a bar drawn on sc, with the [Dots]
// look.
func DefaultBarStyles(sc style.Scope) BarStyles { return BarStylesFor(sc, Dots) }

// BarStylesFor returns the styles for a bar drawn on sc, with the
// given look.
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
		// Draw the keys and labels in the segment's own text color, which is
		// readable on its fill.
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
	// Sheet runs across the bottom edge, as wide as the screen. Its keys are
	// in a grid with as many columns as fit, as in neovim's which-key or
	// spacemacs.
	Sheet Shape = iota
	// Popup is a small box with one column, like helix's infobox. It goes
	// below the node that [WhichKey.Near] names, or above it if there's no
	// room below. Without such a node, it goes in the bottom right corner.
	Popup
	// Columns is a box in the bottom right corner, like zellij's modes. Its
	// keys are in short columns, with groups first, each marked by an icon.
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

// WhichKeyStyles is how a [WhichKey] looks and where it goes. Make them from
// a scope with [DefaultWhichKeyStyles] or [WhichKeyStylesFor].
type WhichKeyStyles struct {
	// Shape is where the popup goes, and how it lays out its keys.
	Shape Shape
	// Box is the box around the popup. The keys pressed so far are on its
	// top edge. The sequence keys, such as back, are at the end of its
	// bottom edge, or of its top edge if it has no bottom border.
	Box lipgloss.Style
	// Crumb is the style of each key pressed so far, on Box's top edge.
	// CrumbSep goes between them, such as " › ", in CrumbSepStyle.
	Crumb         lipgloss.Style
	CrumbSep      string
	CrumbSepStyle lipgloss.Style
	// Hints is the style of each key and its label, and of the mark of a
	// [feedback.Status] that can't run or might not.
	Hints feedback.Styles
	// Arrow goes between a key and its label, in ArrowStyle, such as
	// " → ".
	Arrow      string
	ArrowStyle lipgloss.Style
	// Group is the style of the label of a key that more keys can follow.
	// GroupMark goes before the label, such as "+" in "+git".
	Group     lipgloss.Style
	GroupMark string
	// GroupIcon is the icon of a group that [WhichKey.Icon] gives none, such
	// as "▸". Icons are drawn in IconStyle, in a cell before each key. If no
	// entry has an icon, there is no such cell.
	GroupIcon string
	IconStyle lipgloss.Style
	// GroupsFirst lists groups before the keys that run something.
	GroupsFirst bool
	// Hover is the style of an entry under the pointer, which a
	// click presses.
	Hover lipgloss.Style
	// Sep goes between the sequence keys' hints, such as " · ", in
	// SepStyle.
	Sep      string
	SepStyle lipgloss.Style
	// More is the style of the note that says how many keys didn't fit, such
	// as "+3 more".
	More lipgloss.Style
	// Gap is the number of cells between columns of keys.
	Gap int
	// Open is how the popup appears, and Close is how it goes. The zero
	// value of either is instant.
	Open, Close style.Transition
}

// DefaultWhichKeyStyles returns the styles for a [Sheet] over sc.
func DefaultWhichKeyStyles(sc style.Scope) WhichKeyStyles { return WhichKeyStylesFor(sc, Sheet) }

// WhichKeyStylesFor returns the styles for a which-key of the given shape
// over sc, drawn on the [style.Overlay] layer of its theme.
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
	// Draw labels in the normal text color, because they are what people
	// read here.
	s.Hints.Label = sc.Text()
	switch shape {
	case Sheet:
		// A sheet runs from edge to edge, so it needs only a line above it.
		s.Box = s.Box.BorderLeft(false).BorderRight(false).BorderBottom(false)
	case Popup:
		s.Arrow, s.Gap = "  ", 2
	case Columns:
		s.Arrow, s.GroupMark, s.GroupIcon, s.GroupsFirst = "  ", "", "▸", true
	}
	return s
}
