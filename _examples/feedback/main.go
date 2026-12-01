// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command feedback is a tour of the feedback petal's one vocabulary for
// what can't run: a secret's actions, each allowed, not checked yet,
// denied, not possible here, blocked by read-only mode, or waiting on an
// approval, marked the same way in a menu, on buttons and in the footer,
// with a tooltip that says why. An action that can't run still answers its
// key and its click, by saying why.
//
// Keys: the actions' own (c, e, r, d, p, S), or the menu's arrows and
// enter; o turns read-only mode on and off, v changes how keys are drawn,
// and q quits.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

const paneMenu bloom.ID = "actions"

// appKeys are the app's own bindings, besides the actions'.
type appKeys struct {
	Quit, Exit, ReadOnly, Look key.Binding
}

func defaultAppKeys() appKeys {
	return appKeys{
		Quit:     key.New("app.quit", "quit", "q"),
		Exit:     key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
		ReadOnly: key.New("app.read-only", "read-only", "o"),
		Look:     key.New("app.look", "keys", "v"),
	}
}

// actionKeys are the bindings of the secret's actions.
type actionKeys struct {
	Copy, Edit, Rotate, Delete, Promote, Seal key.Binding
}

func defaultActionKeys() actionKeys {
	return actionKeys{
		Copy:    key.New("secret.copy", "copy", "c"),
		Edit:    key.New("secret.edit", "edit", "e"),
		Rotate:  key.New("secret.rotate", "rotate", "r"),
		Delete:  key.New("secret.delete", "delete", "d"),
		Promote: key.New("secret.promote", "promote", "p"),
		Seal:    key.New("secret.seal", "seal", "S"),
	}
}

var (
	_ = key.Register(defaultAppKeys())
	_ = key.Register(defaultActionKeys())
)

// action is something to do with the secret, and whether it can run.
type action struct {
	b key.Binding
	// status is whether it can run, and why why not, as the server would
	// say; write is set for what read-only mode blocks.
	status feedback.Status
	why    string
	write  bool
	// done is what it reports once it has run.
	done string
	// button is its button, for those that have one.
	button *control.Button
}

func newActions(k actionKeys) []*action {
	return []*action{
		{b: k.Copy, done: "copied the password"},
		{b: k.Edit, write: true, done: "opened the editor"},
		{
			b: k.Rotate, write: true, done: "rotated: the server allowed it",
			status: feedback.Unknown, why: "Not checked yet whether you may rotate it: try it",
		},
		{
			b: k.Delete, write: true,
			status: feedback.Denied, why: "Your token needs delete on secret/app/db",
		},
		{
			b: k.Promote, write: true, done: "asked for approval to promote",
			status: feedback.Pending, why: "Runs once two operators approve it",
		},
		{
			b:      k.Seal,
			status: feedback.Unavailable, why: "Not on a standby node: seal the active one",
		},
	}
}

// kbdLooks are the ways keys are drawn, which v cycles through.
var kbdLooks = []struct {
	name string
	kbd  func(style.Scope, style.State) key.Kbd
}{{"bare", key.Bare}, {"chips", key.Chips}, {"brackets", key.Brackets}}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	app   appKeys
	w, h  int

	actions  []*action
	menu     *collection.Model
	help     *help.Bar
	readOnly bool
	look     int
	status   string
}

func newModel() *model {
	m := &model{
		theme:   theme.New(tint.TintTokyoNight, colorprofile.TrueColor),
		app:     defaultAppKeys(),
		actions: newActions(defaultActionKeys()),
		status:  "every action answers: what can't run says why",
	}
	over := m.theme.On(style.Overlay)
	m.ui = bloom.New(
		bloom.WithFocus(&m.focus),
		bloom.WithColors(theme.Colors(m.theme)),
		bloom.WithTooltips(bloom.Tooltips{Style: over.Fill().Padding(0, 1)}),
	)
	items := make(collection.Items, len(m.actions))
	for i, a := range m.actions {
		items[i] = collection.Item{Key: a.b.ID, Text: a.b.Label}
	}
	m.menu = collection.New(items).
		SetID(paneMenu).
		FocusFrom(&m.focus).
		StylesFunc(func() collection.Styles { return collection.DefaultStyles(m.theme.On(style.Surface)) }).
		HideScrollbar(true). // on the panel's border instead
		Render(m.menuRow).
		// Items aren't disabled, so what can't run is still activated, and
		// says why.
		OnActivate(func(e collection.Event) tea.Cmd { return m.use(m.find(e.Key)) })
	// The actions that write have buttons in their tones.
	for _, b := range []struct {
		id   string
		tone style.Tone
	}{{"secret.edit", style.Primary}, {"secret.delete", style.Danger}, {"secret.promote", style.Warning}} {
		a := m.find(b.id)
		a.button = control.NewButton(a.b.Label).
			Styles(control.ButtonStylesFor(m.theme.Scope, b.tone, style.Solid)).
			OnPress(func() tea.Cmd { return m.use(a) })
	}
	m.focus.Set(paneMenu)
	// The footer is the actions' keys, each marked as the menu marks it, in
	// the key look chosen, and a click away.
	m.help = help.NewBar(m.ui).Annotate(m.annotate).StylesFunc(func() help.BarStyles {
		st := help.BarStylesFor(m.theme.Scope, help.Plain)
		st.Hints = m.styles(m.theme.Scope)
		return st
	})
	return m
}

// find is the action of binding ID id.
func (m *model) find(id string) *action {
	for _, a := range m.actions {
		if a.b.ID == id {
			return a
		}
	}
	return nil
}

// check is whether a can run now: read-only mode blocks every write,
// whatever the server allows.
func (m *model) check(a *action) (st feedback.Status, why string) {
	if m.readOnly && a.write {
		return feedback.ReadOnly, "Read-only mode is on: o turns it off"
	}
	return a.status, a.why
}

