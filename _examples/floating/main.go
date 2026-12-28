// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command floating is a tour of overlay.Float, which petals use to place
// something next to something else and keep it on screen.
//
// The toolbar's buttons, from the control petal, each toggle a card of their
// own. The four cards are drawn in four ways: flush against the button, a
// cell away from it, with a triangle in the gap pointing at it, and with an
// arrow joined to the card's border pointing at it. The card at the right
// edge is shifted left to stay on screen.
//
// A click on a task opens its menu beside it. The menu follows the task as
// the list scrolls, and closes once the task scrolls out of sight.
//
// Typing a "/" on the command line at the bottom opens completions at the
// cursor, which follow the cursor as it moves. They are asked for below the
// cursor, but go above, because there is no room below. They show at most 8
// commands at once, and scroll.
//
// Keys: tab and shift+tab move the focus, enter and space press the focused
// button, and pgup and pgdown scroll the tasks. Up and down move through the
// completions, and tab or enter takes one. Esc closes what is open and gives
// the focus back to what opened it, and ctrl+c quits. A click outside what
// is open closes it. So does moving the focus out of it, for example with
// tab from a button whose card is open.
//
// Each key is a binding with an ID. The app's are in keys.go, each float has
// its own, overlay.close, and each button has its own, button.press. The
// styles are made from a bloom/style theme in styles.go.
package main

import (
	"fmt"
	"image"
	"os"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	tint "github.com/lrstanley/bubbletint/v2"
)

const (
	cmdID   bloom.ID = "cmd"
	tasksID bloom.ID = "tasks"
)

var commands = []string{
	"/help", "/clear", "/compact", "/config", "/context", "/cost", "/diff", "/doctor",
	"/export", "/init", "/login", "/logout", "/memory", "/model", "/permissions",
	"/pr", "/quit", "/release", "/resume", "/review", "/status", "/theme", "/todo",
	"/undo", "/vim",
}

// card is a toolbar button and the card it opens.
type card struct {
	label  string
	text   string
	float  *overlay.Float
	button *control.Button
}

type model struct {
	ui    *bloom.Root
	st    styles
	keys  keys
	focus bloom.Focus

	cards []*card

	tasks  []string
	scroll int
	menu   *overlay.Float // the menu beside the task at index row
	row    int

	cmd    *input.Text    // the command line
	comps  *overlay.Float // the completions, at the text cursor of the command line
	cursor int            // the index of the highlighted completion

	status string
}

func newModel() *model {
	m := &model{
		st:     newStyles(theme.New(tint.TintTokyoNightStorm, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		status: "open a card, a task's menu, or type / on the command line",
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme), bloom.WithFocus(&m.focus))
	float := func(anchor bloom.ID) *overlay.Float {
		return overlay.New(m.ui, anchor).Focus(&m.focus)
	}
	m.cards = []*card{
		{label: "flush", text: "against its button", float: float("btn-flush")},
		{label: "gap", text: "a cell away, centered", float: float("btn-gap").Side(bloom.Bottom, bloom.Center).Gap(1)},
		{label: "triangle", text: "a ▲ in the gap", float: float("btn-triangle").Styles(m.st.triangle).Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)},
		{label: "arrow", text: "pointing at its button", float: float("btn-arrow").Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)},
	}
	for _, c := range m.cards {
		c.button = control.NewButton(c.label).SetID(bloom.ID("btn-" + c.label)).
			FocusFrom(&m.focus).OnPress(c.float.Toggle).
			StylesFunc(func(style.Scope) control.ButtonStyles {
				if c.float.IsOpen() {
					return m.st.buttonOn
				}
				return m.st.button
			})
	}
	for i := range 30 {
		m.tasks = append(m.tasks, fmt.Sprintf("task %02d", i+1))
	}
	// Place the menu beside the task. The shift of one row puts the menu's
	// first item, rather than its top line, on the task's row.
	m.menu = float("").Side(bloom.Right, bloom.Start).Shift(-1)
	// Ask for the completions below the cursor. The command line is at the
	// bottom of the screen, so they go above it instead. At most 10 rows,
	// including the padding of its box, shows 8 commands at once, as a
	// shell's completions do.
	m.comps = float(cmdID).Side(bloom.Bottom, bloom.Start).Max(0, 10)
	m.cmd = m.newCommandLine()
	m.focus.Set(cmdID)
	return m
}

