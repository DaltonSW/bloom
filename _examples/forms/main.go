// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command forms is a profile form with stacked confirmation dialogs, in the
// style of vex. Inputs are focusable and show the terminal cursor, the
// language field is a combo, the dropdown petal's, which suggests the
// languages matching what's typed in a menu that floats below it, and
// saving asks for confirmation in a modal dialog, then again in a second one
// stacked on top when a profile was saved before. Each dialog is a focus
// scope: tab only moves between its buttons, and closing it gives focus
// back to where it was. The top dialog recolors everything beneath it, as
// vex does, and the second one springs into place.
//
// The inputs are the input petal's, which edit, place the cursor, and take
// the mouse themselves; text the terminal pastes goes to the focused one.
// The combo keeps its menu in a layer of its own layout, so the program
// never gathers it into its overlay.
// The buttons are the control petal's, which take enter, space and a click
// themselves, and flash as they're pressed.
//
// Keys: tab and shift+tab move focus, typing edits the focused input, enter
// or space presses the focused button, up and down move through the
// languages suggested, enter or a click picks one, tab takes the ghost text,
// esc closes the top dialog, ctrl+c quits. A click outside a dialog closes
// it. Each key is a binding with an ID, on the node it belongs to: the
// app's in keys.go, on the outermost node and the dialogs, and the
// petals' own on their fields and buttons. The styles are made from a bloom/style theme in
// styles.go.
package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback/toast"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs of the form's inputs and buttons, the nodes that can take focus. A
// button shows its ID as its label.
const (
	fieldName     bloom.ID = "name"
	fieldEmail    bloom.ID = "email"
	fieldLanguage bloom.ID = "language"

	buttonReset     bloom.ID = "reset"
	buttonSave      bloom.ID = "save"
	buttonCancel    bloom.ID = "cancel"
	buttonConfirm   bloom.ID = "confirm"
	buttonBack      bloom.ID = "back"
	buttonOverwrite bloom.ID = "overwrite"
)

// The IDs of the focus scopes, which are never shown. NewID keeps them apart
// from the buttons', although a dialog and its button share a name.
var (
	scopeForm      = bloom.NewID("form")
	scopeConfirm   = bloom.NewID("confirm")
	scopeOverwrite = bloom.NewID("overwrite")
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	form    *form
	toasts  *toast.Stack
	buttons struct{ cancel, confirm, back, overwrite *control.Button } // the dialogs'

	focus bloom.Focus
	saved int

	confirm   anim.Presence
	overwrite anim.Presence // fades the overwrite dialog and its backdrop
	drop      anim.Presence // a spring, so it overshoots, for where it sits
}

