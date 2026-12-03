// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// SelectionMode is how many items of a tree can be selected.
type SelectionMode = collection.SelectionMode

const (
	// SelectNone selects nothing: the cursor moves, and items are activated.
	SelectNone = collection.SelectNone
	// SelectSingle selects one item: the one activated, or the one space
	// selects.
	SelectSingle = collection.SelectSingle
	// SelectMultiple marks any number of items, at any depth, and the tree
	// shows how many, and how many inside each collapsed branch.
	SelectMultiple = collection.SelectMultiple
)

// Model is a tree: the items of a [Source] and their children, with a
// cursor over those shown, branches that expand and collapse, a selection,
// and a filter typed into a line above them. It lays out only the rows in
// sight. Make one with [New].
type Model struct {
	id     bloom.ID
	rows   *collection.Model
	filter *input.Text
	src    Source

	mode     SelectionMode
	styles   Styles
	stylesFn func() Styles
	drawn    Styles // the styles of the layout drawn last, for its rows
	keys     key.Keys[KeyMap]
	rowKeys  key.Keys[collection.KeyMap]
	extra    []key.Handler

	title, empty, emptyHint, noMatch string

	filterable, filtering, noScrollbar bool
	render                             func(r Row) bloom.Child

	focus   *bloom.Focus
	focused bool

	// reads are the branches whose children are being read, or couldn't
	// be. spin turns while any are being read.
	reads map[string]readState
	spin  anim.Ticker

	onMove, onActivate, onLoad func(Event) tea.Cmd
	onExpand                   func(ExpandMsg) tea.Cmd
	onSelect                   func(SelectMsg) tea.Cmd
	onDrop                     func(DropMsg) tea.Cmd
}

// New returns a tree of src, focused, with the cursor on its first item,
// nothing expanded, nothing selected, and a filter that / opens.
func New(src Source) *Model {
	m := &Model{
		filterable: true, focused: true,
		empty: "Nothing here", noMatch: "Nothing matches",
		keys: key.NewKeys(DefaultKeyMap()), rowKeys: key.NewKeys(collection.DefaultKeyMap()),
		reads: map[string]readState{},
	}
	m.styles = DefaultStyles(style.Default().Scope)
	m.drawn = m.styles
	// The tree places the rows' scrollbar itself, on its frame's border.
	m.rows = collection.New(nil).HideScrollbar(true).
		Render(m.content).
		RenderArrow(m.arrow).
		StylesFunc(func() collection.Styles { return m.drawn.Rows }).
		OnMove(func(e collection.Event) tea.Cmd { return m.emit(e, m.onMove, moveMsg) }).
		OnActivate(func(e collection.Event) tea.Cmd { return m.emit(e, m.onActivate, activateMsg) }).
		OnExpand(m.expanded).
		OnSelect(m.selected).
		OnDrop(m.dropped)
	// The filter's enter and esc are the tree's, which apply and clear it.
	fkm := input.DefaultTextKeyMap()
	fkm.Submit = fkm.Submit.WithDisabled(true)
	fkm.Clear = fkm.Clear.WithDisabled(true)
	m.filter = input.NewText().KeyMap(fkm).Prefix("/").Placeholder("filter").
		StylesFunc(func() input.Styles { return m.drawn.Filter }).
		OnChange(func(msg input.ChangeMsg) tea.Cmd {
			m.setQuery(strings.TrimSpace(msg.Value))
			return nil
		})
	m.filter.Blur()
	return m.SetID(bloom.NewID("tree")).SetSource(src)
}

// ID is the tree's ID, the ID of its node in the frame.
func (m *Model) ID() bloom.ID { return m.id }

// SetID sets the tree's ID, such as one of the program's for [bloom.Focus]
// to focus, in place of the one [New] made.
func (m *Model) SetID(id bloom.ID) *Model {
	m.id = id
	m.rows.SetID(id.Sub("rows"))
	m.filter.SetID(id.Sub("filter"))
	return m
}

