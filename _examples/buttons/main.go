// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command buttons is a tour of the button petal: its variants, its tones,
// buttons with their keys shown as a part of them or as a letter of their
// label, boxed buttons, a button that loads, one whose status keeps it from
// running and says why, and one held to confirm.
//
// Each button takes the model's focus, so tab and a click move between
// them, and Root.Key routes keys to the focused one and to every button's
// own key. The line at the bottom says what was pressed last, beside the
// keys that work now, from the help petal, which leaves out the buttons'
// own keys, as they show them.
//
// Keys: tab and shift+tab move the focus, enter and space press, holding
// them holds, ctrl+r runs, ctrl+s saves, o opens, and ctrl+c quits. A click
// presses, and holding the mouse down holds.
package main

import (
	"fmt"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings, which its buttons show.
type keys struct {
	Run, Save, Open, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Run:  key.New("app.run", "run", "ctrl+r"),
		Save: key.New("app.save", "save", "ctrl+s"),
		Open: key.New("app.open", "open", "o"),
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority(),
	}
}

var _ = key.Register(defaultKeys())

// deployDoneMsg is the deploy finished, which the deploy button loads
// until.
type deployDoneMsg struct{}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	variants, tones   []*control.Button
	run, save, open   *control.Button
	boxed, boxedSolid *control.Button
	deploy, promote   *control.Button
	remove            *control.Button
	buttons           []*control.Button
	bar               *help.Bar // the keys that work now
	last              string
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "-"}
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(t)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)

	sc := t.Scope
	button := func(label string, st control.ButtonStyles) *control.Button {
		b := control.NewButton(label).Styles(st).FocusFrom(&m.focus)
		b.OnPress(func() tea.Cmd { m.last = label + " pressed"; return nil })
		m.buttons = append(m.buttons, b)
		return b
	}
	for _, v := range style.Variants() {
		m.variants = append(m.variants, button(v.String(), control.ButtonStylesFor(sc, style.Primary, v)))
	}
	for _, tn := range style.Tones() {
		m.tones = append(m.tones, button(tn.String(), control.ButtonStylesFor(sc, tn, style.Solid)))
	}

	m.run = button("Run", control.ButtonStylesFor(sc, style.Primary, style.Solid)).Glyph("▶").Key(m.keys.Run)
	m.save = button("Save", control.ButtonStylesFor(sc, style.Neutral, style.Soft)).Key(m.keys.Save)
	m.open = button("Open", control.ButtonStylesFor(sc, style.Info, style.Soft)).Key(m.keys.Open).Mnemonic(true)

	m.boxed = button("Save", control.BoxedButtonStylesFor(sc, style.Primary, style.Outline))
	m.boxedSolid = button("Ship it", control.BoxedButtonStylesFor(sc, style.Success, style.Solid))

	m.deploy = button("Deploy", control.ButtonStylesFor(sc, style.Primary, style.Solid)).Glyph("⇡")
	m.deploy.OnPress(func() tea.Cmd {
		m.last = "deploying…"
		done := tea.Tick(2*time.Second, func(time.Time) tea.Msg { return deployDoneMsg{} })
		return tea.Batch(m.deploy.SetLoading(true), done)
	})
	m.promote = button("Promote", control.ButtonStylesFor(sc, style.Warning, style.Solid)).
		Status(feedback.Denied, "Needs a green build on main")
	m.remove = button("Hold to delete", control.ButtonStylesFor(sc, style.Danger, style.Soft)).
		Hold(1200 * time.Millisecond)

	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(sc))
	m.focus.Set(m.variants[0].ID())
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the focused button's, every
		// button's own key, the app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case deployDoneMsg:
		m.last = "deployed"
		cmd = tea.Batch(cmd, m.deploy.SetLoading(false))
	}
	// The rest go to the buttons: their timers, their spinners and
	// holds, and keys coming up.
	for _, b := range m.buttons {
		if bcmd, used := b.Update(msg); used {
			cmd = tea.Batch(cmd, bcmd)
		}
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	// Keys coming up let a held key let go of a hold at once.
	v.KeyboardEnhancements.ReportEventTypes = true
	return v
}

func (m *model) layout() bloom.Child {
	caption := func(s string) bloom.Child {
		return bloom.Text(s).Style(m.theme.Subtle().Italic(true))
	}
	row := func(bs ...*control.Button) bloom.Child {
		children := make([]bloom.Child, len(bs))
		for i, b := range bs {
			children[i] = b
		}
		return bloom.Row(children...).Gap(2)
	}

	body := bloom.Column(
		caption("variants: solid soft outline ghost link"),
		row(m.variants...),
		bloom.Fixed(1, nil),
		caption("tones"),
		row(m.tones...),
		bloom.Fixed(1, nil),
		caption("with a key: a part of the button, or a letter of its label"),
		row(m.run, m.save, m.open),
		bloom.Fixed(1, nil),
		caption("boxed"),
		row(m.boxed, m.boxedSolid),
		bloom.Fixed(1, nil),
		bloom.Row(
			bloom.Column(caption("loading"), m.deploy),
			bloom.Column(caption("can't run, and says why"), m.promote),
			bloom.Column(caption("hold to confirm"), m.remove),
		).Gap(3),
	)
	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), body)),
		bloom.Fixed(1, bloom.Row(bloom.Text(" "+m.last+" ·").Style(m.theme.Muted()), bloom.Fill(m.bar)).Gap(1)),
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
