// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"strconv"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// TabsLook is how [Tabs] mark the active tab and how they are laid out.
type TabsLook uint8

const (
	// Underline puts the tabs over a rule. The part of the rule under the
	// active tab is thick and in the tone, and glides to the next tab that
	// becomes active. It is two rows tall, and fills the width it's given.
	Underline TabsLook = iota
	// Pill puts the active tab on a fill of the tone, and the tab under the
	// pointer on the hover shade. It is one row, at its own width.
	Pill
	// CompactPill is a pill with the tabs a cell apart. Only the active tab
	// is padded, by a cell on either side. The tabs after it move over to
	// make room, and the row is equally wide whichever tab is active. It is
	// one row, at its own width.
	CompactPill
	// Folder draws the active tab as a folder's tab: a box open at the
	// bottom, joined to the rule the tabs sit on. It is three rows tall, and
	// fills the width it's given.
	Folder
	// Powerline puts the tabs on a bar, with the active tab on a fill of
	// the tone and an arrow after it. It is one row, and fills the width
	// it's given.
	Powerline
	// OnBorder puts the active tab between brackets, in the tone. It is for
	// tabs on a box's border, placed there with [bloom.BoxNode.Edge]. It is
	// one row, at its own width.
	OnBorder
	// Vertical puts the tabs in a column, for a narrow sidebar. The active
	// tab is on the tone's soft fill with a bar before it, which glides to
	// the next tab that becomes active. Each tab's badge and mark are at the
	// end of its row. It takes one row for each tab, and fills the width
	// it's given.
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
	// Label is the style of the tab's label. Box is what the tab is drawn
	// in: its fill and padding. The padding is part of the tab, so a click
	// on it switches to the tab, and an underline spans it.
	Label, Box lipgloss.Style
	// Ends draws [TabsStyles.Before] and [TabsStyles.After] on either side
	// of the active tab, such as a bracket, a folder's side or a powerline
	// arrow. Other tabs keep the same room empty, so switching tabs moves
	// none of them.
	Ends lipgloss.Style
	// PlainBadge draws the tab's badge in Label rather than in its tone. It
	// is for tabs on a fill, where the tone would be hard to read.
	PlainBadge bool
}

// TabsStyles is how [Tabs] look. Make them with [TabsStylesFor], from a
// [TabsLook] and a tone.
type TabsStyles struct {
	// Look is how the active tab is marked, and how the tabs are laid out.
	Look TabsLook

	// Idle is a tab at rest, Hover is a tab under the pointer, and
	// Disabled is a tab that can't be switched to. Active is the active
	// tab, and ActiveFocused is the active tab while the tabs have the
	// keyboard's focus.
	Idle, Hover, Active, ActiveFocused, Disabled TabLook

	// Badges are the styles of a tab's badge, indexed by its [Tab.Tone], in
	// the order of [style.Tones].
	Badges []lipgloss.Style

	// Close is the mark after the label of a closable tab, such as "×". It
	// is drawn in CloseStyle, or in CloseHover while the pointer is over the
	// mark. A click on it asks to close the tab.
	//
	// Modified is the mark of a tab with changes, such as "●", in
	// ModifiedStyle. It takes the place of the close mark, which shows again
	// while the pointer is over the tab, as in editors.
	Close, Modified                       string
	CloseStyle, CloseHover, ModifiedStyle lipgloss.Style

	// Before and After are drawn on either side of the active tab, in the
	// Ends style of its look. For example, they are "[" and "]" for
	// [OnBorder], and the sides of the box for [Folder]. After is an arrow
	// for [Powerline]. Empty draws nothing.
	Before, After string

	// Separator is drawn in the middle of the gap between two tabs, such as
	// "│", in SeparatorStyle. Empty draws nothing.
	Separator      string
	SeparatorStyle lipgloss.Style

	// Rule is the style of the line the tabs sit on, for [Underline] and
	// [Folder], and RuleChar is its character. Indicator is the style of
	// what marks the active tab, and IndicatorChar is its character. For
	// [Underline] the indicator is the part of the rule under the active
	// tab, and for [Vertical] it is a bar before the tab.
	Rule, Indicator         lipgloss.Style
	RuleChar, IndicatorChar string

	// Frame is the style of the box around a [Folder]'s active tab, and
	// Border holds the characters it's drawn with.
	Frame  lipgloss.Style
	Border lipgloss.Border

	// Bar is the fill behind the tabs, across the width they're given, for
	// [Powerline]. A plain style draws no fill.
	Bar lipgloss.Style

	// Prev and Next are the markers on either side of the tabs, such as "‹"
	// and "›", shown when more tabs are hidden on that side. A click on a
	// marker switches to the nearest hidden tab. Markers are drawn in More,
	// or in MoreHover under the pointer. [Vertical] tabs show the number of
	// hidden tabs after the marker, such as "↑ 2".
	Prev, Next      string
	More, MoreHover lipgloss.Style

	// Gap is how many cells there are between two tabs laid out across.
	//
	// The active tab can have more padding than a tab at rest, as in
	// [CompactPill]. Room for the extra padding is kept in the row's width,
	// so the row is equally wide whichever tab is active.
	Gap int

	// Glide is how the indicator moves to the tab that becomes active, for
	// [Underline] and [Vertical]. [TabsStylesFor] sets it to the theme's
	// [style.MotionChange], if that may move. The zero value moves the
	// indicator at once, which is what reduced or disabled motion gives.
	Glide style.Transition
}

