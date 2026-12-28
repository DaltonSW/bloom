// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command dropdowns shows the dropdown petal's selects, in a settings dialog
// and on a bar at the bottom of the screen.
//
// A select lays out its field and its menu of options together, in an
// overlay of its own. The menu is in an overlay.Float, a layer that floats.
// The program therefore never gathers the menus into its top-level overlay,
// yet each menu is drawn whole, over its dialog and past the dialog's edge.
// The select on the bar opens its menu above its field, because there is no
// room below.
//
// Each select shows something different:
//
//   - The region's options are in groups, with their codes beside them. The
//     option under the cursor can have a hint below it. One option can't be
//     picked, and says why.
//   - The theme previews each option across the whole screen as the cursor
//     moves over it. Picking one keeps it, and esc puts the old theme back.
//   - Backups can't be changed on this plan. The field is marked, and
//     says why.
//   - The profile can be cleared.
//
// The buttons are the control petal's, which handle enter, space, and clicks
// themselves, and flash when pressed. The settings button shows its key, s,
// as the underlined letter of its label.
//
// Keys: s opens the settings, tab and shift+tab move focus, and enter,
// space, or down opens the focused select. In a menu, the arrows move
// through the options, typing a label's first letters finds one, and enter
// or space picks it. Esc closes the menu, then the dialog, backspace clears
// the profile, and q quits. A click outside a menu closes it, and a click
// outside the dialog closes the dialog.
//
// Each key is a binding with an ID, on the node it belongs to. The app's are
// in keys.go, and go on the outermost node, the settings button, and the
// dialog. A select's are on its field. The styles are made from a
// bloom/style theme in styles.go, and made again when the theme changes.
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
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/control/dropdown"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// scopeSettings is the ID of the settings dialog, which is a focus scope.
// The buttons and selects make their own IDs.
var scopeSettings = bloom.NewID("settings")

// selectWidth is the width of a select's field.
const selectWidth = 24

// settings are the values the dialog sets. The model keeps a copy when the
// dialog opens, so that cancel can put them back.
type settings struct {
	region string
	theme  *tint.Tint
	font   int
}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys

	region  *dropdown.Select[string]
	theme   *dropdown.Select[*tint.Tint]
	font    *dropdown.Select[int]
	backups *dropdown.Select[string]
	profile *dropdown.Select[string]
	buttons struct{ settings, cancel, save *control.Button }

	focus  bloom.Focus
	status string

	dialog anim.Presence
	saved  settings
}

