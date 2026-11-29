// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/lrstanley/bubbletint/chromatint/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	text   lipgloss.Style
	muted  lipgloss.Style
	faint  lipgloss.Style
	bright lipgloss.Style
	accent lipgloss.Style

	item         lipgloss.Style
	itemPath     lipgloss.Style
	itemSel      lipgloss.Style
	itemSelHover lipgloss.Style
	itemPreview  lipgloss.Style
	itemHover    lipgloss.Style
	bar          lipgloss.Style
	name         lipgloss.Style
	nameSel      lipgloss.Style
	nameExternal lipgloss.Style
	meta         lipgloss.Style
	iconFunc     lipgloss.Style
	iconMethod   lipgloss.Style
	iconIface    lipgloss.Style
	iconExternal lipgloss.Style
	wire         lipgloss.Style
	wireHot      lipgloss.Style

	screen       lipgloss.Style
	panel        lipgloss.Style
	dialog       lipgloss.Style
	row          lipgloss.Style
	rowSel       lipgloss.Style
	rowSelBlur   lipgloss.Style
	code         map[chroma.TokenType]lipgloss.Style
	mark         lipgloss.Style
	lineNo       lipgloss.Style
	lineNoMarked lipgloss.Style

	// The lists of the code view, and the results of search, which are rows
	// without padding, and how each row looks under the pointer.
	callsPanel      lipgloss.Style
	rowHover        lipgloss.Style
	rowSelHover     lipgloss.Style
	rowSelBlurHover lipgloss.Style
	result          lipgloss.Style
	resultSel       lipgloss.Style
	resultHover     lipgloss.Style
	resultSelHover  lipgloss.Style

	// codeStyle is the chroma style made from the tint by chromatint,
	// without backgrounds, so the code takes its pane's.
	codeStyle *chroma.Style

	// painted caches highlighted lines of code: they are drawn every frame
	// while anything animates.
	painted map[paintKey]string
}

