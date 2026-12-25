// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command table-views draws a table the program's own way, from the parts
// the table petal gives it. One table of services, with its sort, its filter
// and its cursor, is shown as either of two views: rows that open, each a
// line with its details under it once it's opened, or cards, under a line
// of what to sort them by.
//
// For the table's own look, see the table example.
//
// Keys: the arrows (or j and k) move, enter or a click opens a service and
// closes it, s sorts, / filters, v changes the view, and q quits.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection/table"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	View, Quit, Exit key.Binding
}

func defaultKeys() keys {
	return keys{
		View: key.New("app.view", "view", "v"),
		Quit: key.New("app.quit", "quit", "q"),
		Exit: key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// service is a row of the table.
type service struct {
	name, status, region string
	cpu                  int
	owner, image, note   string
}

const (
	running = "running"
	euWest  = "eu-west"
)

var services = []*service{
	{"api-gateway", running, euWest, 62, "mara", "gateway:2.4.1", "12 of 12 replicas ready"},
	{"auth", running, "us-east", 34, "joel", "auth:3.0.2", "6 of 6 replicas ready"},
	{"billing", "degraded", euWest, 91, "priya", "billing:1.2.7", "restarted 4 times in the last hour"},
	{"search-index", "deploying", "ap-south", 48, "tomas", "search:5.4.0", "rolling out, 2 of 3 replicas ready"},
	{"notifier", "stopped", "us-east", 0, "joel", "notifier:2.1.0", "stopped by joel, 3 days ago"},
	{"ledger-sync", running, euWest, 12, "priya", "ledger:0.8.3", "last synced 4 minutes ago"},
	{"payments", running, "us-west", 27, "amara", "payments:1.3.0", "2 of 2 replicas ready"},
}

func statusTone(s *service) style.Tone {
	switch s.status {
	case running:
		return style.Success
	case "degraded":
		return style.Warning
	case "deploying":
		return style.Info
	}
	return style.Neutral
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	table *table.Model[*service]
	bar   *help.Bar
	cards bool
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(t)), bloom.WithFocus(&m.focus))
	m.table = table.New(
		table.NewColumn("NAME", func(s *service) string { return s.name }).Sortable().Grow(1),
		table.NewColumn("STATUS", func(s *service) string { return s.status }).Sortable().Tone(statusTone),
		table.NewColumn("REGION", func(s *service) string { return s.region }).Sortable().Collapse(1),
		table.NewColumn("CPU", func(s *service) string { return strconv.Itoa(s.cpu) + "%" }).
			Align(lipgloss.Right).Sort(func(a, b *service) int { return a.cpu - b.cpu }),
	).Key(func(s *service) string { return s.name }).SetRows(services).
		FocusFrom(&m.focus).
		Detail(m.details).Open(services[0].name, true).
		OnActivate(func(e table.Event[*service]) tea.Cmd { return m.table.ToggleOpen(e.Key) })
	m.table.Focus()
	m.bar = help.NewBar(m.ui).StylesFunc(func() help.BarStyles { return help.DefaultBarStyles(t.Scope) })
	return m
}

// view lays the table out: a head of the view's own over the rows, each
// drawn by row, with the filter's line above them while it's open.
func (m *model) view(ctx bloom.Context) bloom.Child {
	sz := table.Sizes{Gutter: 2, Gap: 3, Sort: 2}
	head, row := m.titles, m.line
	if m.cards {
		sz = table.Sizes{Stacked: true}
		head, row = m.sorts, m.card
	}
	p := m.table.Parts(ctx, sz)

	lines := []bloom.Child{bloom.Fixed(2, head(p))}
	if filter := p.Filter(); filter != nil {
		lines = append(lines, bloom.Fixed(2, filter))
	}
	rows := p.Rows(func(r table.Row[*service]) bloom.Child { return row(p, r) })
	if rows == nil {
		rows = bloom.Text("No services match").Style(m.scope().Muted())
	}
	return p.Box(lipgloss.NewStyle(), bloom.Column(append(lines, bloom.Fill(rows))...))
}

// titles is the head of the rows that open: each column's title, over it,
// which a click sorts by.
func (m *model) titles(p *table.Parts[*service]) bloom.Child {
	return p.Line(nil, nil, func(h table.Header[*service]) bloom.Child {
		return m.title(h, h.Align)
	})
}

