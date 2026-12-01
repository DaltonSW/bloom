// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command help is a tour of the help petal: a footer of the keys that work
// now, made from the same bindings the keys run, that gives way as it
// narrows, an overlay of every key, grouped by scope, to filter and run
// from, and a dialog with its own keys on its border, only as wide as they
// are. Each file's actions are marked with whether they can run: README.md
// can't be deleted, sharing hasn't been checked yet, and read-only mode
// blocks every write. Space is a leader key: a moment after it, the
// which-key lists what can follow, in groups.
//
// Keys: the files' own (enter, e, r, d, s, y), ? for every key, o turns
// read-only mode on and off, v changes how the footer looks, [ and ] narrow
// and widen it, and q quits. After space: f and a file's action, t and a
// toggle (w changes where the which-key goes), or q to quit. Every hint is
// a click away, too.
package main

import (
	"fmt"
	"os"
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

const (
	paneFiles bloom.ID = "files"
	dlgDelete bloom.ID = "confirm"
)

// appKeys are the app's own bindings, on the root, so they work wherever
// the focus is.
type appKeys struct {
	Quit, Exit, ReadOnly, Look, Shape, Narrow, Widen key.Binding
}

// The keys after the leader, space, are second keys of the bindings that
// have one of their own, which the footer shows, and the which-key lists
// in groups: "space f" the files', "space t" the toggles.
func defaultAppKeys() appKeys {
	return appKeys{
		Quit:     key.New("app.quit", "quit", "q", "space q").WithWeight(2),
		Exit:     key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
		ReadOnly: key.New("app.read-only", "read-only", "o", "space t o"),
		Look:     key.New("app.look", "look", "v", "space t v"),
		Shape:    key.New("app.shape", "which-key shape", "space t w").WithSecondary(),
		Narrow:   key.New("app.narrow", "narrower", "[").WithGroup("width"),
		Widen:    key.New("app.widen", "wider", "]").WithGroup("width"),
	}
}

// confirmKeys are the delete dialog's.
type confirmKeys struct {
	Yes, No key.Binding
}

func defaultConfirmKeys() confirmKeys {
	return confirmKeys{
		Yes: key.New("confirm.yes", "delete", "y", "enter"),
		No:  key.New("confirm.no", "cancel", "n", "esc"),
	}
}

// fileKeys are what can be done to the file under the cursor.
type fileKeys struct {
	Edit, Rename, Delete, Share, Copy key.Binding
}

func defaultFileKeys() fileKeys {
	return fileKeys{
		Edit:   key.New("file.edit", "edit", "e", "space f e").WithWeight(1),
		Rename: key.New("file.rename", "rename", "r", "space f r").WithWeight(1),
		Delete: key.New("file.delete", "delete", "d", "space f d").WithWeight(1),
		Share:  key.New("file.share", "share", "s", "space f s").WithWeight(1),
		Copy:   key.New("file.copy", "copy path", "y", "space f y").WithWeight(1),
	}
}

var (
	_ = key.Register(defaultAppKeys())
	_ = key.Register(defaultFileKeys())
	_ = key.Register(defaultConfirmKeys())
)

// looks are how the footer can look, which v cycles through.
var looks = []struct {
	name string
	look help.Look
}{{"dots", help.Dots}, {"plain", help.Plain}, {"chips", help.Chips}, {"powerline", help.Powerline}}

// shapes are where the which-key can go, which space t w cycles through.
var shapes = []struct {
	name  string
	shape help.Shape
}{{"sheet", help.Sheet}, {"popup", help.Popup}, {"columns", help.Columns}}

// widths are how wide the footer can be, of the window, in percent, which
// [ and ] step through.
var widths = []int{100, 75, 55, 35}

var files = []string{"README.md", "go.mod", "main.go", "help.go", "notes.txt"}

type model struct {
	ui      *bloom.Root
	focus   bloom.Focus
	theme   *style.Theme
	app     appKeys
	file    fileKeys
	confirm confirmKeys
	w, h    int

	files *collection.Model
	bar   *help.Bar      // the footer
	keys  *help.Overlay  // every key, on ?
	which *help.WhichKey // the keys that can follow space
	ask   *help.Bar      // the delete dialog's keys, on its border

	readOnly bool
	shared   map[string]bool // files shared, whose sharing is known to work
	deleting string          // the file the dialog asks to delete, if it's open
	look     int
	shape    int
	width    int
	status   string
}

func newModel() *model {
	m := &model{
		theme:   theme.New(tint.TintTokyoNight, colorprofile.TrueColor),
		app:     defaultAppKeys(),
		file:    defaultFileKeys(),
		confirm: defaultConfirmKeys(),
		shared:  map[string]bool{},
		status:  "the footer is the keys that work now · ? lists every key",
	}
	over := m.theme.On(style.Overlay)
	m.ui = bloom.New(
		bloom.WithFocus(&m.focus),
		bloom.WithColors(theme.Colors(m.theme)),
		bloom.WithTooltips(bloom.Tooltips{Style: over.Fill().Padding(0, 1)}),
	)
	m.files = collection.New(collection.Strings(files...)).
		SetID(paneFiles).
		FocusFrom(&m.focus).
		StylesFunc(func() collection.Styles { return collection.DefaultStyles(m.theme.On(style.Surface)) }).
		HideScrollbar(true). // on the panel's border instead
		OnActivate(func(e collection.Event) tea.Cmd { m.status = "opened " + e.Key; return nil }).
		Keys(m.fileHandlers()...)
	m.focus.Set(paneFiles)

	// The footer and the overlay read the bindings the root routes, and ask
	// the model only what the bindings don't say.
	m.bar = help.NewBar(m.ui).StylesFunc(m.barStyles).Annotate(m.annotate)
	m.keys = help.NewOverlay(m.ui).
		StylesFunc(func() help.OverlayStyles { return help.DefaultOverlayStyles(m.theme.Scope) }).
		Annotate(m.annotate).
		ScopeName(func(s bloom.KeyScope) string {
			switch s.ID {
			case paneFiles:
				return "Files"
			case "app":
				return "App"
			}
			return "" // named for its keys, such as "Focus"
		})
	// The which-key names the toggles' group, which would be named "app"
	// for its bindings' IDs, and goes by the files as a popup.
	m.which = help.NewWhichKey(m.ui).
		StylesFunc(func() help.WhichKeyStyles { return help.WhichKeyStylesFor(m.theme.Scope, shapes[m.shape].shape) }).
		Annotate(m.annotate).
		Group("space t", "toggle").
		Near(func() bloom.ID { return paneFiles })
	// The dialog's bar is its own keys alone: the focus keys, and the
	// overlay's toggle, go without saying there.
	m.ask = help.NewBar(m.ui).
		StylesFunc(func() help.BarStyles {
			st := help.DefaultBarStyles(m.theme.On(style.Overlay))
			st.Bar = st.Bar.Padding(0, 1)
			return st
		}).
		Annotate(func(h *help.Hint) { h.Secondary = h.ID != m.confirm.Yes.ID && h.ID != m.confirm.No.ID })
	return m
}

// barStyles are the footer's styles, in the look chosen, on a raised bar.
func (m *model) barStyles() help.BarStyles {
	bar := m.theme.On(style.Raised)
	st := help.BarStylesFor(bar, looks[m.look].look)
	st.Bar = bar.Fill().Padding(0, 1)
	return st
}

// current is the file under the cursor.
func (m *model) current() string {
	if r, ok := m.files.Cursor(); ok {
		return r.Key
	}
	return ""
}

// check is whether the file action with binding ID id can run on the file
// under the cursor, and why not.
func (m *model) check(id string) (st feedback.Status, why string) {
	f := m.current()
	write := id == m.file.Edit.ID || id == m.file.Rename.ID || id == m.file.Delete.ID
	switch {
	case m.readOnly && write:
		return feedback.ReadOnly, "Read-only mode is on: o turns it off"
	case id == m.file.Delete.ID && f == "README.md":
		return feedback.Denied, "README.md is protected"
	case id == m.file.Share.ID && !m.shared[f]:
		return feedback.Unknown, "Not checked yet whether " + f + " can be shared: try it"
	}
	return feedback.Allowed, ""
}

// annotate marks each file action with whether it can run.
func (m *model) annotate(h *help.Hint) {
	switch h.ID {
	case m.file.Edit.ID, m.file.Rename.ID, m.file.Delete.ID, m.file.Share.ID, m.file.Copy.ID:
		h.Status, h.Why = m.check(h.ID)
	}
}

// use runs the file action with binding ID id, or says why it can't.
func (m *model) use(id, done string) func() tea.Cmd {
	return func() tea.Cmd {
		st, why := m.check(id)
		if !st.Runs() {
			m.status = "can't: " + feedback.Tip(st, why)
			return nil
		}
		if id == m.file.Share.ID {
			// Tried, and it worked, so it's known now.
			m.shared[m.current()] = true
		}
		m.status = done + " " + m.current()
		return nil
	}
}

// askDelete opens the dialog that asks whether to delete the file under
// the cursor, or says why it can't be.
func (m *model) askDelete() tea.Cmd {
	if st, why := m.check(m.file.Delete.ID); !st.Runs() {
		m.status = "can't: " + feedback.Tip(st, why)
		return nil
	}
	m.deleting = m.current()
	return nil
}

// fileHandlers are the files' actions, on the list's node, so they're
// listed with its keys, and work while it has focus.
func (m *model) fileHandlers() []key.Handler {
	return []key.Handler{
		key.Do(m.file.Edit, m.use(m.file.Edit.ID, "editing")),
		key.Do(m.file.Rename, m.use(m.file.Rename.ID, "renaming")),
		key.Do(m.file.Delete, m.askDelete),
		key.Do(m.file.Share, m.use(m.file.Share.ID, "shared")),
		key.Do(m.file.Copy, m.use(m.file.Copy.ID, "copied the path of")),
	}
}

func (m *model) handlers() []key.Handler {
	return []key.Handler{
		key.Do(m.app.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.Exit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.ReadOnly, func() tea.Cmd {
			m.readOnly = !m.readOnly
			m.status = "read-only mode " + onOff(m.readOnly)
			return nil
		}),
		key.Do(m.app.Look, func() tea.Cmd { m.look = (m.look + 1) % len(looks); return nil }),
		key.Do(m.app.Shape, func() tea.Cmd {
			m.shape = (m.shape + 1) % len(shapes)
			m.status = "which-key shape: " + shapes[m.shape].name
			return nil
		}),
		key.Do(m.app.Narrow, func() tea.Cmd { m.width = min(m.width+1, len(widths)-1); return nil }),
		key.Do(m.app.Widen, func() tea.Cmd { m.width = max(m.width-1, 0); return nil }),
	}
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := m.ui.Key(msg)
		cmd = tea.Batch(cmd, kcmd)
	case tea.PasteMsg:
		pcmd, _ := m.keys.Update(msg, m.ui.Frame()) // into the overlay's filter
		cmd = tea.Batch(cmd, pcmd)
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "help"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// about is what the panel beside the files says.
const about = "The footer is made from the bindings the keys run, so it shows " +
	"what works now: move to README.md and delete is marked, as it can't be " +
	"deleted. Narrow the footer with [ and the least important hints give " +
	"way first, ending in \"? more\". Every hint is a click away.\n\n" +
	"? opens every key, by scope. Type to find one, and enter runs it."

func (m *model) layout() bloom.Child {
	t := m.theme
	panel := t.On(style.Surface)
	setting := func(name, value string) bloom.Child {
		return bloom.Row(bloom.Text(name+" ").Style(t.Muted()), bloom.Text(value).Style(t.Heading()))
	}
	head := bloom.Row(
		bloom.Text(" help ").Style(t.Tone(style.Primary, style.Solid, style.Idle)),
		setting("look", looks[m.look].name),
		setting("footer", strconv.Itoa(widths[m.width])+"%"),
		setting("read-only", onOff(m.readOnly)),
	).Gap(3)

	// The files' scrollbar is on the panel's right border.
	list := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		return bloom.Box(panel.Box(state(m.files.Focused())).Padding(0, 1), m.files).
			Edge(bloom.Right, bloom.Stretch, m.files.Scrollbar(ctx))
	})
	info := bloom.Box(panel.Box(style.Idle).Padding(0, 1), bloom.Text(about).Style(panel.Muted()))
	footer := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		return bloom.Row(bloom.Fixed(ctx.Width()*widths[m.width]/100, m.bar))
	})

	page := bloom.Box(t.Fill().Padding(1, 2, 0), bloom.Column(
		bloom.Fixed(1, head),
		bloom.Fixed(1, nil),
		bloom.Fixed(len(files)+2, bloom.Row(bloom.Fixed(24, list), bloom.Fill(info)).Gap(2)),
		bloom.Space(),
		bloom.Fixed(1, bloom.Text(m.status).Style(t.Muted()).Truncate()),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, footer),
	))

	var layers []bloom.LayerNode
	if m.deleting != "" {
		layers = append(layers, m.dialog())
	}
	// The overlay goes over it all, the dialog too, and ? opens it from
	// anywhere. The which-key goes over that.
	return m.which.Attach(m.keys.Attach(bloom.Overlay(page, layers...).ID("app").Keys(m.handlers()...)))
}

// dialog asks whether to delete a file, with its keys on its border, as
// wide as they are.
func (m *model) dialog() bloom.LayerNode {
	sc := m.theme.On(style.Overlay)
	done := func(status string) func() tea.Cmd {
		return func() tea.Cmd {
			m.status, m.deleting = status, ""
			return nil
		}
	}
	body := bloom.Text("Delete " + m.deleting + "? It can't be undone.").Style(sc.Text())
	box := bloom.Box(sc.Frame(style.Danger, style.Idle).Padding(1, 2), body).
		Edge(bloom.Top, bloom.Start, bloom.Text(" Delete ").Style(sc.Heading())).
		Edge(bloom.Bottom, bloom.End, m.ask)
	return bloom.Layer(box).ID(dlgDelete).Modal().Backdrop(fx.Dim{Amount: 0.5}).Keys(
		key.Do(m.confirm.Yes, done("deleted "+m.deleting)),
		key.Do(m.confirm.No, done("kept "+m.deleting)),
	)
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
