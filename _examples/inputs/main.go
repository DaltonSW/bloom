// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command inputs puts two Bubbles text inputs side by side, each in a
// focusable box, and shows the real terminal cursor in the focused one.
// Both inputs are focused once, as far as Bubbles knows, so both report a
// cursor: bloom's focus, given to the root with WithFocus, picks the one
// shown, as the terminal has only one.
//
// Keys go through Root.Key. Each box captures text and gives the keys it
// gets to its input, so only the input in the focused box types. The app's
// quit binding, in keys.go, is a priority one, so it works from inside an
// input, and the root moves the focus with tab and shift+tab, after the
// input has passed on a key it doesn't use. The styles come from a
// bloom/style theme, in styles.go.
//
// Keys: tab and shift+tab move focus, a click focuses a box, typing edits
// the focused input, and esc or ctrl+c quits.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/help"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs of the boxes that take focus.
const (
	paneLeft  bloom.ID = "left"
	paneRight bloom.ID = "right"
)

var panes = []bloom.ID{paneLeft, paneRight}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	focus  bloom.Focus
	inputs map[bloom.ID]*textinput.Model
	bar    *help.Bar // the keys, under the boxes
}

// newInput returns the input in the box with ID id.
func newInput(id bloom.ID, st styles) *textinput.Model {
	in := textinput.New()
	in.Prompt = string(id) + "> "
	in.Placeholder = "type here"
	in.SetStyles(st.input)
	// Report where the cursor is, rather than drawing one.
	in.SetVirtualCursor(false)
	// Focused once, so it takes keys, and reports its cursor; bloom shows
	// the cursor only while the input's box has bloom's focus.
	in.Focus()
	return &in
}

func newModel() *model {
	m := &model{st: newStyles(theme.New(tint.TintEverforestDarkMed, colorprofile.TrueColor)), keys: defaultKeys()}
	// Clicks move the focus, and so do tab and shift+tab, in Root.Key.
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	m.inputs = map[bloom.ID]*textinput.Model{
		paneLeft:  newInput(paneLeft, m.st),
		paneRight: newInput(paneRight, m.st),
	}
	m.focus.Set(paneLeft)
	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(m.st.theme.Scope))
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.resize()
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the focused box's input,
		// then the app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	}

	// Other messages, such as a paste, go to the input in the focused box
	// only.
	if in, ok := m.inputs[m.focus.Current()]; ok {
		var icmd tea.Cmd
		*in, icmd = in.Update(msg)
		cmd = tea.Batch(cmd, icmd)
	}
	return m, cmd
}

// typeInto gives the keys that reach the box of in to in. A Bubbles input
// doesn't say which keys it used, so it used a key that types text, or
// that changed its text or cursor. Any other key, such as tab, goes on to
// the nodes around the box. The input's command is returned either way,
// and Root.Key keeps it, such as a paste's, whose text comes later.
func typeInto(in *textinput.Model) func(tea.KeyPressMsg) (tea.Cmd, bool) {
	return func(msg tea.KeyPressMsg) (tea.Cmd, bool) {
		val, pos := in.Value(), in.Position()
		var cmd tea.Cmd
		*in, cmd = in.Update(msg)
		return cmd, key.IsText(msg) || in.Value() != val || in.Position() != pos
	}
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

// layout places a box for each input, and the line of help under them. The
// app's bindings go on the outermost node.
func (m *model) layout() bloom.Child {
	boxes := make([]bloom.Child, 0, len(panes))
	for _, id := range panes {
		st := m.st.panel
		if m.focus.Is(id) {
			st = m.st.focused
		}
		in := m.inputs[id]
		// The text with the cursor needs no ID: the box around it is what
		// takes the focus, and the keys.
		field := bloom.Text(in.View()).Cursor(in.Cursor())
		boxes = append(boxes, bloom.Fill(bloom.Box(st, field)).ID(id).Focusable().Keys(
			key.Captures(key.CaptureText),
			key.Func(typeInto(in)),
		))
	}
	// Where the focus is, then the keys, from the bindings.
	focus := bloom.Text(fmt.Sprintf("focus: %s · click a box to move it · ", m.focus.Current())).Style(m.st.hint)
	return bloom.Column(
		bloom.Auto(bloom.Row(boxes...)),
		bloom.Fixed(1, bloom.Row(focus, bloom.Fill(m.bar))),
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// resize gives each input the width of its box, inside the border and
// padding, less its prompt and a cell for the cursor after the text.
func (m *model) resize() {
	frame := bloom.Solve(m.w, m.h, m.layout())
	for _, id := range panes {
		if r, ok := frame.Rect(id); ok {
			in := m.inputs[id]
			in.SetWidth(max(0, r.Dx()-m.st.panel.GetHorizontalFrameSize()-lipgloss.Width(in.Prompt)-1))
		}
	}
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