// ListID is the ID of the [bloom.List] of its rows, for [bloom.Frame.List].
func (m *Model) ListID() bloom.ID { return m.rows.ListID() }

// SetSource replaces the items, such as once a branch's children are read,
// or when they're all read again. The cursor, the selection and what's
// expanded stay with their keys; the cursor on an item that's gone stays
// where it was, on the item now there. Selected items that are gone are no
// longer selected. A branch loading whose children are now given is done
// loading.
func (m *Model) SetSource(src Source) *Model {
	m.src = src
	m.settle()
	m.rows.SetSource(nodes{src})
	m.counted()
	return m
}

// Source returns the items.
func (m *Model) Source() Source { return m.src }

// Selection sets how many items can be selected. Changing it clears the
// selection.
func (m *Model) Selection(mode SelectionMode) *Model {
	if mode != m.mode {
		m.mode = mode
		m.rows.Selection(mode)
	}
	return m
}

// Cascade sets whether, in a multiple selection, marking a branch marks
// everything inside it, and taking its mark off takes theirs, and the marks
// of the branches it's in. A branch is marked while everything inside it
// that can be is, and shows [Styles] Rows Partial while only some of it is;
// one whose children aren't read yet marks them once they are. It's on by
// default; off, each item is marked on its own.
func (m *Model) Cascade(cascade bool) *Model {
	m.rows.Cascade(cascade)
	return m
}

// Title sets the tree's title: on the top border of a [Styles] Frame with
// one, or on a line above the rows, with the count of what's selected.
func (m *Model) Title(s string) *Model { m.title = s; return m }

// Render sets fn to draw each row's content, in place of the tree's own
// ([Model.Content]): what goes right of the cursor's lead, the indent and
// guides, the arrow and the selection's check, which stay the tree's, as
// does the row's fill. A row can be any number of lines tall, and only those
// in sight are drawn. Nil draws the tree's own again.
func (m *Model) Render(fn func(r Row) bloom.Child) *Model { m.render = fn; return m }

// Styles sets how the tree looks.
func (m *Model) Styles(s Styles) *Model { m.styles, m.drawn = s, s; return m }

// StylesFunc sets fn to give the styles each time the tree is drawn, in
// place of those set with Styles, such as to follow a theme that changes.
func (m *Model) StylesFunc(fn func() Styles) *Model { m.stylesFn = fn; return m }

func (m *Model) st() Styles {
	if m.stylesFn != nil {
		return m.stylesFn()
	}
	return m.styles
}

// KeyMap sets the tree's own keys, those of its filter, and to read a
// branch's children again.
func (m *Model) KeyMap(km KeyMap) *Model { m.keys.Set(km); return m }

// RowKeyMap sets the keys that move through the rows, expand and collapse
// them, and select, activate and move them, as the collection under the
// tree takes them.
func (m *Model) RowKeyMap(km collection.KeyMap) *Model {
	m.rowKeys.Set(km)
	m.applyKeys()
	return m
}

// Rebind has the tree take its keys from lk, such as the user's keymap, by
// their IDs: its own, the rows', and the filter's.
func (m *Model) Rebind(lk key.Lookup) *Model {
	m.keys.Use(lk)
	m.rowKeys.Use(lk)
	m.filter.Rebind(lk)
	m.applyKeys()
	return m
}

// Keys adds the program's own bindings to the tree's node, after its own,
// such as a key that deletes the item under the cursor, so they work while
// it has focus, and help lists them with its own. While the filter is open,
// it types the letters they're bound to.
func (m *Model) Keys(hs ...key.Handler) *Model { m.extra = append(m.extra, hs...); return m }

// Filterable sets whether / opens the filter, a line above the rows that
// shows only the items whose text matches what's typed into it, with their
// ancestors. It's on by default. Turning it off clears the filter.
func (m *Model) Filterable(on bool) *Model {
	m.filterable = on
	if !on {
		m.ClearFilter()
	}
	return m
}

