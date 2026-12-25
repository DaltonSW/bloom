// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"strconv"

	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/input"
	"charm.land/lipgloss/v2"
)

// Shape is where the palette goes on the screen.
type Shape uint8

const (
	// Dialog is a box near the top of the screen, in the middle, no wider
	// than [Styles] Width, with a title, the modes as tabs, and its keys
	// along the bottom.
	Dialog Shape = iota
	// Sheet runs across the top edge of the screen, as wide as it, with a
	// line under it.
	Sheet
	// Inline runs across the bottom edge of the screen, the query on its
	// last line and the commands above it, as vim's ":" does.
	Inline
)

var shapeNames = [...]string{"dialog", "sheet", "inline"}

// String returns the shape's name, such as "dialog".
func (s Shape) String() string {
	if int(s) < len(shapeNames) {
		return shapeNames[s]
	}
	return "shape(" + strconv.Itoa(int(s)) + ")"
}

// Styles is how a palette looks, and where it goes. Build them from a
// scope with [DefaultStyles] or [StylesFor].
type Styles struct {
	// Shape is where the palette goes.
	Shape Shape
	// Width is how wide a [Dialog] is at most, and Top how many rows down
	// from the top of the screen it is.
	Width, Top int
	// Rows is how many rows of commands the palette shows at most, past
	// which they scroll, and fewer where the screen is short.
	Rows int

	// Box is the box around the palette. A [Sheet] has the modes or its
	// keys on the bottom edge, and [Inline] on the top one. Lines of
	// RuleChar, in Rule, set the commands apart from what's around them.
	Box      lipgloss.Style
	Rule     lipgloss.Style
	RuleChar string

	// Title is what a [Dialog]'s first page is called, at its top, in
	// TitleStyle, as the title of a page over it is. The pages under that
	// one go before it, in TitleUnder, with TitleSep after each.
	Title                  string
	TitleStyle, TitleUnder lipgloss.Style
	TitleSep               string

	// Prompt goes before the query, in PromptStyle, such as "›". In a
	// [Dialog], a mode's prefix goes in its place. In the other shapes, the
	// title of each page open, or a mode's prefix, goes after it, in Crumb,
	// with CrumbSep after each, in PromptStyle.
	Prompt      string
	PromptStyle lipgloss.Style
	Crumb       lipgloss.Style
	CrumbSep    string

	// Input is the query, with Placeholder in it while it's empty on the
	// first page, and PagePlaceholder on a page without one of its own.
	Input                        input.Styles
	Placeholder, PagePlaceholder string

	// List is how the commands look: the cursor's row, the headings of
	// groups, the letters that matched the query, in Match, the check of
	// the command in effect on a page of choices, and the scrollbar. A
	// command's title is drawn in its Text styles, and its detail in
	// Muted.
	List list.Styles
	// Marks draws each command's key, at the right edge of its row, and
	// the mark of a [feedback.Status] that can't run, or may not, before
	// its title.
	Marks feedback.Styles
	// PageMark goes at the right edge of a command that opens a page, in
	// PageMarkStyle, such as "›".
	PageMark      string
	PageMarkStyle lipgloss.Style
	// RecentTitle heads the commands run lately, and Actions is the group
	// of the keymap's actions.
	RecentTitle, Actions string

	// Loading is what says more commands are on their way, at the end of
	// the query's row, its spinner and its text, Empty what shows in place
	// of the commands when none match the query, and Failed why they
	// didn't load, on a row after them.
	Loading       feedback.SpinnerStyles
	Empty, Failed lipgloss.Style

	// ModePrefix is each mode's prefix, and ModeName its name. A [Dialog]
	// lists them as tabs, after one for its first page, ModeAll, the one
	// open in ModeOpen. The other shapes list them on Box's edge while the
	// first page's query is empty, ModeSep between them, in ModeName.
	ModePrefix, ModeName, ModeOpen lipgloss.Style
	ModeSep, ModeAll               string

	// Bar is the palette's keys: along the bottom of a [Dialog], and on
	// Box's edge in the other shapes, while the modes aren't.
	Bar help.BarStyles

	// Backdrop is drawn over what's under the palette, with its transition
	// as its strength, such as [fx.Dim].
	Backdrop []fx.Effect
	// Open is how the palette comes in, and Close how it goes: fading, or
	// where the transition moves cells, sliding in from its edge of the
	// screen, for a [Sheet] or [Inline]. The zero value of either is at
	// once.
	Open, Close style.Transition
}

