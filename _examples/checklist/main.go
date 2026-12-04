// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command checklist is a tour of the feedback petal's checklists: steps that
// run in the open, each showing where it stands, how long it took, and what
// it printed. Two pipelines run side by side, one after another, step by
// step: CI, whose tests are sub-steps, each printing as it runs, and a
// release, whose compile fails, which stops it there: the steps yet to run
// are skipped, and what's done stays done, with why it failed under the step
// that did. One of CI's tests passes with a warning, which doesn't stop it.
//
// Installing writes a progress meter to its step's output, as a writer,
// which starts its line over as it goes, as a terminal shows one.
//
// Tab moves between the two, and the arrows between their steps. Enter, or
// a click on a step, shows what it printed, scrolled to its end, or hides
// it; the wheel, a drag of its scrollbar, and page up and down scroll it.
// On a step with sub-steps, enter shows or hides them, which a step that's
// done folds away. v changes the look: boxed, a tree, or plain. m steps the
// motion down, from full to reduced, where the spinners breathe, to off,
// where they're still, and back.
//
// Keys: tab, the arrows, enter, page up and down, r runs them again, v
// changes the look, m the motion, and q or ctrl+c quits.
package main

import (
	"errors"
	"fmt"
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
	Restart, Look, Motion, Quit, Exit key.Binding
}

func defaultKeys() keys {
	return keys{
		Restart: key.New("app.restart", "run again", "r"),
		Look:    key.New("app.look", "look", "v"),
		Motion:  key.New("app.motion", "motion", "m"),
		Quit:    key.New("app.quit", "quit", "q"),
		Exit:    key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// every is how often a step moves on: prints its next line, or finishes.
const every = 150 * time.Millisecond

// task is what a step does, as the tour plays it: how long it takes, the
// lines it prints along the way, or a progress meter, written to its output
// as a terminal shows one, and why it fails, or what it warns of, if it
// does.
type task struct {
	takes time.Duration
	lines []string
	meter string
	fails string
	warns string
}

// pipeline is a checklist, and the tasks of its steps, by key.
type pipeline struct {
	list  *feedback.Checklist
	tasks map[string]task
	ran   time.Duration // how long the step running has run
	shown int           // how many of its lines it has printed
}

// tickMsg moves the pipelines of run on.
type tickMsg struct{ run int }

func ci() *pipeline {
	return &pipeline{
		list: feedback.NewChecklist(
			feedback.Step{Key: "checkout", Label: "Checkout"},
			feedback.Step{Key: "install", Label: "Install dependencies"},
			feedback.Step{Key: "test", Label: "Run tests", Steps: []feedback.Step{
				{Key: "test/layer", Label: "bloom/layer"},
				{Key: "test/focus", Label: "bloom/focus"},
				{Key: "test/fx", Label: "bloom/fx"},
			}},
			feedback.Step{Key: "publish", Label: "Publish"},
		).Title("CI").SetID("ci"),
		tasks: map[string]task{
			"checkout": {takes: 600 * time.Millisecond, lines: []string{"Fetching origin", "HEAD is now at 0e62bb8"}},
			"install":  {takes: 2400 * time.Millisecond, meter: "go: downloading modules"},
			"test/layer": {takes: 1500 * time.Millisecond, lines: []string{
				"=== RUN   TestLayerOrder", "--- PASS: TestLayerOrder (0.01s)",
				"=== RUN   TestLayerClip", "--- PASS: TestLayerClip (0.00s)",
			}},
			"test/focus": {takes: 3600 * time.Millisecond, lines: focusTests()},
			"test/fx": {takes: 1800 * time.Millisecond, lines: []string{
				"=== RUN   TestChase", "--- PASS: TestChase (0.03s)", "=== RUN   TestSixel", "--- SKIP: TestSixel (0.00s)",
			}, warns: "1 skipped: TestSixel needs a sixel terminal"},
			"publish": {takes: 1200 * time.Millisecond, lines: []string{"pushing bloom v0.1.0", "published"}},
		},
	}
}

// focusTests is what the focus tests print: more than shows, expanded,
// which scrolls.
func focusTests() []string {
	lines := []string{"=== RUN   TestFocusRing"}
	for _, name := range []string{"wraps", "skips", "nested", "blur", "click", "keys", "tab", "trap", "restore"} {
		lines = append(lines, "=== RUN   TestFocusRing/"+name, "    --- PASS: TestFocusRing/"+name+" (0.00s)")
	}
	return append(lines, "--- PASS: TestFocusRing (0.02s)")
}

func release() *pipeline {
	return &pipeline{
		list: feedback.NewChecklist(
			feedback.Step{Key: "lint", Label: "Lint"},
			feedback.Step{Key: "compile", Label: "Compile"},
			feedback.Step{Key: "test", Label: "Test", Steps: []feedback.Step{
				{Key: "test/unit", Label: "Unit"},
				{Key: "test/race", Label: "Race"},
			}},
			feedback.Step{Key: "push", Label: "Publish"},
		).Title("Release").SetID("release"),
		tasks: map[string]task{
			"lint": {takes: 1800 * time.Millisecond, lines: []string{"golangci-lint run ./...", "0 issues."}},
			"compile": {
				takes: 2100 * time.Millisecond,
				lines: []string{"go build ./...", "# bloomfx.dev/bloom"},
				fails: "layer.go:88: undefined: Anchor",
			},
		},
	}
}

// start starts p's next step, if it has one.
func (p *pipeline) start() tea.Cmd {
	k, ok := p.list.Next()
	if !ok {
		return nil
	}
	p.ran, p.shown = 0, 0
	return p.list.Start(k)
}

// step moves the step running on by a tick: it prints its next line, as
// its lines are spread over the time it takes, and once that's up, it
// finishes, or fails, and the next starts.
func (p *pipeline) step() tea.Cmd {
	k, ok := p.running()
	if !ok {
		return nil
	}
	t := p.tasks[k]
	p.ran += every
	if t.meter != "" {
		// Written to the step's output, as a writer: each tick starts the
		// line over, as a terminal shows a progress meter.
		fmt.Fprintf(p.list.Output(k), "\r%s %3d%%", t.meter, min(p.ran*100/t.takes, 100))
		if p.ran >= t.takes {
			fmt.Fprintln(p.list.Output(k))
		}
	}
	for p.shown < len(t.lines) && time.Duration(p.shown+1)*t.takes/time.Duration(len(t.lines)+1) <= p.ran {
		p.list.Print(k, t.lines[p.shown])
		p.shown++
	}
	if p.ran < t.takes {
		return nil
	}
	switch {
	case t.fails != "":
		p.list.Fail(k, errors.New(t.fails))
		return nil
	case t.warns != "":
		p.list.Warn(k, t.warns)
	default:
		p.list.Done(k)
	}
	return p.start()
}

// running returns the key of the step running.
func (p *pipeline) running() (string, bool) {
	for k := range p.tasks {
		if p.list.State(k) == feedback.StepRunning {
			return k, true
		}
	}
	return "", false
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	pipes  []*pipeline
	run    int // the run, so a tick of an old one is dropped
	look   feedback.ChecklistLook
	motion anim.MotionLevel
	bar    *help.Bar
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), look: feedback.ChecklistBoxed}
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(t)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{Style: t.On(style.Overlay).Fill().Padding(0, 1)}),
	)
	m.pipes = []*pipeline{ci(), release()}
	for _, p := range m.pipes {
		p.list.FocusFrom(&m.focus).StylesFunc(func() feedback.ChecklistStyles {
			st := feedback.ChecklistStylesFor(m.theme.Scope, m.look)
			st.Open = 8 // what a step printed, expanded, scrolls past 8 rows
			return st
		})
	}
	m.focus.Set(m.pipes[0].list.ID())
	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(t.Scope))
	return m
}

