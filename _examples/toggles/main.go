// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command toggles is a tour of the toggle petal's checkboxes and switches:
// a group of checkboxes under a select-all, which goes mixed while only
// some are checked, with a detail under one and one that can't be changed,
// which says why; checkboxes of glyphs; and a switch of each look, whose
// knobs slide, and one that's disabled.
//
// Each toggle takes the model's focus, so tab and a click move between
// them, and Root.Key routes keys to the focused one. The line at the bottom
// says what changed last, beside the keys that work now, from the help
// petal.
//
// Keys: tab and shift+tab move the focus, space flips the toggle with it,
// and ctrl+c quits. A click on a toggle, or on its label, flips it.
package main

import (
	"fmt"
	"os"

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

// keys are the app's bindings.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority().WithOrder(1),
	}
}

var _ = key.Register(defaultKeys())

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	notify   *control.Group
	switches []*control.Toggle // one of each look
	glyphs   []*control.Toggle
	bar      *help.Bar // the keys that work now
	last     string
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
	box := control.ToggleStylesFor(sc, control.Brackets, style.Primary)

	m.notify = control.NewGroup(
		m.toggle("all", "Notify me about", box),
		m.toggle("deploys", "Deploys", box).Detail("failed or promoted").SetChecked(true),
		m.toggle("incidents", "Incidents", box).SetChecked(true),
		m.toggle("digest", "Weekly digest", box),
		m.toggle("billing", "Billing", box).SetChecked(true).Status(feedback.Denied, "Only admins can change billing"),
	)

	sw := func(look control.ToggleLook, tone style.Tone) control.ToggleStyles {
		return control.ToggleStylesFor(sc, look, tone)
	}
	m.switches = []*control.Toggle{
		m.toggle("auto-deploy", "Auto-deploy", sw(control.Rail, style.Success)).SetChecked(true),
		m.toggle("dry run", "Dry run", sw(control.Rail, style.Success)),
		m.toggle("wrap", "Wrap lines", sw(control.HeavyRail, style.Primary)).SetChecked(true),
		m.toggle("autosave", "Autosave", sw(control.Dots, style.Primary)),
		m.toggle("sync", "Sync", sw(control.Square, style.Primary)).SetChecked(true),
		m.toggle("previews", "Previews", sw(control.Round, style.Primary)),
		m.toggle("telemetry", "Telemetry", sw(control.OnOff, style.Primary)),
		m.toggle("maintenance", "Maintenance", sw(control.Rail, style.Warning)).Disabled(true),
	}
	glyphs := sw(control.Glyphs, style.Primary)
	m.glyphs = []*control.Toggle{
		m.toggle("line numbers", "Numbers", glyphs).SetChecked(true),
		m.toggle("minimap", "Minimap", glyphs),
	}

	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(sc))
	m.focus.Set(m.notify.All().ID())
	return m
}

// toggle returns a toggle labeled label, in st, which takes the model's
// focus and says what changed, as name.
func (m *model) toggle(name, label string, st control.ToggleStyles) *control.Toggle {
	return control.NewCheckbox(label).Styles(st).FocusFrom(&m.focus).
		OnChange(func(msg control.ToggleMsg) tea.Cmd {
			m.last = name + ": " + msg.State.String()
			return nil
		})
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
		// Keys go to the bindings of the layout: the focused toggle's, the
		// app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	}
	// The rest go to the toggles: the frames of a switch's knob as it
	// slides.
	if gcmd, used := m.notify.Update(msg); used {
		cmd = tea.Batch(cmd, gcmd)
	}
	for _, t := range append(m.switches, m.glyphs...) {
		if tcmd, used := t.Update(msg); used {
			cmd = tea.Batch(cmd, tcmd)
		}
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	caption := func(s string) bloom.Child {
		return bloom.Text(s).Style(m.theme.Subtle().Italic(true))
	}
	switches := []bloom.Child{caption("switches, whose knobs slide")}
	for _, t := range m.switches {
		switches = append(switches, t)
	}
	body := bloom.Row(
		bloom.Column(
			caption("a group, with a select-all"), m.notify,
			bloom.Fixed(1, nil),
			caption("glyphs"),
			bloom.Row(m.glyphs[0], m.glyphs[1]).Gap(2),
		),
		bloom.Column(switches...),
	).Gap(6)
	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), body)),
		bloom.Fixed(1, bloom.Row(bloom.Text(" "+m.last+" ·").Style(m.theme.Muted()), bloom.Fill(m.bar)).Gap(1)),
	).Keys(
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