// Filter shows only the items whose text matches query, the letters matched
// highlighted, in the tree's order, with their ancestors expanded to show
// them, as [collection.Model.Filter] does, with the filter's line showing
// query. It doesn't open the filter for typing. Clearing it puts back what
// was expanded. A branch whose children aren't read yet matches only by its
// own text.
func (m *Model) Filter(query string) *Model {
	m.filter.SetValue(query)
	m.setQuery(strings.TrimSpace(query))
	return m
}

// setQuery filters the rows by query, and says how many match.
func (m *Model) setQuery(query string) {
	m.rows.Filter(query)
	m.counted()
}

// Query returns the filter's query.
func (m *Model) Query() string { return m.rows.Query() }

// Matches returns how many items the filter matched, without the ancestors
// shown for them, or 0 without a query.
func (m *Model) Matches() int { return m.rows.Matches() }

// Filtering reports whether the filter is open for typing.
func (m *Model) Filtering() bool { return m.filtering }

// OpenFilter opens the filter for typing, as / does.
func (m *Model) OpenFilter() *Model {
	if m.filterable {
		m.setFiltering(true)
	}
	return m
}

// ApplyFilter closes the filter for typing, keeping what it shows, as enter
// does in it, so the keys move through the rows again.
func (m *Model) ApplyFilter() *Model { m.setFiltering(false); return m }

// ClearFilter clears the filter and closes it, as esc does.
func (m *Model) ClearFilter() *Model {
	m.setFiltering(false)
	if m.filter.Value() != "" || m.Query() != "" {
		m.Filter("")
	}
	return m
}

// setFiltering opens or closes the filter for typing: while it's open, it
// takes the keys that type, and the rows only those that don't.
func (m *Model) setFiltering(on bool) {
	if on == m.filtering {
		return
	}
	m.filtering = on
	m.focusParts()
	m.applyKeys()
}

// focusParts focuses the rows, and the filter while it's open, as the tree
// is. With the model's focus, they stay focused, and the tree's node, which
// takes it, decides whether the focus reaches them, as it is laid out (see
// [bloom.Context.Focus]); with the tree's own, they follow it.
func (m *Model) focusParts() {
	on := m.focus != nil || m.focused
	if on {
		m.rows.Focus()
	} else {
		m.rows.Blur()
	}
	switch {
	case on && m.filtering:
		m.filter.Focus()
	case m.filter.Focused():
		m.filter.Blur()
	}
}

// applyKeys gives the rows their keys, and while the filter is open, only
// those that don't type.
func (m *Model) applyKeys() {
	km := *m.rowKeys.Get()
	if m.filtering {
		km = km.Typing()
	}
	m.rows.KeyMap(km)
}

// Matcher sets how the filter matches text: [collection.Fuzzy], the
// default, or [collection.Contains], or one of the program's own.
func (m *Model) Matcher(fn collection.Matcher) *Model {
	m.rows.Matcher(fn)
	m.counted()
	return m
}

// Wrap sets whether a step of one row from either end goes around to the
// other.
func (m *Model) Wrap(on bool) *Model { m.rows.Wrap(on); return m }

// Free sets whether the wheel and the scrollbar scroll the rows, leaving
// the cursor where it is until it next moves, rather than take it along.
func (m *Model) Free(on bool) *Model { m.rows.Free(on); return m }

// Drag sets whether dragging across the rows takes the cursor along, and in
// a multiple selection, marks the rows dragged over, while items aren't
// [Model.Movable]. It's on by default.
func (m *Model) Drag(on bool) *Model { m.rows.Drag(on); return m }

