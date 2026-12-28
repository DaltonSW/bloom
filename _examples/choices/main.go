// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command choices is a tour of the choice petal, which picks one of several
// options. It shows five looks:
//
//   - radios laid out down, with a detail under each option
//   - a bar of segments, whose thumb slides to the chosen option
//   - radios laid out across, which start with none chosen and require
//     an answer
//   - a cycle, which steps through its options
//   - cards
//
// Some options can't be chosen, and say why.
//
// Every choice shares the model's focus, so tab and a click move between
// them, and Root.Update routes keys to the focused one. The line at the
// bottom shows what was chosen last and the keys that work now, listed by
// the help petal.
//
// Keys: tab and shift+tab move the focus, the arrows, home, and end choose,
// and an underlined letter chooses its option. ctrl+s saves, or says what is
// still to be chosen, and ctrl+c quits. A click chooses.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Save, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Save: key.New("app.save", "save", "ctrl+s").WithPriority(),
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority().WithOrder(1),
	}
}

var _ = key.Register(defaultKeys())

// chooser is the part of a choice the model uses, whatever the type of
// its values.
type chooser interface {
	bloom.Child
	Update(msg tea.Msg) (tea.Cmd, bool)
	Check() error
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys

	strategy, view, schedule, retention, plan bloom.Child
	choices                                   []chooser
	bar                                       *help.Bar // the keys that work now
	last                                      string
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "-"}
	m.ui = bloom.New(
		bloom.WithTheme(t),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)

	strategy := newChoice(m, "strategy", control.Radios,
		control.Option[string]{Value: "rolling", Label: "Rolling", Detail: "one pod at a time", Key: "r"},
		control.Option[string]{Value: "blue/green", Label: "Blue/green", Detail: "swap all at once", Key: "b"},
		control.Option[string]{
			Value: "canary", Label: "Canary", Detail: "send 5% first", Key: "c",
			Disabled: true, Why: "Needs a service mesh",
		},
	)
	strategy.SetValue("blue/green")

	view := newChoice(m, "view", control.Segments,
		control.Option[string]{Value: "logs", Label: "Logs"},
		control.Option[string]{Value: "metrics", Label: "Metrics"},
		control.Option[string]{Value: "traces", Label: "Traces"},
		control.Option[string]{Value: "profiles", Label: "Profiles"},
	)
	view.SetValue("metrics")

	schedule := newChoice(m, "schedule", control.Radios,
		control.Option[string]{Value: "daily", Label: "Daily"},
		control.Option[string]{Value: "weekly", Label: "Weekly"},
		control.Option[string]{Value: "hourly", Label: "Hourly", Disabled: true, Why: "Hourly runs need the team plan"},
	).Across(true).Required(true)

	retention := newChoice(m, "retention", control.Cycle,
		control.Option[string]{Value: "7d", Label: "7 days"},
		control.Option[string]{Value: "30d", Label: "30 days"},
		control.Option[string]{Value: "90d", Label: "90 days"},
		control.Option[string]{Value: "1y", Label: "1 year"},
	)
	retention.SetValue("30d")

	plan := newChoice(m, "plan", control.Cards,
		control.Option[string]{Value: "starter", Label: "Starter", Detail: "$0 · 1 seat"},
		control.Option[string]{Value: "team", Label: "Team", Detail: "$12 · 10 seats"},
		control.Option[string]{Value: "scale", Label: "Scale", Detail: "$40 · no limit"},
	).Across(true)
	plan.SetValue("team")

	m.strategy, m.view, m.schedule, m.retention, m.plan = strategy, view, schedule, retention, plan
	m.bar = help.NewBar(m.ui)
	m.focus.Set(strategy.ID())
	return m
}

// newChoice returns a choice of opts, drawn in look, that shares the model's
// focus. When it changes, the status line shows name and the chosen value.
func newChoice(m *model, name string, look control.ChoiceLook, opts ...control.Option[string]) *control.Choice[string] {
	c := control.NewChoice(opts...).Look(look).FocusFrom(&m.focus).
		OnChange(func(msg control.ChoiceMsg[string]) tea.Cmd {
			m.last = name + ": " + msg.Value
			return nil
		})
	m.choices = append(m.choices, c)
	return c
}

// save checks every choice, as a form does before it is submitted. The check
// makes a required choice with no answer show its error.
func (m *model) save() tea.Cmd {
	m.last = "saved"
	for _, c := range m.choices {
		if err := c.Check(); err != nil {
			m.last = "can't save: " + err.Error()
		}
	}
	return nil
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	// Pass every message to the choices too, which need the frames of the
	// sliding thumb.
	for _, c := range m.choices {
		if ccmd, used := c.Update(msg); used {
			cmd = tea.Batch(cmd, ccmd)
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
	body := bloom.Column(
		bloom.Row(
			bloom.Column(caption("down, with details"), m.strategy),
			bloom.Column(
				caption("segments, whose thumb slides"), m.view,
				bloom.Fixed(1, nil),
				caption("across, which has to be answered"), m.schedule,
				bloom.Fixed(1, nil),
				bloom.Row(bloom.Text("retention").Style(m.theme.Muted()), m.retention).Gap(1),
			),
		).Gap(6),
		bloom.Fixed(1, nil),
		caption("cards"),
		m.plan,
	)
	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), body)),
		bloom.Fixed(1, bloom.Row(bloom.Text(" "+m.last+" ·").Style(m.theme.Muted()), bloom.Fill(m.bar)).Gap(1)),
	).Keys(
		key.Do(m.keys.Save, m.save),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
