// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command list is a tour of the list petal, in four lists: services in
// groups under headings, with versions and badges, one read-only, marked
// with space, a click or a drag, and filtered as / is typed into, the
// letters matched highlighted; the same services, inverted, each with its
// status on a line under it; actions under an arrow, one dangerous, with
// their keys; and incidents, of which there are none, which says what to
// do next.
//
// Each list takes the model's focus, so tab and a click move between them,
// and Root.Key routes keys to the focused one. The line at the bottom says
// what the lists last did, beside the keys that work now, from the help
// petal.
//
// Keys: tab and shift+tab move the focus, the arrows (or j and k) move,
// space marks, / filters, enter applies the filter, or picks, esc clears
// it, z changes the density, and q quits. A click picks, a drag marks, and
// the wheel moves.
package main

import (
	"fmt"
	"os"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Density, Quit, Exit key.Binding
}

func defaultKeys() keys {
	return keys{
		Density: key.New("app.density", "density", "z"),
		Quit:    key.New("app.quit", "quit", "q"),
		Exit:    key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// service is a service the lists show.
type service struct {
	name, env, version, status string
	fresh, readOnly            bool
}

// The environments the services are in.
const (
	deployed = "deployed"
	staging  = "staging"
)

var services = []service{
	{"api-gateway", deployed, "v2.4.1", "ok · 12 replicas", false, false},
	{"apps-router", deployed, "v1.9.0", "ok · 4 replicas", true, false},
	{"auth", deployed, "v3.0.2", "ok · 6 replicas", false, false},
	{"billing", deployed, "v1.2.7", "ok · 2 replicas", false, false},
	{"ledger-sync", deployed, "v0.8.3", "ok · rebuilt 4m ago", false, false},
	{"notifier", deployed, "v2.1.0", "degraded · 3/5 ready", false, false},
	{"search-index", deployed, "v5.4.0", "ok · rebuilt 4m ago", false, false},
	{"api-mock", staging, "v0.1.0", "ok · 1 replica", false, true},
	{"payments-sandbox", staging, "v1.3.0-rc1", "ok · 1 replica", true, false},
	{"web", staging, "v4.0.0-beta", "rolling out · 2/3", false, false},
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	services, statuses, actions, incidents *list.Model
	lists                                  []*list.Model
	bar                                    *help.Bar
	last                                   string
	comfortable                            bool
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "space marks · / filters · keys, wheel and drag share one cursor"}
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(t)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{Style: t.On(style.Overlay).Fill().Padding(0, 1)}),
	)

	// The services, in groups under their environments.
	var grouped list.Items
	for i, s := range services {
		if i == 0 || services[i-1].env != s.env {
			grouped = append(grouped, list.Heading(strings.ToUpper(s.env)))
		}
		it := list.Item{Key: s.name, Title: s.name, Hint: s.version}
		if s.fresh {
			it.Badge, it.Tone = "new", style.Info
		}
		if s.readOnly {
			it.Disabled, it.Reason = true, "read-only"
		}
		grouped = append(grouped, it)
	}
	m.services = m.newList("services", list.Bar, grouped).Title("Services").
		Selection(list.SelectMultiple).NoMatch("No services match")

	// The same, inverted, each with its status under it.
	m.statuses = m.newList("statuses", list.Inverted, list.Of(services, func(s service) list.Item {
		return list.Item{Key: s.name, Title: s.name, Detail: s.status, Danger: strings.HasPrefix(s.status, "degraded")}
	})).Title("Inverted · 2-line").DetailLines(1).NoMatch("No services match")

	// Actions, one dangerous, with their keys.
	m.actions = m.newList("actions", list.Arrow, list.Items{
		{Key: "rotate", Title: "Rotate keys", Hint: "R"},
		{Key: "rollback", Title: "Roll back", Hint: "r"},
		{Key: "scale", Title: "Scale to zero", Badge: "new", Tone: style.Info},
		list.Separator(),
		{Key: "delete", Title: "Delete service", Danger: true, Hint: "d"},
	}).Title("Arrow · compact").Filterable(false)

	// Incidents, of which there are none.
	m.incidents = m.newList("incidents", list.Bar, nil).Title("Incidents").
		Empty("No open incidents", "n opens one, from an alert")

	m.bar = help.NewBar(m.ui).StylesFunc(func() help.BarStyles { return help.DefaultBarStyles(m.theme.Scope) })
	m.services.Focus()
	return m
}

// newList returns a list of src named name, in look, which takes the
// model's focus and says what it did.
func (m *model) newList(name string, look list.Look, src list.Source) *list.Model {
	l := list.New(src).SetID(bloom.ID(name)).FocusFrom(&m.focus).
		StylesFunc(func() list.Styles {
			sc := m.theme.On(style.Surface)
			density := list.Compact
			if m.comfortable {
				density = list.Comfortable
			}
			return list.Boxed(list.StylesFor(sc, look, density), sc)
		}).
		OnActivate(func(e list.Event) tea.Cmd {
			m.last = name + ": picked " + e.Item.Title
			return nil
		}).
		OnSelect(func(msg list.SelectMsg) tea.Cmd {
			m.last = fmt.Sprintf("%s: %d marked", name, len(msg.Keys))
			return nil
		})
	m.lists = append(m.lists, l)
	return l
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
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	}
	// Text the terminal pastes goes to a list's open filter.
	for _, l := range m.lists {
		if lcmd, used := l.Update(msg, m.ui.Frame()); used {
			cmd = tea.Batch(cmd, lcmd)
		}
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "list"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	t := m.theme
	panel := t.On(style.Surface)
	body := bloom.Box(panel.Fill().Padding(1, 2), bloom.Column(
		bloom.Fill(bloom.Row(bloom.Fill(m.services), bloom.Fill(m.statuses)).Gap(2)),
		bloom.Fill(bloom.Row(bloom.Fill(m.actions), bloom.Fill(m.incidents)).Gap(2)),
	).Gap(1))
	footer := bloom.Row(
		bloom.Auto(bloom.Text(" "+m.last+" ·").Style(t.Muted().Italic(true))).Min(12),
		bloom.Fill(m.bar),
	).Gap(1)
	return bloom.Box(t.Fill(), bloom.Column(bloom.Fill(body), bloom.Fixed(1, footer))).ID("app").Keys(
		key.Do(m.keys.Density, func() tea.Cmd { m.comfortable = !m.comfortable; return nil }),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.keys.Exit, func() tea.Cmd { return tea.Quit }),
	)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
