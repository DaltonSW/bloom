// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package theme has the desktop's styles, all made by NewStyles from one
// bloom/style theme, which is made from a bubbletint tint. The model and
// each component keep a copy of their own. To change the theme, [Change]
// sends a [ChangeMsg] with the new styles, which the model and every
// component take in Update.
package theme

import (
	"image/color"

	shared "bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// Tints are the tints the settings app offers: old screens and the neon of
// the eighties. The first is the one the desktop starts with.
var Tints = []*tint.Tint{
	tint.TintRosePineMoon, tint.TintAmberCrtRetro, tint.TintGreenPhosphorCrt, tint.TintIbm5153Cga,
	tint.TintVacuumTube, tint.TintTerminalGreen1999, tint.TintOutrunElectric, tint.TintCursedVhs,
	tint.TintCyberdyne, tint.TintMiamiHeat,
}

// Styles are the desktop's styles.
type Styles struct {
	Tint  *tint.Tint   // the tint the styles are made from, which the settings app names
	Theme *style.Theme // the tint's theme, which every style asks for a role

	// The desktop: its wallpaper, and its icons.
	Paper     lipgloss.Style
	Icon      lipgloss.Style
	IconHover lipgloss.Style
	IconOn    lipgloss.Style

	// A window: its frame and title bar, which are brighter on the window
	// in front, and the controls on its title bar.
	Frame   lipgloss.Style
	FrameOn lipgloss.Style
	Title   lipgloss.Style
	TitleOn lipgloss.Style
	Grip    lipgloss.Style
	GripOn  lipgloss.Style
	Control lipgloss.Style
	CtlOver lipgloss.Style
	CtlShut lipgloss.Style
	Corner  lipgloss.Style

	// The outline of where a dragged window would snap to.
	Outline lipgloss.Style

	// What the apps show inside their windows: text, and rows to pick from.
	Body     lipgloss.Style
	Faint    lipgloss.Style
	Row      lipgloss.Style
	RowHover lipgloss.Style
	RowOn    lipgloss.Style

	// The calculator's display and keys.
	Display    lipgloss.Style
	Key        lipgloss.Style
	KeyOp      lipgloss.Style
	KeyHover   lipgloss.Style
	KeyEq      lipgloss.Style
	KeyEqHover lipgloss.Style

	// The start menu: an item, as wide as the menu, the item under the
	// pointer, the rule above logging out, and the banner beside them.
	MenuItem   lipgloss.Style
	MenuHover  lipgloss.Style
	MenuRule   lipgloss.Style
	Banner     lipgloss.Style
	BannerText lipgloss.Style

	// The taskbar: the start button, a button for each window, the status,
	// and the clock.
	Bar      lipgloss.Style
	Start    lipgloss.Style
	StartOn  lipgloss.Style
	Task     lipgloss.Style
	TaskOn   lipgloss.Style
	TaskMin  lipgloss.Style
	TaskOver lipgloss.Style
	Status   lipgloss.Style
	Clock    lipgloss.Style

	// The splash: the logo, the progress bar under it, a thin line, and the
	// word under that.
	SplashLogo lipgloss.Style
	SplashBar  feedback.ProgressStyles
	SplashWord lipgloss.Style
}

// NewStyles makes the desktop's styles from the theme of tint t. Every
// style asks the theme for a role, never a color, so the desktop reads on
// any tint, even one of a single hue. A window and the taskbar are drawn on
// a surface, the calculator's keys and the taskbar's buttons are raised off
// it, and the start menu is an overlay.
func NewStyles(t *tint.Tint) Styles {
	th := shared.New(t, colorprofile.TrueColor)
	win := th.On(style.Surface) // a window, and the taskbar
	key := th.On(style.Raised)  // a key, and a taskbar button
	menu := th.On(style.Overlay)
	selected := th.On(style.SelectedRow)

	// A window is a frame, whose line shows at any depth, as its title bar
	// is drawn on it. The window in front has the focus, which colors it.
	frame := win.Frame(style.Neutral, style.Idle).Padding(0, 1)
	icon := func(s lipgloss.Style) lipgloss.Style { return s.Width(12).Align(lipgloss.Center).Padding(0, 1) }
	rowOn := style.Onto(selected.Text(), win.Row(style.Selected|style.Focus)).Bold(true)
	banner := th.Tone(style.Primary, style.Solid, style.Idle)
	button := key.Fill() // a key, a taskbar button, and the clock
	line := lipgloss.NewStyle().Width(SplashWidth).Align(lipgloss.Center)

	return Styles{
		Tint:  t,
		Theme: th,

		Paper:     th.Line(),
		Icon:      icon(th.Text()),
		IconHover: icon(style.Onto(th.Text(), th.Row(style.Hover))),
		IconOn:    icon(th.Tone(style.Primary, style.Solid, style.Selected)),

		Frame:   frame,
		FrameOn: win.Frame(style.Neutral, style.Focus).Padding(0, 1),
		Title:   win.Muted(),
		TitleOn: win.Tone(style.Primary, style.Solid, style.Idle),
		Grip:    win.LineStrong(),
		GripOn:  win.ToneText(style.Primary),
		Control: win.Fill(),
		CtlOver: win.Tone(style.Primary, style.Solid, style.Hover),
		CtlShut: win.Tone(style.Danger, style.Solid, style.Hover),
		Corner:  win.ToneText(style.Primary),

		// An outline sets its line's color, for the frame to draw.
		Outline: th.Tone(style.Primary, style.Outline, style.Idle).Border(lipgloss.DoubleBorder()),

		Body:     win.Fill(),
		Faint:    win.Muted(),
		Row:      win.Fill(),
		RowHover: style.Onto(win.Text(), win.Row(style.Hover)),
		RowOn:    rowOn,

		Display:    th.On(style.Inset).Fill().Bold(true).Padding(0, 1),
		Key:        button,
		KeyOp:      key.ToneText(style.Secondary),
		KeyHover:   key.Tone(style.Secondary, style.Solid, style.Hover),
		KeyEq:      key.Tone(style.Primary, style.Solid, style.Idle),
		KeyEqHover: key.Tone(style.Primary, style.Solid, style.Hover),

		MenuItem:   menu.Fill().Width(MenuWidth),
		MenuHover:  style.Onto(selected.Text(), menu.Row(style.Selected|style.Focus)).Bold(true).Width(MenuWidth),
		MenuRule:   menu.Line(),
		Banner:     banner,
		BannerText: banner.Width(3).Align(lipgloss.Center),

		Bar:      win.Fill(),
		Start:    banner,
		StartOn:  th.Tone(style.Primary, style.Soft, style.Idle),
		Task:     button,
		TaskOn:   rowOn,
		TaskMin:  win.Muted(),
		TaskOver: style.Onto(key.Text(), key.Row(style.Hover)),
		Status:   win.Muted(),
		Clock:    button,

		SplashLogo: line.Inherit(th.ToneText(style.Primary)).Bold(true),
		SplashBar:  splashBar(th.Scope),
		SplashWord: line.Inherit(th.Muted()),
	}
}

// Colors returns the text and background colors of the theme, for the root
// and the terminal.
func (s Styles) Colors() (fg, bg color.Color) { return shared.Colors(s.Theme) }

// MenuWidth is how wide the start menu's items are.
const MenuWidth = 18

// splashBar is the splash's progress bar, on sc: a thin line, in the
// primary tone, on a subtle one. It follows the power as it's drawn,
// rather than springing after it.
func splashBar(sc style.Scope) feedback.ProgressStyles {
	st := feedback.ProgressStylesFor(sc, feedback.LineBar, style.Primary)
	st.Track, st.Frequency = sc.Subtle(), 0
	return st
}

// SplashWidth is how wide the splash's logo and progress bar are.
const SplashWidth = 24

// ChangeMsg changes the desktop's theme to the one Styles are made from. The
// model takes it first, and then gives it to each of its components, which
// pass it on to theirs. Each copies the styles: they are held by pointer so
// that the message stays small, as every component checks every message for
// it.
type ChangeMsg struct{ Styles *Styles }

// Change returns the command that changes the theme to tint t.
func Change(t *tint.Tint) tea.Cmd {
	return func() tea.Msg {
		st := NewStyles(t)
		return ChangeMsg{Styles: &st}
	}
}
