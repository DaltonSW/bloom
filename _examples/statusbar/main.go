// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command statusbar is a tour of the status bar petal. The same segments are
// shown in each look, and once more in a bar whose width can be changed, to
// see them give way: a segment is cut, then switches to its short text, then
// is left out.
//
//   - The mode is a badge.
//   - The branch opens a list of branches, which floats next to the segment.
//   - A spinner and the number of tasks show while tasks run.
//   - The time the session has left turns to the warning tone when it's
//     short, and a click renews the session.
//
// The line at the bottom is a status bar too. It shows the keys that work now,
// listed by the help petal, and the time.
//
// Keys: i, v, and esc switch the mode; b opens the branches, where the arrows
// and enter pick one; t starts a task; r renews the session; left and right
// change the width of the narrow bar; q quits. A click on the mode switches
// it, and a click on the branch or the session's time does the same as its
// key.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/nav"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Insert, Visual, Normal, Branch, Task, Renew, Narrower, Wider, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Insert:   key.New("mode.insert", "insert", "i").WithGroup("mode"),
		Visual:   key.New("mode.visual", "visual", "v").WithGroup("mode"),
		Normal:   key.New("mode.normal", "normal", "esc").WithGroup("mode"),
		Branch:   key.New("app.branch", "branch", "b"),
		Task:     key.New("app.task", "task", "t"),
		Renew:    key.New("app.renew", "renew", "r"),
		Narrower: key.New("app.narrower", "narrower", "left").WithHelp("←").WithGroup("width"),
		Wider:    key.New("app.wider", "wider", "right").WithHelp("→").WithGroup("width"),
		Quit:     key.New("app.quit", "quit", "q", "ctrl+c").WithHelp("q").WithOrder(1).WithWeight(1),
	}
}

var _ = key.Register(defaultKeys())

// mode is the editor's mode, and the tone of its badge.
type mode struct {
	name, short string
	tone        style.Tone
}

var (
	normal = mode{"NORMAL", "N", style.Primary}
	insert = mode{"INSERT", "I", style.Success}
	visual = mode{"VISUAL", "V", style.Secondary}
)

const (
	// taskTakes is how long a task runs.
	taskTakes = 4 * time.Second
	// session is how long a session lasts once it's renewed. With less than
	// low left, its time is in the warning tone.
	session = 30*time.Minute + 30*time.Second
	low     = 5 * time.Minute
	// widest is the width the narrow bar starts at, and step is how much a
	// key changes it.
	widest, step = 80, 6
)

// taskDoneMsg says that a task has finished.
type taskDoneMsg struct{}

type model struct {
	ui    *bloom.Root
	theme *style.Theme
	focus bloom.Focus
	keys  keys

	bars   []*nav.StatusBar // one in each look
	narrow *nav.StatusBar
	width  int // the width of the narrow bar

	mode     mode
	branch   string
	branches *list.Model
	picker   *overlay.Float // holds the branches, next to the segment that opened it
	tasks    int            // how many tasks are running
	working  *feedback.Spinner
	ttl      *nav.Clock

	foot  *nav.StatusBar // the line at the bottom
	hints *help.Bar
	clock *nav.Clock
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{
		theme: t, keys: defaultKeys(), mode: normal, branch: "feat/status-bar", width: widest,
		narrow:  nav.NewStatusBar(),
		working: feedback.NewSpinner("").Tone(style.Info),
		ttl:     nav.NewCountdown(time.Now().Add(low - 30*time.Second)),
		foot:    nav.NewStatusBar(),
		clock:   nav.NewClock(),
	}
	m.ui = bloom.New(bloom.WithTheme(t), bloom.WithFocus(&m.focus), bloom.WithTooltips(bloom.Tooltips{}))
	for _, l := range nav.StatusBarLooks() {
		m.bars = append(m.bars, nav.NewStatusBar().Look(l))
	}
	m.hints = help.NewBar(m.ui)
	m.picker = overlay.New(m.ui, "").Side(bloom.Bottom, bloom.Start).Focus(&m.focus)
	m.branches = list.New(list.Strings("main", "feat/status-bar", "feat/tabs", "fix/focus")).
		FocusFrom(&m.focus).
		OnActivate(func(e list.Event) tea.Cmd {
			m.branch = e.Key
			return m.picker.Close()
		})
	return m
}

