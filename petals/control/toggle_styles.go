// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"strconv"

	"bloomfx.dev/petals/feedback"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// ToggleLook is how a [Toggle] shows its value: as a checkbox, a mark
// before its label, or as a switch, a knob that slides along a rail.
type ToggleLook uint8

const (
	// Brackets is a checkbox in plain text: "[x]", "[ ]" and "[-]", for
	// checked, unchecked and mixed.
	Brackets ToggleLook = iota
	// Glyphs is a checkbox of box glyphs: "☑", "☐" and "⊟".
	Glyphs
	// Rail is a switch: a dot on a line, "━━━●" while it's on, heavy and in
	// the tone, and "○───" while it's off, hollow on a thin quiet line.
	// Without color, it shows its value three ways: where the dot is,
	// whether it's filled, and how heavy the line is.
	Rail
	// HeavyRail is a switch: a dot on a heavy line, "━━━●", in the tone
	// while it's on, and quiet while it's off.
	HeavyRail
	// Dots is a switch: a dot on a dotted line, "···●", in the tone while
	// it's on, and quiet while it's off.
	Dots
	// Square is a switch: a square that slides between brackets, "[  ■]",
	// in the tone while it's on.
	Square
	// Round is a switch: a dot that slides between parentheses, "(  ●)",
	// in the tone while it's on.
	Round
	// OnOff is a switch: a word in a well, "ON" on the tone's fill to the
	// right while it's on, and "OFF" to the left while it's off.
	OnOff
)

