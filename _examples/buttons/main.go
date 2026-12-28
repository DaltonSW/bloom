// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command buttons is a tour of the button petal. It shows the button's
// variants and tones, buttons that show their key beside the label or as
// a letter of it, boxed buttons, and a button that loads. One button has
// a status that keeps it from running, and says why. Another is held down
// to confirm.
//
// Every button shares the model's focus, so tab and a click move between
// them. Root.Update routes keys to the focused button, and also to any
// button whose own key was pressed. The line at the bottom shows what
// was pressed last and the keys that work now, listed by the help petal.
// The buttons' own keys are left out of that list, because the buttons
// show them.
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

// keys are the app's bindings. Those with a button are shown on it.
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

// deployDoneMsg says that the deploy has finished. The deploy button shows
// as loading until it arrives.
type deployDoneMsg struct{}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys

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
		bloom.WithTheme(t),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)

	button := func(label string) *control.Button {
		b := control.NewButton(label).FocusFrom(&m.focus)
		b.OnPress(func() tea.Cmd { m.last = label + " pressed"; return nil })
		m.buttons = append(m.buttons, b)
		return b
	}
	for _, v := range style.Variants() {
		m.variants = append(m.variants, button(v.String()).Tone(style.Primary).Variant(v))
	}
	for _, tn := range style.Tones() {
		m.tones = append(m.tones, button(tn.String()).Tone(tn))
	}

	m.run = button("Run").Tone(style.Primary).Glyph("▶").Key(m.keys.Run)
	m.save = button("Save").Variant(style.Soft).Key(m.keys.Save)
	m.open = button("Open").Tone(style.Info).Variant(style.Soft).Key(m.keys.Open).Mnemonic(true)

	m.boxed = button("Save").Tone(style.Primary).Variant(style.Outline).Boxed(true)
	m.boxedSolid = button("Ship it").Tone(style.Success).Boxed(true)

	m.deploy = button("Deploy").Tone(style.Primary).Glyph("⇡")
	m.deploy.OnPress(func() tea.Cmd {
		m.last = "deploying…"
		done := tea.Tick(2*time.Second, func(time.Time) tea.Msg { return deployDoneMsg{} })
		return tea.Batch(m.deploy.SetLoading(true), done)
	})
	m.promote = button("Promote").Tone(style.Warning).
		Status(feedback.Denied, "Needs a green build on main")
	m.remove = button("Hold to delete").Tone(style.Danger).Variant(style.Soft).
		Hold(1200 * time.Millisecond)

	m.bar = help.NewBar(m.ui)
	m.focus.Set(m.variants[0].ID())
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg.(type) {
	case deployDoneMsg:
		m.last = "deployed"
		cmd = tea.Batch(cmd, m.deploy.SetLoading(false))
	}
	// Pass everything else to the buttons. They need the messages of their
	// own timers, spinners, and holds, and key releases.
	for _, b := range m.buttons {
		if bcmd, used := b.Update(msg); used {
			cmd = tea.Batch(cmd, bcmd)
		}
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.layout())
	// With key releases reported, a hold ends as soon as its key is let go.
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