// DefaultTabsStyles returns the styles of [Underline] tabs in the
// [style.Primary] tone, for drawing on sc.
func DefaultTabsStyles(sc style.Scope) TabsStyles {
	return TabsStylesFor(sc, Underline, style.Primary)
}

// TabsStylesFor returns the styles of tabs with the given look, in tone t,
// for drawing on sc:
//
//   - [Underline] draws the part of the rule under the active tab thick and
//     in the tone, and the active label bold and in the tone.
//   - [Pill] and [CompactPill] put the active tab on the tone's solid fill,
//     in bold, or in reverse video if the fill has no color.
//   - [Folder] draws the active tab's box in the strong line style, and its
//     label bold and in the tone.
//   - [Powerline] puts the tabs on the bar's fill, and the active tab on
//     the tone's solid fill with the powerline arrow, "\ue0b0", after it.
//     The arrow is as tall as the cell, and narrows from the fill to a
//     point. Terminals such as kitty, WezTerm, foot and Ghostty draw it
//     themselves. Others need a font with powerline glyphs, or another
//     After, such as "▶".
//   - [OnBorder] puts the active tab between "[" and "]", bold and in
//     the tone.
//   - [Vertical] puts the active tab on the tone's soft fill, in bold, with
//     "▌" in the tone before it. It uses the solid fill instead if the soft
//     fill can't be told apart from sc, as with 16 colors.
//
// Other tabs are muted, brighter under the pointer, and subtle while
// disabled. Badges are in their tab's tone, and a neutral badge is muted.
// The keyboard's focus underlines the active tab's label, as in
// [style.Scope.Tone]. Neither the focus nor the active tab is therefore
// shown by color alone.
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
		// Before and After are the sides of the active tab's box. The other
		// tabs keep room for them.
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
		// If the fill has a color, draw the arrow in it on the bar's color.
		// If the fill is reverse video, draw the arrow in the tone.
		s.Active.Ends = tone
		if bg := fill.GetBackground(); style.HasColor(bg) {
			s.Active.Ends = plain.Foreground(bg).Background(s.Bar.GetBackground())
		}
	case OnBorder:
		// The room for brackets on either side of every tab keeps
		// them apart.
		s.Gap = 0
		s.Before, s.After = "[", "]"
	case Vertical:
		s.Gap = 0
		s.IndicatorChar = "▌"
		s.Idle, s.Hover, s.Disabled = padded(s.Idle), padded(s.Hover), padded(s.Disabled)
		// Use the soft fill in its selected state. If it doesn't show, use
		// the solid fill at rest instead of selected, because below 256
		// colors a selected solid fill is underlined, as the keyboard's
		// focus is.
		v, state := style.Soft, style.Selected
		if !sc.SoftShaded(t, state) {
			v, state = style.Solid, style.Idle
		}
		s.Active = padded(onFill(sc.Tone(t, v, state), TabLook{}, plain.Bold(true)))
		if v == style.Soft {
			// Tones are readable on a soft fill, unlike on a solid one,
			// so the label is in the tabs' tone and a badge is in its
			// tab's tone.
			s.Active.Label = s.Active.Label.Foreground(tone.GetForeground())
			s.Active.PlainBadge = false
		}
		s.Prev, s.Next = "↑", "↓"
	}
	s.ActiveFocused = s.Active
	s.ActiveFocused.Label = style.Focused(s.Active.Label)
	return s
}

// onFill returns l drawn on fill, which is a tone's fill from
// [style.Scope.Tone]. The box takes the fill's colors, or reverse video if
// it has none, so the fill shows at any color depth. The label is drawn in
// label, and so is the badge, because its tone would be hard to read on
// the fill.
func onFill(fill lipgloss.Style, l TabLook, label lipgloss.Style) TabLook {
	box := lipgloss.NewStyle().Background(fill.GetBackground()).Foreground(fill.GetForeground()).
		Reverse(fill.GetReverse()).Underline(fill.GetUnderline())
	if !style.HasColor(fill.GetBackground()) && !fill.GetUnderline() {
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
	// Check active first, because a program can make a disabled tab active,
	// and that tab must still look active.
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
