// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Swatch is a color and the attributes that go with it: those that stand in
// for the color where the terminal can't draw it, such as underline for a
// hover shade with 16 colors, or reverse for a fill with none. A nil Color is
// the terminal's own default.
type Swatch struct {
	Color color.Color
	Attr  Attr
}

// or returns s, or fallback when s is unset, as in a palette written by
// hand before s was a part of it.
func (s Swatch) or(fallback Swatch) Swatch {
	if s.Color == nil && s.Attr == 0 {
		return fallback
	}
	return s
}

// fg is st in the swatch's color as text, with its attributes.
func (s Swatch) fg(st lipgloss.Style) lipgloss.Style {
	if s.Color != nil {
		st = st.Foreground(s.Color)
	}
	return s.Attr.apply(st)
}

// bg is st filled with the swatch's color, with its attributes.
func (s Swatch) bg(st lipgloss.Style) lipgloss.Style {
	if s.Color != nil {
		st = st.Background(s.Color)
	}
	return s.Attr.apply(st)
}

// apply adds the attributes in a to st. Only those in a are set, so a style
// that inherits from the result still takes the rest from its parent.
func (a Attr) apply(st lipgloss.Style) lipgloss.Style {
	if a&Bold != 0 {
		st = st.Bold(true)
	}
	if a&Faint != 0 {
		st = st.Faint(true)
	}
	if a&Italic != 0 {
		st = st.Italic(true)
	}
	if a&Underline != 0 {
		st = st.Underline(true)
	}
	if a&Reverse != 0 {
		st = st.Reverse(true)
	}
	if a&Strikethrough != 0 {
		st = st.Strikethrough(true)
	}
	return st
}

// ToneSet is one tone as it's drawn on one ground.
//
// The role tags name each swatch after bubbletint's roles, with "$" for the
// tone the set belongs to: see [Palette].
type ToneSet struct {
	// Text is the tone as text and marks, kept readable on the ground.
	Text Swatch `role:"$"`
	// Fill is the tone as a solid fill, as it is on any ground.
	Fill Swatch `role:"ground@$"`
	// FillHover and FillActive are the fill under the pointer and pressed.
	FillHover  Swatch `role:"$:hover"`
	FillActive Swatch `role:"$:pressed"`
	// OnFill is the text that reads on the fill, and OnFillHover and
	// OnFillActive the text on it under the pointer and pressed. Where the
	// fill is the terminal's own color in reverse video, its states are the
	// color's other brightness, in the text's swatch.
	OnFill       Swatch `role:"fg@$"`
	OnFillHover  Swatch `role:"fg@$:hover"`
	OnFillActive Swatch `role:"fg@$:pressed"`
	// Soft is the tone faded into the ground, as a fill.
	Soft Swatch `role:"$-soft"`
	// SoftHover and SoftActive are the soft fill under the pointer and
	// pressed.
	SoftHover  Swatch `role:"$-soft:hover"`
	SoftActive Swatch `role:"$-soft:pressed"`
	// OnSoft is the tone as text on its soft fill.
	OnSoft Swatch `role:"$@$-soft"`
}

// Ground is everything drawn on one layer: the layer's own fill and its
// states, its text and lines, a neutral control, an inset well, and every
// tone, each worked out for what it's drawn on, so muted text on a dialog
// reads on the dialog, and a danger button on a menu stands off the menu.
type Ground struct {
	// Fill is the layer itself.
	Fill Swatch `role:"ground"`
	// Hover, Active and Selected are the layer's fill under the pointer,
	// pressed, and selected: a row of a list on the layer.
	Hover    Swatch `role:"ground:hover"`
	Active   Swatch `role:"ground:pressed"`
	Selected Swatch `role:"ground:selected"`
	// SelectedHover is a selected row under the pointer.
	SelectedHover Swatch `role:"ground:selected:hover"`

	// Text is body text; Muted is secondary text that still reads as body
	// text; Subtle is hints, placeholders and disabled text.
	Text   Swatch `role:"fg"`
	Muted  Swatch `role:"muted"`
	Subtle Swatch `role:"subtle"`
	// Line is an outline or divider; LineStrong is an emphasized one, or a
	// scrollbar's thumb.
	Line       Swatch `role:"border"`
	LineStrong Swatch `role:"border-strong"`

	// Control is a neutral button or chip: a step off the layer. OnControl
	// is its text, and OnControlHover and OnControlActive its text under the
	// pointer and pressed.
	Control         Swatch `role:"control"`
	ControlHover    Swatch `role:"control:hover"`
	ControlActive   Swatch `role:"control:pressed"`
	OnControl       Swatch `role:"fg@control"`
	OnControlHover  Swatch `role:"fg@control:hover"`
	OnControlActive Swatch `role:"fg@control:pressed"`

	// Inset is a well sunk into the layer, such as an input, and InsetFocus
	// the well of one that has focus. OnInset is the text in it, and
	// OnInsetDanger an invalid value's.
	Inset         Swatch `role:"sunken"`
	InsetFocus    Swatch `role:"sunken:selected"`
	OnInset       Swatch `role:"fg@sunken"`
	OnInsetDanger Swatch `role:"danger@sunken"`

	// The tones, as they're drawn on the layer.
	Neutral   ToneSet `role:"neutral"`
	Primary   ToneSet `role:"accent"`
	Secondary ToneSet `role:"accent2"`
	Info      ToneSet `role:"info"`
	Success   ToneSet `role:"success"`
	Warning   ToneSet `role:"warning"`
	Danger    ToneSet `role:"danger"`
}

