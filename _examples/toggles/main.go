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
// them, and Root.Update routes keys to the focused one. The line at the bottom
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
		bloom.WithTheme(t),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)
	m.notify = control.NewGroup(
		m.toggle("all", "Notify me about"),
		m.toggle("deploys", "Deploys").Detail("failed or promoted").SetChecked(true),
		m.toggle("incidents", "Incidents").SetChecked(true),
		m.toggle("digest", "Weekly digest"),
		m.toggle("billing", "Billing").SetChecked(true).Status(feedback.Denied, "Only admins can change billing"),
	)

	m.switches = []*control.Toggle{
		m.toggle("auto-deploy", "Auto-deploy").Look(control.Rail).Tone(style.Success).SetChecked(true),
		m.toggle("dry run", "Dry run").Look(control.Rail).Tone(style.Success),
		m.toggle("wrap", "Wrap lines").Look(control.HeavyRail).SetChecked(true),
		m.toggle("autosave", "Autosave").Look(control.Dots),
		m.toggle("sync", "Sync").Look(control.Square).SetChecked(true),
		m.toggle("previews", "Previews").Look(control.Round),
		m.toggle("telemetry", "Telemetry").Look(control.OnOff),
		m.toggle("maintenance", "Maintenance").Look(control.Rail).Tone(style.Warning).Disabled(true),
	}
	m.glyphs = []*control.Toggle{
		m.toggle("line numbers", "Numbers").Look(control.Glyphs).SetChecked(true),
		m.toggle("minimap", "Minimap").Look(control.Glyphs),
	}

	m.bar = help.NewBar(m.ui)
	m.focus.Set(m.notify.All().ID())
	return m
}

// toggle returns a toggle labeled label, which takes the model's focus and
// says what changed, as name.
func (m *model) toggle(name, label string) *control.Toggle {
	return control.NewCheckbox(label).FocusFrom(&m.focus).
		OnChange(func(msg control.ToggleMsg) tea.Cmd {
			m.last = name + ": " + msg.State.String()
			return nil
		})
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	// Every message goes to the toggles too, for the frames of a switch's knob as it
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
	return m.ui.View(m.layout())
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
