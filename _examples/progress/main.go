// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command progress is a tour of the feedback petal's progress bars.
// It shows:
//
//   - a download, with its rate, the time left, and a glint passing over it
//   - a gradient across the finished part, drawn in half cells, and a
//     gradient across the whole bar
//   - a bar with the percent drawn inside it
//   - segments for the steps of a deploy
//   - a thin line
//   - a bar whose total isn't known at first, which sweeps until it is
//   - disks colored by how full they are
//
// Each bar springs to its new value as the work advances, and its edge moves
// in eighths of a cell. The bars have no labels of their own, so the tour
// puts labels in a column before them, to line the bars up.
//
// m steps the motion down from full to reduced to off, then back to full.
// With reduced motion, the bars jump to each value, and the sweep stands
// still and breathes. With motion off, the sweep is still. The line at the
// bottom shows the keys that work now, listed by the help petal.
//
// Keys: r runs it all again, m changes the motion, and q or ctrl+c quits.
package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Restart, Motion, Quit, Exit key.Binding
}

func defaultKeys() keys {
	return keys{
		Restart: key.New("app.restart", "run again", "r"),
		Motion:  key.New("app.motion", "motion", "m"),
		Quit:    key.New("app.quit", "quit", "q"),
		Exit:    key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// every is how often the work advances.
const every = 200 * time.Millisecond

// tickMsg advances the work. run is the run that the tick belongs to.
type tickMsg struct{ run int }

// The work that the bars follow, each at its own pace.
const (
	downloadSize = 160e6 // bytes
	deploySteps  = 10
	resolveAfter = 3 * time.Second // how long the total takes to be known
	packages     = 140
)

// disks are the disks, with how full each one starts and how much it fills
// per tick, as fractions from 0 to 1.
var disks = []struct {
	name        string
	from, speed float64
}{
	{"/", 0.38, 0.002},
	{"/home", 0.62, 0.005},
	{"/var", 0.8, 0.003},
}

type model struct {
	ui    *bloom.Root
	theme *style.Theme
	keys  keys

	download, gradient, heat, inside, deploy, line, resolve *feedback.Progress
	disks                                                   []*feedback.Progress
	all                                                     []*feedback.Progress

	run    int // the current run, so that ticks of an older run are dropped
	ticks  int // ticks of the run so far
	motion anim.MotionLevel
	bar    *help.Bar
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithTheme(t), bloom.WithTooltips(bloom.Tooltips{}))

	m.download = m.add().Glint(true).Total(downloadSize).Unit(feedback.Bytes).
		Readouts(feedback.Percent | feedback.Rate | feedback.ETA)
	m.gradient = m.add().Tone(style.Primary, style.Secondary)
	m.heat = m.add().Tone(style.Success, style.Warning, style.Danger).Across(true)
	m.inside = m.add().Inside(true).Readouts(feedback.Percent | feedback.Elapsed)
	m.deploy = m.add().Bar(feedback.SegmentBar).Tone(style.Success).
		Total(deploySteps).Readouts(feedback.Count)
	m.line = m.add().Bar(feedback.LineBar).Tone(style.Info)
	m.resolve = m.add().Tone(style.Secondary, style.Primary).
		Readouts(feedback.Count | feedback.Elapsed)
	for range disks {
		m.disks = append(m.disks, m.add().Thresholds(0.7, 0.9))
	}

	m.bar = help.NewBar(m.ui)
	return m
}

// add returns a new progress bar, which m updates.
func (m *model) add() *feedback.Progress {
	p := feedback.NewProgress()
	m.all = append(m.all, p)
	return p
}

// Init starts the work.
func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), m.restart()) }

// restart runs the work again from the start.
func (m *model) restart() tea.Cmd {
	m.run++
	m.ticks = 0
	cmds := make([]tea.Cmd, 0, len(m.all)+1)
	m.resolve.Total(0)
	for _, p := range m.all {
		p.Set(0)
	}
	for i, d := range disks {
		m.disks[i].Set(d.from)
	}
	for _, p := range m.all {
		cmds = append(cmds, p.Start())
	}
	return tea.Batch(append(cmds, m.tick())...)
}

