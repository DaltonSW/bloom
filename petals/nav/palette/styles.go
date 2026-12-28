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
	// Dialog is a box near the top of the screen, centered, and no wider
	// than [Styles] Width. It has a title, the modes as tabs, and its keys
	// along the bottom.
	Dialog Shape = iota
	// Sheet runs across the top edge of the screen, over its full width,
	// with a line under it.
	Sheet
	// Inline runs across the bottom edge of the screen. The query is on its
	// last line and the commands are above it, like vim's ":".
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

// Styles is how a palette looks and where it goes. Make them from a scope
// with [DefaultStyles] or [StylesFor].
type Styles struct {
	// Shape is where the palette goes.
	Shape Shape
	// Width is the largest width of a [Dialog], and Top is how many rows
	// below the top of the screen it starts.
	Width, Top int
	// Rows is the most rows of commands the palette shows. More commands
	// than that scroll. A short screen shows fewer.
	Rows int

	// Box is the box around the palette. A [Sheet] has the modes or its keys
	// on the bottom edge, and an [Inline] palette has them on the top edge.
	// Rule is the style of the lines that separate the commands from the
	// parts around them, and RuleChar is the character of those lines.
	Box      lipgloss.Style
	Rule     lipgloss.Style
	RuleChar string

	// Title is the name of a [Dialog]'s first page, shown at the top. The
	// title of the top page is in TitleStyle. The titles of the pages under
	// it go before it in TitleUnder, each followed by TitleSep.
	Title                  string
	TitleStyle, TitleUnder lipgloss.Style
	TitleSep               string

	// Prompt goes before the query, in PromptStyle, such as "›". In a
	// [Dialog], a mode's prefix takes its place. In the other shapes, a
	// crumb for each open page follows it, in Crumb. The crumb is the
	// page's title, or a mode's prefix. CrumbSep goes after each crumb,
	// in PromptStyle.
	Prompt      string
	PromptStyle lipgloss.Style
	Crumb       lipgloss.Style
	CrumbSep    string

	// Input is the style of the query. Placeholder shows while the query is
	// empty on the first page, and PagePlaceholder on a page that has no
	// placeholder of its own.
	Input                        input.Styles
	Placeholder, PagePlaceholder string

	// List is how the commands look. It styles the cursor's row, the
	// headings of groups, the scrollbar, the matched letters (in Match), and
	// the check of the command in effect on a page of choices. A command's
	// title is drawn in the Text styles, and its detail in Muted.
	List list.Styles
	// Marks draws each command's key at the right edge of its row. It also
	// draws the mark of a [feedback.Status] before the title, for a command
	// that can't run or might not.
	Marks feedback.Styles
	// PageMark is shown at the right edge of a command that opens a page, in
	// PageMarkStyle, such as "›".
	PageMark      string
	PageMarkStyle lipgloss.Style
	// RecentTitle is the heading of the recent commands, and Actions is the
	// name of the group of the keymap's actions.
	RecentTitle, Actions string

	// Loading is the spinner and text at the end of the query's row that say
	// more commands are loading. Empty is the style of the text shown in
	// place of the commands when none match the query. Failed is the style
	// of the row after the commands that says why loading failed.
	Loading       feedback.SpinnerStyles
	Empty, Failed lipgloss.Style

	// ModePrefix is the style of each mode's prefix, and ModeName of
	// its name.
	//
	// A [Dialog] lists the modes as tabs, after a tab named ModeAll for its
	// first page, with the open tab in ModeOpen. The other shapes list them
	// on the edge of Box while the first page's query is empty, with ModeSep
	// between them, in ModeName.
	ModePrefix, ModeName, ModeOpen lipgloss.Style
	ModeSep, ModeAll               string

	// Bar is the style of the palette's keys. They are along the bottom of a
	// [Dialog], and on the edge of Box in the other shapes, unless the modes
	// are shown there.
	Bar help.BarStyles

	// Backdrop is the effects drawn over what's under the palette, such as
	// [fx.Dim]. Their strength follows the palette's transition.
	Backdrop []fx.Effect
	// Open is how the palette appears, and Close is how it goes. It
	// fades. If the transition moves cells, a [Sheet] or [Inline] palette
	// slides in from its edge of the screen instead. The zero value of
	// either is instant.
	Open, Close style.Transition
}

// DefaultStyles returns the styles for a [Dialog] over sc.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Dialog) }

// StylesFor returns the styles for a palette of the given shape over sc,
// drawn on the [style.Overlay] layer of its theme.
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
		// If the shade can't show, as with 16 colors or none, draw the crumb
		// as bold text in the primary tone.
		s.Crumb = sc.ToneText(style.Primary).Bold(true)
	}
	switch shape {
	case Dialog:
		// The dialog is set apart by its shade, with a line only if the
		// shade can't show.
		s.Box = sc.Box(style.Idle).Padding(0, 1)
		s.List.Rows.Lead, s.List.Rows.LeadTail = "›", " "
		s.ModeName = sc.Muted()
		s.Bar = help.BarStylesFor(sc, help.Plain)
		s.Bar.Sep = "   "
		s.Bar.Hints.Kbd.Key = sc.ToneText(style.Primary).Bold(true)
		s.Backdrop = []fx.Effect{fx.Dim{Amount: 0.4}}
	case Sheet:
		// A sheet runs from edge to edge, so it needs only a line under it.
		s.Box = s.Box.BorderTop(false).BorderLeft(false).BorderRight(false)
		s.Backdrop = []fx.Effect{fx.Dim{Amount: 0.3}}
	case Inline:
		s.Box = s.Box.BorderBottom(false).BorderLeft(false).BorderRight(false)
		s.Rows = 8
	}
	return s
}
