// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command launch is a deploy console that puts the motion effects to work.
// Cards shimmer as placeholders until their data arrives, and their numbers
// then roll over like an odometer as they change. Deploying needs the
// service's name typed in as confirmation, and a wrong one shakes the input.
// A tour spotlights each card in turn, decoding its explanation into place,
// and a successful deploy bursts confetti from the button and glitches a
// LIVE badge into the header.
//
// The styles are made from a bloom/style theme in styles.go, and the keys
// are bloom/key bindings: the app's in keys.go, on the outermost node, and
// each component's in its own file, on its own node. The form's input
// captures text, so typing goes to it.
//
// Keys: tab and shift+tab move focus, typing edits the input, enter deploys,
// ctrl+t steps the tour, ctrl+p pauses the numbers, ctrl+r starts over, esc
// ends the tour, ctrl+c quits.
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
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs nodes are given: cardID.Sub(i) is the card for statistic i.
const (
	cardID       bloom.ID = "card"
	inputConfirm bloom.ID = "confirm"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	stats stats
	form  form
	tour  tour
	bar   *help.Bar // the keys, made from the bindings

	focus bloom.Focus
}

func newModel() *model {
	// Effects that play once run from 0 to 1 at a steady pace, and rest at 1,
	// where they have finished.
	effect := func(d time.Duration) anim.Value {
		return anim.NewValue(1, anim.Duration(d), anim.Ease(anim.Linear))
	}
	m := &model{st: newStyles(theme.New(tint.TintAyuMirage, colorprofile.TrueColor)), keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	m.stats = stats{
		st:      m.st,
		keys:    defaultStatsKeys(),
		shimmer: anim.NewLoop(shimmerPeriod),
		every:   time.Second,
		roll:    effect(700 * time.Millisecond),
	}
	for i, c := range cards {
		m.stats.vals[i], m.stats.prev[i] = c.start, c.start
	}
	m.form = form{
		st:    m.st,
		keys:  defaultFormKeys(),
		focus: &m.focus,
		shake: effect(450 * time.Millisecond),
		burst: effect(1800 * time.Millisecond),
		badge: effect(700 * time.Millisecond),
	}
	m.form.in, m.form.button = m.form.newConfirm(), m.form.newButton()
	m.tour = tour{
		st:       m.st,
		keys:     defaultTourKeys(),
		presence: anim.NewPresence(anim.Duration(250 * time.Millisecond)),
		text:     effect(800 * time.Millisecond),
	}
	m.bar = help.NewBar(m.ui).Styles(m.st.keys).Annotate(m.annotate)
	m.focus.Set(inputConfirm)
	return m
}

// annotate keeps the bar to the console's own keys: moving the focus goes
// without saying. Deploying, the input's submit, is kept the longest, as
// the tour, pausing and starting over are.
func (m *model) annotate(h *help.Hint) {
	switch h.ID {
	case "input.submit":
		h.Label, h.Weight = "deploy", 1
	case m.ui.FocusKeys().Next.ID, m.ui.FocusKeys().Press.ID:
		h.Secondary = true
	}
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd {
	return m.stats.load()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case loadedMsg, statsMsg:
		cmds = append(cmds, m.stats.Update(msg))
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout, then move the focus.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	default:
		// Text the terminal pastes goes to the input, while it has focus.
		icmd, _ := m.form.in.Update(msg, m.ui.Frame())
		cmds = append(cmds, icmd)
	}
	cmds = append(cmds, anim.Update(msg,
		&m.stats.shimmer, &m.stats.roll,
		&m.form.shake, &m.form.burst, &m.form.badge,
		&m.tour.presence, &m.tour.text,
	))
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

// handlers are the app's bindings, on the outermost node, with the tour's,
// whose layer isn't there while it's off.
func (m *model) handlers() []key.Handler {
	return append([]key.Handler{
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}, m.tour.handlers()...)
}

// layout places the header, the cards, the form and the keys, with the
// tour over them.
func (m *model) layout() bloom.Child {
	header := bloom.Row(
		bloom.Text("◆ deploy").Style(m.st.heading),
		bloom.Text("· production").Style(m.st.label),
		bloom.Space(),
		m.form.badgeNode(),
	).Gap(1)

	paused := ""
	if m.stats.paused {
		paused = " (paused)"
	}
	state := fmt.Sprintf("updates: %d%s · tour: %d", m.stats.updates, paused, m.tour.step)

	base := bloom.Child(bloom.Column(
		header,
		bloom.Fixed(1, nil),
		&m.stats,
		bloom.Fixed(1, nil),
		&m.form,
		bloom.Space(),
		bloom.Row(bloom.Fill(m.bar), bloom.Text(state).Style(m.st.status)).Gap(2),
	))

	// Confetti bursts from the middle of the button, over everything.
	if m.form.deployed && m.form.burst.Animating() {
		if r, ok := m.ui.Frame().Rect(m.form.button.ID()); ok {
			center := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
			burst := fx.Burst{At: center, Count: 90, Seed: m.form.bursts}
			base = bloom.Transition(m.form.burst.Float(), base, burst)
		}
	}
	return bloom.Overlay(base, m.tour.Layer(m.ui.Frame())).Keys(m.handlers()...)
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithFPS(60)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