// sorts is the head of the cards, which have no columns to put titles
// over: what they can be sorted by, side by side.
func (m *model) sorts(p *table.Parts[*service]) bloom.Child {
	kids := []bloom.Child{bloom.Text("Sort by").Style(m.scope().Muted()).Truncate()}
	for _, h := range p.Headers {
		kids = append(kids, m.title(h, lipgloss.Left))
	}
	return bloom.Row(append(kids, bloom.Space())...).Gap(2)
}

// title is what a click sorts by column h with, and the way it's sorted.
func (m *model) title(h table.Header[*service], align lipgloss.Position) bloom.Child {
	text, ts := strings.ToLower(h.Title), m.scope().Subtle()
	if h.Sorted {
		ts = m.scope().ToneText(style.Primary).Bold(true)
		text += map[bool]string{false: " ↑", true: " ↓"}[h.Desc]
	}
	return bloom.Text(text).Style(ts.Align(align)).HoverStyle(m.scope().Text().Align(align)).Truncate().On(h.Handlers()...)
}

// line is a row that opens: its values, each under its title, and once it's
// opened, its details under them.
func (m *model) line(p *table.Parts[*service], r table.Row[*service]) bloom.Child {
	arrow := "▸"
	if r.Open {
		arrow = "▾"
	}
	line := p.Line(bloom.Text(arrow).Style(m.edge(r)), nil, func(h table.Header[*service]) bloom.Child {
		return bloom.Text(r.Cell(h.Column).Value).Style(m.ink(r, h.Column).Align(h.Align)).Truncate()
	})
	if !r.Open {
		return line
	}
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(m.edge(r).GetForeground()).PaddingLeft(1).MarginBottom(1)
	return bloom.Column(bloom.Fixed(1, line), bloom.Auto(bloom.Box(box, r.Detail())))
}

// details is what a service shows once it's opened, in either view.
func (m *model) details(s *service) bloom.Child {
	sc := m.scope()
	var lines []string
	for _, f := range [][2]string{{"owner", s.owner}, {"image", s.image}, {"note", s.note}} {
		lines = append(lines, sc.Muted().Width(8).Render(f[0])+sc.Text().Render(f[1]))
	}
	return bloom.Text(strings.Join(lines, "\n")).NoWrap()
}

// card is a service as a card: its name and status, and under them, the
// rest of it, with its details once it's opened.
func (m *model) card(_ *table.Parts[*service], r table.Row[*service]) bloom.Child {
	const name, status, region, cpu = 0, 1, 2, 3
	value := func(c int) bloom.Child {
		return bloom.Text(r.Cell(c).Value).Style(m.ink(r, c)).Truncate()
	}
	muted := m.scope().Muted()
	lines := []bloom.Child{
		bloom.Fixed(1, bloom.Row(bloom.Fill(value(name)), bloom.Auto(value(status)))),
		bloom.Fixed(1, bloom.Row(
			bloom.Auto(value(region)), bloom.Fill(bloom.Text(" · "+r.Row.owner).Style(muted)), bloom.Auto(value(cpu)),
		)),
	}
	if r.Open {
		lines = append(lines, bloom.Fixed(1, nil), bloom.Auto(r.Detail()))
	}
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(m.edge(r).GetForeground()).Padding(0, 1)
	return bloom.Box(box, bloom.Column(lines...))
}

// edge is the lines around row r, brighter under the cursor.
func (m *model) edge(r table.Row[*service]) lipgloss.Style {
	if r.Cursor {
		return m.scope().ToneText(style.Primary)
	}
	return m.scope().Line()
}

// ink is the text of row r's value in column c: in its tone, if it has one,
// and its name bold under the cursor and the pointer.
func (m *model) ink(r table.Row[*service], c int) lipgloss.Style {
	if tone, ok := r.Cell(c).Tone(); ok {
		return m.scope().ToneText(tone)
	}
	if c > 0 {
		return m.scope().Muted()
	}
	return m.scope().Text().Bold(r.Cursor || r.Hovered)
}

func (m *model) scope() style.Scope { return m.theme.On(style.Surface) }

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
	tcmd, _ := m.table.Update(msg, m.ui.Frame()) // text pasted into the filter
	return m, tea.Batch(cmd, tcmd)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "table-views"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	body := bloom.Box(m.scope().Fill().Padding(1, 2), bloom.LayoutFunc(m.view))
	return bloom.Box(m.theme.Fill(), bloom.Column(bloom.Fill(body), bloom.Fixed(1, m.bar))).ID("app").Keys(
		key.Do(m.keys.View, func() tea.Cmd { m.cards = !m.cards; return nil }),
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