// paintKey is a line of a function's code, with the callee whose call sites
// are marked on it.
type paintKey struct {
	f      *fn
	marked *fn
	line   int
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, such as muted text or the selected row,
// so the example reads on any theme, dark or light. The code alone is
// colored by the palette of tint c, the tint t was made from, through
// chromatint, as a theme has no roles for syntax.
func newStyles(t *style.Theme, c *tint.Tint) styles {
	// The tree, the sidebar and the code view's lists sit on panels, and
	// search's results on its dialog, so each row's highlight steps off the
	// layer it's on.
	panel, dialog := t.On(style.Surface), t.On(style.Raised)
	onSel := t.On(style.SelectedRow).Text() // text on the selected row
	// A list without focus marks its selection quietly, which is also how
	// the tree marks the path to the selected function. Each takes a shade
	// of its own under the pointer.
	const (
		sel     = style.Selected | style.Focus
		selBlur = style.Selected
	)

	// A function in the tree past the selected one is drawn on a fill half
	// way from the screen's background to a panel's. The theme has no layer
	// between the two, so it's a blend of theirs.
	pal := t.Palette()
	preview := lipgloss.Blend1D(3, pal.Background.Fill.Color, pal.Surface.Fill.Color)[1]

	codeStyle, err := chroma.NewStyle("golens", chromatint.StyleEntry(c, false))
	if err != nil {
		panic(err)
	}

	item := panel.Fill().PaddingRight(1)
	pad := func(st lipgloss.Style) lipgloss.Style { return st.Padding(0, 1) }
	return styles{
		theme: t,

		text:   t.Text(),
		muted:  t.Muted(),
		faint:  t.Subtle(),
		bright: t.Heading(),
		accent: t.ToneText(style.Primary),

		item:         item,
		itemPath:     style.Onto(panel.Text(), panel.Row(selBlur)).PaddingRight(1),
		itemSel:      style.Onto(onSel, panel.Row(sel)).PaddingRight(1),
		itemSelHover: style.Onto(onSel, panel.Row(sel|style.Hover)).PaddingRight(1),
		itemPreview:  item.Background(preview),
		itemHover:    style.Onto(panel.Text(), panel.Row(style.Hover)).PaddingRight(1),
		bar:          panel.ToneText(style.Primary),
		name:         panel.Text(),
		nameSel:      onSel.Bold(true),
		nameExternal: panel.Muted().Italic(true),
		meta:         panel.Muted(),
		// The kinds of function are told apart by hue, with no meaning
		// beyond that: the theme's status tones stand in for the yellow, blue
		// and cyan of the tint.
		iconFunc:     panel.ToneText(style.Warning),
		iconMethod:   panel.ToneText(style.Info),
		iconIface:    panel.ToneText(style.Secondary),
		iconExternal: panel.Muted(),
		wire:         t.Line(),
		wireHot:      t.ToneText(style.Primary),

		screen:     t.Fill(),
		panel:      pad(panel.Fill()),
		dialog:     pad(dialog.Frame(style.Neutral, style.Idle)),
		row:        pad(panel.Text()),
		rowSel:     pad(style.Onto(onSel, panel.Row(sel))),
		rowSelBlur: pad(style.Onto(panel.Text(), panel.Row(selBlur))),

		code:         make(map[chroma.TokenType]lipgloss.Style),
		mark:         panel.Tone(style.Primary, style.Soft, style.Idle).Bold(true),
		lineNo:       panel.Subtle(),
		lineNoMarked: panel.ToneText(style.Primary),

		callsPanel:      panel.Fill(),
		rowHover:        pad(style.Onto(panel.Text(), panel.Row(style.Hover))),
		rowSelHover:     pad(style.Onto(onSel, panel.Row(sel|style.Hover))),
		rowSelBlurHover: pad(style.Onto(panel.Text(), panel.Row(selBlur|style.Hover))),
		result:          dialog.Text(),
		resultSel:       style.Onto(dialog.Text(), dialog.Row(sel)),
		resultHover:     style.Onto(dialog.Text(), dialog.Row(style.Hover)),
		resultSelHover:  style.Onto(dialog.Text(), dialog.Row(sel|style.Hover)),

		codeStyle: codeStyle,
		painted:   make(map[paintKey]string),
	}
}

// icon returns f's icon and its style.
func (st *styles) icon(f *fn) (string, lipgloss.Style) {
	switch f.kind {
	case kindMethod:
		return "ƒ", st.iconMethod
	case kindInterface:
		return "◇", st.iconIface
	case kindExternal:
		return "ƒ", st.iconExternal
	case kindFunc:
	}
	return "ƒ", st.iconFunc
}

// line returns line i of f's code, highlighted, with the call sites of
// marked on it marked.
func (st *styles) line(f *fn, i int, marked *fn) string {
	sites := f.sites[marked]
	var on []site
	for _, s := range sites {
		if s.line == i {
			on = append(on, s)
		}
	}
	if len(on) == 0 {
		marked = nil
	}
	key := paintKey{f: f, marked: marked, line: i}
	if s, ok := st.painted[key]; ok {
		return s
	}
	var mark func(int) bool
	if len(on) > 0 {
		mark = func(col int) bool {
			for _, s := range on {
				if s.col == col {
					return true
				}
			}
			return false
		}
	}
	s := st.paint(f.src[i], f.toks[i], mark)
	st.painted[key] = s
	return s
}

// signature returns f's signature, highlighted.
func (st *styles) signature(f *fn) string {
	key := paintKey{f: f, line: -1}
	if s, ok := st.painted[key]; ok {
		return s
	}
	lines := strings.Split(f.sig, "\n")
	toks := highlight(lines)
	for i := range lines {
		lines[i] = st.paint(lines[i], toks[i], nil)
	}
	s := strings.Join(lines, "\n")
	st.painted[key] = s
	return s
}
