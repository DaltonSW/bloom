// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command backdrops shows every backdrop effect. Behind the screen, an
// ambient effect draws a moving texture of glyphs into its empty cells:
// rings that ripple out from clicks and from the pointer as it moves,
// patches of glyphs that drift and gather around the pointer, or falling
// rain, all on one anim.Ticker. Over it, a dialog's backdrop changes the
// screen beneath it, fading in and out with the dialog: dimmed,
// desaturated, recolored, spotlit, redrawn in braille, or with an ambient
// effect of its own.
//
// Keys: tab and the arrows switch the screen's backdrop, b the dialog's, d
// opens and closes the dialog, space pauses, q quits. Click anywhere to drop
// a ripple. They are bloom/key bindings: the app's on the outermost node, in
// keys.go, and the dialog's on its layer, in dialog.go. The styles are made
// from a bloom/style theme in styles.go.
package main

import (
	"fmt"
	"image"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	clock   anim.Ticker
	drops   fx.Drops
	pointer image.Point // where the pointer is, and where it last left a drop
	trail   image.Point
	hovered bool // whether the pointer has moved since starting
	screen  int  // index into screens
	backed  int  // index into dialogs
	dialog  dialog
}

func newModel() *model {
	m := &model{
		st:    newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)),
		keys:  defaultKeys(),
		clock: anim.NewTicker(),
	}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)))
	m.dialog = dialog{
		st:       m.st,
		keys:     defaultDialogKeys(),
		presence: anim.NewPresence(anim.Duration(350 * time.Millisecond)),
		next:     func() tea.Cmd { return m.showDialog((m.backed + 1) % len(dialogs)) },
	}
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return m.clock.Start() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.MouseClickMsg:
		m.drops.Add(fx.Drop{At: image.Pt(msg.Mouse().X, msg.Mouse().Y), Time: m.clock.Elapsed()})
	case tea.MouseMotionMsg:
		m.pointer, m.hovered = image.Pt(msg.Mouse().X, msg.Mouse().Y), true
		// The pointer leaves small drops behind it as it moves.
		if d := m.pointer.Sub(m.trail); d.X*d.X+4*d.Y*d.Y >= 25 {
			m.drops.Add(fx.Drop{At: m.pointer, Time: m.clock.Elapsed(), Size: 0.3})
			m.trail = m.pointer
		}
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the dialog's while it is
		// open, and the app's.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	return m, tea.Batch(append(cmds, anim.Update(msg, &m.clock, &m.dialog.presence))...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	// The clock slows while the terminal is not focused.
	v.ReportFocus = true
	// The pointer is followed everywhere, not just over hoverable nodes.
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

// handlers are the app's bindings, which switch the backdrops, open the
// dialog, and pause.
func (m *model) handlers() []key.Handler {
	step := func(by int) func() tea.Cmd {
		return func() tea.Cmd {
			m.screen = (m.screen + len(screens) + by) % len(screens)
			return nil
		}
	}
	return []key.Handler{
		key.Do(m.keys.Next, step(1)),
		key.Do(m.keys.Prev, step(-1)),
		// The first press opens the dialog; while it is open, its own b
		// switches its backdrop.
		key.Do(m.keys.Backdrop, func() tea.Cmd { return m.showDialog(m.backed) }),
		key.Do(m.keys.Dialog, m.dialog.presence.Show),
		key.Do(m.keys.Pause, m.clock.Toggle),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// pickScreen switches the screen's backdrop to i.
func (m *model) pickScreen(i int) tea.Cmd {
	m.screen = i
	return nil
}

// showDialog opens the dialog with backdrop i.
func (m *model) showDialog(i int) tea.Cmd {
	m.backed = i
	return m.dialog.presence.Show()
}

// lens is the radius the drift gathers in around the pointer, once it has
// moved.
func (m *model) lens() int {
	if !m.hovered {
		return 0
	}
	return 16
}

// layout places the panel over the screen's backdrop, with the keys at the
// bottom, and the dialog over it all.
func (m *model) layout() bloom.Child {
	screen, backed := screens[m.screen], dialogs[m.backed]

	state := "running"
	if !m.clock.Animating() {
		state = "paused"
	}
	footer := fmt.Sprintf(" %s · %s · %s (%s) · %s", screen.name,
		hints(m.keys.Next, m.keys.Backdrop, m.keys.Dialog), hints(m.keys.Pause), state, hints(m.keys.Quit))
	page := bloom.Column(
		bloom.Fill(bloom.Centered(panel{
			st: &m.st, screen: m.screen, backed: m.backed,
			pickScreen: m.pickScreen, pickDialog: m.showDialog,
		})),
		bloom.Text(footer).Style(m.st.status).Truncate(),
	)

	// The screen's backdrop draws into the empty cells of the whole screen,
	// behind the panel, whose own background keeps it out.
	base := bloom.Transition(1, page, screen.effects(m)...)

	return bloom.Overlay(base, m.dialog.Layer(backed, backed.effects(m)...)).Keys(m.handlers()...)
}

func main() {
	p := tea.NewProgram(newModel(), tea.WithFPS(60), tea.WithFilter(bloom.ThrottleMouse(15*time.Millisecond)))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
