// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command collection is a tour of the collection petal, the model behind
// every list-like petal: the Go standard library's packages as a tree, with
// a cursor that keys, clicks, the wheel and the scrollbar all move, a
// filter that matches fuzzily and highlights what it matched, keeping each
// match's ancestors in sight, and a selection that marks ranges.
//
// Keys: arrows (or h, j, k, l) move and expand, / filters, space marks,
// shift with a move marks a range, ctrl+a marks all and esc none; v changes
// the look, z the density, s the selection mode, and q quits.
package main

import (
	"fmt"
	"os"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	tint "github.com/lrstanley/bubbletint/v2"
)

const (
	paneList   bloom.ID = "packages"
	paneFilter bloom.ID = "filter"
)

// appKeys are the app's bindings, on the root.
type appKeys struct {
	Quit, Exit, Filter, Look, Density, Mode key.Binding
}

func defaultAppKeys() appKeys {
	return appKeys{
		Quit:    key.New("app.quit", "quit", "q"),
		Exit:    key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
		Filter:  key.New("app.filter", "filter", "/"),
		Look:    key.New("app.look", "look", "v"),
		Density: key.New("app.density", "density", "z"),
		Mode:    key.New("app.mode", "selection", "s"),
	}
}

// filterKeys are the filter's, besides the text it types.
type filterKeys struct {
	Clear, Done key.Binding
}

func defaultFilterKeys() filterKeys {
	return filterKeys{
		Clear: key.New("filter.clear", "clear", "ctrl+u"),
		Done:  key.New("filter.done", "done", "esc", "enter", "down"),
	}
}

var (
	_ = key.Register(defaultAppKeys())
	_ = key.Register(defaultFilterKeys())
)

var (
	looks     = []collection.Look{collection.Bar, collection.Inverted, collection.Arrow}
	lookNames = []string{"bar", "inverted", "arrow"}
	densities = []string{"compact", "comfortable"}
	modes     = []collection.SelectionMode{collection.SelectMultiple, collection.SelectSingle, collection.SelectNone}
	modeNames = []string{"multiple", "single", "none"}
)

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	app   appKeys
	fk    filterKeys
	w, h  int

	list   *collection.Model
	query  string
	status string

	look, density, mode int
}

func newModel() *model {
	m := &model{
		theme:  theme.New(tint.TintTokyoNight, colorprofile.TrueColor),
		app:    defaultAppKeys(),
		fk:     defaultFilterKeys(),
		status: "/ filters · space marks · enter opens",
	}
	m.ui = bloom.New(bloom.WithFocus(&m.focus), bloom.WithColors(theme.Colors(m.theme)))
	m.list = collection.New(packages()).
		SetID(paneList).
		FocusFrom(&m.focus).
		Selection(modes[m.mode]).
		Empty("no packages match").
		StylesFunc(m.styles).
		OnActivate(func(e collection.Event) tea.Cmd {
			m.status = "opened " + e.Key
			return nil
		}).
		OnSelect(func(msg collection.SelectMsg) tea.Cmd {
			m.status = fmt.Sprintf("%d selected", len(msg.Keys))
			return nil
		})
	m.list.SetExpanded("net", true).SetExpanded("net/http", true)
	m.focus.Set(paneList)
	return m
}

// styles are the list's, in the look and density chosen, on the panel.
func (m *model) styles() collection.Styles {
	density := collection.Compact
	if m.density == 1 {
		density = collection.Comfortable
	}
	return collection.StylesFor(m.theme.On(style.Surface), looks[m.look], density)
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
	v.WindowTitle = "collection"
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
	return []key.Handler{
		key.Do(m.app.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.Exit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.app.Filter, func() tea.Cmd { m.focus.Set(paneFilter); return nil }),
		key.Do(m.app.Look, func() tea.Cmd { m.look = (m.look + 1) % len(looks); return nil }),
		key.Do(m.app.Density, func() tea.Cmd { m.density = (m.density + 1) % len(densities); return nil }),
		key.Do(m.app.Mode, func() tea.Cmd {
			m.mode = (m.mode + 1) % len(modes)
			m.list.Selection(modes[m.mode])
			return nil
		}),
	}
}

// filterHandlers type into the query, capturing text so q types rather
// than quits.
func (m *model) filterHandlers() []key.Handler {
	set := func(q string) {
		m.query = q
		m.list.Filter(strings.TrimSpace(q))
	}
	return []key.Handler{
		key.Captures(key.CaptureText),
		key.Func(func(msg tea.KeyPressMsg) (tea.Cmd, bool) {
			switch {
			case key.IsText(msg):
				set(m.query + msg.Text)
				return nil, true
			case msg.Code == tea.KeyBackspace && m.query != "":
				q := []rune(m.query)
				set(string(q[:len(q)-1]))
				return nil, true
			}
			return nil, false
		}),
		key.Do(m.fk.Clear, func() tea.Cmd { set(""); return nil }).When(func() bool { return m.query != "" }),
		key.Do(m.fk.Done, func() tea.Cmd { m.focus.Set(paneList); return nil }),
	}
}