// floats returns every float. Update passes each message to all of them.
func (m *model) floats() []*overlay.Float {
	fs := []*overlay.Float{m.menu, m.comps}
	for _, c := range m.cards {
		fs = append(fs, c.float)
	}
	return fs
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	// Pass every message to the command line too, so that it gets pasted
	// text while it has focus.
	ccmd, _ := m.cmd.Update(msg, m.ui.Frame())
	cmds = append(cmds, ccmd)
	switch msg := msg.(type) {
	case overlay.ClosedMsg:
		// When the app closed the float itself, it has already set
		// the status.
		if msg.Reason != overlay.Closed {
			m.status = fmt.Sprintf("closed: %s", msg.Reason)
		}
	}
	// A float closes once its anchor is gone from the frame, or the focus
	// has left it.
	for _, f := range m.floats() {
		cmd, _ := f.Update(msg, m.ui.Frame())
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

func (m *model) layout() bloom.Child {
	var buttons []bloom.Child
	for i, c := range m.cards {
		if i > 0 {
			buttons = append(buttons, bloom.Space())
		}
		buttons = append(buttons, bloom.Auto(m.button(c)))
	}
	toolbar := bloom.Row(buttons...)
	base := bloom.Column(
		bloom.Fixed(1, bloom.Text("Floating placement").Style(m.st.heading)),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, toolbar),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, bloom.Text("Tasks: click one for its menu, and scroll with the wheel or pgup/pgdown").Style(m.st.muted).Truncate()),
		bloom.Fill(taskList{m: m}),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, m.commandLine()),
		bloom.Fixed(1, bloom.Text(m.status).Style(m.st.status).Truncate()),
	)
	var layers []bloom.LayerNode
	if m.menu.IsOpen() {
		layers = append(layers, m.taskMenu())
	}
	return bloom.Overlay(base, layers...).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// button returns c's button, with its card below it. The button is drawn as
// on while the card is open.
func (m *model) button(c *card) bloom.Child {
	body := bloom.Column(
		bloom.Text(strings.ToUpper(c.label[:1])+c.label[1:]).Style(m.st.cardHead),
		bloom.Text(c.text).Style(m.st.cardText),
	)
	return c.float.Attach(c.button, bloom.Box(m.st.cardPad, body))
}

// taskList lists the tasks, in a scroll that the wheel and the page
// keys move.
type taskList struct{ m *model }

func (l taskList) Layout(ctx bloom.Context) bloom.Child {
	m := l.m
	// last is the largest offset at which the tasks still fill the space.
	last := func() int { return max(len(m.tasks)-ctx.Height(), 0) }
	scrollBy := func(n int) {
		m.scroll = min(max(m.scroll+n, 0), last())
	}
	rows := make([]bloom.Child, len(m.tasks))
	for i, t := range m.tasks {
		st := m.st.row
		if m.menu.IsOpen() && i == m.row {
			st = m.st.rowOpen
		}
		rows[i] = bloom.Text(t).Style(st).HoverStyle(m.st.rowHover).ID(taskID(i)).On(on.Click(func() tea.Cmd {
			m.row = i
			m.menu.Anchor(taskID(i))
			return m.menu.Open()
		}))
	}
	page := max(ctx.Height()-1, 1)
	return bloom.Row(bloom.Fixed(24, bloom.Scroll(bloom.Column(rows...), min(m.scroll, last())))).ID(tasksID).
		On(on.Scroll(func(_, dy int) tea.Cmd { scrollBy(dy); return nil })).
		Keys(
			key.Do(m.keys.PageUp, func() tea.Cmd { scrollBy(-page); return nil }),
			key.Do(m.keys.PageDown, func() tea.Cmd { scrollBy(page); return nil }),
		)
}

func taskID(i int) bloom.ID { return bloom.ID(fmt.Sprintf("task-%d", i)) }

// taskMenu returns the layer of the task menu, beside the task it was
// opened on.
func (m *model) taskMenu() bloom.LayerNode {
	task := m.tasks[m.row]
	item := func(label, did string) bloom.Child {
		return bloom.Text(label).Style(m.st.item).HoverStyle(m.st.itemOn).On(on.Click(func() tea.Cmd {
			m.status = did + " " + task
			return m.menu.Close()
		}))
	}
	return m.menu.Layer(bloom.Column(
		item("Mark done", "marked done:"),
		item("Rename", "renaming"),
		item("Delete", "deleted"),
	))
}