func newModel() *model {
	m := &model{
		keys:   defaultKeys(),
		dialog: anim.NewPresence(anim.Duration(200 * time.Millisecond)),
	}
	m.st = newStyles(theme.New(tint.TintCatppuccinMacchiato, colorprofile.TrueColor))
	// A click moves the focus before the handler of the clicked node runs.
	// Tab moves it only if no binding in the layout takes the key first.
	//
	// With tooltips on, a select says why it won't open, and shows any text
	// that was cut short.
	m.ui = bloom.New(
		bloom.WithTheme(m.st.theme),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)
	m.status = "press " + m.keys.Settings.HelpKey() + " for the settings, or " +
		m.ui.FocusKeys().Next.HelpKey() + " to the profile"

	// Options with the same Group are listed together under its heading,
	// with a line between groups.
	const europe, asia = "Europe", "Asia Pacific"
	m.region = newSelect(m,
		dropdown.Option[string]{Value: "eu-west-1", Label: "Dublin", Detail: "eu-west-1", Group: europe, Hint: "Closest to most of the team"},
		dropdown.Option[string]{Value: "eu-central-1", Label: "Frankfurt", Detail: "eu-central-1", Group: europe},
		dropdown.Option[string]{Value: "eu-west-3", Label: "Paris", Detail: "eu-west-3", Group: europe},
		dropdown.Option[string]{Value: "ap-south-1", Label: "Mumbai", Detail: "ap-south-1", Group: asia},
		dropdown.Option[string]{Value: "ap-northeast-2", Label: "Seoul", Group: asia, Disabled: true, Why: "no quota"},
	)
	m.region.SetValue("eu-central-1")
	m.region.OnChange(func(msg dropdown.ChangeMsg[string]) tea.Cmd {
		m.status = "Region: " + m.region.Options()[msg.Index].Label
		return nil
	})

	m.theme = newSelect(m,
		dropdown.Option[*tint.Tint]{Value: tint.TintCatppuccinMacchiato, Label: "Macchiato"},
		dropdown.Option[*tint.Tint]{Value: tint.TintCatppuccinMocha, Label: "Mocha"},
		dropdown.Option[*tint.Tint]{Value: tint.TintCatppuccinFrappe, Label: "Frappé"},
		dropdown.Option[*tint.Tint]{Value: tint.TintCatppuccinLatte, Label: "Latte"},
	)
	m.theme.SetValue(tint.TintCatppuccinMacchiato)
	// The whole screen previews each theme as the cursor moves over it. If
	// the menu closes without a pick, the picked theme comes back.
	m.theme.OnPreview(func(msg dropdown.PreviewMsg[*tint.Tint]) tea.Cmd {
		m.setTheme(msg.Value)
		return nil
	})
	m.theme.OnChange(func(msg dropdown.ChangeMsg[*tint.Tint]) tea.Cmd {
		m.setTheme(msg.Value)
		m.status = "Theme: " + m.theme.Options()[msg.Index].Label
		return nil
	})

	m.font = newSelect(m,
		dropdown.Option[int]{Value: 12, Label: "12 pt"},
		dropdown.Option[int]{Value: 13, Label: "13 pt"},
		dropdown.Option[int]{Value: 14, Label: "14 pt"},
		dropdown.Option[int]{Value: 16, Label: "16 pt"},
		dropdown.Option[int]{Value: 18, Label: "18 pt"},
	)
	m.font.SetValue(14)
	m.font.OnChange(func(msg dropdown.ChangeMsg[int]) tea.Cmd {
		m.status = fmt.Sprintf("Font size: %dpt", msg.Value)
		return nil
	})

	m.backups = newSelect(m,
		dropdown.Option[string]{Value: "free", Label: "Weekly"},
		dropdown.Option[string]{Value: "daily", Label: "Daily"},
	).Status(feedback.Denied, "Daily backups need a paid plan")
	m.backups.SetValue("free")

	m.profile = newSelect(m,
		dropdown.Option[string]{Value: "default"},
		dropdown.Option[string]{Value: "work"},
		dropdown.Option[string]{Value: "presentation"},
		dropdown.Option[string]{Value: "focus"},
	).Placeholder("no profile").Clearable(true)
	m.profile.SetValue("default")
	m.profile.OnChange(func(msg dropdown.ChangeMsg[string]) tea.Cmd {
		m.status = "Profile: " + msg.Value
		if msg.Index < 0 {
			m.status = "Profile cleared"
		}
		return nil
	})

	button := func(label string, press func() tea.Cmd) *control.Button {
		return control.NewButton(label).FocusFrom(&m.focus).OnPress(press)
	}
	m.buttons.settings = button("settings", m.openSettings).
		Key(m.keys.Settings).Mnemonic(true)
	m.buttons.cancel = button("cancel", func() tea.Cmd { return m.closeSettings(false) }).Key(m.keys.Close)
	m.buttons.save = button("save", func() tea.Cmd { return m.closeSettings(true) }).Tone(style.Primary)
	m.buttons.settings.Focus()
	return m
}

// newSelect returns a select of opts that shares the model's focus.
func newSelect[T comparable](m *model, opts ...dropdown.Option[T]) *dropdown.Select[T] {
	return dropdown.New(opts...).FocusFrom(&m.focus)
}

// setTheme draws everything in tint t, starting with the next frame.
func (m *model) setTheme(t *tint.Tint) {
	m.st = newStyles(theme.New(t, colorprofile.TrueColor))
	m.ui.SetTheme(m.st.theme)
}

// updater is a select with any type of value. Update uses it to pass
// messages to every select.
type updater interface {
	Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool)
}

