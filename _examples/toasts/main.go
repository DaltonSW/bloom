// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command toasts is a tour of the toast petal: toasts in each tone, stacked
// in a corner, the newest nearest the edge, each sliding in and counting
// down with a bar that pauses while the pointer is over the stack. Deleting
// a file says so with an Undo, whose key works wherever the focus is; a
// release publishes behind a spinner that settles into how it went; and a
// connection that keeps dropping counts up on one toast, rather than
// stacking more.
//
// alt+t moves the focus to the toasts, to act on them with the keyboard:
// the arrows move between them, enter acts, x dismisses, and esc goes back.
// v changes how they're drawn, as cards, beside a bar, or as pills, and c
// moves them to another corner.
//
// Keys: 1-4 show a toast in each tone, d deletes a file, u undoes it, p
// publishes, l drops the connection, v and c change the look and the
// corner, m the motion, and q or ctrl+c quits.
package main

import (
	"fmt"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback/toast"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Info, Success, Warning, Error  key.Binding
	Delete, Undo, Publish, Drop    key.Binding
	Variant, Corner, Motion, Clear key.Binding
	Quit, Exit                     key.Binding
}

func defaultKeys() keys {
	return keys{
		Info:    key.New("app.info", "info", "1").WithGroup("tones"),
		Success: key.New("app.success", "success", "2").WithGroup("tones"),
		Warning: key.New("app.warning", "warning", "3").WithGroup("tones"),
		Error:   key.New("app.error", "error", "4").WithGroup("tones"),
		Delete:  key.New("app.delete", "delete", "d"),
		Undo:    key.New("app.undo", "undo", "u"),
		Publish: key.New("app.publish", "publish", "p"),
		Drop:    key.New("app.drop", "drop connection", "l"),
		Variant: key.New("app.variant", "look", "v"),
		Corner:  key.New("app.corner", "corner", "c"),
		Motion:  key.New("app.motion", "motion", "m").WithSecondary(),
		Clear:   key.New("app.clear", "clear", "backspace").WithSecondary(),
		Quit:    key.New("app.quit", "quit", "q"),
		Exit:    key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
	}
}

var _ = key.Register(defaultKeys())

// corners are where the stack goes, in turn.
var corners = []struct {
	name string
	x, y bloom.Align
}{
	{"bottom right", bloom.End, bloom.End},
	{"top right", bloom.End, bloom.Start},
	{"bottom center", bloom.Center, bloom.End},
	{"top left", bloom.Start, bloom.Start},
}

type model struct {
	ui    *bloom.Root
	theme *style.Theme
	keys  keys
	w, h  int
	focus bloom.Focus

	toasts  *toast.Stack
	styles  toast.Styles // the toasts', built as variant changes
	variant toast.Variant
	corner  int
	motion  anim.MotionLevel
	bar     *help.Bar

	files    []string
	trash    []string // deleted, newest last, for undo
	releases int      // releases published, so every other one fails
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{
		theme: t,
		keys:  defaultKeys(),
		files: []string{"README.md", "go.mod", "main.go", "notes.txt", "logo.png", "LICENSE"},
	}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(t)), bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}))
	// The stack asks for its styles on every frame, so they're built once
	// for each look, not here.
	m.styles = toast.StylesFor(t, m.variant)
	m.toasts = toast.New().Focus(&m.focus).StylesFunc(func() toast.Styles { return m.styles })
	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(t.Scope))
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd {
	return m.toasts.Show(toast.Info("Welcome to the toasts").Detail("alt+t moves the focus to them"))
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	cmd, _ := m.toasts.Update(msg)
	return m, tea.Batch(append(cmds, cmd)...)
}

// del moves the first file to the trash, with an Undo on its toast.
func (m *model) del() tea.Cmd {
	if len(m.files) == 0 {
		return m.toasts.Show(toast.Warning("Nothing left to delete").Detail("u brings the last file back"))
	}
	f := m.files[0]
	m.files = m.files[1:]
	m.trash = append(m.trash, f)
	return m.toasts.Show(toast.Neutral("Moved "+f+" to the trash").
		Detail(fmt.Sprintf("%d left", len(m.files))).
		Action("Undo", m.keys.Undo, m.undo))
}

// undo brings the file deleted last back.
func (m *model) undo() tea.Cmd {
	if len(m.trash) == 0 {
		return nil
	}
	f := m.trash[len(m.trash)-1]
	m.trash = m.trash[:len(m.trash)-1]
	m.files = append([]string{f}, m.files...)
	return m.toasts.Show(toast.Success("Restored " + f))
}

