// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command floating is a tour of overlay.Float, the one way petals place
// what floats next to something else, and keep it on screen.
//
// The toolbar's buttons, from the control petal, each toggle a card of their
// own, drawn four ways:
// flush against the button, a cell away from it, with a triangle in the gap
// pointing at it, and pointing at it with an arrow joined to the card's
// border. The one at the right edge is shifted along it to stay on screen.
// A click on a task opens its menu beside it; the menu follows the task as
// the list scrolls, and closes once the task scrolls out of sight. Typing a
// "/" on the command line at the bottom opens completions at the cursor,
// which follow it as it types: asked for below, they go above, as there's
// no room below, and they show at most 8 at once, and scroll.
//
// Keys: tab and shift+tab move the focus, enter and space press the focused
// button, pgup and pgdown scroll the tasks, up and down move through the
// completions and tab or enter takes one, esc closes what's open and gives
// the focus back to what opened it, ctrl+c quits. A click outside what's
// open closes it, and so does the focus moving out of it, such as with tab
// from a button whose card is open. Each key is a binding with an ID: the
// app's in keys.go, each float's own, overlay.close, and each button's,
// button.press. The styles are made from a bloom/style theme in styles.go.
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
	w, h  int
	focus bloom.Focus

	cards []*card

	tasks  []string
	scroll int
	menu   *overlay.Float // the menu of task menuRow, beside it
	row    int

	cmd    *input.Text    // the command line
	comps  *overlay.Float // the completions, at the command line's cursor
	cursor int            // the completion under the cursor

	status string
}

func newModel() *model {
	m := &model{
		st:     newStyles(theme.New(tint.TintTokyoNightStorm, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		status: "open a card, a task's menu, or type / on the command line",
	}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	float := func(anchor bloom.ID) *overlay.Float {
		return overlay.New(anchor).Styles(m.st.float).Focus(&m.focus)
	}
	m.cards = []*card{
		{label: "flush", text: "against its button", float: float("btn-flush")},
		{label: "gap", text: "a cell away, centered", float: float("btn-gap").Side(bloom.Bottom, bloom.Center).Gap(1)},
		{label: "triangle", text: "a ▲ in the gap", float: float("btn-triangle").Styles(m.st.triangle).Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)},
		{label: "arrow", text: "pointing at its button", float: float("btn-arrow").Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)},
	}
	for _, c := range m.cards {
		c.button = control.NewButton(c.label).SetID(bloom.ID("btn-" + c.label)).
			FocusFrom(&m.focus).OnPress(c.float.Toggle)
	}
	for i := range 30 {
		m.tasks = append(m.tasks, fmt.Sprintf("task %02d", i+1))
	}
	// Beside the task, with its first item on the task's row, across the
	// menu's top line.
	m.menu = float("").Side(bloom.Right, bloom.Start).Shift(-1)
	// Below the cursor, as asked, though the command line is at the bottom.
	// At most 10 rows, its box's padding included, so it shows 8 commands
	// at once, as a shell's completions do.
	m.comps = float(cmdID).Side(bloom.Bottom, bloom.Start).Max(0, 10)
	m.cmd = m.newCommandLine()
	m.focus.Set(cmdID)
	return m
}

// floats are every float, for Update to give each message to.
func (m *model) floats() []*overlay.Float {
	fs := []*overlay.Float{m.menu, m.comps}
	for _, c := range m.cards {
		fs = append(fs, c.float)
	}
	return fs
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	case tea.PasteMsg, tea.ClipboardMsg:
		// Text the terminal pastes goes to the command line, while it has
		// focus.
		ccmd, _ := m.cmd.Update(msg, m.ui.Frame())
		cmds = append(cmds, ccmd)
	case overlay.ClosedMsg:
		// What the app closed itself, it has said why already.
		if msg.Reason != overlay.Closed {
			m.status = fmt.Sprintf("closed: %s", msg.Reason)
		}
	}
	// Each float closes once what it hangs from is gone from the frame, or
	// the focus has left it. Root.Key gave the floats their keys already.
	for _, f := range m.floats() {
		cmd, _ := f.Update(nil, m.ui.Frame())
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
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

// button is c's button, on while its card is open, with the card below it.
func (m *model) button(c *card) bloom.Child {
	st := m.st.button
	if c.float.IsOpen() {
		st = m.st.buttonOn
	}
	body := bloom.Column(
		bloom.Text(strings.ToUpper(c.label[:1])+c.label[1:]).Style(m.st.cardHead),
		bloom.Text(c.text).Style(m.st.cardText),
	)
	return c.float.Attach(c.button.Styles(st), bloom.Box(m.st.cardPad, body))
}

// taskList is the tasks, in a scroll that the wheel and page keys move.
type taskList struct{ m *model }

func (l taskList) Layout(ctx bloom.Context) bloom.Child {
	m := l.m
	// The scroll keeps to the last offset that still fills the space.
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

// taskMenu is the menu of the task it was opened on, beside it.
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

// newCommandLine returns the command line's input. Its completions move to
// its cursor as it changes, and while they're open, it takes every key, so
// their keys come before the rest. Enter, as tab, takes one.
func (m *model) newCommandLine() *input.Text {
	km := input.DefaultTextKeyMap()
	km.Submit = km.Submit.WithDisabled(true)
	return input.NewText().SetID(cmdID).FocusFrom(&m.focus).KeyMap(km).
		Styles(input.DefaultStyles(m.st.theme.Scope)).
		OnChange(func(input.ChangeMsg) tea.Cmd { return m.typed() }).
		Keys(m.cmdKeys()...)
}

// commandLine is the command line, with its completions at its cursor
// while it starts with "/".
func (m *model) commandLine() bloom.Child {
	return bloom.Row(
		bloom.Fixed(2, bloom.Text(">").Style(m.st.muted)),
		bloom.Fixed(30, m.comps.Attach(m.cmd, completions{m: m})),
	)
}

// matches are the commands that start with what's typed.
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

// col is the command line's cursor's column, past the input's padding. A
// command is short enough that the input never scrolls.
func (m *model) col() int {
	v := m.cmd.Value()
	return 1 + ansi.StringWidth(v[:min(m.cmd.Editor().Cursor().Col, len(v))])
}

// typed moves the completions to the cursor, and opens them while there
// are some, and closes them once there are none.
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

// cmdKeys are the completions' keys, on the command line's node after its
// own, while the completions are open.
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

// accept takes completion i.
func (m *model) accept(i int) tea.Cmd {
	ms := m.matches()
	if i >= len(ms) {
		return nil
	}
	m.cmd.SetValue(ms[i])
	m.status = "completed " + ms[i]
	return m.comps.Close()
}

// completions are the commands that match, as many as fit, around the
// cursor.
type completions struct{ m *model }

func (c completions) Layout(ctx bloom.Context) bloom.Child {
	m := c.m
	ms := m.matches()
	// The float is no taller than its Max, or the room it has, which it
	// gives its content: the window of matches that fits, with the cursor
	// in it.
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
