// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/match"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// mode is a page the first page's query opens by starting with prefix.
type mode struct {
	prefix, name string
	page         func() Page
}

// level is a page open in the palette.
type level struct {
	page Page
	// prefix is the mode's prefix of a page a mode opened, or "".
	prefix string
	// first is set for the palette's first page, of the app's commands
	// and the keymap's, whose query opens modes.
	first bool
	// cmds are the page's own commands, then those it loaded.
	cmds []Command
	// recent are the indexes in cmds of the commands run lately, latest
	// first, on the first page.
	recent []int
	// query is what was typed on the page as the page after it opened,
	// put back on going back to it.
	query string
	// tried is set once a command of the page has previewed, so leaving
	// it puts back what it showed.
	tried bool
}

// Model is a command palette: every action of the app, searchable from
// one box, in a layer over the screen. Make one with [New], and put it
// over the app's layout with [Model.Attach]:
//
//	m.palette = palette.New(m.ui).Commands(goTo...).Recent(5)
//	...
//	return m.palette.Attach(page) // : opens it, wherever the focus is
//
// Its first page lists the commands run lately, the program's own, and
// the actions of the keymap in effect, as [bloom.Root.Bindings] has them
// as it opens: it's modal, so the bindings under it don't reach keys while
// it's open. An action it runs, it runs once it has closed, in the frame
// drawn without it, with [bloom.Root.RunNext].
type Model struct {
	id     bloom.ID
	root   *bloom.Root
	styles styled.Styles[Styles]
	shape  Shape
	drawn  Styles // the styles of the layout drawn last
	keys   key.Keys[KeyMap]
	own    map[string]bool // the IDs of keys

	cmds     []Command // the program's own, on the first page
	acts     []Command // the keymap's actions, as the palette opened
	keymap   bool      // the first page lists the keymap's actions
	annotate func(*help.Hint)
	modes    []mode
	matcher  collection.Matcher
	keep     int      // how many recent commands to keep
	recent   []string // the IDs of the commands run lately, latest first

	stack []*level // the pages open, the first first; none while it's closed
	in    *input.Text
	list  *list.Model
	bar   *help.Bar
	f     match.Func // the query, compiled as the rows were last rebuilt
	// moved is set once the user moves the cursor, by key or mouse, since
	// the query last changed, so commands that stream in leave it be.
	moved bool
	// previewed is the key of the row previewed last on the page on top.
	previewed string

	loadDelay time.Duration
	seq       int                // the load asked for last
	stop      context.CancelFunc // cancels the load on its way, or nil
	loading   bool               // a load is on its way
	loadErr   error              // why the last load failed
	spinner   *feedback.Spinner
	spin      func() tea.Cmd // the spinner's Start, or its beats left out in tests

	onRun func(Command) tea.Cmd
}

// New returns a palette of the bindings of root, the program's, closed,
// with the default styles and keys, listing the keymap's actions.
func New(root *bloom.Root) *Model {
	m := &Model{
		root:    root,
		keys:    key.NewKeys(DefaultKeyMap()),
		keymap:  true,
		matcher: collection.Fuzzy,
	}
	m.styles = styled.New(func(sc style.Scope) Styles { return StylesFor(sc, m.shape) })
	m.drawn = m.st()
	m.in = input.NewText().Clearable(true).
		StylesFunc(func(style.Scope) input.Styles { return m.drawn.Input }).
		OnChange(m.edited)
	m.list = list.New(nil).Filterable(false).HideScrollbar(true).
		Selection(list.SelectNone).
		Render(m.row).
		StylesFunc(func(style.Scope) list.Styles { return m.drawn.List }).
		OnMove(func(list.Event) tea.Cmd { m.moved = true; return m.syncPreview() }).
		OnActivate(func(e list.Event) tea.Cmd { return m.activate(e.Key) }).
		Empty("", "")
	// The query takes the keys; the list takes the mouse.
	m.list.RowKeyMap(collection.KeyMap{})
	m.bar = help.NewBar(root).More("").
		StylesFunc(func(style.Scope) help.BarStyles { return m.drawn.Bar }).
		Annotate(m.barHint)
	m.loadDelay = loadDelayDefault
	m.spinner = feedback.NewSpinner("Searching…").
		StylesFunc(func(style.Scope) feedback.SpinnerStyles { return m.drawn.Loading })
	m.spin = m.spinner.Start
	m.syncInput()
	return m.SetID(bloom.NewID("palette"))
}