// fill puts the same segments in bar, whichever bar it is. id is the ID of
// its branch segment, which the list of branches opens next to.
func (m *model) fill(bar *nav.StatusBar, id bloom.ID) *nav.StatusBar {
	ttl := style.Neutral
	if m.ttl.Left() < low {
		ttl = style.Warning
	}
	return bar.Left(
		nav.Segment{
			Text: m.mode.name, Short: m.mode.short, Tone: m.mode.tone, Badge: true, Weight: 3,
			OnClick: m.nextMode, Tip: "Switch the mode",
		},
		nav.Segment{ID: id, Text: "⎇ " + m.branch, OnClick: func() tea.Cmd { return m.pick(id) }},
		nav.Segment{Text: "nav/statusbar.go", Short: "statusbar.go", MinWidth: 12, Weight: 2},
	).Center(
		nav.Segment{
			Child: m.working, Text: tasks(m.tasks), Short: strconv.Itoa(m.tasks),
			Tone: style.Info, Weight: 1, Hidden: m.tasks == 0,
		},
	).Right(
		nav.Segment{Text: "ttl " + m.ttl.Text(), Short: m.ttl.Text(), Tone: ttl, OnClick: m.renew, Tip: "Renew the session"},
		nav.Segment{Text: "Ln 142, Col 8", Short: "142:8", Weight: 2},
	)
}

// tasks says how many tasks are running.
func tasks(n int) string {
	if n == 1 {
		return "1 task"
	}
	return strconv.Itoa(n) + " tasks"
}

func (m *model) nextMode() tea.Cmd {
	m.mode = map[mode]mode{normal: insert, insert: visual, visual: normal}[m.mode]
	return nil
}

// pick opens the list of branches next to the segment with the given ID.
func (m *model) pick(id bloom.ID) tea.Cmd {
	m.branches.SetCursor(m.branch)
	return tea.Batch(m.picker.Anchor(id).Open(), m.branches.Focus())
}

// start starts a task. The spinner spins while any task runs.
func (m *model) start() tea.Cmd {
	m.tasks++
	done := tea.Tick(taskTakes, func(time.Time) tea.Msg { return taskDoneMsg{} })
	if m.tasks > 1 {
		return done
	}
	return tea.Batch(done, m.working.Start())
}

func (m *model) renew() tea.Cmd { return m.ttl.Until(time.Now().Add(session)).Start() }

func (m *model) resize(by int) tea.Cmd {
	m.width = min(max(m.width+by, 2), widest)
	return nil
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), m.clock.Start(), m.ttl.Start()) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	if _, ok := msg.(taskDoneMsg); ok {
		m.tasks--
		if m.tasks == 0 {
			m.working.Finish(feedback.Succeeded)
		}
	}
	spin, _ := m.working.Update(msg)
	ttl, _ := m.ttl.Update(msg)
	clock, _ := m.clock.Update(msg)
	picker, _ := m.picker.Update(msg, m.ui.Frame())
	return m, tea.Batch(cmd, spin, ttl, clock, picker)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.layout())
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

func (m *model) layout() bloom.Child {
	caption := func(s string) bloom.Child { return bloom.Text(s).Style(m.theme.Subtle().Italic(true)) }
	looks := nav.StatusBarLooks()
	rows := make([]bloom.Child, 0, 3*len(looks)+2)
	for i, l := range looks {
		id := bloom.ID("branch-" + l.String())
		rows = append(rows, caption(l.String()), m.fill(m.bars[i], id), bloom.Fixed(1, nil))
	}
	rows = append(rows,
		caption(fmt.Sprintf("in %d columns", m.width)),
		bloom.Row(bloom.Fixed(m.width, m.fill(m.narrow, "branch-narrow"))),
	)

	set := func(to mode) func() tea.Cmd { return func() tea.Cmd { m.mode = to; return nil } }
	page := bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), bloom.Column(rows...))),
		m.foot.Left(nav.Segment{Child: m.hints, MinWidth: 12}).Right(nav.Segment{Text: m.clock.Text()}),
	).Keys(
		key.Do(m.keys.Insert, set(insert)),
		key.Do(m.keys.Visual, set(visual)),
		key.Do(m.keys.Normal, set(normal)),
		key.Do(m.keys.Branch, func() tea.Cmd { return m.pick("branch-flat") }),
		key.Do(m.keys.Task, m.start),
		key.Do(m.keys.Renew, m.renew),
		key.Do(m.keys.Narrower, func() tea.Cmd { return m.resize(-step) }),
		key.Do(m.keys.Wider, func() tea.Cmd { return m.resize(step) }),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	)
	return m.picker.Attach(page, bloom.Fixed(4, m.branches))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