// selects returns all of the model's selects.
func (m *model) selects() []updater {
	return []updater{m.region, m.theme, m.font, m.backups, m.profile}
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg), anim.Update(msg, &m.dialog)}
	// A select closes its menu once the focus has left it, and puts back
	// what it was previewing. The focus may have been moved by the keys
	// handled above, by a click, or by opening the settings.
	for _, s := range m.selects() {
		cmd, _ := s.Update(msg, m.ui.Frame())
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// value returns the value picked in s.
func value[T comparable](s *dropdown.Select[T]) T {
	v, _ := s.Value()
	return v
}

// openSettings opens the settings dialog. Pushing the dialog's scope moves
// the focus, which closes any open select menu.
func (m *model) openSettings() tea.Cmd {
	m.saved = settings{region: value(m.region), theme: value(m.theme), font: value(m.font)}
	m.focus.Push(scopeSettings)
	m.focus.Set(m.theme.ID())
	return m.dialog.Show()
}

// closeSettings closes the settings dialog. It keeps what was picked in the
// dialog when save is set, and otherwise puts back the old values.
func (m *model) closeSettings(save bool) tea.Cmd {
	if m.focus.Scope() != scopeSettings {
		return nil
	}
	if save {
		m.status = fmt.Sprintf("saved: %s, %s, %dpt",
			m.region.Options()[m.region.Index()].Label, m.theme.Options()[m.theme.Index()].Label, value(m.font))
	} else {
		m.region.SetValue(m.saved.region)
		m.theme.SetValue(m.saved.theme)
		m.font.SetValue(m.saved.font)
		m.setTheme(m.saved.theme)
		m.status = "settings left as they were"
	}
	m.focus.Pop()
	return m.dialog.Hide()
}

// layout places the about panel, the status line, and the bar, with the
// settings dialog over them. The app's bindings go on the outermost node.
// The dialog's go on the dialog itself, because keys don't go past a
// modal layer.
func (m *model) layout() bloom.Child {
	about := bloom.Box(m.st.panel, bloom.Column(
		bloom.Text("Dropdowns").Style(m.st.heading),
		bloom.Fixed(1, nil),
		bloom.Text("Each select keeps its menu in an overlay of its own, next to its field. "+
			"The menu floats, so it's drawn whole past the edges of the dialog it's in.").Style(m.st.text),
		bloom.Fixed(1, nil),
		bloom.Text("The theme previews each option as the cursor moves over it; esc puts it back.").Style(m.st.text),
	))

	bar := bloom.Row(
		m.buttons.settings,
		bloom.Space(),
		bloom.Text("Profile").Style(m.st.label),
		bloom.Fixed(selectWidth, m.profile),
	).Gap(1)

	base := bloom.Column(
		bloom.Fill(bloom.Centered(bloom.Row(bloom.Fixed(56, about)))),
		bloom.Text(" "+m.status).Style(m.st.status).Truncate(),
		bar,
	)

	body := bloom.Column(
		bloom.Text("Settings").Style(m.st.heading),
		m.row("Theme", m.theme),
		m.row("Font size", m.font),
		m.row("Region", m.region),
		m.row("Backups", m.backups),
		bloom.Row(bloom.Space(), m.buttons.cancel, m.buttons.save).Gap(2),
	).Gap(1)
	dialog := bloom.Layer(bloom.Box(m.st.dialog, body)).
		ID(scopeSettings).
		Modal().
		On(on.ClickOutside(func() tea.Cmd { return m.closeSettings(false) })).
		Backdrop(m.st.backdrop).
		Shadow(1, 1, fx.Dim{Amount: 0.7}).
		Presence(m.dialog, fx.Fade{})
	return bloom.Overlay(base, dialog).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// row returns select s with its label, as a row of the dialog.
func (m *model) row(label string, s bloom.Child) bloom.Child {
	return bloom.Row(
		bloom.Fixed(12, bloom.Text(label).Style(m.st.label)),
		bloom.Fixed(selectWidth, s),
	)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
