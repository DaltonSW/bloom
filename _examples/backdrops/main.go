// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command backdrops shows every backdrop effect, both behind the whole
// screen and beneath a dialog.
//
// Behind the screen, an ambient effect draws a moving texture of glyphs into
// the empty cells. It is one of three: rings that ripple out from clicks and
// from the pointer as it moves, patches of glyphs that drift and gather
// around the pointer, or falling rain. All three run on one anim.Ticker.
//
// Over the screen, a dialog's backdrop changes the screen beneath it, and
// fades in and out with the dialog. The screen is dimmed, desaturated,
// recolored, spotlit, redrawn in braille, or given an ambient effect of
// its own.
//
// Keys: tab and the arrows switch the screen's backdrop, b switches the
// dialog's, d opens and closes the dialog, space pauses, q quits. Click
// anywhere to drop a ripple.
//
// The keys are bloom/key bindings. The app's are on the outermost node, in
// keys.go, and the dialog's are on its buttons, in dialog.go. The styles are
// made from a bloom/style theme in styles.go.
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
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	bar  *help.Bar // lists the keys, from the bindings

	clock   anim.Ticker
	drops   fx.Drops
	pointer image.Point    // where the pointer is
	trail   image.Point    // where the pointer last left a drop
	hovered bool           // whether the pointer has moved since the start
	screens *nav.Tabs[int] // pick the screen's backdrop, by its index in screens
	backed  int            // the dialog's backdrop, by its index in dialogs
	dialog  *dialog
}

func newModel() *model {
	m := &model{
		st:    newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)),
		keys:  defaultKeys(),
		clock: anim.NewTicker(),
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	tabs := make([]nav.Tab[int], len(screens))
	for i, s := range screens {
		tabs[i] = nav.Tab[int]{Value: i, Label: s.name}
	}
	m.screens = nav.NewTabs(tabs...).Look(nav.Pill).Tone(style.Secondary).KeyMap(screenKeys())
	m.dialog = newDialog(m.st, func() tea.Cmd { return m.showDialog((m.backed + 1) % len(dialogs)) })
	m.bar = help.NewBar(m.ui)
	return m
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), m.clock.Start()) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		m.drops.Add(fx.Drop{At: image.Pt(msg.Mouse().X, msg.Mouse().Y), Time: m.clock.Elapsed()})
	case tea.MouseMotionMsg:
		m.pointer, m.hovered = image.Pt(msg.Mouse().X, msg.Mouse().Y), true
		// The pointer leaves small drops behind it as it moves.
		if d := m.pointer.Sub(m.trail); d.X*d.X+4*d.Y*d.Y >= 25 {
			m.drops.Add(fx.Drop{At: m.pointer, Time: m.clock.Elapsed(), Size: 0.3})
			m.trail = m.pointer
		}
	}
	return m, tea.Batch(append(cmds, anim.Update(msg, &m.clock, &m.dialog.presence))...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.layout())
	// Focus reports let the clock slow down while the terminal is
	// not focused.
	v.ReportFocus = true
	// Follow the pointer everywhere, rather than only over hoverable nodes.
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

// handlers returns the handlers of the app's bindings, which open the
// dialog, switch its backdrop, pause, and quit.
func (m *model) handlers() []key.Handler {
	return []key.Handler{
		// The first press opens the dialog. While the dialog is open, its
		// own binding for b switches its backdrop instead.
		key.Do(m.keys.Backdrop, func() tea.Cmd { return m.showDialog(m.backed) }),
		key.Do(m.keys.Dialog, m.dialog.presence.Show),
		key.Do(m.keys.Pause, m.clock.Toggle),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// showDialog opens the dialog with backdrop i.
func (m *model) showDialog(i int) tea.Cmd {
	m.backed = i
	return m.dialog.presence.Show()
}

// lens returns the radius around the pointer in which the drift gathers. It
// is zero until the pointer has moved.
func (m *model) lens() int {
	if !m.hovered {
		return 0
	}
	return 16
}

// layout places the panel over the screen's backdrop, the keys at the
// bottom, and the dialog over everything.
func (m *model) layout() bloom.Child {
	i, _ := m.screens.Value()
	screen, backed := screens[i], dialogs[m.backed]

	state := "running"
	if !m.clock.Animating() {
		state = "paused"
	}
	footer := bloom.Row(
		bloom.Text(fmt.Sprintf(" %s · %s · ", screen.name, state)).Style(m.st.status),
		bloom.Fill(m.bar),
	)
	page := bloom.Column(
		bloom.Fill(bloom.Centered(panel{
			st: &m.st, screens: m.screens, about: screen.about, backed: m.backed,
			pickDialog: m.showDialog,
		})),
		footer,
	)

	// The screen's backdrop draws into the empty cells of the whole
	// screen. The panel has a background of its own, which keeps the
	// effect out of it.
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
