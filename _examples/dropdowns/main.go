// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command dropdowns is a settings dialog of select fields, each of which
// keeps its list of options next to it: a select lays out its field and its
// list together, in an overlay of its own, with the list in an
// overlay.Float, a layer that floats. The program never gathers the lists
// into its top-level overlay, yet a list is drawn whole past the edge of
// the dialog it is in, and over it. The select on the bar at the bottom of
// the screen opens its list above it, as there is no room below, and each
// list reads from its Context which side of its field it opened on, to
// leave the edge facing the field open.
//
// The buttons are the control petal's, which take enter, space and a click
// themselves, and flash as they're pressed. The settings button shows its
// key, s, as the letter of its label, underlined.
//
// Keys: s opens the settings, tab and shift+tab move focus, enter and space
// press the focused button, open the focused select or pick the option
// under the cursor, up and down move the cursor, esc closes the list, then
// the dialog, q quits. A click outside a list closes it, and one outside
// the dialog closes the dialog. Each key is a binding with an ID, on the
// node it belongs to: the app's in keys.go, on the outermost node, the
// settings button and the dialog, and a select's, which its list captures
// every key for while it's open, in select.go. The styles are made from a
// bloom/style theme in styles.go.
package main

import (
	"fmt"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs of the buttons, which show their IDs as their labels. Each select
// makes its own ID.
const (
	buttonSettings bloom.ID = "settings"
	buttonCancel   bloom.ID = "cancel"
	buttonSave     bloom.ID = "save"
)

// scopeSettings is the ID of the settings dialog, a focus scope. NewID keeps
// it apart from the settings button's, although they share a name.
var scopeSettings = bloom.NewID("settings")

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	theme    *selectField
	font     *selectField
	language *selectField
	profile  *selectField
	buttons  struct{ settings, cancel, save *control.Button }

	focus  bloom.Focus
	status string

	settings anim.Presence
	saved    [3]int // what the dialog's selects were when it opened, for cancel
}

func newModel() *model {
	m := &model{
		st:       newStyles(theme.New(tint.TintCatppuccinMacchiato, colorprofile.TrueColor)),
		keys:     defaultKeys(),
		settings: anim.NewPresence(anim.Duration(200 * time.Millisecond)),
	}
	// Clicks move the focus, before the handler of what was clicked runs,
	// and Root.Key moves it with tab, after the layout's bindings.
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	m.status = "press " + m.keys.Settings.HelpKey() + " for the settings, or " +
		m.ui.FocusKeys().Next.HelpKey() + " to the profile"
	m.theme = m.newSelect("Theme", 0, []string{
		"Macchiato", "Mocha", "Frappé", "Latte",
	})
	m.font = m.newSelect("Font size", 2, []string{
		"12", "13", "14", "16", "18",
	})
	m.language = m.newSelect("Language", 0, []string{
		"English", "Deutsch", "Español", "Français", "Italiano", "日本語", "Português", "Svenska",
	})
	m.profile = m.newSelect("Profile", 0, []string{
		"default", "work", "presentation", "focus",
	})
	button := func(id bloom.ID, st control.Styles, press func() tea.Cmd) *control.Button {
		return control.NewButton(string(id)).SetID(id).Styles(st).FocusFrom(&m.focus).OnPress(press)
	}
	m.buttons.settings = button(buttonSettings, m.st.button, m.openSettings).Key(m.keys.Settings).Mnemonic(true)
	m.buttons.cancel = button(buttonCancel, m.st.button, func() tea.Cmd { return m.closeSettings(false) }).
		Key(m.keys.Close)
	m.buttons.save = button(buttonSave, m.st.buttonMain, func() tea.Cmd { return m.closeSettings(true) })
	m.focus.Set(buttonSettings)
	return m
}

