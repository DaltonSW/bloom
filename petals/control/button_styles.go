// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"image/color"
	"time"

	"bloomfx.dev/petals/feedback"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Look is how a [Button] looks in one state.
type Look struct {
	// Face is the button itself: its fill, its text and its padding, which
	// is drawn in its fill. Every state's should be the same size, so
	// nothing moves as the state does.
	Face lipgloss.Style
	// Bracket is the color of [Styles.Open] and [Styles.Close], either side
	// of the face.
	Bracket lipgloss.Style
	// Box is the frame around the face and the key, such as the line of a
	// [BoxedStylesFor] button: a plain style for none.
	Box lipgloss.Style
	// Key is the button's key: on a fill of its own, joined to the face's
	// end, with [Styles.KeyFilled], or else drawn in the face, after its
	// label, onto the face's fill.
	Key lipgloss.Style
}

// Styles is how a button looks: in one tone and variant, from
// [StylesFor], or framed in a line, three rows tall, from
// [BoxedStylesFor].
type Styles struct {
	// Idle is the button at rest, Hover under the pointer, Focused while
	// it has focus, FocusedHover both, Pressed while it's pressed, and
	// Disabled while it's disabled, or its status keeps it from running.
	// DisabledFocused is a button whose status keeps it from running with
	// focus, which it still takes, so the keyboard reaches why.
	Idle, Hover, Focused, FocusedHover, Pressed, Disabled, DisabledFocused Look

	// Open and Close go either side of the face, in the look's Bracket, as
	// an outline's "[" and "]". Empty is none.
	Open, Close string

	// KeyFilled puts the key on a fill of its own, joined to the end of
	// the face, as a part of the button, rather than in the face after its
	// label. Either way, the key is part of the button.
	KeyFilled bool

	// Mnemonic is drawn over the letter of the label that's the button's
	// key, for a [Button.Mnemonic] button.
	Mnemonic lipgloss.Style

	// HoldFill is the part of a [Button.Hold] button's face that's been
	// held so far, which grows across it, and HoldTrack the rest.
	HoldFill, HoldTrack lipgloss.Style

	// Spinner is the frames of the spinner of a loading button, each one
	// cell wide, shown in turn every SpinnerEvery. With motion off, the
	// first is shown, still.
	Spinner      []string
	SpinnerEvery time.Duration

	// Flash is how long a press shows the button pressed, after a key or a
	// click: zero for not at all.
	Flash time.Duration

	// Marks is how a [Button.Status] marks the button: its mark before the
	// label, dimmed where the status is, and why it can't run in its
	// tooltip.
	Marks feedback.Styles
}

// DefaultStyles returns a [style.Neutral] [style.Solid] button on sc.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, style.Neutral, style.Solid) }

// StylesFor returns a button on sc in tone t, drawn as variant v, one row
// tall, as [style.Scope.Tone] draws them. An outline is in brackets, as
// "[ Save ]". The key is a part of the button: a filled button's is joined
// to its end, on a fill of its own a step from the face's, a solid's on
// its tone's soft fill and a soft's on its pressed one, where those show
// apart from the face's; otherwise it's in the face after the label, not
// bold, or muted where the face has no fill. A press inverts the button.
func StylesFor(sc style.Scope, t style.Tone, v style.Variant) Styles {
	// What a filled button's key is drawn on, in state st.
	keyFill := func(st style.State) lipgloss.Style {
		if v == style.Solid {
			return sc.Tone(t, style.Soft, st)
		}
		return sc.Tone(t, style.Soft, st|style.Active)
	}
	filled := (v == style.Solid || v == style.Soft) &&
		apart(keyFill(style.Idle).GetBackground(), sc.Tone(t, v, style.Idle).GetBackground())
	look := func(st style.State) Look {
		face := sc.Tone(t, v, st)
		switch {
		case st.Has(style.Active):
			face = inverted(face)
		case st.Has(style.Disabled) && st.Has(style.Focus):
			// Disabled wins over focus in the contract, but a button that
			// says why it can't run takes focus all the same.
			face = focusOn(face)
		}
		// A link is underlined, and its padding would be too.
		pad := 1
		if v == style.Link {
			pad = 0
		}
		// The keys don't show the focus: the face does.
		kst := st &^ style.Focus
		l := Look{
			Face:    face.Padding(0, pad),
			Bracket: lipgloss.NewStyle().Foreground(sc.Tone(t, style.Outline, st).GetBorderTopForeground()),
			Box:     lipgloss.NewStyle(),
			// In the face, the key takes the face's colors, but for a face
			// without a fill, where it's muted; never bold or underlined.
			Key: lipgloss.NewStyle().Bold(false).Underline(false),
		}
		switch {
		case filled:
			l.Key = keyFill(kst).Bold(false).Padding(0, 1)
		case st.Has(style.Disabled):
		case v == style.Outline, v == style.Ghost, v == style.Link:
			l.Key = l.Key.Foreground(sc.Muted().GetForeground())
		}
		return l
	}

	s := Styles{
		Idle:            look(style.Idle),
		Hover:           look(style.Hover),
		Focused:         look(style.Focus),
		FocusedHover:    look(style.Focus | style.Hover),
		Pressed:         look(style.Active),
		Disabled:        look(style.Disabled),
		DisabledFocused: look(style.Disabled | style.Focus),
		KeyFilled:       filled,
		Mnemonic:        lipgloss.NewStyle().Underline(true),
		HoldFill:        sc.Tone(t, style.Solid, style.Idle),
		HoldTrack:       sc.Tone(t, style.Soft, style.Idle),
		Spinner:         []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		SpinnerEvery:    80 * time.Millisecond,
		Marks:           feedback.DefaultStyles(sc),
	}
	if v == style.Outline {
		s.Open, s.Close = "[", "]"
	}
	// A flash is a reply to something done, as the theme's feedback is,
	// but only as long as it takes to see.
	if tr := sc.Theme().Motion(style.MotionFeedback); tr.Enabled() {
		s.Flash = min(tr.Duration, flash)
	}
	return s
}