// ID returns the ID of the palette's layer.
func (m *Model) ID() bloom.ID { return m.id }

// SetID sets the ID of the palette's layer, from which the IDs of its
// parts are made, in place of the one [New] made.
func (m *Model) SetID(id bloom.ID) *Model {
	m.id = id
	m.in.SetID(id.Sub("query"))
	m.list.SetID(id.Sub("list"))
	m.bar.SetID(id.Sub("keys"))
	return m
}

// Shape sets where the palette goes: a [Dialog] unless it's set.
func (m *Model) Shape(s Shape) *Model {
	m.shape = s
	m.styles.Reset()
	return m
}

// Styles sets how the palette looks, whatever the theme, in place of those of
// its [Model.Shape].
func (m *Model) Styles(s Styles) *Model {
	m.styles.Set(s)
	return m
}

// StylesFunc sets fn to give the styles each time the palette is drawn, for
// the theme it's drawn with, in place of those of its [Model.Shape]. It runs
// each time, so styles that are slow to make are best kept until what they're
// made from changes.
func (m *Model) StylesFunc(fn func(sc style.Scope) Styles) *Model {
	m.styles.Func(fn)
	return m
}

func (m *Model) st() Styles { return m.styles.On(m.root.Theme().Scope) }

// KeyMap sets the palette's keys.
func (m *Model) KeyMap(km KeyMap) *Model {
	m.keys.Set(km)
	m.syncInput()
	return m
}

// Rebind has the palette take its keys from lk, such as the user's
// keymap, by their IDs: its own, and its query's.
func (m *Model) Rebind(lk key.Lookup) *Model {
	m.keys.Use(lk)
	m.in.Rebind(lk)
	m.syncInput()
	return m
}

// km returns the palette's keys in effect.
func (m *Model) km() *KeyMap {
	if m.keys.Sync() {
		m.syncInput()
	}
	return m.keys.Get()
}

// syncInput gives the query the keys it takes from the palette, before
// its own: those that move the cursor, run, and go back. Its editing keys
// go without saying, so the palette's bar leaves them out.
func (m *Model) syncInput() {
	km := m.keys.Get()
	m.own = map[string]bool{}
	for _, b := range key.All(km) {
		m.own[b.ID] = true
	}
	ik := input.DefaultTextKeyMap()
	ik.Submit = ik.Submit.WithDisabled(true)
	// Complete takes the ghost text, and more.
	ik.Accept = ik.Accept.WithDisabled(true)
	keep := ik.Clear.ID
	key.Each(&ik, func(b *key.Binding) {
		if b.ID != keep {
			*b = b.WithHidden()
		}
	})
	empty := func() bool { return m.in.Value() == "" }
	m.in.KeyMap(ik).Intercept(
		key.Do(km.Back, m.Back).When(func() bool { return empty() && len(m.stack) > 1 }),
		key.Do(km.Up, func() tea.Cmd { return m.step(-1) }),
		key.Do(km.Down, func() tea.Cmd { return m.step(1) }),
		key.Do(km.PageDown, func() tea.Cmd { return m.step(m.list.Collection().Page()) }),
		key.Do(km.PageUp, func() tea.Cmd { return m.step(-m.list.Collection().Page()) }),
		key.Do(km.Run, m.runCursor).When(m.runnable),
		key.Do(km.Complete, m.complete).When(m.completable),
		// With nothing to complete, it doesn't move the focus either.
		key.Do(km.Complete.WithHidden(), func() tea.Cmd { return nil }).When(func() bool { return !m.completable() }),
	)
}

// barHint leaves all but the palette's own keys, and clearing the query,
// to the bar's tooltip, so it reads as what the palette does.
func (m *Model) barHint(h *help.Hint) {
	closes := m.km().Close.ID
	h.Secondary = h.Secondary || (!m.own[h.ID] && h.ID != clearID)
	if h.ID == closes && len(m.stack) > 1 {
		h.Label = "back"
	}
}

// clearID is the ID of the query's key that clears it.
var clearID = input.DefaultTextKeyMap().Clear.ID

// Commands sets the program's own commands, listed on the first page,
// before the keymap's actions.
func (m *Model) Commands(cmds ...Command) *Model {
	m.cmds = slices.Clone(cmds)
	return m
}

