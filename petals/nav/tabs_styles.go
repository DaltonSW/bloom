// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"image/color"
	"strconv"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// TabsLook is how [Tabs] mark the active tab, and lay them out.
type TabsLook uint8

const (
	// Underline is the tabs over a rule, the active one's stretch of it
	// thick and in the tone, gliding to the next tab that becomes active.
	// Two rows tall, across the room it's given.
	Underline TabsLook = iota
	// Pill is the active tab on a fill of the tone, and the one under the
	// pointer on the hover shade. One row, at its own width.
	Pill
	// CompactPill is a pill with the tabs a cell apart, and only the
	// active one padded, a cell either side: the tabs after it move over
	// to make room for its pill, and the row is as wide whichever tab is
	// active. One row, at its own width.
	CompactPill
	// Folder is the active tab in a box open at the bottom, joined to the
	// rule the tabs sit on, as a folder's tab. Three rows tall, across the
	// room it's given.
	Folder
	// Powerline is the tabs on a bar, the active one on a fill of the
	// tone, with an arrow after it. One row, across the room it's given.
	Powerline
	// OnBorder is the active tab between brackets, in the tone, to sit on
	// a box's border: put the tabs there with [bloom.BoxNode.Edge]. One
	// row, at its own width.
	OnBorder
	// Vertical is the tabs down a column, for a narrow sidebar, the active
	// one on the tone's soft fill with a bar before it, which glides to the
	// next tab that becomes active, and each tab's badge and mark at the
	// end of its row. One row a tab, across the room it's given.
	Vertical
)