// newCommandLine returns the command line's input. When its text changes,
// its completions move to its cursor. While they are open, the input takes
// every key, so the completions' keys come before any others. Enter takes
// a completion, as tab does, so the input's own binding for enter is
// turned off.
func (m *model) newCommandLine() *input.Text {
	km := input.DefaultTextKeyMap()
	km.Submit = km.Submit.WithDisabled(true)
	return input.NewText().SetID(cmdID).FocusFrom(&m.focus).KeyMap(km).
		OnChange(func(input.ChangeMsg) tea.Cmd { return m.typed() }).
		Keys(m.cmdKeys()...)
}

// commandLine returns the command line, with its completions at its cursor
// while its text starts with "/".
func (m *model) commandLine() bloom.Child {
	return bloom.Row(
		bloom.Fixed(2, bloom.Text(">").Style(m.st.muted)),
		bloom.Fixed(30, m.comps.Attach(m.cmd, completions{m: m})),
	)
}

// matches returns the commands that start with what is typed, other than an
// exact match.
func (m *model) matches() []string {
	cmd := m.cmd.Value()
	if !strings.HasPrefix(cmd, "/") {
		return nil
	}
	var out []string
	for _, c := range commands {
		if strings.HasPrefix(c, cmd) && c != cmd {
			out = append(out, c)
		}
	}
	return out
}

// col returns the column of the command line's cursor, including the input's
// padding. A command is short enough that the input never scrolls.
func (m *model) col() int {
	v := m.cmd.Value()
	return 1 + ansi.StringWidth(v[:min(m.cmd.Editor().Cursor().Col, len(v))])
}

// typed moves the completions to the cursor. It opens them when there are
// some, and closes them when there are none.
func (m *model) typed() tea.Cmd {
	m.comps.At(image.Rect(m.col(), 0, m.col()+1, 1))
	n := len(m.matches())
	m.cursor = min(m.cursor, max(n-1, 0))
	switch {
	case n > 0 && !m.comps.IsOpen():
		m.cursor = 0
		return m.comps.Open()
	case n == 0:
		return m.comps.Close()
	}
	return nil
}

// cmdKeys returns the completions' key handlers, which are active while the
// completions are open. They go on the command line's node, after the
// input's own.
func (m *model) cmdKeys() []key.Handler {
	open := m.comps.IsOpen
	return []key.Handler{
		key.Captures(key.CaptureAll).When(open),
		key.Do(m.keys.Up, func() tea.Cmd {
			m.cursor = max(m.cursor-1, 0)
			return nil
		}).When(open),
		key.Do(m.keys.Down, func() tea.Cmd {
			m.cursor = min(m.cursor+1, len(m.matches())-1)
			return nil
		}).When(open),
		key.Do(m.keys.Accept, func() tea.Cmd { return m.accept(m.cursor) }).When(open),
	}
}

// accept replaces the typed text with completion i, and closes the
// completions.
func (m *model) accept(i int) tea.Cmd {
	ms := m.matches()
	if i >= len(ms) {
		return nil
	}
	m.cmd.SetValue(ms[i])
	m.status = "completed " + ms[i]
	return m.comps.Close()
}

// completions lists the matching commands around the highlighted one, as
// many as fit.
type completions struct{ m *model }

func (c completions) Layout(ctx bloom.Context) bloom.Child {
	m := c.m
	ms := m.matches()
	// The float gives its content the height it can have, which is limited
	// by its Max and by the room on screen. Show the part of the matches
	// that fits in that height and includes the highlighted one.
	h := max(ctx.Height(), 1)
	first := min(max(m.cursor-h+1, 0), max(len(ms)-h, 0))
	rows := make([]bloom.Child, 0, min(h, len(ms)))
	for i := first; i < len(ms) && i < first+h; i++ {
		st := m.st.item
		if i == m.cursor {
			st = m.st.itemOn
		}
		rows = append(rows, bloom.Text(ms[i]).Style(st).HoverStyle(m.st.itemOn).On(on.Click(func() tea.Cmd {
			return m.accept(i)
		})))
	}
	return bloom.Row(bloom.Fixed(16, bloom.Column(rows...)))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
