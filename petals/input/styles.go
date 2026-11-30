// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"image/color"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Styles is how a text input looks. Build them from a theme with
// [DefaultStyles] or [StylesFor]. The selection, and the band that sweeps
// across text as it's copied, are bloom's, drawn as it draws every other
// selection.
type Styles struct {
	// Field is the box around the text and what sits beside it in it: at
	// rest, Focused while the input has focus, Invalid while it shows an
	// error, InvalidFocused while it does with focus, and Disabled while
	// it's disabled. Their frames should be the same size, so nothing moves
	// as the state does. A field with a top border has the label and the
	// counter on it; otherwise the label goes before the field, and the
	// counter in it.
	Field, Focused, Invalid, InvalidFocused, Disabled lipgloss.Style

	// Placeholder is the text shown while the input is empty, and Ghost the
	// rest of a suggested value after what's typed. Each is drawn onto the
	// field's fill (see [style.Onto]).
	Placeholder, Ghost lipgloss.Style

	// Prefix and Suffix are the adornments before and after the text, such
	// as an icon or a unit.
	Prefix, Suffix lipgloss.Style

	// Clear is the button that clears the value, in ClearStyle, or
	// ClearHover under the pointer.
	Clear                  string
	ClearStyle, ClearHover lipgloss.Style

	// Counter is how many characters the value holds, of its limit, and
	// CounterFull the count once the value is at its limit.
	Counter, CounterFull lipgloss.Style

	// Mark goes at the end of a field that shows an error, in MarkStyle,
	// so the error shows without color. Empty is no mark.
	Mark      string
	MarkStyle lipgloss.Style

	// Label is the input's label, and LabelFocused the label while the
	// input has focus, LabelInvalid while it shows an error, and
	// LabelDisabled while it's disabled.
	Label, LabelFocused, LabelInvalid, LabelDisabled lipgloss.Style

	// Error is the error under the field, which wraps to its width.
	Error lipgloss.Style

	// Hint is the key that accepts ghost text, drawn at the end of the
	// field while there is any to accept, if AcceptHint is set.
	Hint       key.Kbd
	AcceptHint bool

	// Cursor is the terminal's own cursor, shown at the caret while the
	// input has focus: its shape, blink, and color, a nil color being the
	// terminal's. Its position is the input's to set.
	Cursor tea.Cursor
}

// Look is how an input's field is framed.
type Look uint8

const (
	// Inset sinks the field into what it's on, as a filled well; where the
	// well can't show, its text is underlined.
	Inset Look = iota
	// Boxed draws a line around the field, with the label and the counter
	// on its top edge.
	Boxed
	// Underline draws a line under the field.
	Underline
	// Inline frames nothing, for an input in a line of text, such as a
	// prompt.
	Inline
)

// DefaultStyles returns the styles for drawing on sc, in the [Inset] look.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Inset) }

// StylesFor returns the styles for drawing on sc in look.
func StylesFor(sc style.Scope, look Look) Styles {
	danger := sc.ToneText(style.Danger)
	s := Styles{
		Clear:         "×",
		Mark:          "✗",
		Counter:       sc.Subtle(),
		CounterFull:   sc.ToneText(style.Warning),
		MarkStyle:     danger.Bold(true),
		Label:         sc.Muted(),
		LabelFocused:  sc.Text().Bold(true),
		LabelInvalid:  danger,
		LabelDisabled: sc.Subtle(),
		Error:         danger,
		Hint:          key.Chips(sc, style.Idle),
		AcceptHint:    true,
		Cursor:        tea.Cursor{Shape: tea.CursorBar, Blink: true},
	}

	switch look {
	case Boxed:
		field := func(st style.State) lipgloss.Style {
			return sc.Frame(style.Neutral, st).Foreground(textOf(sc, st)).Padding(0, 1)
		}
		s.Field, s.Focused = field(style.Idle), field(style.Focus)
		s.Invalid, s.InvalidFocused = field(style.Invalid), field(style.Invalid|style.Focus)
		s.Disabled = field(style.Idle).BorderForeground(sc.Line().GetForeground()).Foreground(sc.Subtle().GetForeground())
	case Underline:
		field := func(st style.State) lipgloss.Style {
			line := sc.Field(st).GetBorderTopForeground()
			return sc.Fill().Foreground(textOf(sc, st)).
				Border(lipgloss.NormalBorder(), false, false, true, false).
				BorderForeground(line).BorderBackground(sc.Fill().GetBackground())
		}
		s.Field, s.Focused = field(style.Idle), field(style.Focus)
		s.Invalid, s.InvalidFocused = field(style.Invalid), field(style.Invalid|style.Focus)
		s.Disabled = field(style.Idle).Foreground(sc.Subtle().GetForeground())
	case Inline:
		field := func(st style.State) lipgloss.Style { return sc.Fill().Foreground(textOf(sc, st)) }
		s.Field, s.Focused = field(style.Idle), field(style.Focus)
		s.Invalid, s.InvalidFocused = field(style.Invalid), field(style.Invalid|style.Focus)
		s.Disabled = field(style.Idle).Foreground(sc.Subtle().GetForeground())
	case Inset:
		field := func(st style.State) lipgloss.Style { return sc.Field(st).Padding(0, 1) }
		s.Field, s.Focused = field(style.Idle), field(style.Focus)
		s.Invalid, s.InvalidFocused = field(style.Invalid), field(style.Invalid|style.Focus)
		s.Disabled = field(style.Disabled)
		// A keycap's soft fill doesn't show on the well, so the key is in
		// brackets.
		s.Hint = key.Brackets(sc.Theme().On(style.Inset), style.Idle)
	}

	s.Placeholder = sc.Subtle().Italic(true)
	s.Ghost = sc.Subtle()
	s.Prefix, s.Suffix = sc.Muted(), sc.Muted()
	s.ClearStyle, s.ClearHover = sc.Subtle(), sc.Text().Bold(true)
	return s
}

// textOf is the color of the text of a field in state st, on sc's fill.
func textOf(sc style.Scope, st style.State) color.Color {
	if st.Has(style.Invalid) {
		return sc.ToneText(style.Danger).GetForeground()
	}
	return sc.Text().GetForeground()
}