// use runs a, or says why it can't.
func (m *model) use(a *action) tea.Cmd {
	if a == nil {
		return nil
	}
	st, why := m.check(a)
	if !st.Runs() {
		m.status = fmt.Sprintf("can't %s: %s", a.b.Label, feedback.Tip(st, why))
		return nil
	}
	if st == feedback.Unknown {
		// Tried, and the server allowed it, so it's known now.
		a.status, a.why = feedback.Allowed, ""
	}
	m.status = a.done
	return nil
}

// styles are how marks are drawn on sc, in the key look chosen.
func (m *model) styles(sc style.Scope) feedback.Styles {
	return feedback.StylesFor(sc, kbdLooks[m.look].kbd)
}

// menuRow is a row of the menu: the action marked, and its key.
func (m *model) menuRow(r collection.Row) bloom.Child {
	a := m.actions[r.Index] // the menu's items are the actions, in order
	st, why := m.check(a)
	sc := m.theme.On(style.Surface)
	if r.Cursor && r.Focused {
		sc = m.theme.On(style.SelectedRow)
	}
	fs := m.styles(sc)
	fs.Text = r.Ink.Text
	return bloom.Row(
		bloom.Fill(fs.Item(a.b.Label, st, why)),
		bloom.Auto(bloom.Text(fs.Key(a.b, st))),
	).Gap(2)
}

// legend is the vocabulary: each status, its marks, and what it means.
func (m *model) legend(sc style.Scope) bloom.Child {
	fs := m.styles(sc)
	del := key.New("secret.delete", "delete", "d")
	rows := []bloom.Child{bloom.Fixed(1, bloom.Text("One mark, wherever it shows").Style(sc.Heading()))}
	for _, s := range feedback.Statuses() {
		meaning := s.Reason()
		if meaning == "" {
			meaning = "Runs"
		}
		rows = append(rows, bloom.Fixed(1, bloom.Row(
			bloom.Fixed(12, bloom.Text(s.String()).Style(sc.Muted())),
			bloom.Fixed(16, fs.Hint(del, s, "")),
			bloom.Fill(bloom.Text(meaning).Style(sc.Subtle()).Truncate()),
		)))
	}
	return bloom.Column(rows...)
}

// buttons are the actions' buttons, marked by their status: dimmed where
// they can't run, with their mark before their label, and why in their
// tooltip, which a click on one that can't run pins open.
func (m *model) buttons() bloom.Child {
	var out []bloom.Child
	for _, a := range m.actions {
		if a.button != nil {
			out = append(out, a.button.Status(m.check(a)))
		}
	}
	return bloom.Row(out...).Gap(2)
}

// annotate marks each action's hint in the footer with whether it can run,
// and leaves the rest of the keys to the menu and the header.
func (m *model) annotate(h *help.Hint) {
	a := m.find(h.ID)
	h.Secondary = a == nil
	if a != nil {
		h.Status, h.Why = m.check(a)
	}
}

// appHints are the app's own keys, which always run.
func (m *model) appHints(sc style.Scope) bloom.Child {
	fs := m.styles(sc)
	var hints []bloom.Child
	for _, b := range []key.Binding{m.app.ReadOnly, m.app.Look, m.app.Quit} {
		hints = append(hints, fs.Hint(b, feedback.Allowed, ""))
	}
	return bloom.Row(hints...).Gap(2)
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "feedback"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (m *model) handlers() []key.Handler {
	hs := []key.Handler{
		key.Do(m.app.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.Exit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.ReadOnly, func() tea.Cmd {
			m.readOnly = !m.readOnly
			m.status = "read-only mode " + onOff(m.readOnly)
			return nil
		}),
		key.Do(m.app.Look, func() tea.Cmd { m.look = (m.look + 1) % len(kbdLooks); return nil }),
	}
	for _, a := range m.actions {
		// Bound whatever their status, so each key answers.
		hs = append(hs, key.Do(a.b, func() tea.Cmd { return m.use(a) }))
	}
	return hs
}

func (m *model) layout() bloom.Child {
	t := m.theme
	panel := t.On(style.Surface)

	setting := func(name, value string) bloom.Child {
		return bloom.Row(bloom.Text(name+" ").Style(t.Muted()), bloom.Text(value).Style(t.Heading()))
	}
	head := bloom.Row(
		bloom.Text(" feedback ").Style(t.Tone(style.Primary, style.Solid, style.Idle)),
		bloom.Text("secret/app/db").Style(t.Text()),
		setting("keys", kbdLooks[m.look].name),
		setting("read-only", onOff(m.readOnly)),
		bloom.Space(),
		m.appHints(t.Scope),
	).Gap(3)

	// The menu's scrollbar is on the panel's right border.
	menu := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		return bloom.Box(panel.Box(state(m.menu.Focused())).Padding(0, 1), m.menu).
			Edge(bloom.Right, bloom.Stretch, m.menu.Scrollbar(ctx))
	})
	legend := bloom.Box(panel.Box(style.Idle).Padding(0, 1), m.legend(panel))
	return bloom.Box(t.Fill().Padding(1, 2), bloom.Column(
		bloom.Fixed(1, head),
		bloom.Fixed(1, nil),
		bloom.Fixed(9, bloom.Row(bloom.Fixed(26, menu), bloom.Fill(legend)).Gap(2)),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, m.buttons()),
		bloom.Space(),
		bloom.Fixed(1, bloom.Text(m.status).Style(t.Muted()).Truncate()),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, m.help),
	)).ID("app").Keys(m.handlers()...)
}

func state(focused bool) style.State {
	if focused {
		return style.Focus
	}
	return style.Idle
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}
