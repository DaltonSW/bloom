// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"image/color"
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Styles is how the inputs look, a [Text] or an [Area], each using the
// slots it has parts for. Build them from a theme with [DefaultStyles] or
// [StylesFor]. The selection, and the band that sweeps across text as it's
// copied, are bloom's, drawn as it draws every other selection.
type Styles struct {
	// FieldStyles is the field, its label and its error. A field with a top
	// border has the counter on it too. Otherwise, a Text's label goes
	// before the field and its counter in it, and an Area's label goes
	// above the field and its counter below it. A Text's Mark goes in its
	// field, and an Area's beside its counter.
	FieldStyles

	// Ghost is the rest of a suggested value after what's typed, drawn
	// onto the field's fill (see [style.Onto]).
	Ghost lipgloss.Style

	// Prefix and Suffix are the adornments before and after the text, such
	// as an icon or a unit.
	Prefix, Suffix lipgloss.Style

	// Counter is how many characters the value holds, of its limit, and
	// CounterFull the count once the value is at its limit.
	Counter, CounterFull lipgloss.Style

	// Hint is the key that accepts ghost text, drawn at the end of the
	// field while there is any to accept, if AcceptHint is set.
	Hint       key.Kbd
	AcceptHint bool

	// LineNumber is the number of each line of an [Area] with
	// [Area.LineNumbers], and LineNumberCurrent the number of the caret's
	// line while the area has focus. Prompt is what [Area.Prompt] puts
	// before each line. Each is drawn onto the field's fill.
	LineNumber, LineNumberCurrent, Prompt lipgloss.Style

	// Scrollbar is how an Area's scrollbar looks while its text doesn't all
	// fit, on the field's right border, or in its last column without one,
	// and ScrollbarHover how it looks under the pointer. A thumb with no
	// color of its own takes the color of the field's border, as its state
	// sets it, so it reads as part of the border.
	Scrollbar, ScrollbarHover bloom.ScrollbarStyle

	// Cursor is the terminal's own cursor, shown at the caret while the
	// input has focus: its shape, blink, and color, a nil color being the
	// terminal's. Its position is the input's to set.
	Cursor tea.Cursor
}

// FieldStyles is how a field looks: an input's, and that of a field that
// sits beside one in a form and matches it, such as a select.
type FieldStyles struct {
	// Field is the box around the value and what sits beside it in it: at
	// rest, Focused while it has focus, Invalid while it shows an error,
	// InvalidFocused while it does with focus, and Disabled while it's
	// disabled. Their frames should be the same size, so nothing moves as
	// the state does. A field with a top border has the label on it.
	Field, Focused, Invalid, InvalidFocused, Disabled lipgloss.Style

	// Placeholder is the text shown while there's no value, drawn onto the
	// field's fill (see [style.Onto]).
	Placeholder lipgloss.Style

	// Clear is the button that clears the value, in ClearStyle, or
	// ClearHover under the pointer.
	Clear                  string
	ClearStyle, ClearHover lipgloss.Style

	// Mark goes at the end of a field that shows an error, in MarkStyle,
	// so the error shows without color. Empty is no mark.
	Mark      string
	MarkStyle lipgloss.Style

	// Label is the field's label, and LabelFocused the label while the
	// field has focus, LabelInvalid while it shows an error, and
	// LabelDisabled while it's disabled.
	Label, LabelFocused, LabelInvalid, LabelDisabled lipgloss.Style

	// Error is the error under the field, which wraps to its width.
	Error lipgloss.Style
}

// State returns the field's box as it is now, focused, showing an error,
// or disabled, the colors and attributes of its fill, without its frame,
// for what's drawn in it, and the style of its label.
func (s *FieldStyles) State(focused, invalid, disabled bool) (box, ink, label lipgloss.Style) {
	switch {
	case disabled:
		box, label = s.Disabled, s.LabelDisabled
	case invalid && focused:
		box, label = s.InvalidFocused, s.LabelInvalid
	case invalid:
		box, label = s.Invalid, s.LabelInvalid
	case focused:
		box, label = s.Focused, s.LabelFocused
	default:
		box, label = s.Field, s.Label
	}
	ink = lipgloss.NewStyle().Foreground(box.GetForeground()).Background(box.GetBackground()).
		Bold(box.GetBold()).Italic(box.GetItalic()).Faint(box.GetFaint()).
		Underline(box.GetUnderline()).Reverse(box.GetReverse())
	return box, ink, label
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

var lookNames = [...]string{"inset", "boxed", "underline", "inline"}

// String returns the look's name, such as "boxed".
func (l Look) String() string {
	if int(l) < len(lookNames) {
		return lookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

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
	s.LineNumber, s.LineNumberCurrent, s.Prompt = sc.Subtle(), sc.Text(), sc.Muted()
	s.ScrollbarHover = bloom.ScrollbarStyle{ThumbStyle: sc.Text()}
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
