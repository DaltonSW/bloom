// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command transitions is a gallery of reveal transitions and of the
// combinators that sequence, stagger, ease and reverse effects. Every card
// runs its transition in and out on a loop driven by one animated value.
// Two dialogs open with transitions of their own: one with an iris that
// grows from the button that opened it, the other unfolding.
//
// Keys: d opens the iris dialog, u the unfolding one, as a click on its
// button does, esc closes it, space pauses with the gallery fully shown, q
// quits. The styles are made from a bloom/style theme in styles.go, and the
// key bindings are in keys.go.
package main

import (
	"fmt"
	"image"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs of the buttons that open dialogs.
const (
	buttonIris   bloom.ID = "iris"
	buttonUnfold bloom.ID = "unfold"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	dkey dialogKeys
	w, h int

	t      anim.Sequence // the gallery's progress, in and out
	iris   anim.Presence
	unfold anim.Presence
	irisAt image.Point // frame coordinates of the button that opened the iris
	paused bool

	irisButton, unfoldButton *control.Button
}

func newModel() *model {
	open := []anim.Option{anim.Duration(500 * time.Millisecond), anim.Ease(anim.InOutCubic)}
	m := &model{
		st:     newStyles(theme.New(tint.TintKanagawaWave, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		dkey:   defaultDialogKeys(),
		t:      progress(0, false),
		iris:   anim.NewPresence(open...),
		unfold: anim.NewPresence(open...),
	}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)))
	// One dialog opens at once: the other's button waits until it's gone,
	// as it closes.
	button := func(label string, id bloom.ID, kb key.Binding, press func() tea.Cmd) *control.Button {
		return control.NewButton(label).SetID(id).Key(kb).Styles(m.st.button).When(m.closed).OnPress(press)
	}
	m.irisButton = button("Iris dialog", buttonIris, m.keys.Iris, func() tea.Cmd {
		m.irisAt = center(m.ui.Frame(), buttonIris)
		return m.iris.Show()
	})
	m.unfoldButton = button("Unfold dialog", buttonUnfold, m.keys.Unfold, m.unfold.Show)
	return m
}

// progress returns the gallery's progress from start: in and out over and
// over, holding at each end, or when paused, settling fully shown.
func progress(start float64, paused bool) anim.Sequence {
	steps := []anim.Step{
		anim.To(1), anim.Hold(900 * time.Millisecond),
		anim.To(0), anim.Hold(900 * time.Millisecond),
	}
	if paused {
		steps = []anim.Step{anim.To(1, anim.Duration(300*time.Millisecond))}
	}
	return anim.NewSequence(start, steps...).
		With(anim.Duration(1600*time.Millisecond), anim.Ease(anim.InOutCubic))
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return m.t.Loop() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: an open dialog's, or the
		// app's.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}

	cmds = append(cmds, anim.Update(msg, &m.t, &m.iris, &m.unfold))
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

func (m *model) pause() tea.Cmd {
	m.paused = !m.paused
	m.t = progress(m.t.Float(), m.paused)
	if m.paused {
		return m.t.Play()
	}
	return m.t.Loop()
}

// closed reports whether neither dialog is open, so one can open.
func (m *model) closed() bool { return !m.iris.Visible() && !m.unfold.Visible() }

// handlers are the app's key handlers, for the outermost node.
func (m *model) handlers() []key.Handler {
	return []key.Handler{
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.keys.Pause, m.pause),
	}
}

// layout places the gallery over the bar of buttons, and the dialogs over
// them both. The app's bindings go on the outermost node, but for those of
// the buttons, which are on them.
func (m *model) layout() bloom.Child {
	t := m.t.Float()
	hint := func(b key.Binding) string { return b.HelpKey() + ": " + b.Label }
	bar := bloom.Row(
		m.irisButton,
		m.unfoldButton,
		bloom.Text(fmt.Sprintf("t = %.2f · %s · %s", t, hint(m.keys.Pause), hint(m.keys.Quit))).Style(m.st.status).Truncate(),
	).Gap(1)
	base := bloom.Column(
		bloom.Fill(gallery{st: &m.st, t: t}),
		bar,
	)

	iris := m.dialog(
		"Iris dialog",
		"Opened by an iris that grows\nfrom the button that opened it.",
	).Presence(m.iris, fx.Iris{From: fx.At(m.irisAt)})
	unfold := m.dialog(
		"Unfold dialog",
		"Opened by unfolding from\nits middle row outward.",
	).Presence(m.unfold, fx.Unfold{})

	return bloom.Overlay(base, iris, unfold).Keys(m.handlers()...)
}

// dialog returns a modal layer over a dimmed gallery. Its bindings are on
// it, as keys go to a modal layer and the nodes it is inside.
func (m *model) dialog(title, text string) bloom.LayerNode {
	content := bloom.Column(
		bloom.Text(title).Style(m.st.name),
		bloom.Text(strings.TrimSpace(text)),
		bloom.Text(m.dkey.Close.HelpKey()+" closes").Style(m.st.status),
	)
	return bloom.Layer(bloom.Box(m.st.dialog, content)).Modal().Backdrop(fx.Dim{Amount: 0.6}).
		Keys(key.Do(m.dkey.Close, func() tea.Cmd { return tea.Batch(m.iris.Hide(), m.unfold.Hide()) }))
}

// center returns the middle of the node with the given id in frame, or the
// zero point, which an iris takes to mean the middle of what it reveals.
func center(f *bloom.Frame, id bloom.ID) image.Point {
	r, ok := f.Rect(id)
	if !ok {
		return image.Point{}
	}
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithFPS(60)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