// Tone returns the set for tone t; an unknown tone is [Neutral].
func (g *Ground) Tone(t Tone) *ToneSet {
	switch t {
	case Primary:
		return &g.Primary
	case Secondary:
		return &g.Secondary
	case Info:
		return &g.Info
	case Success:
		return &g.Success
	case Warning:
		return &g.Warning
	case Danger:
		return &g.Danger
	case Neutral:
	}
	return &g.Neutral
}

// Palette is every color a theme draws with, for every layer: what [Derive]
// works out, and what any other source of colors fills in, such as a
// bubbletint tint, a brand's colors, or a palette written by hand. It's a
// plain struct, so a palette needs nothing from this package to be made.
//
// A palette is already fitted to the terminal: at [Depth16] its colors are
// the terminal's 16, and at [DepthNone] they're nil, with attributes in their
// place. [New] makes a [Theme] of it.
//
// # Role tags
//
// Each swatch's role tag names it in bubbletint's roles, so a source that
// knows them can fill a palette by reflection, with nothing imported either
// way:
//
//   - A struct field's tag "@ground" draws everything in it on that ground:
//     the Raised field's swatches are drawn on a dialog, as "@raised".
//   - A struct field's tag "name" stands for "$" in everything in it: the
//     Danger field's "$-soft" is "danger-soft".
//   - A swatch's tag is a role, its states after colons, and optionally the
//     fill it's drawn on, after an "@": "fg@danger" is body text on a danger
//     fill, and "accent:hover" the accent's fill under the pointer. "ground"
//     is the ground itself.
//
// A tag of "-" is skipped.
type Palette struct {
	// Depth is what the palette was fitted to.
	Depth Depth `role:"-"`
	// Dark is whether the background is dark.
	Dark bool `role:"-"`

	Background  Ground `role:"@bg"`
	Surface     Ground `role:"@surface"`
	Raised      Ground `role:"@raised"`
	Overlay     Ground `role:"@overlay"`
	Inset       Ground `role:"@sunken"`
	SelectedRow Ground `role:"@bg:selected"`
}

// On returns the ground for layer l; an unknown layer is [Background].
func (p *Palette) On(l Layer) *Ground {
	switch l {
	case Surface:
		return &p.Surface
	case Raised:
		return &p.Raised
	case Overlay:
		return &p.Overlay
	case Inset:
		return &p.Inset
	case SelectedRow:
		return &p.SelectedRow
	case Background:
	}
	return &p.Background
}

// swatches returns a pointer to every swatch in g, for working over all of
// them, such as to fit them to a depth.
func (g *Ground) swatches() []*Swatch {
	out := []*Swatch{
		&g.Fill, &g.Hover, &g.Active, &g.Selected, &g.SelectedHover,
		&g.Text, &g.Muted, &g.Subtle, &g.Line, &g.LineStrong,
		&g.Control, &g.ControlHover, &g.ControlActive, &g.OnControl, &g.OnControlHover, &g.OnControlActive,
		&g.Inset, &g.InsetFocus, &g.OnInset, &g.OnInsetDanger,
	}
	for _, t := range Tones() {
		ts := g.Tone(t)
		out = append(out, &ts.Text, &ts.Fill, &ts.FillHover, &ts.FillActive, &ts.OnFill, &ts.OnFillHover, &ts.OnFillActive,
			&ts.Soft, &ts.SoftHover, &ts.SoftActive, &ts.OnSoft)
	}
	return out
}

// each calls fn with every swatch in p.
func (p *Palette) each(fn func(*Swatch)) {
	for _, l := range Layers() {
		for _, s := range p.On(l).swatches() {
			fn(s)
		}
	}
}
