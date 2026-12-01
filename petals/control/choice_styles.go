// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"strconv"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// ChoiceLook is how a [Choice] lays its options out.
type ChoiceLook uint8

const (
	// Radios are radio buttons: a mark before each label, "(•)" for the
	// one chosen, with its detail under the label.
	Radios ChoiceLook = iota
	// Segments are options side by side in one bar, the one chosen on a
	// fill, its thumb, which slides to the next one chosen. They show no
	// details, and are always laid out across.
	Segments
	// Cards are options each in a box, the one chosen in a line of the
	// tone, as wide as the widest, with its detail under the label.
	Cards
	// Cycle is the option chosen alone, between arrows that step to the
	// one before or after it, going round from the last to the first, as
	// in a list of settings: "‹ weekly ›". It's as wide as the widest
	// option, so the arrows stay put. It shows no details, and is always
	// laid out across.
	Cycle
)

// String returns the look's name, such as "segments".
func (l ChoiceLook) String() string {
	switch l {
	case Radios:
		return "radios"
	case Segments:
		return "segments"
	case Cards:
		return "cards"
	case Cycle:
		return "cycle"
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// ChoiceLooks returns every look, from [Radios] to [Cycle].
func ChoiceLooks() []ChoiceLook { return []ChoiceLook{Radios, Segments, Cards, Cycle} }

// OptionLook is how an option of a [Choice] looks in one state.
type OptionLook struct {
	// Mark is the radio mark before the label, [ChoiceStyles.On] or Off,
	// or the arrows of [Cycle], [ChoiceStyles.Open] and Close.
	Mark lipgloss.Style
	// Label is the option's label, and Detail what's under it.
	Label, Detail lipgloss.Style
	// Box is what the option is drawn in: a card's frame and padding, or a
	// segment's fill and padding, which the thumb's slides over. A plain
	// style for none.
	Box lipgloss.Style
}

// ChoiceStyles is how a [Choice] looks: as radios, segments or cards, in
// a tone, from [ChoiceStylesFor].
type ChoiceStyles struct {
	// Look is how the options are laid out.
	Look ChoiceLook

	// Idle is an option at rest, Hover one under the pointer, and Focused
	// the one with the keyboard's focus, while none is chosen. Chosen is
	// the one chosen, and ChosenFocused that one while the choice has
	// focus: for segments, these are the thumb. Disabled is an option
	// that can't be chosen, or every option of a disabled choice but the
	// one chosen, which is ChosenDisabled; for a disabled choice, the
	// label of an option that could be chosen otherwise isn't struck
	// through.
	Idle, Hover, Focused, Chosen, ChosenFocused, Disabled, ChosenDisabled OptionLook

	// On and Off are the radio marks, before the label of the option
	// chosen and of the rest, with a space after them, such as "[x]" and
	// "[ ]", or "◉" and "○", in place of the default "(•)" and "( )". The
	// narrower is padded to the width of the wider. Empty is none.
	On, Off string

	// Open and Close go either side of the options: in Bracket, as the
	// ends of a bar of segments, such as "[" and "]", or in the option's
	// Mark, as the arrows of [Cycle], such as "<" and ">", Gap cells from
	// the label. Empty is none.
	Open, Close string
	Bracket     lipgloss.Style

	// Mnemonic is drawn over the letter of a label that's its option's
	// key (see [Option.Key]).
	Mnemonic lipgloss.Style

	// Error is the error under the options, such as [ErrRequired], which
	// shows once [Choice.Check] is called, until an option is chosen. It
	// starts with ErrorMark and a space, so it shows without color. Empty
	// is no mark.
	Error     lipgloss.Style
	ErrorMark string

	// Gap is how many cells there are between options laid out across, or
	// between the arrows of [Cycle] and its label. Laid out down, there are
	// none.
	Gap int

	// Slide is how the thumb of segments moves to the option chosen:
	// [style.Theme.Motion] of [style.MotionChange], which may move. Zero,
	// as when motion is turned off or reduced, is at once.
	Slide style.Transition
}

// DefaultChoiceStyles returns [Radios] in the [style.Primary] tone, on sc.
func DefaultChoiceStyles(sc style.Scope) ChoiceStyles {
	return ChoiceStylesFor(sc, Radios, style.Primary)
}

// ChoiceStylesFor returns options laid out as look, on sc, in tone t:
//
//   - [Radios] mark the option chosen in the tone, "(•)", and the rest
//     "( )".
//   - [Segments] are a bar between two lines, the one chosen on the
//     tone's soft fill, in bold, or its solid one where the soft fill
//     doesn't show apart from sc, as with 16 colors.
//   - [Cards] are boxes in the quiet line, the one chosen in a line of the
//     tone, its label in the tone, in bold.
//   - [Cycle] is the label of the option chosen, between "‹" and "›" in
//     the tone.
//
// The error, once [Choice.Check] shows it, is in the danger tone, after
// "✗".
//
// The keyboard's focus underlines the label it's on, as [style.Scope.Tone]
// shows it, and an option that can't be chosen is subtle, its label struck
// through, so neither is shown by color alone.
func ChoiceStylesFor(sc style.Scope, look ChoiceLook, t style.Tone) ChoiceStyles {
	text, muted, subtle := sc.Text(), sc.Muted(), sc.Subtle()
	tone := sc.ToneText(t)
	s := ChoiceStyles{
		Look:     look,
		Mnemonic: lipgloss.NewStyle().Underline(true),
		Bracket:  sc.Line(),
		Gap:      2,

		Error:     sc.ToneText(style.Danger),
		ErrorMark: "✗",
	}
	if tr := sc.Theme().Motion(style.MotionChange); tr.Move {
		s.Slide = tr
	}

	base := OptionLook{Mark: muted, Label: text, Detail: muted, Box: lipgloss.NewStyle()}
	s.Idle = base
	s.Hover = base
	s.Hover.Mark = tone
	s.Focused = base
	s.Focused.Label = style.Focused(text)
	s.Chosen = base
	s.Chosen.Mark = tone.Bold(true)
	s.ChosenFocused = s.Chosen
	s.ChosenFocused.Label = style.Focused(text)
	s.Disabled = OptionLook{Mark: subtle, Label: subtle.Strikethrough(true), Detail: subtle, Box: lipgloss.NewStyle()}
	s.ChosenDisabled = OptionLook{Mark: subtle, Label: subtle, Detail: subtle, Box: lipgloss.NewStyle()}

	switch look {
	case Radios:
		s.On, s.Off = "(•)", "( )"
	case Segments:
		s.segments(sc, t)
	case Cards:
		s.cards(sc, t)
	case Cycle:
		s.cycle(sc, t)
	}
	return s
}

// segments makes s a bar of segments, on sc, in tone t.
func (s *ChoiceStyles) segments(sc style.Scope, t style.Tone) {
	subtle := sc.Subtle()
	s.Open, s.Close, s.Gap = "│", "│", 0
	// The thumb is the tone's soft fill, where it shows apart from the
	// layer, and its solid one where it doesn't.
	v := style.Soft
	if !sc.SoftShaded(t, style.Selected) {
		v = style.Solid
	}
	pad := func(l OptionLook) OptionLook {
		l.Box = l.Box.Padding(0, 1)
		return l
	}
	thumb := func(st style.State) OptionLook {
		// The fill alone, which the focus doesn't change, as the tone
		// does where it takes the place of reverse video: the label's
		// own style is drawn onto it. Where it has no color, it's in
		// reverse video, so the thumb shows at any depth.
		fill := sc.Tone(t, v, st&^style.Focus)
		box := lipgloss.NewStyle().Background(fill.GetBackground()).Foreground(fill.GetForeground()).
			Reverse(fill.GetReverse()).Padding(0, 1)
		if !style.HasColor(fill.GetBackground()) {
			box = box.Reverse(true)
		}
		label := lipgloss.NewStyle().Bold(true)
		if st.Has(style.Disabled) {
			label = subtle
		}
		if st.Has(style.Focus) {
			label = style.Focused(label.Reverse(box.GetReverse()))
		}
		return OptionLook{Label: label, Box: box}
	}
	s.Idle, s.Hover, s.Focused, s.Disabled = pad(s.Idle), pad(s.Hover), pad(s.Focused), pad(s.Disabled)
	s.Hover.Label = sc.Tone(t, style.Ghost, style.Hover).UnsetPadding()
	s.Chosen = thumb(style.Selected)
	s.ChosenFocused = thumb(style.Selected | style.Focus)
	s.ChosenDisabled = thumb(style.Selected | style.Disabled)
}

// cards makes s boxes, on sc, in tone t.
func (s *ChoiceStyles) cards(sc style.Scope, t style.Tone) {
	tone := sc.ToneText(t)
	s.Gap = 1
	card := func(l OptionLook, line lipgloss.Style) OptionLook {
		l.Box = line.Padding(0, 1)
		return l
	}
	quiet := sc.Frame(style.Neutral, style.Idle)
	strong := quiet.BorderForeground(sc.LineStrong().GetForeground())
	// The card chosen is in a line of the tone, or of the strong line
	// while the choice is disabled. Where lines have no color, its line
	// is thick instead.
	chosen := func(line lipgloss.Style) lipgloss.Style {
		if sc.Theme().Depth() == style.DepthNone {
			line = line.Border(lipgloss.ThickBorder())
		}
		return line
	}
	s.Idle = card(s.Idle, quiet)
	s.Hover = card(s.Hover, strong)
	s.Focused = card(s.Focused, quiet)
	s.Chosen = card(s.Chosen, chosen(sc.Frame(t, style.Idle)))
	s.Chosen.Label = tone.Bold(true)
	s.ChosenFocused = card(s.ChosenFocused, chosen(sc.Frame(t, style.Focus)))
	s.ChosenFocused.Label = style.Focused(tone.Bold(true))
	s.Disabled = card(s.Disabled, quiet)
	s.ChosenDisabled = card(s.ChosenDisabled, chosen(strong))
}

// cycle makes s a cycle, its arrows in tone t, on sc.
func (s *ChoiceStyles) cycle(sc style.Scope, t style.Tone) {
	text, tone := sc.Text(), sc.ToneText(t)
	s.Open, s.Close, s.Gap = "‹", "›", 1
	arrows := func(l OptionLook, mark lipgloss.Style) OptionLook {
		l.Mark = mark
		return l
	}
	s.Idle = arrows(s.Idle, tone)
	s.Focused = arrows(s.Focused, tone.Bold(true))
	s.Chosen = arrows(s.Chosen, tone)
	s.Chosen.Label = text.Bold(true)
	s.ChosenFocused = arrows(s.ChosenFocused, tone.Bold(true))
	s.ChosenFocused.Label = style.Focused(text.Bold(true))
}

// look returns the look of an option in state o: chosen or not, disabled,
// with the keyboard's focus, or under the pointer. An option of a disabled
// choice that could be chosen otherwise isn't struck through.
func (s *ChoiceStyles) look(o optionState) OptionLook {
	switch {
	case o.chosen && o.disabled:
		return s.ChosenDisabled
	case o.disabled:
		lk := s.Disabled
		if o.off {
			lk.Label = lk.Label.Strikethrough(false)
		}
		return lk
	case o.chosen && o.focused:
		return s.ChosenFocused
	case o.chosen:
		return s.Chosen
	case o.focused:
		return s.Focused
	case o.hovered:
		return s.Hover
	}
	return s.Idle
}