// Movable sets whether items can be moved, by a drag or alt and an arrow,
// each of which sends a [DropMsg] saying where they go, for the program to
// move them in its source and give it back with [Model.SetSource] (see
// [collection.Model.Movable]): dropped on a branch's text, into it, first;
// elsewhere on a row, before it. Dragging a marked item, in a multiple
// selection, moves every marked item, a marked branch with what's inside it.
func (m *Model) Movable(on bool) *Model { m.rows.Movable(on); return m }

// SkipDisabled sets whether the cursor passes over disabled items. By
// default it rests on them, so their reasons can be read.
func (m *Model) SkipDisabled(on bool) *Model { m.rows.SkipDisabled(on); return m }

// ActivateOnDoubleClick sets whether a click only moves the cursor, and
// selects in a single selection, and a double click activates.
func (m *Model) ActivateOnDoubleClick(on bool) *Model { m.rows.ActivateOnDoubleClick(on); return m }

// WheelStep sets how many rows a step of the mouse wheel goes. Zero or
// less, the default, uses the Root's [bloom.WithWheelStep].
func (m *Model) WheelStep(rows int) *Model { m.rows.WheelStep(rows); return m }

// HideScrollbar sets whether the scrollbar is left out of the tree's
// layout, such as to place [Model.Scrollbar] somewhere of the program's.
// Shown, it's on the right border of the tree's frame, if it has one (see
// [Styles] Frame), and otherwise in a column beside the rows.
func (m *Model) HideScrollbar(hide bool) *Model { m.noScrollbar = hide; return m }

// Empty sets what shows when there are no items, and hint, under it, what
// to do about it, such as "a adds one". An empty hint shows none.
func (m *Model) Empty(text, hint string) *Model { m.empty, m.emptyHint = text, hint; return m }

// NoMatch sets what shows before the query when the filter matches
// nothing, such as "No files match". Under it, the tree says how to clear
// the filter.
func (m *Model) NoMatch(text string) *Model { m.noMatch = text; return m }

// OnMove sets fn to run when the cursor moves onto another item. Without
// it, the tree sends a [MoveMsg].
func (m *Model) OnMove(fn func(e Event) tea.Cmd) *Model { m.onMove = fn; return m }

// OnActivate sets fn to run when a leaf is activated: enter, or a click.
// Activating a branch expands or collapses it instead. Without it, the tree
// sends an [ActivateMsg].
func (m *Model) OnActivate(fn func(e Event) tea.Cmd) *Model { m.onActivate = fn; return m }

// OnExpand sets fn to run when a branch is expanded or collapsed. Without
// it, the tree sends an [ExpandMsg].
func (m *Model) OnExpand(fn func(msg ExpandMsg) tea.Cmd) *Model { m.onExpand = fn; return m }

// OnLoad sets fn to run when a [Item] Lazy branch whose children aren't
// read yet is expanded, or tried again after they couldn't be, to read
// them, such as with a command that reads a directory. The branch shows
// they're loading until [Model.Loaded] says they're read, or why they
// couldn't be. Without it, the tree sends a [LoadMsg].
func (m *Model) OnLoad(fn func(e Event) tea.Cmd) *Model { m.onLoad = fn; return m }

// OnSelect sets fn to run when the selection changes. Without it, the tree
// sends a [SelectMsg].
func (m *Model) OnSelect(fn func(msg SelectMsg) tea.Cmd) *Model { m.onSelect = fn; return m }

// OnDrop sets fn to run when items are moved (see [Model.Movable]). Without
// it, the tree sends a [DropMsg].
func (m *Model) OnDrop(fn func(msg DropMsg) tea.Cmd) *Model { m.onDrop = fn; return m }

// FocusFrom has the tree take focus from f, the model's focus: it's focused
// while f has its ID, and its node can be focused, so [bloom.Root] routes
// keys to it only then, and a click focuses it, with [bloom.WithFocus].
// Without it, the tree keeps its own, which only [Model.Focus] and
// [Model.Blur] move. Keeping its own, it's drawn focused only while the focus
// reaches it too: while the nearest node around it that can take the focus
// has it, if there's one (see [bloom.Context.Focus]).
func (m *Model) FocusFrom(f *bloom.Focus) *Model {
	m.focus = f
	m.focusParts()
	return m
}

