// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"image/color"

	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/overlay"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Look is how a select's field is framed: the looks of a text input, so a
// select sits in a form beside one and matches it.
type Look = input.Look

const (
	// Inset sinks the field into what it's on, as a filled well; where the
	// well can't show, its text is underlined.
	Inset = input.Inset
	// Boxed draws a line around the field, with the label on its top edge.
	Boxed = input.Boxed
	// Underline draws a line under the field.
	Underline = input.Underline
	// Inline frames nothing, for a select in a line of text, such as a
	// list of settings.
	Inline = input.Inline
)

// Styles is how a [Select] looks: its field, and the menu its options
// float in. Build them from a theme with [DefaultStyles] or [StylesFor].
type Styles struct {
	// Field is the box around the value, the arrow and what sits beside
	// them: at rest, Focused while the select has focus or is open, Invalid
	// while it shows an error, InvalidFocused while it does with focus, and
	// Disabled while it's disabled, or its status keeps it from opening.
	// Their frames should be the same size, so nothing moves as the state
	// does. A field with a top border has the label on it; otherwise the
	// label goes before the field.
	Field, Focused, Invalid, InvalidFocused, Disabled lipgloss.Style

	// Value is the label of the value picked, or of the option previewed
	// while the menu is open, Placeholder the text shown while nothing is,
	// and Struck the value while the status keeps the select from opening.
	// Each is drawn onto the field's fill (see [style.Onto]).
	Value, Placeholder, Struck lipgloss.Style

	// Arrow is drawn at the end of the field while the menu is closed, and
	// ArrowOpen while it's open, in ArrowStyle.
	Arrow, ArrowOpen string
	ArrowStyle       lipgloss.Style

	// Clear is the button that clears the value of a [Select.Clearable]
	// select, in ClearStyle, or ClearHover under the pointer.
	Clear                  string
	ClearStyle, ClearHover lipgloss.Style

	// Mark goes at the end of a field that shows an error, in MarkStyle, so
	// the error shows without color. Empty is no mark.
	Mark      string
	MarkStyle lipgloss.Style

	// Label is the select's label, and LabelFocused the label while the
	// select has focus, LabelInvalid while it shows an error, and
	// LabelDisabled while it's disabled.
	Label, LabelFocused, LabelInvalid, LabelDisabled lipgloss.Style

	// Error is the error under the field.
	Error lipgloss.Style

	// Marks is how a [Select.Status] marks the select: its mark at the end
	// of the field, in place of the arrow, and why it can't be changed in
	// its tooltip.
	Marks feedback.Styles

	// Menu is the box the options float in, and MenuRows how many rows of
	// options it shows at most, past which they scroll. The scrollbar goes
	// on a box's right border, or without one, in a column beside the
	// options while they scroll. A box with a top border also has what's
	// typed to find an option on it, and one with a bottom border says how
	// to put the value back while another is previewed; without a bottom
	// border, that goes on a line under the options, after the hint.
	Menu     lipgloss.Style
	MenuRows int

	// List is how the options look: the cursor's row, the value picked's
	// check, the headings and separators of groups, the letters typed to
	// find the option under the cursor, in Match, and the scrollbar. An
	// option's label is drawn in its Text styles, and its detail in Muted.
	// A scrollbar on the menu's border whose thumb has no color of its own
	// takes the border's.
	List list.Styles

	// Hint is the hint of the option under the cursor, on a line under the
	// options, which wraps to HintLines lines at most.
	Hint      lipgloss.Style
	HintLines int

	// Typed is what's typed to find an option, on the menu's top border,
	// and Restore what says how to put the value back, on its bottom border
	// or its hint's line.
	Typed, Restore lipgloss.Style

	// Float is how the menu floats: its motion as it opens and closes. Its
	// box is Menu, so Float's Box is left unset.
	Float overlay.Styles
}

// DefaultStyles returns the styles for drawing on sc, in the [Inset] look.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Inset) }

// StylesFor returns the styles for drawing on sc, the field in look, and
// the menu on the [style.Overlay] layer: set apart by its shade alone, or
// where the shade can't show, as with 16 colors or none, in a line.
func StylesFor(sc style.Scope, look Look) Styles {
	in := input.StylesFor(sc, look)
	t := sc.Theme()
	menu := t.On(style.Overlay)

	rows := list.DefaultStyles(menu)
	rows.Rows.Chosen = "✓"
	// The menu is set apart by its shade where that shows against both
	// the background and what the select is drawn on, such as a dialog,
	// or a popover on the overlay layer itself.
	box := menu.Fill()
	if !menu.Shaded() || sameColor(box.GetBackground(), sc.Fill().GetBackground()) {
		box = menu.Frame(style.Neutral, style.Idle)
		// The menu's line takes the scrollbar, whose thumb with no color
		// of its own takes the line's.
		rows.Rows.Scrollbar.ThumbStyle = rows.Rows.Scrollbar.ThumbStyle.UnsetForeground()
	}

	fs := overlay.DefaultStyles(t)
	fs.Box, fs.Framed = lipgloss.NewStyle(), lipgloss.NewStyle()

	return Styles{
		Field:          in.Field,
		Focused:        in.Focused,
		Invalid:        in.Invalid,
		InvalidFocused: in.InvalidFocused,
		Disabled:       in.Disabled,

		Value:       lipgloss.NewStyle(),
		Placeholder: in.Placeholder,
		Struck:      sc.Subtle().Strikethrough(true),

		Arrow:      "▾",
		ArrowOpen:  "▴",
		ArrowStyle: sc.Muted(),

		Clear:      in.Clear,
		ClearStyle: in.ClearStyle,
		ClearHover: in.ClearHover,

		Mark:      in.Mark,
		MarkStyle: in.MarkStyle,

		Label:         in.Label,
		LabelFocused:  in.LabelFocused,
		LabelInvalid:  in.LabelInvalid,
		LabelDisabled: in.LabelDisabled,
		Error:         in.Error,

		Marks: feedback.DefaultStyles(sc),

		Menu:     box,
		MenuRows: 8,
		List:     rows,

		Hint:      menu.Muted().Italic(true),
		HintLines: 1,
		Typed:     menu.ToneText(style.Primary).Bold(true),
		Restore:   menu.Subtle(),

		Float: fs,
	}
}

// sameColor reports whether a and b are the same color, or both none.
func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
