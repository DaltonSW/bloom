// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command fig-display is a tour of the fig petal's displays: text in large
// letters and digits. It shows:
//
//   - a title, whose letters are revealed one after another
//   - a clock, an uptime and a count of requests, whose digits roll over as
//     they change
//   - the same word in less and less space, which steps down from large
//     letters to plain text
//   - a deploy with a wave of light passing over it, and a sign that flickers
//
// Change the look and the light of the title to compare them. m steps the
// motion down from full to reduced to off, then back to full. With reduced
// motion, letters only fade, and the light is still. With motion off, nothing
// moves. The line at the bottom shows the keys that work now, listed by the
// help petal.
//
// Keys: v changes the title's look, l its light, r reveals it again, m
// changes the motion, and q or ctrl+c quits.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/media/fig"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Look, Light, Reveal, Motion, Quit, Exit key.Binding
}

func defaultKeys() keys {
	return keys{
		Look:   key.New("app.look", "look", "v"),
		Light:  key.New("app.light", "light", "l"),
		Reveal: key.New("app.reveal", "reveal", "r"),
		Motion: key.New("app.motion", "motion", "m"),
		Quit:   key.New("app.quit", "quit", "q"),
		Exit:   key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// opened is the time the clock starts at. The hour rolls over soon after.
var opened = time.Date(2026, 11, 8, 12, 59, 56, 0, time.UTC)

// widths are the widths of the boxes that show the same word.
var widths = []int{30, 19, 11, 7}

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

type model struct {
	ui    *bloom.Root
	theme *style.Theme
	keys  keys
	bar   *help.Bar

	title, clock, uptime, requests, deploying, sign *fig.Display
	all                                             []*fig.Display

	look  fig.Look
	light fig.Light
	ticks int
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), light: fig.Shine}
	m.ui = bloom.New(bloom.WithTheme(t))
	m.title = m.add("bloom").Tone(style.Primary, style.Secondary, style.Danger).Light(m.light)
	m.clock = m.add(opened.Format(time.TimeOnly)).Look(fig.Segment).Tone(style.Info)
	m.uptime = m.add("99.98%").Look(fig.Segment).Tone(style.Success)
	m.requests = m.add("9985").Tone(style.Warning, style.Danger)
	m.deploying = m.add("deploying").Look(fig.SmallCaps).Tone(style.Primary, style.Info).Light(fig.Wave)
	m.sign = m.add("open").Look(fig.Outline).Tone(style.Danger).Light(fig.Flicker)
	m.bar = help.NewBar(m.ui)
	return m
}

// add returns a new display of text, which m updates.
func (m *model) add(text string) *fig.Display {
	d := fig.NewDisplay(text)
	m.all = append(m.all, d)
	return d
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.ui.Init(), m.title.Reveal(), m.start(), tick())
}

// start starts the light of every display that has one.
func (m *model) start() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.all))
	for _, d := range m.all {
		cmds = append(cmds, d.Start())
	}
	return tea.Batch(cmds...)
}

// step moves the clock and the counters on by a second.
func (m *model) step() tea.Cmd {
	m.ticks++
	cmds := []tea.Cmd{
		tick(),
		m.clock.To(opened.Add(time.Duration(m.ticks) * time.Second).Format(time.TimeOnly)),
		m.requests.To(strconv.Itoa(9985 + 7*m.ticks)),
	}
	if m.ticks%4 == 0 {
		cmds = append(cmds, m.uptime.To(fmt.Sprintf("99.9%d%%", 8-m.ticks/4%3)))
	}
	return tea.Batch(cmds...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	if _, ok := msg.(tickMsg); ok {
		cmds = append(cmds, m.step())
	}
	for _, d := range m.all {
		cmd, _ := d.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) nextLook() tea.Cmd {
	m.look = (m.look + 1) % (fig.SmallCaps + 1)
	m.title.Look(m.look)
	return nil
}

func (m *model) nextLight() tea.Cmd {
	m.light = (m.light + 1) % (fig.Flicker + 1)
	return m.title.Light(m.light).Start()
}

// cycleMotion steps the program's motion down from full to reduced to off,
// then back to full, where the lights start again.
func (m *model) cycleMotion() tea.Cmd {
	anim.SetMotion((anim.Motion() + 1) % (anim.Off + 1))
	return m.start()
}

func (m *model) View() tea.View { return m.ui.View(m.layout()) }

// card returns a box around child, with a title on its border.
func (m *model) card(title string, child bloom.Child) bloom.BoxNode {
	return bloom.Box(m.theme.Box(style.Idle).Padding(0, 1), child).
		Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(m.theme.Muted()))
}

func (m *model) layout() bloom.Child {
	fits := make([]bloom.Child, len(widths))
	for i, w := range widths {
		// These never change, so they needn't be kept or updated.
		word := fig.NewDisplay("Bloom").Tone(style.Secondary, style.Primary)
		fits[i] = bloom.Fixed(w+4, m.card(strconv.Itoa(w)+" cells", bloom.Centered(word)))
	}
	page := bloom.Column(
		bloom.Fixed(6, bloom.Centered(m.title)),
		bloom.Fixed(1, bloom.Space()),
		bloom.Fixed(7, bloom.Row(
			bloom.Fill(m.card("clock", bloom.Centered(m.clock))),
			bloom.Fill(m.card("uptime", bloom.Centered(m.uptime))),
			bloom.Fill(m.card("requests", bloom.Centered(m.requests))),
		).Gap(1)),
		bloom.Fixed(7, bloom.Row(fits...).Gap(1)),
		bloom.Fixed(6, bloom.Row(
			bloom.Fill(bloom.Centered(m.deploying)),
			bloom.Fill(bloom.Centered(m.sign)),
		)),
	)
	state := fmt.Sprintf(" %v · %v · motion: %v ·", m.look, m.light, anim.Motion())
	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), page)),
		bloom.Fixed(1, bloom.Row(
			bloom.Auto(bloom.Text(state).Style(m.theme.Muted())),
			bloom.Fill(m.bar),
		).Gap(1)),
	).Keys(
		key.Do(m.keys.Look, m.nextLook),
		key.Do(m.keys.Light, m.nextLight),
		key.Do(m.keys.Reveal, m.title.Reveal),
		key.Do(m.keys.Motion, m.cycleMotion),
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
