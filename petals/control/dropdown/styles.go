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

// Look is how a select's or a combo's field is framed: the looks of a text
// input, so either sits in a form beside one and matches it.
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

// MenuStyles is how the menu of options floating from a [Select] or a
// [Combo] looks.
type MenuStyles struct {
	// Menu is the box the options float in, and MenuRows how many rows of
	// options it shows at most, past which they scroll. The scrollbar goes
	// on a box's right border, or without one, in a column beside the
	// options while they scroll.
	Menu     lipgloss.Style
	MenuRows int

	// List is how the options look: the cursor's row, the value picked's
	// check, the headings and separators of groups, the letters that
	// matched what's typed, in Match, and the scrollbar. An option's label
	// is drawn in its Text styles, and its detail in Muted. A scrollbar on
	// the menu's border whose thumb has no color of its own takes the
	// border's.
	List list.Styles

	// Hint is the hint of the option under the cursor, on a line under the
	// options, which wraps to HintLines lines at most.
	Hint      lipgloss.Style
	HintLines int

	// Float is how the menu floats: its motion as it opens and closes. Its
	// box is Menu, so Float's Box is left unset.
	Float overlay.Styles
}

// menuStylesFor returns the menu's styles, for a field drawn on sc: on the
// [style.Overlay] layer, set apart by its shade alone, or where the shade
// can't show, as with 16 colors or none, in a line.
func menuStylesFor(sc style.Scope) MenuStyles {
	t := sc.Theme()
	menu := t.On(style.Overlay)

	rows := list.DefaultStyles(menu)
	rows.Rows.Chosen = "✓"
	// The menu is set apart by its shade where that shows against both
	// the background and what the field is drawn on, such as a dialog, or
	// a popover on the overlay layer itself.
	box := menu.Fill()
	if !menu.Shaded() || sameColor(box.GetBackground(), sc.Fill().GetBackground()) {
		box = menu.Frame(style.Neutral, style.Idle)
		// The menu's line takes the scrollbar, whose thumb with no color
		// of its own takes the line's.
		rows.Rows.Scrollbar.ThumbStyle = rows.Rows.Scrollbar.ThumbStyle.UnsetForeground()
	}

	fs := overlay.DefaultStyles(t)
	fs.Box, fs.Framed = lipgloss.NewStyle(), lipgloss.NewStyle()

	return MenuStyles{
		Menu:      box,
		MenuRows:  8,
		List:      rows,
		Hint:      menu.Muted().Italic(true),
		HintLines: 1,
		Float:     fs,
	}
}

// SelectStyles is how a [Select] looks: its field, and the menu its
// options float in. Build them from a theme with [DefaultSelectStyles] or
// [SelectStylesFor].
type SelectStyles struct {
	// FieldStyles is the field, as a text input's is (see
	// [input.FieldStyles]), so the select matches one beside it: the box
	// around the value, the arrow and what sits beside them, Focused while
	// the select has focus or is open, with the label before it, or on its
	// top border where it has one; the placeholder shown while nothing is
	// picked; the button that clears a [Select.Clearable] select; and the
	// error, under the field, with its mark at the field's end.
	input.FieldStyles

	// MenuStyles is the menu. A box with a top border also has what's
	// typed to find an option on it, and one with a bottom border says how
	// to put the value back while another is previewed; without a bottom
	// border, that goes on a line under the options, after the hint.
	MenuStyles

	// Value is the label of the value picked, or of the option previewed
	// while the menu is open, and Struck the value while the status keeps
	// the select from opening. Each is drawn onto the field's fill (see
	// [style.Onto]).
	Value, Struck lipgloss.Style

	// Arrow is drawn at the end of the field while the menu is closed, and
	// ArrowOpen while it's open, in ArrowStyle.
	Arrow, ArrowOpen string
	ArrowStyle       lipgloss.Style

	// Marks is how a [Select.Status] marks the select: its mark at the end
	// of the field, in place of the arrow, and why it can't be changed in
	// its tooltip.
	Marks feedback.Styles

	// Typed is what's typed to find an option, on the menu's top border,
	// and Restore what says how to put the value back, on its bottom border
	// or its hint's line.
	Typed, Restore lipgloss.Style
}

// DefaultSelectStyles returns the styles for drawing on sc, in the [Inset]
// look.
func DefaultSelectStyles(sc style.Scope) SelectStyles { return SelectStylesFor(sc, Inset) }

// SelectStylesFor returns the styles for drawing on sc, the field in look,
// and the menu on the [style.Overlay] layer: set apart by its shade alone,
// or where the shade can't show, as with 16 colors or none, in a line.
func SelectStylesFor(sc style.Scope, look Look) SelectStyles {
	menu := sc.Theme().On(style.Overlay)
	return SelectStyles{
		FieldStyles: input.StylesFor(sc, look).FieldStyles,
		MenuStyles:  menuStylesFor(sc),

		Value:  lipgloss.NewStyle(),
		Struck: sc.Subtle().Strikethrough(true),

		Arrow:      "▾",
		ArrowOpen:  "▴",
		ArrowStyle: sc.Muted(),

		Marks: feedback.DefaultStyles(sc),

		Typed:   menu.ToneText(style.Primary).Bold(true),
		Restore: menu.Subtle(),
	}
}

// ComboStyles is how a [Combo] looks: its field, a text input's, and the
// menu of what matches what's typed. Build them from a theme with
// [DefaultComboStyles] or [ComboStylesFor].
type ComboStyles struct {
	// MenuStyles is the menu. The headings of groups head the recent
	// options too.
	MenuStyles

	// Input is the field, as a text input's is: the ghost text of the
	// option under the cursor in its Ghost, and the key that takes it,
	// beside the text, while its AcceptHint is set.
	Input input.Styles

	// Create is the option that creates what's typed, CreateMark before
	// it, and CreateText the text typed, in quotes.
	Create, CreateText lipgloss.Style
	CreateMark         string

	// Loading is the row that says more options are on their way, its
	// spinner and its text, Empty what shows in place of the options when
	// none match what's typed, and Failed why they didn't load, in their
	// place.
	Loading       feedback.SpinnerStyles
	Empty, Failed lipgloss.Style
}

// DefaultComboStyles returns the styles for drawing on sc, in the [Inset]
// look.
func DefaultComboStyles(sc style.Scope) ComboStyles { return ComboStylesFor(sc, Inset) }

// ComboStylesFor returns the styles for drawing on sc, the field in look,
// and the menu on the [style.Overlay] layer, as [SelectStylesFor] does.
func ComboStylesFor(sc style.Scope, look Look) ComboStyles {
	menu := sc.Theme().On(style.Overlay)
	loading := feedback.DefaultSpinnerStyles(menu)
	loading.Label = menu.Subtle().Italic(true)
	return ComboStyles{
		Input:      input.StylesFor(sc, look),
		MenuStyles: menuStylesFor(sc),
		Create:     menu.Text(),
		CreateText: menu.Text().Bold(true),
		CreateMark: "+",
		Loading:    loading,
		Empty:      menu.Subtle().Italic(true),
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
