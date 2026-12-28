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
	// Radios are radio buttons. Each has a mark before its label, "(•)" for
	// the chosen one, and its detail under the label.
	Radios ChoiceLook = iota
	// Segments are options side by side in one bar. The chosen one is on a
	// fill, called the thumb, which slides to the next one chosen. They show
	// no details, and are always laid out across.
	Segments
	// Cards are options in boxes, all as wide as the widest. The chosen
	// one's box is drawn in a line of the tone. Each shows its detail under
	// its label.
	Cards
	// Cycle shows only the chosen option, between arrows that step to
	// the option before or after it: "‹ weekly ›". The arrows wrap
	// around from the last option to the first. It suits a list of
	// settings, for example.
	//
	// It's as wide as the widest option, so that the arrows don't move. It
	// shows no details, and is always laid out across.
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

// OptionLook holds how an option of a [Choice] looks in one state.
type OptionLook struct {
	// Mark is the style of the radio mark before the label
	// ([ChoiceStyles.On] or Off), or of the arrows of [Cycle]
	// ([ChoiceStyles.Open] and Close).
	Mark lipgloss.Style
	// Label is the style of the option's label, and Detail of the detail
	// under it.
	Label, Detail lipgloss.Style
	// Box is what the option is drawn in: a card's frame and padding, or a
	// segment's fill and padding, which the thumb slides over. Use a plain
	// style for no box.
	Box lipgloss.Style
}

// ChoiceStyles holds how a [Choice] looks: its layout, the style of its
// options in each state, and the characters it's drawn with. Make one for a
// look and a tone with [ChoiceStylesFor].
type ChoiceStyles struct {
	// Look is how the options are laid out.
	Look ChoiceLook

	// These are the looks of an option in each state:
	//
	//   - Idle: at rest.
	//   - Hover: under the pointer.
	//   - Focused: has the keyboard's focus, while no option is chosen.
	//   - Chosen: the chosen option. For segments, this is the thumb.
	//   - ChosenFocused: the chosen option while the choice has focus. For
	//     segments, this is the thumb.
	//   - Disabled: can't be chosen, or the choice is disabled. If only the
	//     choice is disabled, the label isn't struck through.
	//   - ChosenDisabled: the chosen option, if it or the choice
	//     is disabled.
	Idle, Hover, Focused, Chosen, ChosenFocused, Disabled, ChosenDisabled OptionLook

	// On and Off are the radio marks before the labels: On for the chosen
	// option, and Off for the others. A space follows each. The defaults are
	// "(•)" and "( )". Others could be "[x]" and "[ ]", or "◉" and "○". The
	// narrower mark is padded to the width of the wider. Empty draws none.
	On, Off string

	// Open and Close go on either side of the options. For segments they are
	// the ends of the bar, for example "[" and "]", drawn in Bracket. For
	// [Cycle] they are the arrows, for example "<" and ">", drawn in the
	// option's Mark style, Gap cells from the label. Empty draws none.
	Open, Close string
	Bracket     lipgloss.Style

	// Mnemonic is drawn over the letter of a label that is the option's key
	// (see [Option.Key]).
	Mnemonic lipgloss.Style

	// Error is the style of the error under the options, for example
	// [ErrRequired]. The error shows once [Choice.Check] is called, until an
	// option is chosen. It starts with ErrorMark and a space, so that it's
	// recognizable without color. An empty ErrorMark draws no mark.
	Error     lipgloss.Style
	ErrorMark string

	// Gap is how many cells are between options laid out across, or
	// between the arrows of [Cycle] and its label. Options laid out down
	// have no gap.
	Gap int

	// Slide is how the thumb of segments moves to the chosen option. By
	// default it's the theme's [style.MotionChange] transition (see
	// [style.Theme.Motion]), if that transition may move. Zero moves the
	// thumb at once, and is used when motion is reduced or off.
	Slide style.Transition
}

// DefaultChoiceStyles returns the styles of [Radios] in the [style.Primary]
// tone, on sc.
func DefaultChoiceStyles(sc style.Scope) ChoiceStyles {
	return ChoiceStylesFor(sc, Radios, style.Primary)
}

// ChoiceStylesFor returns the styles of options laid out as look, on sc, in
// tone t:
//
//   - [Radios] mark the chosen option with "(•)" in the tone, and the others
//     with "( )".
//   - [Segments] are a bar between two lines. The chosen one is in bold on
//     the tone's soft fill. If the soft fill doesn't show apart from sc, as
//     with 16 colors, it's on the tone's solid fill.
//   - [Cards] are boxes drawn in the quiet line. The chosen one's box is
//     drawn in a line of the tone, and its label is bold and in the tone.
//   - [Cycle] is the label of the chosen option, between "‹" and "›" in
//     the tone.
//
// The error that [Choice.Check] shows is in the danger tone, after "✗".
//
// Neither the focus nor a disabled option is shown by color alone. The
// keyboard's focus underlines the label it's on, as [style.Scope.Tone]
// shows it. An option that can't be chosen is subtle, with its label
// struck through.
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

// segments sets the styles of a bar of segments, on sc, in tone t.
func (s *ChoiceStyles) segments(sc style.Scope, t style.Tone) {
	subtle := sc.Subtle()
	s.Open, s.Close, s.Gap = "│", "│", 0
	// The thumb is the tone's soft fill if that shows apart from the layer,
	// or else its solid fill.
	v := style.Soft
	if !sc.SoftShaded(t, style.Selected) {
		v = style.Solid
	}
	pad := func(l OptionLook) OptionLook {
		l.Box = l.Box.Padding(0, 1)
		return l
	}
	thumb := func(st style.State) OptionLook {
		// Take only the fill, without the focus, because the tone can change
		// reverse video to show the focus. The label's own style is drawn
		// onto the fill. If the fill has no color, use reverse video, so
		// that the thumb shows at any color depth.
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

// cards sets the styles of cards, on sc, in tone t.
func (s *ChoiceStyles) cards(sc style.Scope, t style.Tone) {
	tone := sc.ToneText(t)
	s.Gap = 1
	card := func(l OptionLook, line lipgloss.Style) OptionLook {
		l.Box = line.Padding(0, 1)
		return l
	}
	quiet := sc.Frame(style.Neutral, style.Idle)
	strong := quiet.BorderForeground(sc.LineStrong().GetForeground())
	// The chosen card's line is in the tone, or is the strong line while the
	// choice is disabled. Where lines have no color, the chosen card's line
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

// cycle sets the styles of a cycle, on sc, with its arrows in tone t.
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

// look returns the look of an option in state o. A disabled state comes
// first, then chosen, then focused, then under the pointer. An option that
// is disabled only because the whole choice is isn't struck through.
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