// String returns the look's name, such as "underline".
func (l TabsLook) String() string {
	switch l {
	case Underline:
		return "underline"
	case Pill:
		return "pill"
	case CompactPill:
		return "compact-pill"
	case Folder:
		return "folder"
	case Powerline:
		return "powerline"
	case OnBorder:
		return "on-border"
	case Vertical:
		return "vertical"
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// TabsLooks returns every look, from [Underline] to [Vertical].
func TabsLooks() []TabsLook {
	return []TabsLook{Underline, Pill, CompactPill, Folder, Powerline, OnBorder, Vertical}
}

// TabLook is how a tab looks in one state.
type TabLook struct {
	// Label is the tab's label, and Box what it's drawn in: its fill and
	// padding. Its padding counts toward the tab, so a click on it
	// switches to it, and an underline is as wide.
	Label, Box lipgloss.Style
	// Ends draws [TabsStyles.Before] and After either side of the tab,
	// such as a bracket, a folder's side or a powerline arrow. Tabs it isn't
	// drawn on keep the room for them, so switching tabs moves none.
	Ends lipgloss.Style
	// PlainBadge draws the tab's badge in Label rather than in its tone,
	// such as on a fill, where the tone wouldn't read.
	PlainBadge bool
}

// TabsStyles is how [Tabs] look: underlined, as pills, folders, a
// powerline, on a box's border, or down a sidebar, in a tone, from
// [TabsStylesFor].
type TabsStyles struct {
	// Look is how the active tab is marked, and how the tabs are laid out.
	Look TabsLook

	// Idle is a tab at rest, Hover one under the pointer, and Disabled one
	// that can't be switched to. Active is the active tab, and
	// ActiveFocused that one while the tabs have the keyboard's focus.
	Idle, Hover, Active, ActiveFocused, Disabled TabLook

	// Badges are the styles of a tab's badge, by its [Tab.Tone], in the
	// order [style.Tones] lists them.
	Badges []lipgloss.Style

	// Close is the mark after the label of a closable tab, which a click
	// on closes it, such as "×", in CloseStyle, or CloseHover under the
	// pointer. Modified is the mark of a tab with changes, such as "●", in
	// ModifiedStyle: it takes the place of the close mark, which shows
	// over it under the pointer, as editors do.
	Close, Modified                       string
	CloseStyle, CloseHover, ModifiedStyle lipgloss.Style

	// Before and After go either side of the active tab, in its look's
	// Ends, such as "[" and "]" for [OnBorder], the sides of a [Folder]'s
	// box, or a powerline arrow after it. Empty is none.
	Before, After string

	// Separator is drawn in the middle of the gap between two tabs, such as
	// "│", in SeparatorStyle. Empty is none.
	Separator      string
	SeparatorStyle lipgloss.Style

	// Rule is the line the tabs sit on, of RuleChar, for [Underline] and
	// [Folder]. Indicator marks the active tab, of IndicatorChar: its
	// stretch of the rule for [Underline], or a bar before it for
	// [Vertical].
	Rule, Indicator         lipgloss.Style
	RuleChar, IndicatorChar string

	// Frame is the line of the active tab's box, for [Folder], of Border.
	Frame  lipgloss.Style
	Border lipgloss.Border

	// Bar is the fill the tabs are on, across the room they're given, as
	// for [Powerline]. A plain style for none.
	Bar lipgloss.Style

	// Prev and Next are the markers either side of tabs that don't fit,
	// which a click on switches to the nearest of them, such as "‹" and
	// "›", in More, or MoreHover under the pointer. [Vertical] tabs show
	// how many are hidden after them, such as "↑ 2".
	Prev, Next      string
	More, MoreHover lipgloss.Style

	// Gap is how many cells there are between two tabs, laid out across.
	// The room for the active tab's padding past that of a tab at rest, as
	// a [CompactPill]'s, is kept at the end of the row, so the row is as
	// wide whichever tab is active.
	Gap int

	// Glide is how the indicator moves to the tab that becomes active, for
	// [Underline] and [Vertical]: [style.Theme.Motion] of
	// [style.MotionChange], which may move. Zero, as when motion is turned
	// off or reduced, is at once.
	Glide style.Transition
}

// DefaultTabsStyles returns [Underline] tabs in the [style.Primary] tone,
// on sc.
func DefaultTabsStyles(sc style.Scope) TabsStyles {
	return TabsStylesFor(sc, Underline, style.Primary)
}

// TabsStylesFor returns tabs that look as look says, on sc, in tone t:
//
//   - [Underline] marks the active tab's stretch of the rule, thick, in the
//     tone, and its label in the tone, in bold.
//   - [Pill] and [CompactPill] put the active tab on the tone's solid fill,
//     in bold, or in reverse video where the fill has no color.
//   - [Folder] draws the active tab's box in the strong line, its label in
//     the tone, in bold.
//   - [Powerline] puts the tabs on the bar's fill, the active one on the
//     tone's solid fill with the powerline arrow, "\ue0b0", after it:
//     as tall as the cell, from its fill to a point. Terminals such as
//     kitty, WezTerm, foot and Ghostty draw it themselves; others need a
//     font with powerline glyphs, or another After, such as "▶".
//   - [OnBorder] puts the active tab between "[" and "]", in the tone, in
//     bold.
//   - [Vertical] puts the active tab on the tone's soft fill, in bold, with
//     "▌" in the tone before it, or on its solid fill where the soft fill
//     doesn't show apart from sc, as with 16 colors.
//
// Other tabs are muted, brighter under the pointer, and subtle while
// disabled. Badges are in their tab's tone, a neutral one muted. The
// keyboard's focus underlines the active tab's label, as
// [style.Scope.Tone] shows it, so neither it nor the active tab is shown by
// color alone.
func TabsStylesFor(sc style.Scope, look TabsLook, t style.Tone) TabsStyles {
	text, muted, subtle := sc.Text(), sc.Muted(), sc.Subtle()
	tone := sc.ToneText(t)
	plain := lipgloss.NewStyle()
	s := TabsStyles{
		Look:           look,
		Close:          "×",
		Modified:       "●",
		CloseStyle:     subtle,
		CloseHover:     sc.ToneText(style.Danger),
		ModifiedStyle:  sc.ToneText(style.Warning),
		SeparatorStyle: sc.Line(),
		Rule:           sc.Line(),
		RuleChar:       "─",
		Indicator:      tone,
		IndicatorChar:  "━",
		Frame:          sc.LineStrong(),
		Border:         sc.Theme().Border(),
		Bar:            plain,
		Prev:           "‹",
		Next:           "›",
		More:           muted,
		MoreHover:      text,
		Gap:            1,
	}
	for _, bt := range style.Tones() {
		s.Badges = append(s.Badges, sc.ToneText(bt))
	}
	if tr := sc.Theme().Motion(style.MotionChange); tr.Move {
		s.Glide = tr
	}

	s.Idle = TabLook{Label: muted, Box: plain, Ends: plain}
	s.Hover = TabLook{Label: text, Box: plain, Ends: plain}
	s.Disabled = TabLook{Label: subtle, Box: plain, Ends: plain}
	s.Active = TabLook{Label: tone.Bold(true), Box: plain, Ends: tone.Bold(true)}

	padded := func(l TabLook) TabLook {
		l.Box = l.Box.Padding(0, 1)
		return l
	}
	switch look {
	case Underline:
		s.Gap = 0
		s.Idle, s.Hover, s.Disabled, s.Active = padded(s.Idle), padded(s.Hover), padded(s.Disabled), padded(s.Active)
	case Pill:
		s.Idle, s.Disabled = padded(s.Idle), padded(s.Disabled)
		s.Hover = padded(onFill(sc.Tone(style.Neutral, style.Ghost, style.Hover), s.Hover, text))
		s.Active = padded(onFill(sc.Tone(t, style.Solid, style.Idle), TabLook{}, plain.Bold(true)))
	case CompactPill:
		s.Active = padded(onFill(sc.Tone(t, style.Solid, style.Idle), TabLook{}, plain.Bold(true)))
	case Folder:
		// The active tab's sides are its box's, and the others keep their
		// room.
		s.Gap = 0
		s.Idle, s.Hover, s.Disabled, s.Active = padded(s.Idle), padded(s.Hover), padded(s.Disabled), padded(s.Active)
		s.Before, s.After, s.Active.Ends = s.Border.Left, s.Border.Right, s.Frame
	case Powerline:
		s.Gap = 0
		bar := sc.Theme().On(style.Surface)
		s.Bar = bar.Fill()
		s.Idle, s.Hover, s.Disabled = padded(s.Idle), padded(s.Hover), padded(s.Disabled)
		fill := sc.Tone(t, style.Solid, style.Idle)
		s.Active = padded(onFill(fill, TabLook{}, plain.Bold(true)))
		s.After = "\ue0b0"
		// The arrow is the fill's color on the bar's, where the fill has
		// one, and in the tone where it's reverse video.
		s.Active.Ends = tone
		if bg := fill.GetBackground(); isColor(bg) {
			s.Active.Ends = plain.Foreground(bg).Background(s.Bar.GetBackground())
		}
	case OnBorder:
		// The brackets' room either side of every tab keeps them apart.
		s.Gap = 0
		s.Before, s.After = "[", "]"
	case Vertical:
		s.Gap = 0
		s.IndicatorChar = "▌"
		s.Idle, s.Hover, s.Disabled = padded(s.Idle), padded(s.Hover), padded(s.Disabled)
		// The soft fill, as selected, or the solid one, at rest, where the
		// soft one doesn't show: below 256 colors, a selected solid fill
		// is underlined, as the keyboard's focus is.
		v, state := style.Soft, style.Selected
		if !sc.SoftShaded(t, state) {
			v, state = style.Solid, style.Idle
		}
		s.Active = padded(onFill(sc.Tone(t, v, state), TabLook{}, plain.Bold(true)))
		if v == style.Soft {
			// Tones read on a soft fill, as they don't on a solid one:
			// the label is in its own, and a badge in its tab's.
			s.Active.Label = s.Active.Label.Foreground(tone.GetForeground())
			s.Active.PlainBadge = false
		}
		s.Prev, s.Next = "↑", "↓"
	}
	s.ActiveFocused = s.Active
	s.ActiveFocused.Label = focusOn(s.Active.Label)
	return s
}

// onFill is l drawn on fill, a tone's fill as [style.Scope.Tone] gives it:
// its box takes the fill's colors, or reverse video where it has none, so
// it shows at any depth, and its label is label, on it. Its badge is drawn
// in the label, as its tone wouldn't read on the fill.
func onFill(fill lipgloss.Style, l TabLook, label lipgloss.Style) TabLook {
	box := lipgloss.NewStyle().Background(fill.GetBackground()).Foreground(fill.GetForeground()).
		Reverse(fill.GetReverse()).Underline(fill.GetUnderline())
	if !isColor(fill.GetBackground()) && !fill.GetUnderline() {
		box = box.Reverse(true)
	}
	l.Box = box
	l.Label = label
	l.Ends = lipgloss.NewStyle()
	l.PlainBadge = true
	return l
}

// look returns the look of a tab in state ts.
func (s *TabsStyles) look(ts tabState) TabLook {
	// The active tab looks active, as a program can make one that's
	// disabled active, and then it's what shows.
	switch {
	case ts.active && ts.focused:
		return s.ActiveFocused
	case ts.active:
		return s.Active
	case ts.disabled:
		return s.Disabled
	case ts.hovered:
		return s.Hover
	}
	return s.Idle
}

// badge returns the style of a badge in tone t.
func (s *TabsStyles) badge(t style.Tone) lipgloss.Style {
	if int(t) < len(s.Badges) {
		return s.Badges[t]
	}
	return lipgloss.NewStyle()
}

// isColor reports whether c is a color, rather than none.
func isColor(c color.Color) bool {
	if c == nil {
		return false
	}
	_, none := c.(lipgloss.NoColor)
	return !none
}

// focusOn is st with the keyboard's focus, as [style.Scope.Tone] shows it:
// underlined, or italic where it's underlined or reversed already.
func focusOn(st lipgloss.Style) lipgloss.Style {
	if !st.GetUnderline() && !st.GetReverse() {
		return st.Underline(true)
	}
	return st.Italic(true)
}