// Focus focuses the tree.
func (m *Model) Focus() tea.Cmd {
	if m.focus != nil {
		m.focus.Set(m.id)
	}
	m.focused = true
	m.focusParts()
	return nil
}

// Blur takes the focus from the tree.
func (m *Model) Blur() {
	if m.focus != nil && m.focus.Is(m.id) {
		m.focus.Clear()
	}
	m.focused = false
	m.focusParts()
}

// Focused reports whether the tree has focus.
func (m *Model) Focused() bool {
	if m.focus != nil {
		return m.focus.Is(m.id)
	}
	return m.focused
}

// Len returns how many rows are shown: the items at the top level, and the
// children of those expanded, or those the filter shows.
func (m *Model) Len() int { return m.rows.Len() }

// Cursor returns the item under the cursor, its key, and whether there is
// one.
func (m *Model) Cursor() (Item, string, bool) {
	r, ok := m.rows.Cursor()
	if !ok {
		return Item{}, "", false
	}
	return item(r.Source, r.Index), r.Key, true
}

// SetCursor moves the cursor to the item with key k, if it's shown,
// reporting whether it is. It doesn't run OnMove. See [Model.Reveal] for an
// item inside a collapsed branch.
func (m *Model) SetCursor(k string) bool { return m.rows.SetCursor(k) }

// Reveal expands the ancestors of the item with key k, and moves the cursor
// to it, reporting whether it's there. It doesn't run OnMove or OnExpand.
func (m *Model) Reveal(k string) bool {
	above, ok := path(m.src, k, nil)
	if !ok {
		return false
	}
	for _, a := range above {
		m.rows.SetExpanded(a, true)
	}
	return m.rows.SetCursor(k)
}

// Expanded reports whether the branch with key k shows its children.
func (m *Model) Expanded(k string) bool { return m.rows.Expanded(k) }

// SetExpanded expands or collapses the branch with key k. Collapsing one
// with the cursor inside moves the cursor onto it. It doesn't run OnExpand,
// nor OnLoad.
func (m *Model) SetExpanded(k string, expanded bool) *Model {
	m.rows.SetExpanded(k, expanded)
	return m
}

// Selected returns the keys of the selected items, in the order of the
// source, including those inside collapsed branches, and those the filter
// hides.
func (m *Model) Selected() []string { return m.rows.Selected() }

// IsSelected reports whether the item with key k is selected.
func (m *Model) IsSelected(k string) bool { return m.rows.IsSelected(k) }

// SetSelected selects the items with keys ks, and no others: in a single
// selection, the first of them. It doesn't run OnSelect.
func (m *Model) SetSelected(ks ...string) *Model {
	m.rows.SetSelected(ks...)
	return m
}

// Collection returns the collection under the tree, for what the tree
// doesn't say itself, such as moving its cursor with
// [collection.Model.Step]. Set its keys, styles, source, rendering and hooks
// through the tree.
func (m *Model) Collection() *collection.Model { return m.rows }

// Update handles a message given f, the frame on screen, and reports
// whether it used it: the spinner's frames while branches load, text the
// terminal pastes into the open filter, and for a program that routes keys
// itself, rather than with [bloom.Root.Key], the tree's keys, as [key.Run]
// does. Pass it every message while a branch can load.
func (m *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		if cmd := m.spin.Update(msg); cmd != nil {
			return cmd, true
		}
		if m.filtering && m.Focused() {
			return m.filter.Update(msg, f)
		}
		return nil, false
	}
	// In the order Root.Key gives them the key: the rows, the filter, and
	// the tree.
	if cmd, used := m.rows.Update(k, f); used {
		return cmd, true
	}
	if m.filtering {
		if cmd, used := m.filter.Update(k, f); used {
			return cmd, true
		}
	}
	return key.Run(k, m.handlers()...)
}

