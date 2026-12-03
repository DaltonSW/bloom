// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command combobox is a tour of the dropdown petal's combo, a text input
// whose menu suggests the options matching what's typed, in three fields of
// a deploy form:
//
//   - the service, strict, so its value is one of the services: they're
//     matched as fzf matches, best first, the letters that matched lit up,
//     the services picked last come first before anything is typed, and a
//     name that isn't one of them can be created;
//   - the image, free text, so any image can be typed: its options come
//     from a registry, searched as typing pauses, which takes a moment, and
//     a row says so meanwhile; "private/" isn't allowed to be searched;
//   - the branch, with no menu: the branch that completes what's typed
//     shows after it as ghost text, as a shell does.
//
// Each combo keeps its menu in a layer of its own layout, floating over
// the fields under it. The line at the bottom says what the combos last
// did, beside the keys that work now, from the help petal.
//
// Keys: tab and shift+tab move the focus, typing narrows, down and up move
// through the options, enter picks, tab, right or end take the ghost text,
// esc closes a menu, and ctrl+c quits. A click on a field opens its menu,
// and one on an option picks it.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control/dropdown"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings. The fields take text, so quitting is a
// priority chord.
type keys struct{ Quit key.Binding }

func defaultKeys() keys {
	return keys{Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority()}
}

var _ = key.Register(defaultKeys())

// svc is the detail of a service that runs all the time.
const svc = "svc"

// services are what can be deployed. Their values label them.
var services = []dropdown.Option[string]{
	{Value: "checkout-api", Detail: svc},
	{Value: "billing-worker", Detail: "job"},
	{Value: "kube-bench", Detail: "job"},
	{Value: "k8s-bundle-ctl", Detail: svc},
	{Value: "search-indexer", Detail: svc},
	{Value: "notifier", Detail: svc},
	{Value: "ledger-sync", Detail: "cron"},
	{Value: "payments-gateway", Detail: svc},
	{Value: "legacy-proxy", Disabled: true, Why: "retired"},
}

// images are what the registry has.
var images = []string{
	"nginx:1.27-alpine", "nginx:1.26", "postgres:16-alpine", "postgres:15",
	"redis:7.4", "golang:1.25", "node:22-slim", "python:3.13-slim",
	"grafana/grafana:11.3", "prom/prometheus:v3.0",
}

// errPrivate is what the registry says to a search of its private images.
var errPrivate = errors.New("registry: private images need a login")

// search is the registry's search, which takes a moment, unless what's
// typed changes first.
func search(ctx context.Context, q string) ([]dropdown.Option[string], error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(450 * time.Millisecond):
	}
	if strings.HasPrefix(q, "private/") {
		return nil, errPrivate
	}
	var out []dropdown.Option[string]
	for _, img := range images {
		if strings.Contains(img, q) {
			out = append(out, dropdown.Option[string]{Value: img, Detail: "registry"})
		}
	}
	return out, nil
}

// branches are those the branch field completes.
var branches = []dropdown.Option[string]{
	{Value: "main"}, {Value: "feat/petals"}, {Value: "feat/combo"}, {Value: "fix/menu-width"},
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	service, image, branch *dropdown.Combo[string]
	bar                    *help.Bar
	last                   string
}

func newModel() *model {
	t := theme.New(tint.TintCatppuccinMocha, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "type to narrow"}
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(t)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{Style: t.On(style.Overlay).Fill().Padding(0, 1)}),
	)

	m.service = m.newCombo("service", "Service", services...).Placeholder("Search services").
		Recent(3).SetRecent(services[0], services[4])
	// A service that isn't one of them is added, and picked.
	m.service.OnCreate(func(msg dropdown.CreateMsg) tea.Cmd {
		o := dropdown.Option[string]{Value: msg.Text, Detail: "new"}
		m.service.SetOptions(append(m.service.Options(), o)...).SetValue(o.Value)
		m.last = "service: created " + msg.Text
		return nil
	})

	m.image = m.newCombo("image", "Image").Placeholder("nginx:latest").Strict(false).
		Load(search).LoadDelay(150 * time.Millisecond).LoadingText("searching registry…")

	m.branch = m.newCombo("branch", "Branch", branches...).Placeholder("main").Strict(false).GhostOnly(true)

	m.bar = help.NewBar(m.ui).StylesFunc(func() help.BarStyles { return help.DefaultBarStyles(m.theme.Scope) })
	m.service.Focus()
	return m
}

// newCombo returns a combo of opts with ID id, labeled label, which takes
// the model's focus and says what it did.
func (m *model) newCombo(id bloom.ID, label string, opts ...dropdown.Option[string]) *dropdown.Combo[string] {
	return dropdown.NewCombo(opts...).SetID(id).Label(label).FocusFrom(&m.focus).
		StylesFunc(func() dropdown.ComboStyles {
			return dropdown.ComboStylesFor(m.theme.On(style.Surface), dropdown.Boxed)
		}).
		OnChange(func(msg dropdown.ChangeMsg[string]) tea.Cmd {
			switch {
			case msg.Text == "":
				m.last = string(id) + ": cleared"
			case msg.Index < 0 && msg.Value == "":
				m.last = fmt.Sprintf("%s: took %q", id, msg.Text)
			default:
				m.last = fmt.Sprintf("%s: picked %s", id, msg.Value)
			}
			return nil
		})
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	rest := msg
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
		rest = nil
	}
	// Root.Key gave the combos their keys. They're given every other
	// message, or nil for a key, so they see the focus leave, and get the
	// options they load, and the text the terminal pastes.
	for _, c := range []*dropdown.Combo[string]{m.service, m.image, m.branch} {
		cmd, _ := c.Update(rest, m.ui.Frame())
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "combobox"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	t := m.theme
	panel := t.On(style.Surface)
	note := func(s string) bloom.Child { return bloom.Text(s).Style(panel.Subtle().Italic(true)) }
	form := bloom.Box(panel.Fill().Padding(1, 3), bloom.Column(
		bloom.Text("Deploy").Style(panel.ToneText(style.Primary).Bold(true)),
		note("strict · fuzzy · recent first · create"),
		m.service,
		note("free text · searched as you type"),
		m.image,
		note("ghost only · tab or → takes it"),
		m.branch,
	).Gap(0))
	footer := bloom.Row(
		bloom.Auto(bloom.Text(" "+m.last+" ·").Style(t.Muted().Italic(true))).Min(12),
		bloom.Fill(m.bar),
	).Gap(1)
	return bloom.Box(t.Fill(), bloom.Column(
		bloom.Fill(bloom.Centered(bloom.Row(bloom.Fixed(46, form)))),
		bloom.Fixed(1, footer),
	)).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