// publish publishes a release behind a spinner, which settles as it goes:
// every other one fails.
func (m *model) publish() tea.Cmd {
	m.releases++
	n := m.releases
	return m.toasts.Promise(toast.Loading("Publishing release").Detail(fmt.Sprintf("v2.%d.0", n)), func() toast.Toast {
		time.Sleep(1800 * time.Millisecond)
		if n%2 == 0 {
			return toast.Error(fmt.Sprintf("Couldn't publish v2.%d.0", n)).
				Detail("the registry timed out").
				Action("Retry", key.New("app.retry", "retry", "r"), m.publish)
		}
		return toast.Success(fmt.Sprintf("Published v2.%d.0", n)).Detail("7 artifacts uploaded")
	})
}

// drop drops the connection: the toast counts up as it does again.
func (m *model) drop() tea.Cmd {
	return m.toasts.Show(toast.Error("Connection lost").Detail("retrying in 5s"))
}

func (m *model) cycleVariant() tea.Cmd {
	m.variant = (m.variant + 1) % (toast.Pill + 1)
	m.styles = toast.StylesFor(m.theme, m.variant)
	return m.toasts.Show(toast.Of(style.Primary, "Drawn as a "+m.variant.String()))
}

func (m *model) cycleCorner() tea.Cmd {
	m.corner = (m.corner + 1) % len(corners)
	c := corners[m.corner]
	m.toasts.Position(c.x, c.y)
	return m.toasts.Show(toast.Of(style.Secondary, "Stacked "+c.name))
}

// cycleMotion steps the program's motion down, from full to reduced to
// off, and back to full.
func (m *model) cycleMotion() tea.Cmd {
	m.motion = (m.motion + 1) % (anim.Off + 1)
	anim.SetMotion(m.motion)
	return m.toasts.Show(toast.Neutral("Motion: " + [...]string{"full", "reduced", "off"}[m.motion]))
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.toasts.Attach(m.layout()))
	v.AltScreen = true
	v.ReportFocus = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	sc := m.theme.Scope
	files := make([]bloom.Child, 0, len(m.files)+2)
	files = append(files, bloom.Fixed(1, bloom.Text("files").Style(sc.Heading())))
	for _, f := range m.files {
		files = append(files, bloom.Fixed(1, bloom.Text("  "+f).Style(sc.Muted()).Truncate()))
	}
	if len(m.files) == 0 {
		files = append(files, bloom.Fixed(1, bloom.Text("  (empty)").Style(sc.Subtle())))
	}
	about := bloom.Text("Toasts stack in a corner, newest nearest the edge. Each counts down; " +
		"the count stands still while the pointer is over them. alt+t moves the focus to them.").
		Style(sc.Subtle().Italic(true))

	return bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), bloom.Column(
			bloom.Auto(bloom.Row(bloom.Grow(1, about).Max(60))),
			bloom.Fixed(1, nil),
			bloom.Auto(bloom.Column(files...)),
		))),
		bloom.Fixed(1, bloom.Row(bloom.Fill(m.bar))),
	).Keys(
		key.Do(m.keys.Info, func() tea.Cmd {
			return m.toasts.Show(toast.Info("Build cache warmed").Detail("312 packages, 1.2 GB"))
		}),
		key.Do(m.keys.Success, func() tea.Cmd {
			return m.toasts.Show(toast.Success("Deployed web-api to staging").Detail("v2.14.0 · 3 replicas healthy"))
		}),
		key.Do(m.keys.Warning, func() tea.Cmd {
			return m.toasts.Show(toast.Warning("Disk almost full").Detail("/var is at 91%"))
		}),
		key.Do(m.keys.Error, func() tea.Cmd {
			return m.toasts.Show(toast.Error("Couldn't reach the registry").Detail("dial tcp: i/o timeout"))
		}),
		key.Do(m.keys.Delete, m.del),
		key.Do(m.keys.Publish, m.publish),
		key.Do(m.keys.Drop, m.drop),
		key.Do(m.keys.Variant, m.cycleVariant),
		key.Do(m.keys.Corner, m.cycleCorner),
		key.Do(m.keys.Motion, m.cycleMotion),
		key.Do(m.keys.Clear, m.toasts.Clear),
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