// String returns the look's name, such as "rail".
func (l ToggleLook) String() string {
	switch l {
	case Brackets:
		return "brackets"
	case Glyphs:
		return "glyphs"
	case Rail:
		return "rail"
	case HeavyRail:
		return "heavyrail"
	case Dots:
		return "dots"
	case Square:
		return "square"
	case Round:
		return "round"
	case OnOff:
		return "onoff"
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// Switch reports whether the look is a switch, rather than a checkbox.
func (l ToggleLook) Switch() bool { return l >= Rail && l <= OnOff }

// ToggleLooks returns every look, from [Brackets] to [OnOff].
func ToggleLooks() []ToggleLook {
	return []ToggleLook{Brackets, Glyphs, Rail, HeavyRail, Dots, Square, Round, OnOff}
}

// ToggleStyles is how a [Toggle] looks: as a checkbox or a switch, in a
// tone, from [ToggleStylesFor].
type ToggleStyles struct {
	// Look is how the toggle shows its value.
	Look ToggleLook

	// On, Off and Mixed show each value: a checkbox's mark, such as "[x]",
	// "[ ]" and "[-]", the narrower padded to the width of the widest; a
	// switch's knob, one cell wide, such as "●", "○" and "◐"; or the words
	// of [OnOff], such as "ON" and "OFF".
	On, Off, Mixed string

	// Open and Close are the ends of a switch, such as "[" and "]", in
	// Bracket. Empty is none.
	Open, Close string
	Bracket     lipgloss.Style
	// RailOn is each cell of a switch's rail, under the knob, while it's
	// on, such as "━", and RailOff while it's off or mixed, such as "─".
	// Each is one cell wide.
	RailOn, RailOff string
	// Width is how many cells a switch's rail is, the knob's among them, or
	// for [OnOff], how many cells its word slides across.
	Width int

	// MarkOn, MarkOff and MarkMixed are a checkbox's mark, or a switch's
	// rail, for each value, and MarkHover one that's unchecked under the
	// pointer. MarkDisabled is any value of one that can't be changed.
	MarkOn, MarkOff, MarkMixed, MarkHover, MarkDisabled lipgloss.Style
	// KnobOn and KnobOff are a switch's knob, or the word of [OnOff], on
	// and otherwise, drawn onto the rail, KnobHover one that's off under the
	// pointer, and KnobDisabled one that can't be changed.
	KnobOn, KnobOff, KnobHover, KnobDisabled lipgloss.Style

	// Label is the label, LabelFocused while the toggle has the keyboard's
	// focus, and LabelDisabled while its status keeps it from being
	// changed: struck through, which a disabled toggle's isn't. Without a
	// label, the focus shows on the mark, or the switch: underlined, or
	// italic where it's in reverse video.
	Label, LabelFocused, LabelDisabled lipgloss.Style
	// Detail is what's under the label, and DetailDisabled that of a toggle
	// that can't be changed.
	Detail, DetailDisabled lipgloss.Style

	// Gap is how many cells there are between the mark and the label.
	Gap int

	// Slide is how a switch's knob moves to its value: [style.Theme.Motion]
	// of [style.MotionChange], which may move. Zero, as when motion is
	// turned off or reduced, is at once.
	Slide style.Transition

	// Marks is how a [Toggle.Status] marks the toggle: its mark before the
	// label, dimmed where the status is, and why it can't be changed in its
	// tooltip.
	Marks feedback.Styles
}

// DefaultCheckboxStyles returns [Brackets] in the [style.Primary] tone, on
// sc.
func DefaultCheckboxStyles(sc style.Scope) ToggleStyles {
	return ToggleStylesFor(sc, Brackets, style.Primary)
}

// DefaultSwitchStyles returns a [Rail] in the [style.Primary] tone, on sc.
func DefaultSwitchStyles(sc style.Scope) ToggleStyles {
	return ToggleStylesFor(sc, Rail, style.Primary)
}

// ToggleStylesFor returns a toggle drawn as look, on sc, in tone t:
//
//   - A checkbox, [Brackets] or [Glyphs], marks checked and mixed in the
//     tone, in bold, and unchecked muted, which takes the tone under the
//     pointer.
//   - A switch that slides a knob along a rail, [Rail], [HeavyRail],
//     [Dots], [Square] and [Round], draws its rail and its knob in the
//     tone while it's on, and the rail in the quiet line and the knob muted
//     otherwise, the knob taking the tone under the pointer. Its ends are
//     in the quiet line. None of them needs a fill, so each looks the same
//     at any depth.
//   - [OnOff] is a well of the neutral soft fill, "ON" on the tone's solid
//     fill while it's on, and "OFF" muted on the well while it's off; where
//     the well doesn't show apart from sc, as with 16 colors, it's between
//     brackets.
//
// A switch's knob slides as [style.MotionChange] moves: with motion
// reduced or off, it moves at once. Where colors can't show, the value is
// still set apart: by the mark, or by where the knob is.
//
// The keyboard's focus underlines the label, as [style.Scope.Tone] shows
// it. A toggle whose status keeps it from being changed is subtle, its
// label struck through, so neither is shown by color alone.
func ToggleStylesFor(sc style.Scope, look ToggleLook, t style.Tone) ToggleStyles {
	text, muted, subtle, line := sc.Text(), sc.Muted(), sc.Subtle(), sc.Line()
	tone := sc.ToneText(t)
	s := ToggleStyles{
		Look:           look,
		Label:          text,
		LabelFocused:   style.Focused(text),
		LabelDisabled:  subtle.Strikethrough(true),
		Detail:         muted,
		DetailDisabled: subtle,
		Gap:            1,
		Bracket:        line,
		Marks:          feedback.DefaultStyles(sc),
	}
	if tr := sc.Theme().Motion(style.MotionChange); tr.Move {
		s.Slide = tr
	}

	if !look.Switch() {
		s.MarkOn, s.MarkMixed = tone.Bold(true), tone.Bold(true)
		s.MarkOff, s.MarkHover, s.MarkDisabled = muted, tone, subtle
		s.On, s.Off, s.Mixed = "[x]", "[ ]", "[-]"
		if look == Glyphs {
			s.On, s.Off, s.Mixed = "☑", "☐", "⊟"
		}
		return s
	}

	if look == OnOff {
		s.onOff(sc, t)
		return s
	}

	// A knob on a rail: in the tone while it's on, and quiet otherwise.
	s.MarkOn, s.MarkOff, s.MarkMixed, s.MarkHover, s.MarkDisabled = tone, line, line, line, subtle
	s.KnobOn, s.KnobOff, s.KnobHover, s.KnobDisabled = tone.Bold(true), muted, tone, subtle
	s.On, s.Off, s.Mixed = "●", "●", "●"
	s.Width = 4
	switch look {
	case Rail:
		s.Off, s.Mixed = "○", "◐"
		s.RailOn, s.RailOff = "━", "─"
	case HeavyRail:
		s.RailOn, s.RailOff = "━", "━"
	case Dots:
		s.RailOn, s.RailOff = "·", "·"
	case Square:
		s.On, s.Off, s.Mixed = "■", "■", "■"
		s.Open, s.Close, s.Width = "[", "]", 3
		s.RailOn, s.RailOff = " ", " "
	case Round:
		s.Open, s.Close, s.Width = "(", ")", 3
		s.RailOn, s.RailOff = " ", " "
	case Brackets, Glyphs, OnOff:
	}
	return s
}

// onOff makes s an [OnOff] switch, on sc, in tone t.
func (s *ToggleStyles) onOff(sc style.Scope, t style.Tone) {
	muted := sc.Muted()
	s.On, s.Off, s.Mixed = "ON", "OFF", "–"
	s.Width = 1
	// The well doesn't change with the value: the word does.
	well := sc.Tone(style.Neutral, style.Soft, style.Idle)
	if !sc.SoftShaded(style.Neutral, style.Idle) {
		// No well shows: brackets stand in for it.
		well = lipgloss.NewStyle()
		s.Open, s.Close = "[", "]"
	}
	s.MarkOn, s.MarkOff, s.MarkMixed, s.MarkHover, s.MarkDisabled = well, well, well, well, well
	s.KnobOn = sc.Tone(t, style.Solid, style.Idle).Bold(true)
	s.KnobOff = muted
	s.KnobHover = sc.ToneText(t)
	s.KnobDisabled = sc.Subtle()
}

// wordWidth is the width of [OnOff]'s word: its widest, with a cell before
// it.
func (s *ToggleStyles) wordWidth() int {
	return max(ansi.StringWidth(s.On), ansi.StringWidth(s.Off), ansi.StringWidth(s.Mixed)) + 1
}

// markWidth is how wide a toggle's mark is, or its switch, ends and all.
func (s *ToggleStyles) markWidth() int {
	if !s.Look.Switch() {
		return max(ansi.StringWidth(s.On), ansi.StringWidth(s.Off), ansi.StringWidth(s.Mixed))
	}
	w := ansi.StringWidth(s.Open) + s.Width + ansi.StringWidth(s.Close)
	if s.Look == OnOff {
		w += s.wordWidth()
	}
	return w
}