// DefaultStyles returns the styles for a [Dialog] over sc.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Dialog) }

// StylesFor returns the styles for a palette of shape over sc, drawn on
// its theme's [style.Overlay] layer.
func StylesFor(sc style.Scope, shape Shape) Styles {
	t := sc.Theme()
	sc = t.On(style.Overlay)
	edge := lipgloss.NewStyle()
	if bg := sc.Fill().GetBackground(); style.HasColor(bg) {
		edge = edge.Background(bg)
	}

	rows := list.DefaultStyles(sc)
	rows.Rows.Chosen = "●"
	in := input.StylesFor(sc, input.Inline)
	for _, st := range []*lipgloss.Style{&in.Field, &in.Focused, &in.Invalid, &in.InvalidFocused, &in.Disabled} {
		*st = style.Onto(*st, edge)
	}
	in.Placeholder = sc.Subtle()

	loading := feedback.DefaultSpinnerStyles(sc)
	loading.Label = sc.Subtle().Italic(true)

	bar := help.DefaultBarStyles(sc)
	bar.Bar = bar.Bar.Padding(0, 1)

	s := Styles{
		Shape:           shape,
		Width:           72,
		Top:             2,
		Rows:            10,
		Box:             sc.Frame(style.Neutral, style.Idle),
		Rule:            sc.Line(),
		RuleChar:        "─",
		Prompt:          "›",
		PromptStyle:     sc.ToneText(style.Primary).Bold(true),
		Crumb:           sc.Tone(style.Primary, style.Soft, style.Idle).Padding(0, 1),
		CrumbSep:        " ",
		Input:           in,
		Placeholder:     "Search commands",
		PagePlaceholder: "Type to filter",
		List:            rows,
		Marks:           feedback.DefaultStyles(sc),
		PageMark:        "›",
		PageMarkStyle:   sc.Subtle(),
		RecentTitle:     "Recent",
		Actions:         "Actions",
		Loading:         loading,
		Empty:           sc.Subtle().Italic(true),
		Failed:          sc.ToneText(style.Danger),
		ModePrefix:      sc.ToneText(style.Primary).Bold(true),
		ModeName:        sc.Subtle(),
		ModeOpen:        sc.Tone(style.Primary, style.Solid, style.Idle).Bold(true),
		ModeSep:         "  ",
		ModeAll:         "All",
		Title:           "Commands",
		TitleStyle:      sc.Tone(style.Primary, style.Solid, style.Idle).Bold(true).Padding(0, 1),
		TitleUnder:      sc.Muted(),
		TitleSep:        " › ",
		Bar:             bar,
		Open:            t.Motion(style.MotionDialog),
		Close:           t.Motion(style.MotionClose),
	}
	if !sc.SoftShaded(style.Primary, style.Idle) {
		// Where the shade can't show, as with 16 colors or none, the crumb
		// is bold text in the primary tone.
		s.Crumb = sc.ToneText(style.Primary).Bold(true)
	}
	switch shape {
	case Dialog:
		// Set apart by its shade, with a line only where that can't show.
		s.Box = sc.Box(style.Idle).Padding(0, 1)
		s.List.Rows.Lead, s.List.Rows.LeadTail = "›", " "
		s.ModeName = sc.Muted()
		s.Bar = help.BarStylesFor(sc, help.Plain)
		s.Bar.Sep = "   "
		s.Bar.Hints.Kbd.Key = sc.ToneText(style.Primary).Bold(true)
		s.Backdrop = []fx.Effect{fx.Dim{Amount: 0.4}}
	case Sheet:
		// Only a line under it, as it runs from edge to edge.
		s.Box = s.Box.BorderTop(false).BorderLeft(false).BorderRight(false)
		s.Backdrop = []fx.Effect{fx.Dim{Amount: 0.3}}
	case Inline:
		s.Box = s.Box.BorderBottom(false).BorderLeft(false).BorderRight(false)
		s.Rows = 8
	}
	return s
}