// Keymap sets whether the first page lists the actions of the keymap in
// effect, as [bloom.Root.Bindings] has them as the palette opens: each a
// command of its binding's ID, label and key, in the "Actions" group, its
// detail where it's from, named for its ID up to the first dot, such as
// "File" for "file.delete". It's on by default.
func (m *Model) Keymap(show bool) *Model { m.keymap = show; return m }

// Annotate sets fn to fill in each binding the palette lists as an action,
// as the bindings don't say themselves, such as whether it can run (see
// [help.Bar.Annotate]); give the bar and the overlay of the help petal the
// same, so they agree. Setting [key.Binding.Hidden] leaves a binding out of
// each that fn is given to. To leave one out of the palette alone, such as
// the keys that move through a list, which go without saying, give the
// palette a function of its own.
func (m *Model) Annotate(fn func(h *help.Hint)) *Model { m.annotate = fn; return m }

// Mode adds a mode to the first page, which typing prefix at the start of
// the query opens, such as ":" to go to a line, or "@" for a symbol: page
// is called as it opens, and its commands are matched to what's typed
// after the prefix. name is what the palette calls it among the modes it
// lists, such as "go to". Backspace with nothing typed after the prefix
// leaves it.
func (m *Model) Mode(prefix, name string, page func() Page) *Model {
	if prefix == "" || page == nil {
		return m
	}
	m.modes = slices.DeleteFunc(m.modes, func(md mode) bool { return md.prefix == prefix })
	m.modes = append(m.modes, mode{prefix: prefix, name: name, page: page})
	return m
}

// Matcher sets how the query matches the commands' titles:
// [collection.Fuzzy], the default, or [collection.Contains], or one of the
// program's own. The commands that match go best first.
func (m *Model) Matcher(fn collection.Matcher) *Model {
	if fn == nil {
		fn = collection.Fuzzy
	}
	m.matcher = fn
	return m
}

// Recent sets how many of the commands run lately from the first page the
// palette keeps, which it lists first, under a heading, while nothing is
// typed. Zero, the default, keeps none.
func (m *Model) Recent(n int) *Model {
	m.keep = max(n, 0)
	m.recent = m.recent[:min(len(m.recent), m.keep)]
	return m
}

// SetRecent sets the IDs of the commands run lately, latest first, such as
// those kept from the last time the program ran, up to as many as
// [Model.Recent] keeps. A command whose ID isn't on the first page as it
// opens isn't listed.
func (m *Model) SetRecent(ids ...string) *Model {
	m.recent = slices.Clone(ids[:min(len(ids), m.keep)])
	return m
}

// RecentIDs returns the IDs of the commands run lately, latest first.
func (m *Model) RecentIDs() []string { return slices.Clone(m.recent) }

// OnRun sets fn to run as the palette runs a command, after the command's
// own Run, such as to note what the user did.
func (m *Model) OnRun(fn func(Command) tea.Cmd) *Model { m.onRun = fn; return m }

// IsOpen reports whether the palette is open.
func (m *Model) IsOpen() bool { return len(m.stack) > 0 }

// Query returns what's typed on the page on top, after a mode's prefix.
func (m *Model) Query() string { return m.in.Value() }

// Page returns the title of the page on top, "" for the first page.
func (m *Model) Page() string {
	if lv := m.top(); lv != nil {
		return lv.page.Title
	}
	return ""
}

// top is the page on top, or nil while the palette is closed.
func (m *Model) top() *level {
	if len(m.stack) == 0 {
		return nil
	}
	return m.stack[len(m.stack)-1]
}

// Open opens the palette on its first page, listing the commands and the
// bindings in effect in the frame on screen, as they are as it opens, with
// the query empty. It does nothing to a palette already open.
func (m *Model) Open() tea.Cmd {
	if m.IsOpen() {
		return nil
	}
	m.start()
	m.stack = []*level{m.firstPage()}
	return m.show()
}

// OpenMode opens the palette in the mode of prefix (see [Model.Mode]), on
// top of its first page, with query typed after the prefix. It does
// nothing to a palette already open, or for a prefix of no mode.
func (m *Model) OpenMode(prefix, query string) tea.Cmd {
	if m.IsOpen() {
		return nil
	}
	i := slices.IndexFunc(m.modes, func(md mode) bool { return md.prefix == prefix })
	if i < 0 {
		return nil
	}
	m.start()
	m.stack = []*level{m.firstPage()}
	return m.openMode(m.modes[i], query)
}