// newSelect makes a select showing options[value]. Picking an option says
// so in the status line.
func (m *model) newSelect(label string, value int, options []string) *selectField {
	id := bloom.NewID("select")
	return &selectField{
		st:    m.st,
		keys:  defaultSelectKeys(),
		focus: &m.focus,
		picked: func(s *selectField) {
			m.status = fmt.Sprintf("%s: %s", s.label, s.options[s.value])
		},
		id:      id,
		label:   label,
		options: options,
		value:   value,
		list:    newList(m.st, id, &m.focus),
	}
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
		// and then move the focus, or press what is focused.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	cmds = append(cmds, anim.Update(msg, &m.settings))
	// Each select's list closes once the focus has left it, which the keys
	// above, a click, or opening the settings may have moved. Root.Key gave
	// the lists their keys already, so they're given none here.
	for _, s := range []*selectField{m.theme, m.font, m.language, m.profile} {
		cmd, _ := s.list.Update(nil, m.ui.Frame())
		cmds = append(cmds, cmd)
	}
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

// openSettings opens the settings dialog. Pushing its scope moves the
// focus, which closes a select's list.
func (m *model) openSettings() tea.Cmd {
	m.saved = [3]int{m.theme.value, m.font.value, m.language.value}
	m.focus.Push(scopeSettings)
	m.focus.Set(m.theme.id)
	return m.settings.Show()
}

// closeSettings closes the settings dialog, keeping what was picked in it
// when save is set.
func (m *model) closeSettings(save bool) tea.Cmd {
	if m.focus.Scope() != scopeSettings {
		return nil
	}
	if save {
		m.status = fmt.Sprintf("saved: %s, %spt, %s",
			m.theme.options[m.theme.value], m.font.options[m.font.value], m.language.options[m.language.value])
	} else {
		m.theme.value, m.font.value, m.language.value = m.saved[0], m.saved[1], m.saved[2]
		m.status = "settings left as they were"
	}
	m.focus.Pop()
	return m.settings.Hide()
}

// layout places the about panel, the status line and the bar, with the
// settings dialog over them. The app's bindings go on the outermost node,
// and the dialog's own on the dialog, as keys stop at a modal layer.
func (m *model) layout() bloom.Child {
	about := bloom.Box(m.st.panel, bloom.Column(
		bloom.Text("Dropdowns").Style(m.st.heading),
		bloom.Fixed(1, nil),
		bloom.Text("Each select keeps its list in an overlay of its own, next to its field. "+
			"The list floats, so it's drawn whole past the edges of the dialog it's in.").Style(m.st.text),
		bloom.Fixed(1, nil),
		bloom.Text("The profile's list opens above the bar, as there's no room below it.").Style(m.st.text),
	))

	bar := bloom.Row(
		m.buttons.settings,
		bloom.Space(),
		bloom.Text(m.profile.label).Style(m.st.label),
		bloom.Fixed(selectWidth, m.profile),
	).Gap(1)

	base := bloom.Column(
		bloom.Fill(bloom.Centered(bloom.Row(bloom.Fixed(56, about)))),
		bloom.Text(" "+m.status).Style(m.st.status).Truncate(),
		bar,
	)

	body := bloom.Column(
		bloom.Text("Settings").Style(m.st.heading),
		m.row(m.theme),
		m.row(m.font),
		m.row(m.language),
		bloom.Row(bloom.Space(), m.buttons.cancel, m.buttons.save).Gap(2),
	).Gap(1)
	settings := bloom.Layer(bloom.Box(m.st.dialog, body)).
		ID(scopeSettings).
		Modal().
		On(on.ClickOutside(func() tea.Cmd { return m.closeSettings(false) })).
		Backdrop(m.st.backdrop).
		Shadow(1, 1, fx.Dim{Amount: 0.7}).
		Presence(m.settings, fx.Fade{})
	return bloom.Overlay(base, settings).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// row is a select in the dialog, with its label.
func (m *model) row(s *selectField) bloom.Child {
	return bloom.Row(
		bloom.Fixed(12, bloom.Text(s.label).Style(m.st.label)),
		bloom.Fixed(selectWidth, s),
	)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