// apart reports whether fills a and b both show, and show apart.
func apart(a, b color.Color) bool {
	_, noA := a.(lipgloss.NoColor)
	_, noB := b.(lipgloss.NoColor)
	if a == nil || b == nil || noA || noB {
		return false
	}
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := b.RGBA()
	return r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2
}

// flash is the longest a press shows.
const flash = 120 * time.Millisecond

// BoxedStylesFor returns a button on sc in tone t, drawn as variant v, in
// a line, three rows tall: its face with the key beside it, inside a line
// in the tone, or in the quiet line for [style.Neutral], which takes the
// primary tone while it has focus. A disabled button's line is quiet.
func BoxedStylesFor(sc style.Scope, t style.Tone, v style.Variant) Styles {
	s := StylesFor(sc, t, v)
	s.Open, s.Close = "", ""
	box := func(l *Look, st style.State) {
		b := sc.Frame(t, st)
		if st.Has(style.Disabled) && !st.Has(style.Focus) {
			b = b.BorderForeground(sc.Line().GetForeground())
		}
		l.Box = b
	}
	box(&s.Idle, style.Idle)
	box(&s.Hover, style.Hover)
	box(&s.Focused, style.Focus)
	box(&s.FocusedHover, style.Focus|style.Hover)
	box(&s.Pressed, style.Active)
	box(&s.Disabled, style.Disabled)
	box(&s.DisabledFocused, style.Disabled|style.Focus)
	return s
}

// inverted is st in reverse video, or out of it where it's reversed
// already, as a fill drawn with reverse video is below 256 colors: a press
// that shows at any depth. A reversed style is italic, not underlined (see
// [style.Scope.Tone]).
func inverted(st lipgloss.Style) lipgloss.Style {
	rev := !st.GetReverse()
	st = st.Reverse(rev)
	if rev && st.GetUnderline() {
		st = st.Underline(false).Italic(true)
	}
	return st
}

// focusOn is st with the keyboard's focus, as [style.Scope.Tone] shows it:
// underlined, or italic where it's underlined or reversed already.
func focusOn(st lipgloss.Style) lipgloss.Style {
	if !st.GetUnderline() && !st.GetReverse() {
		return st.Underline(true)
	}
	return st.Italic(true)
}

// look returns the look for the button's state: disabled, pressed,
// focused, under the pointer, or at rest.
func (s *Styles) look(disabled, pressed, focused, hovered bool) *Look {
	switch {
	case disabled && focused:
		return &s.DisabledFocused
	case disabled:
		return &s.Disabled
	case pressed:
		return &s.Pressed
	case focused && hovered:
		return &s.FocusedHover
	case focused:
		return &s.Focused
	case hovered:
		return &s.Hover
	}
	return &s.Idle
}