// OpenPage opens the palette on p alone, such as a list of themes bound
// to a key of its own: going back from it closes the palette. It does
// nothing to a palette already open.
func (m *Model) OpenPage(p Page) tea.Cmd {
	if m.IsOpen() {
		return nil
	}
	m.start()
	return m.push(p, "", "")
}

// start readies the palette to open: the bindings as they are, and its
// query empty and focused.
func (m *Model) start() {
	m.acts = m.actions()
	m.in.SetValue("")
	m.in.Focus()
}

// show fills the palette with the page on top, for the query, the cursor on
// its first command, and asks it to load.
func (m *Model) show() tea.Cmd {
	lv := m.top()
	m.in.Placeholder(m.placeholder(lv))
	load := m.request(true)
	m.rebuild()
	m.previewed = ""
	m.home()
	return tea.Batch(load, m.syncPreview())
}

// placeholder is what the query shows while it's empty on lv.
func (m *Model) placeholder(lv *level) string {
	switch {
	case lv.page.Placeholder != "":
		return lv.page.Placeholder
	case lv.first:
		return m.st().Placeholder
	}
	return m.st().PagePlaceholder
}

// firstPage is the first page: the program's commands, then the keymap's
// actions, with those run lately.
func (m *Model) firstPage() *level {
	cmds := slices.Clone(m.cmds)
	if m.keymap {
		cmds = append(cmds, m.acts...)
	}
	lv := &level{first: true, cmds: cmds, page: Page{Commands: cmds}}
	for _, id := range m.recent {
		if i := slices.IndexFunc(cmds, func(c Command) bool { return c.ID == id }); i >= 0 {
			lv.recent = append(lv.recent, i)
		}
	}
	return lv
}

// Actions returns the actions of the keymap in effect in the frame on
// screen, as commands, as the first page lists them (see [Model.Keymap]),
// but for those of the program's own commands' IDs, such as for a mode of
// the actions alone:
//
//	m.palette.Mode(">", "actions", func() palette.Page {
//		return palette.Page{Title: "Actions", Commands: m.palette.Actions()}
//	})
//
// While the palette is open, they're those of the frame under it, as it
// opened.
func (m *Model) Actions() []Command {
	if m.IsOpen() {
		return slices.Clone(m.acts)
	}
	return m.actions()
}

// actions are the bindings in effect, as commands, but for those of the
// palette's own, those help leaves out, and those whose ID one of the
// program's commands has already.
func (m *Model) actions() []Command {
	m.km()
	seen := maps.Clone(m.own)
	for _, c := range m.cmds {
		seen[c.ID] = true
	}
	group := m.st().Actions
	var out []Command
	for _, s := range m.root.Bindings() {
		for _, b := range s.Bindings {
			if seen[b.ID] {
				continue
			}
			h, ok := help.HintOf(b, s.ID, m.annotate)
			if !ok {
				continue
			}
			id := b.ID
			seen[id] = true
			out = append(out, Command{
				ID:      id,
				Title:   capitalize(h.Label),
				Detail:  category(id),
				Group:   group,
				Binding: h.Binding,
				Status:  h.Status,
				Why:     h.Why,
				Run:     func() tea.Cmd { return m.root.RunNext(id) },
			})
		}
	}
	return out
}

// category is where the binding of id is from, named for id up to its
// first dot, such as "File" for "file.delete".
func category(id string) string {
	name, _, ok := strings.Cut(id, ".")
	if !ok {
		return ""
	}
	return capitalize(name)
}

// capitalize returns s with its first letter in upper case.
func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// Close closes the palette, putting back what its pages previewed.
func (m *Model) Close() tea.Cmd {
	if !m.IsOpen() {
		return nil
	}
	revert := m.unwind(0)
	m.close()
	return revert
}

// close closes the palette, leaving what's previewed as it is, and stops
// what's loading.
func (m *Model) close() {
	m.cancelLoad()
	m.stack, m.acts, m.previewed = nil, nil, ""
	m.in.Blur()
}