// counted has the filter say, after a query, how many items it matched.
func (m *Model) counted() {
	suffix := ""
	if m.Query() != "" {
		n := m.Matches()
		suffix = strconv.Itoa(n) + " match"
		if n != 1 {
			suffix += "es"
		}
	}
	m.filter.Suffix(suffix)
}

// Event is an item of a tree that something happened to.
type Event struct {
	// ID is the tree's.
	ID bloom.ID
	// Key is the item's key, and Item the item.
	Key  string
	Item Item
	// Index is where the item is among its siblings: in the tree's source,
	// or its parent's Children.
	Index int
}

// MoveMsg is the cursor moved onto an item, as sent without
// [Model.OnMove].
type MoveMsg struct{ Event }

// ActivateMsg is a leaf activated, as sent without [Model.OnActivate].
type ActivateMsg struct{ Event }

// ExpandMsg is a branch expanded or collapsed, as sent without
// [Model.OnExpand].
type ExpandMsg struct {
	Event

	Expanded bool
}

// LoadMsg asks for the children of a branch, as sent without
// [Model.OnLoad]: read them, give them with [Model.SetSource], and say
// they're read, or why they couldn't be, with [Model.Loaded].
type LoadMsg struct{ Event }

// SelectMsg is the selection changed, as sent without [Model.OnSelect].
type SelectMsg struct {
	ID bloom.ID
	// Keys are the selected items' keys, in the order of the source.
	Keys []string
}

// DropMsg is items moved to a new place, by a drag or the keys, as sent
// without [Model.OnDrop]. The tree doesn't move them: the program does, in
// its source, and gives it back with [Model.SetSource]. The cursor and the
// selection follow their keys there.
type DropMsg struct {
	ID bloom.ID
	// Keys are the keys of the items moved, in the order of the source: the
	// item dragged, or the one under the cursor, or with a multiple
	// selection, every selected item, when the item dragged is one of them,
	// other than those inside a selected branch, which go with it.
	Keys []string
	// Parent is the key of the branch they go into, or empty for the top
	// level. Before is the key of the item, among Parent's children, they go
	// before, or empty for after the last of them.
	Parent, Before string
	// Index is where they go among Parent's children, counted as they are
	// before the move: where Before is, or how many children there are.
	Index int
}

func moveMsg(e Event) tea.Msg     { return MoveMsg{e} }
func activateMsg(e Event) tea.Msg { return ActivateMsg{e} }
func loadMsg(e Event) tea.Msg     { return LoadMsg{e} }

// event is the tree's event of e.
func (m *Model) event(e collection.Event) Event {
	return Event{ID: m.id, Key: e.Key, Item: item(e.Source, e.Index), Index: e.Index}
}

// emit runs fn with the tree's event of e, or sends msg of it.
func (m *Model) emit(e collection.Event, fn func(Event) tea.Cmd, msg func(Event) tea.Msg) tea.Cmd {
	return m.emitEvent(m.event(e), fn, msg)
}

// selected runs OnSelect, with the tree's ID.
func (m *Model) selected(msg collection.SelectMsg) tea.Cmd {
	out := SelectMsg{ID: m.id, Keys: msg.Keys}
	if m.onSelect != nil {
		return m.onSelect(out)
	}
	return func() tea.Msg { return out }
}

// dropped runs OnDrop, with the tree's ID.
func (m *Model) dropped(msg collection.DropMsg) tea.Cmd {
	out := DropMsg{ID: m.id, Keys: msg.Keys, Parent: msg.Parent, Before: msg.Before, Index: msg.Index}
	if m.onDrop != nil {
		return m.onDrop(out)
	}
	return func() tea.Msg { return out }
}