// Init runs the pipelines. It doesn't return the root's Init, which asks
// the terminal for its colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return m.restart() }

// restart runs the pipelines again from the start.
func (m *model) restart() tea.Cmd {
	m.run++
	cmds := make([]tea.Cmd, 0, len(m.pipes)+1)
	for _, p := range m.pipes {
		p.list.Reset()
		cmds = append(cmds, p.start())
	}
	return tea.Batch(append(cmds, m.tick())...)
}

func (m *model) tick() tea.Cmd {
	msg := tickMsg{run: m.run}
	return tea.Tick(every, func(time.Time) tea.Msg { return msg })
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case tickMsg:
		if msg.run != m.run {
			return m, cmd
		}
		cmds := []tea.Cmd{cmd, m.tick()}
		for _, p := range m.pipes {
			cmds = append(cmds, p.step())
		}
		return m, tea.Batch(cmds...)
	}
	// The rest go to the checklists: their beats.
	for _, p := range m.pipes {
		if pcmd, used := p.list.Update(msg); used {
			cmd = tea.Batch(cmd, pcmd)
		}
	}
	return m, cmd
}

// cycleLook changes the checklists' look: boxed, a tree, then plain.
func (m *model) cycleLook() tea.Cmd {
	m.look = [...]feedback.ChecklistLook{
		feedback.ChecklistBoxed: feedback.ChecklistTree,
		feedback.ChecklistTree:  feedback.ChecklistPlain,
		feedback.ChecklistPlain: feedback.ChecklistBoxed,
	}[m.look]
	return nil
}

// cycleMotion steps the program's motion down, from full to reduced to
// off, and back to full.
func (m *model) cycleMotion() tea.Cmd {
	m.motion = (m.motion + 1) % (anim.Off + 1)
	anim.SetMotion(m.motion)
	return nil
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	sc := m.theme.Scope
	panes := make([]bloom.Child, 0, len(m.pipes))
	for _, p := range m.pipes {
		panes = append(panes, bloom.Grow(1, bloom.Column(bloom.Auto(p.list))).Max(46))
	}
	look := [...]string{"plain", "tree", "boxed"}[m.look]
	motion := [...]string{"full", "reduced", "off"}[m.motion]
	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), bloom.Column(
			bloom.Auto(bloom.Row(panes...).Gap(4)),
			bloom.Fixed(1, nil),
			bloom.Auto(bloom.Text("a failure stops the run, and a warning doesn't; what's done stays done").
				Style(sc.Subtle().Italic(true))),
		))),
		bloom.Fixed(1, bloom.Row(
			bloom.Auto(bloom.Text(" look: "+look+" · motion: "+motion+" ·").Style(sc.Muted())),
			bloom.Fill(m.bar),
		).Gap(1)),
	).Keys(
		key.Do(m.keys.Restart, m.restart),
		key.Do(m.keys.Look, m.cycleLook),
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
