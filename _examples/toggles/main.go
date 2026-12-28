// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command toggles is a tour of the toggle petal's checkboxes and switches.
// It shows:
//
//   - a group of checkboxes under a select-all, which is mixed while only
//     some of them are checked. One has a detail under it. Another can't be
//     changed, and says why.
//   - checkboxes drawn as glyphs
//   - a switch in each look, with knobs that slide, and one that is disabled
//   - a list of settings, with a pill of a switch at the right edge of each
//
// Every toggle shares the model's focus, so tab and a click move between
// them, and Root.Update routes keys to the focused one. The line at the
// bottom shows what changed last and the keys that work now, listed by the
// help petal.
//
// Keys: tab and shift+tab move the focus, space flips the focused toggle,
// and ctrl+c quits. A click on a toggle, or on its label, flips it.
package main

import (
	"fmt"
	"os"
	"slices"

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
	settings []*control.Toggle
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

	m.settings = []*control.Toggle{
		m.toggle("blame", "Git blame").Detail("Show who last changed the cursor's line").SetChecked(true),
		m.toggle("conflicts", "Git conflicts").Detail("Color the sides of merge conflicts"),
	}
	for _, t := range m.settings {
		t.Look(control.Pill).Trailing(true)
	}

	m.bar = help.NewBar(m.ui)
	m.focus.Set(m.notify.All().ID())
	return m
}

// toggle returns a toggle labeled label that shares the model's focus. When
// it changes, the status line shows name and its new state.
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
	// Pass every message to the toggles too, which need the frames of a
	// switch's sliding knob.
	if gcmd, used := m.notify.Update(msg); used {
		cmd = tea.Batch(cmd, gcmd)
	}
	for _, t := range slices.Concat(m.switches, m.glyphs, m.settings) {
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
	settings := []bloom.Child{caption("settings, with their switch at the right edge")}
	for _, t := range m.settings {
		settings = append(settings, t)
	}
	top := bloom.Row(
		bloom.Column(
			caption("a group, with a select-all"), m.notify,
			bloom.Fixed(1, nil),
			caption("glyphs"),
			bloom.Row(m.glyphs[0], m.glyphs[1]).Gap(2),
		),
		bloom.Column(switches...),
	).Gap(6)
	body := bloom.Column(top, bloom.Column(settings...)).Gap(1)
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