func newModel() *model {
	m := &model{
		st:        newStyles(theme.New(tint.TintRosePine, colorprofile.TrueColor)),
		keys:      defaultKeys(),
		confirm:   anim.NewPresence(anim.Duration(200 * time.Millisecond)),
		overwrite: anim.NewPresence(anim.Duration(200 * time.Millisecond)),
		drop:      anim.NewPresence(anim.Spring(9, 0.35)),
	}
	// Clicks move the focus, before the handler of what was clicked runs,
	// and Root.Key moves it with tab, after the layout's bindings.
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	m.form = newForm(m.st, &m.focus, m.askToSave)
	// Each dialog's button that backs out of it has esc, which shows on it.
	m.buttons.cancel = newButton(m.st.button, &m.focus, buttonCancel, m.closeTop).Key(m.keys.Close)
	m.buttons.confirm = newButton(m.st.buttonMain, &m.focus, buttonConfirm, m.confirmSave)
	m.buttons.back = newButton(m.st.button, &m.focus, buttonBack, m.closeTop).Key(m.keys.Close)
	m.buttons.overwrite = newButton(m.st.buttonDanger, &m.focus, buttonOverwrite, m.save)
	m.toasts = toast.New().Styles(toast.DefaultStyles(m.st.theme)).Durations(toast.Durations{Default: 2 * time.Second})
	m.focus.Set(fieldName)
	return m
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
		// Keys go to the bindings of the layout, from the focused node out,
		// and then move the focus, or press a focused button.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	// Text the terminal pastes goes to the input with focus, and the
	// language sees the focus leave, which the keys above may have moved.
	tcmd, _ := m.toasts.Update(msg)
	cmds = append(cmds, m.form.Update(msg, m.ui.Frame()), tcmd, anim.Update(msg, &m.confirm, &m.overwrite, &m.drop))
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

// askToSave opens the dialog that confirms saving.
func (m *model) askToSave() tea.Cmd {
	m.focus.Push(scopeConfirm)
	m.focus.Set(buttonConfirm)
	return m.confirm.Show()
}

// confirmSave saves the profile, or, when it was saved before, opens a
// second dialog on top that asks to overwrite it.
func (m *model) confirmSave() tea.Cmd {
	if m.saved == 0 {
		return m.save()
	}
	m.focus.Push(scopeOverwrite)
	m.focus.Set(buttonBack)
	return tea.Batch(m.overwrite.Show(), m.drop.Show())
}

// closeTop closes the topmost dialog, giving focus back to where it was.
func (m *model) closeTop() tea.Cmd {
	switch m.focus.Scope() {
	case scopeOverwrite:
		m.focus.Pop()
		return tea.Batch(m.overwrite.Hide(), m.drop.Hide())
	case scopeConfirm:
		m.focus.Pop()
		return m.confirm.Hide()
	}
	return nil
}

func (m *model) save() tea.Cmd {
	m.saved++
	return tea.Batch(m.closeTop(), m.closeTop(), m.toasts.Show(toast.Success("Profile saved")))
}

func (m *model) dialogs() int {
	n := 0
	if m.confirm.Shown() {
		n++
	}
	if m.overwrite.Shown() {
		n++
	}
	return n
}

// layout places the form, with the status line below it, the dialogs over
// them, and the toasts over everything. The app's bindings go on the
// outermost node of its own.
func (m *model) layout() bloom.Child {
	status := fmt.Sprintf(
		" focus: %s · in the form: %v · dialogs open: %d · saved %d times",
		m.focus.Current(), m.focus.Within(m.ui.Frame(), scopeForm), m.dialogs(), m.saved,
	)

	base := bloom.Column(
		bloom.Fill(bloom.Centered(bloom.Row(bloom.Fixed(60, m.form).ID(scopeForm).Scope()))),
		bloom.Fixed(1, bloom.Text(status).Style(m.st.statusBar)),
	)
	page := bloom.Overlay(base, m.layers()...).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
	return m.toasts.Attach(page)
}

// layers are the dialogs. Each dialog is a modal layer, which
// keys stop at, so each closes with esc on its own button. The language's
// menu is a layer of its own, in the combo's layout.
func (m *model) layers() []bloom.LayerNode {
	profile := fmt.Sprintf("%s <%s>, %s",
		m.form.value(fieldName), m.form.value(fieldEmail), m.form.value(fieldLanguage))
	confirmBody := bloom.Column(
		bloom.Text("Save profile?").Style(m.st.heading),
		bloom.Text(profile),
		bloom.Fixed(1, nil),
		bloom.Row(bloom.Space(), m.buttons.cancel, m.buttons.confirm).Gap(2),
	)

	confirm := bloom.Layer(bloom.Box(m.st.dialog, confirmBody)).
		ID(scopeConfirm).
		Modal().
		On(on.ClickOutside(m.closeTop)).
		Backdrop(m.st.backdrop).
		Shadow(1, 1, fx.Dim{Amount: 0.7}).
		Presence(m.confirm, fx.Fade{}, fx.Slide{From: fx.Bottom})

	// The spring overshoots 1, which bounces the dialog past its place. It
	// only moves the dialog: its fade and backdrop follow an eased presence.
	drop := int(math.Round((1 - m.drop.Float()) * -10))
	overwriteBody := bloom.Column(
		bloom.Text("Overwrite the saved profile?").Style(m.st.headingWarn),
		bloom.Text(fmt.Sprintf("It was saved %d time(s) before.", m.saved)),
		bloom.Fixed(1, nil),
		bloom.Row(bloom.Space(), m.buttons.back, m.buttons.overwrite).Gap(2),
	)
	overwrite := bloom.Layer(bloom.Box(m.st.danger, overwriteBody)).
		ID(scopeOverwrite).
		Modal().
		On(on.ClickOutside(m.closeTop)).
		Offset(0, drop).
		Backdrop(m.st.backdrop).
		Shadow(2, 1, fx.Dim{Amount: 0.7}).
		Presence(m.overwrite, fx.Fade{})

	return []bloom.LayerNode{confirm, overwrite}
}

// newButton returns a button with ID id, labeled with it, drawn with st,
// which takes focus from focus and runs press when pressed.
func newButton(st control.ButtonStyles, focus *bloom.Focus, id bloom.ID, press func() tea.Cmd) *control.Button {
	return control.NewButton(string(id)).SetID(id).Styles(st).FocusFrom(focus).OnPress(press)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