func (m *model) layout() bloom.Child {
	t := m.theme
	panel := t.On(style.Surface)
	inset := t.On(style.Inset)

	focused := m.focus.Is(paneFilter)
	field := inset.Field(state(focused))
	input := bloom.Text("/ " + m.query).Style(field).Cursor(tea.NewCursor(2+ansi.StringWidth(m.query), 0))
	if m.query == "" && !focused {
		input = bloom.Text("/ filter").Style(style.Onto(inset.Subtle(), field))
	}
	filter := bloom.Box(field.Padding(0, 1), input).ID(paneFilter).Focusable().Keys(m.filterHandlers()...)

	setting := func(name, value string) bloom.Child {
		return bloom.Row(bloom.Text(name+" ").Style(t.Muted()), bloom.Text(value).Style(t.Heading()))
	}
	head := bloom.Row(
		bloom.Text(" collection ").Style(t.Tone(style.Primary, style.Solid, style.Idle)),
		setting("look", lookNames[m.look]),
		setting("density", densities[m.density]),
		setting("selection", modeNames[m.mode]),
	).Gap(3)

	list := bloom.Box(panel.Box(state(m.list.Focused())).Padding(0, 1), m.list)
	footer := bloom.Row(
		bloom.Fill(bloom.Text(m.status).Style(t.Subtle()).Truncate()),
		bloom.Text("v look · z density · s selection · q quit").Style(t.Subtle()),
	)
	return bloom.Box(t.Fill().Padding(1, 2), bloom.Column(
		bloom.Fixed(1, head),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, filter),
		bloom.Fixed(1, nil),
		bloom.Fill(list),
		bloom.Fixed(1, footer),
	)).ID("app").Keys(m.handlers()...)
}

func state(focused bool) style.State {
	if focused {
		return style.Focus
	}
	return style.Idle
}

// stdlib is some of the Go standard library's packages, by path.
var stdlib = []string{
	"archive/tar", "archive/zip", "bufio", "bytes", "cmp", "compress/bzip2",
	"compress/flate", "compress/gzip", "compress/zlib", "container/heap",
	"container/list", "container/ring", "context", "crypto/aes", "crypto/cipher",
	"crypto/ecdsa", "crypto/ed25519", "crypto/hmac", "crypto/rand", "crypto/rsa",
	"crypto/sha256", "crypto/tls", "crypto/x509", "database/sql", "embed",
	"encoding/base64", "encoding/binary", "encoding/csv", "encoding/hex",
	"encoding/json", "encoding/xml", "errors", "flag", "fmt", "go/ast",
	"go/parser", "go/token", "hash/crc32", "html/template", "image/color",
	"image/png", "io", "io/fs", "io/ioutil", "iter", "log", "log/slog", "maps", "math",
	"math/big", "math/rand", "mime/multipart", "net", "net/http",
	"net/http/cookiejar", "net/http/httptest", "net/http/httputil",
	"net/http/pprof", "net/mail", "net/netip", "net/rpc", "net/smtp", "net/url",
	"os", "os/exec", "os/signal", "path", "path/filepath", "reflect", "regexp",
	"runtime", "runtime/debug", "runtime/pprof", "slices", "sort", "strconv",
	"strings", "sync", "sync/atomic", "testing", "testing/fstest", "text/tabwriter",
	"text/template", "time", "unicode", "unicode/utf8", "unique", "unsafe",
}

// packages are stdlib as a tree, each package a child of the one its path
// is under: "net/http" under "net". io/ioutil is disabled, with why, and
// unsafe is marked as dangerous.
func packages() collection.Items {
	type node struct {
		item collection.Item
		kids []*node
	}
	root := &node{}
	byPath := map[string]*node{"": root}
	var add func(path string) *node
	add = func(path string) *node {
		if n, ok := byPath[path]; ok {
			return n
		}
		parent, name, ok := strings.CutLast(path, "/")
		if !ok {
			parent, name = "", path
		}
		p := add(parent)
		n := &node{item: collection.Item{Key: path, Text: name}}
		switch path {
		case "io/ioutil":
			n.item.Disabled, n.item.Reason = true, "deprecated: use io and os"
		case "unsafe":
			n.item.Danger = true
		}
		p.kids = append(p.kids, n)
		byPath[path] = n
		return n
	}
	for _, p := range stdlib {
		add(p)
	}
	var build func(n *node) collection.Items
	build = func(n *node) collection.Items {
		out := make(collection.Items, 0, len(n.kids))
		for _, k := range n.kids {
			it := k.item
			if len(k.kids) > 0 {
				it.Children = build(k)
			}
			out = append(out, it)
		}
		return out
	}
	return build(root)
}