// unwind leaves the pages over the first n, putting back what each
// previewed, the one on top first.
func (m *Model) unwind(n int) tea.Cmd {
	var cmds []tea.Cmd
	for len(m.stack) > n {
		lv := m.top()
		m.stack = m.stack[:len(m.stack)-1]
		if lv.tried && lv.page.Revert != nil {
			cmds = append(cmds, lv.page.Revert())
		}
	}
	return tea.Sequence(cmds...)
}

// Toggle opens the palette, or closes it if it's open.
func (m *Model) Toggle() tea.Cmd {
	if m.IsOpen() {
		return m.Close()
	}
	return m.Open()
}

// Back goes back to the page before the one on top, putting back what it
// previewed, and what was typed on the page before, or closes the palette
// on its last page.
func (m *Model) Back() tea.Cmd {
	if len(m.stack) <= 1 {
		return m.Close()
	}
	return m.backTo(len(m.stack) - 1)
}

// backTo goes back to the last of the first n pages, if it's not on top.
func (m *Model) backTo(n int) tea.Cmd {
	if n >= len(m.stack) {
		return nil
	}
	revert := m.unwind(n)
	m.in.SetValue(m.top().query)
	return tea.Sequence(revert, m.show())
}

// push opens p on top, for a mode of prefix, or "" for a command's page,
// with query typed.
func (m *Model) push(p Page, prefix, query string) tea.Cmd {
	if under := m.top(); under != nil {
		under.query = m.in.Value()
	}
	m.stack = append(m.stack, &level{page: p, prefix: prefix, cmds: slices.Clone(p.Commands)})
	m.in.SetValue(query)
	return m.show()
}

// openMode opens md over the first page, which is left empty, with query
// typed after its prefix.
func (m *Model) openMode(md mode, query string) tea.Cmd {
	m.in.SetValue("")
	return m.push(md.page(), md.prefix, query)
}

// edited runs as the user changes the query: on the first page, a mode's
// prefix at its start opens the mode, and otherwise, the commands are
// matched to it, and those to load asked for.
func (m *Model) edited(input.ChangeMsg) tea.Cmd {
	lv := m.top()
	if lv == nil {
		return nil
	}
	if lv.first {
		for _, md := range m.modes {
			if rest, ok := strings.CutPrefix(m.in.Value(), md.prefix); ok {
				return m.openMode(md, rest)
			}
		}
	}
	return m.match("")
}

// match matches the commands of the page on top to the query, and asks
// for those to load. The cursor goes to the row with key keep, or to the
// first where there's none.
func (m *Model) match(keep string) tea.Cmd {
	load := m.request(false)
	m.rebuild()
	if keep != "" && m.list.SetCursor(keep) {
		m.moved = true
	} else {
		m.home()
	}
	return tea.Batch(load, m.syncPreview())
}

// completed reports whether the query is all of the title of c.
func (m *Model) completed(c *Command) bool { return strings.EqualFold(m.in.Value(), c.Title) }

// completion is the title [KeyMap] Complete would type, or "": that of the
// command under the cursor, unless it's all there. A command loaded for the
// query has none, as typing its title would load others in its place.
func (m *Model) completion() string {
	i := m.index(m.cursor())
	if i < 0 || i >= len(m.top().page.Commands) || m.completed(&m.top().cmds[i]) {
		return ""
	}
	return m.top().cmds[i].Title
}

// completable reports whether [KeyMap] Complete has something to do: a
// title to type, or with all of it typed, a page to open.
func (m *Model) completable() bool {
	c := m.command(m.cursor())
	return m.completion() != "" || c != nil && m.completed(c) && c.Page != nil && c.runs()
}

// complete types the title of the command under the cursor, which stays
// under it, or with all of it typed, opens its page, while it's completable.
func (m *Model) complete() tea.Cmd {
	k := m.cursor()
	if title := m.completion(); title != "" {
		m.in.SetValue(title)
		return m.match(k)
	}
	return m.activate(k)
}

// ghost is the completion, if the query is the start of it, whatever its
// case, as the query's ghost text shows it.
func (m *Model) ghost() string {
	q, title := m.in.Value(), m.completion()
	if q == "" || len(title) <= len(q) || !strings.EqualFold(title[:len(q)], q) {
		return ""
	}
	return q + title[len(q):]
}