func (m *model) tick() tea.Cmd {
	msg := tickMsg{run: m.run}
	return tea.Tick(every, func(time.Time) tea.Msg { return msg })
}

// step advances the work by one tick.
func (m *model) step() tea.Cmd {
	m.ticks++
	n := float64(m.ticks)
	at := time.Duration(m.ticks) * every
	cmds := make([]tea.Cmd, 0, len(m.all)+1)

	// The download's speed rises and falls, as a real one's does.
	speed := 9e6 + 6e6*math.Sin(n/7)
	// The other bars advance at their own paces. Each change is a step, so
	// the springs are visible.
	cmds = append(cmds,
		m.download.Add(speed*every.Seconds()),
		m.gradient.To(math.Min(n/90, 1)),
		m.heat.To(0.5+0.45*math.Sin(n/12)),
		m.inside.To(math.Min(n/70, 1)),
		m.line.To(math.Min(n/120, 1)),
	)
	if m.ticks%6 == 0 {
		cmds = append(cmds, m.deploy.Add(1))
	}
	// The bar sweeps until its total is known, which takes a while.
	switch {
	case at >= resolveAfter && !m.resolve.Known():
		m.resolve.Total(packages)
		fallthrough
	case m.resolve.Known():
		cmds = append(cmds, m.resolve.Add(2))
	default:
		m.resolve.Set(m.resolve.Value() + 3) // the packages found so far
	}
	for i, d := range disks {
		cmds = append(cmds, m.disks[i].To(math.Min(d.from+d.speed*n, 1)))
	}
	return tea.Batch(append(cmds, m.tick())...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tickMsg:
		if msg.run != m.run {
			return m, cmd
		}
		return m, tea.Batch(cmd, m.step())
	}
	// Pass everything else to the bars, for the frames of their springs and
	// their other animations.
	for _, p := range m.all {
		if pcmd, used := p.Update(msg); used {
			cmd = tea.Batch(cmd, pcmd)
		}
	}
	return m, cmd
}

// cycleMotion steps the program's motion down from full to reduced to off,
// then back to full.
func (m *model) cycleMotion() tea.Cmd {
	m.motion = (m.motion + 1) % (anim.Off + 1)
	anim.SetMotion(m.motion)
	return nil
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

func (m *model) layout() bloom.Child {
	sc := m.theme.Scope
	rows := make([]bloom.Child, 0, 20)
	caption := func(s string) {
		rows = append(rows, bloom.Fixed(1, bloom.Text(s).Style(sc.Subtle().Italic(true))))
	}
	// bar adds a row with a bar after its label. The labels have a column of
	// their own, so that the bars line up.
	bar := func(label string, p *feedback.Progress) {
		rows = append(rows, bloom.Fixed(1, bloom.Row(
			bloom.Fixed(12, bloom.Text(label).Style(sc.Muted()).Truncate()),
			bloom.Fill(p),
		).Gap(1)))
	}
	caption("a download, with its rate, the time left, and a glint")
	bar("bloom.tar.gz", m.download)
	caption("gradients: across what's done, in half cells, and across the bar")
	bar("assets", m.gradient)
	bar("cpu", m.heat)
	caption("the percent inside, and the time spent")
	bar("building", m.inside)
	caption(fmt.Sprintf("segments: a deploy of %d steps", deploySteps))
	bar("deploying", m.deploy)
	caption("a thin line")
	bar("indexing", m.line)
	caption("a total not known yet, which sweeps until it is")
	bar("resolving", m.resolve)
	caption("disks, colored by how full they are")
	for i, d := range m.disks {
		bar(disks[i].name, d)
	}

	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), bloom.Row(
			bloom.Grow(1, bloom.Column(rows...)).Max(72),
		))),
		bloom.Fixed(1, bloom.Row(
			bloom.Auto(bloom.Text(" motion: "+m.motion.String()+" ·").Style(sc.Muted())),
			bloom.Fill(m.bar),
		).Gap(1)),
	).Keys(
		key.Do(m.keys.Restart, m.restart),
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
