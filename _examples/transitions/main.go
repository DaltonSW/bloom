// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command transitions is a gallery of reveal transitions, and of the
// combinators that sequence, stagger, ease, and reverse effects.
//
// Every card runs its transition in and out on a loop, all driven by one
// animated value. Two dialogs open with transitions of their own. One
// opens with an iris that grows from the button that opened it, and the
// other unfolds.
//
// Keys: d opens the iris dialog and u the unfolding one, as a click on its
// button does. Esc closes a dialog, space pauses with the gallery fully
// shown, and q quits.
//
// The styles are made from a bloom/style theme in styles.go, and the key
// bindings are in keys.go.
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
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui     *bloom.Root
	st     styles
	keys   keys
	dkey   dialogKeys
	keyBar *help.Bar // lists the keys that aren't shown on the buttons

	t      anim.Sequence // the gallery's progress: in and out
	iris   anim.Presence
	unfold anim.Presence
	irisAt image.Point // where the iris grows from: the middle of its button, in frame coordinates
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
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	// Only one dialog can be open at a time. Neither button works until the
	// open dialog has finished closing.
	button := func(label string, kb key.Binding, press func() tea.Cmd) *control.Button {
		return control.NewButton(label).Key(kb).Tone(style.Primary).When(m.closed).OnPress(press)
	}
	m.irisButton = button("Iris dialog", m.keys.Iris, func() tea.Cmd {
		m.irisAt = center(m.ui.Frame(), m.irisButton.ID())
		return m.iris.Show()
	})
	m.unfoldButton = button("Unfold dialog", m.keys.Unfold, m.unfold.Show)
	m.keyBar = help.NewBar(m.ui)
	return m
}

// progress returns the gallery's progress, from start. It goes in and out
// over and over, holding at each end. When paused is set, it instead settles
// with the gallery fully shown.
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

func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), m.t.Loop()) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.Batch(m.ui.Update(msg), anim.Update(msg, &m.t, &m.iris, &m.unfold))
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

func (m *model) pause() tea.Cmd {
	m.paused = !m.paused
	m.t = progress(m.t.Float(), m.paused)
	if m.paused {
		return m.t.Play()
	}
	return m.t.Loop()
}

// closed reports whether neither dialog is visible, so that one can open.
func (m *model) closed() bool { return !m.iris.Visible() && !m.unfold.Visible() }

// handlers returns the handlers of the app's bindings, for the
// outermost node.
func (m *model) handlers() []key.Handler {
	return []key.Handler{
		key.Do(m.keys.Pause, m.pause),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// layout places the gallery above the bar of buttons, and the dialogs over
// both. The app's bindings go on the outermost node, except for the
// buttons' keys. Those are on the buttons, and are shown on them rather
// than in the bar.
func (m *model) layout() bloom.Child {
	t := m.t.Float()
	bar := bloom.Row(
		m.irisButton,
		m.unfoldButton,
		bloom.Text(fmt.Sprintf("t = %.2f ·", t)).Style(m.st.status),
		bloom.Fill(m.keyBar),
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
// the layer, because keys don't go past a modal layer to the gallery.
func (m *model) dialog(title, text string) bloom.LayerNode {
	content := bloom.Column(
		bloom.Text(title).Style(m.st.name),
		bloom.Text(strings.TrimSpace(text)),
		bloom.Text(m.dkey.Close.HelpKey()+" closes").Style(m.st.status),
	)
	return bloom.Layer(bloom.Box(m.st.dialog, content)).Modal().Backdrop(fx.Dim{Amount: 0.6}).
		Keys(key.Do(m.dkey.Close, func() tea.Cmd { return tea.Batch(m.iris.Hide(), m.unfold.Hide()) }))
}

// center returns the middle of the node with the given ID in frame f. If the
// node isn't there, it returns the zero point, which an iris takes to mean
// the middle of what it reveals.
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