// switchMode goes to the mode of prefix from the first page, or from
// another mode, or to the first page for "", keeping what's typed.
func (m *Model) switchMode(prefix string) tea.Cmd {
	lv, q := m.top(), m.in.Value()
	if lv == nil || lv.prefix == prefix {
		return nil
	}
	revert := m.unwind(1)
	if i := slices.IndexFunc(m.modes, func(md mode) bool { return md.prefix == prefix }); i >= 0 {
		return tea.Sequence(revert, m.openMode(m.modes[i], q))
	}
	m.in.SetValue(q)
	return tea.Sequence(revert, m.show())
}

// Update handles the palette's own messages, given f, the frame on screen,
// reporting whether it used msg: the commands its pages load, and text the
// terminal pastes into the query, while it's open. Pass it every message.
func (m *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if cmd, ok := m.updateLoad(msg); ok {
		return cmd, true
	}
	if m.IsOpen() {
		return m.in.Update(msg, f)
	}
	return nil, false
}

// step moves the cursor n rows.
func (m *Model) step(n int) tea.Cmd {
	return m.list.Collection().Step(n)
}

// runnable reports whether there's a row under the cursor for
// [KeyMap] Run to take.
func (m *Model) runnable() bool { return m.command(m.cursor()) != nil }

// runCursor runs the command under the cursor, or opens its page.
func (m *Model) runCursor() tea.Cmd { return m.activate(m.cursor()) }

// activate runs the command of the row with key k, or opens its page. One
// that doesn't run stays as it is, its row saying why. What its page
// previewed is left to the command, and what the pages under it did is put
// back first.
func (m *Model) activate(k string) tea.Cmd {
	c := m.command(k)
	if c == nil || !c.runs() {
		return nil
	}
	if c.Page != nil {
		return m.push(c.Page(), "", "")
	}
	if m.top().first {
		m.remember(c.ID)
	}
	cmd := *c
	m.stack = m.stack[:len(m.stack)-1]
	revert := m.unwind(0)
	m.close()
	var cmds []tea.Cmd
	if cmd.Run != nil {
		cmds = append(cmds, cmd.Run())
	}
	if m.onRun != nil {
		cmds = append(cmds, m.onRun(cmd))
	}
	return tea.Sequence(revert, tea.Batch(cmds...))
}

// remember puts id first of the recent commands.
func (m *Model) remember(id string) {
	if m.keep == 0 || id == "" {
		return
	}
	m.recent = slices.DeleteFunc(m.recent, func(r string) bool { return r == id })
	m.recent = slices.Insert(m.recent, 0, id)
	m.recent = m.recent[:min(len(m.recent), m.keep)]
}

// syncPreview previews the command under the cursor, on a page of
// commands that preview, once the cursor has moved onto another.
func (m *Model) syncPreview() tea.Cmd {
	lv := m.top()
	k := m.cursor()
	if lv == nil || k == m.previewed {
		return nil
	}
	c := m.command(k)
	if c == nil || c.Preview == nil || !c.runs() {
		return nil
	}
	m.previewed = k
	lv.tried = true
	return c.Preview()
}

// Handlers returns the palette's [KeyMap] Open, which opens it, for a node
// of the app's, where [Model.Attach] doesn't fit: the app's outermost, so
// it works wherever the focus is.
func (m *Model) Handlers() []key.Handler {
	return []key.Handler{key.Do(m.km().Open, m.Open).When(func() bool { return !m.IsOpen() })}
}

// Attach returns page with the palette over it while it's open, and its
// [KeyMap] Open, which opens it from anywhere in page. Wrap the app's whole
// layout, its own layers too, so the palette goes over them:
//
//	return m.palette.Attach(bloom.Overlay(page, dialogs...))
func (m *Model) Attach(page bloom.Child) bloom.Child {
	return bloom.LayoutFunc(func(bloom.Context) bloom.Child {
		var layers []bloom.LayerNode
		if m.IsOpen() {
			layers = append(layers, m.Layer())
		}
		return bloom.Overlay(page, layers...).Keys(m.Handlers()...)
	})
}

// clickOutside closes the palette, as a click outside it does.
func (m *Model) clickOutside() tea.Cmd {
	if !m.IsOpen() {
		return on.Pass
	}
	return m.Close()
}

// loadDelayDefault is how long typing pauses before a page loads.
const loadDelayDefault = 120 * time.Millisecond
