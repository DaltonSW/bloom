// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// SelectionMode is how many items of a list can be selected.
type SelectionMode = collection.SelectionMode

const (
	// SelectNone selects nothing: the cursor moves, and items are activated.
	SelectNone = collection.SelectNone
	// SelectSingle selects one item: the one activated, or the one space
	// selects.
	SelectSingle = collection.SelectSingle
	// SelectMultiple marks any number of items, with space, a click, shift
	// and a move or a click, or a drag, and the list shows how many.
	SelectMultiple = collection.SelectMultiple
)

// Model is a list: the items of a [Source], with a cursor over them, a
// selection, and a filter typed into a line above them. It lays out only the
// rows in sight. Make one with [New].
type Model struct {
	// sh is the filter, the focus and the frame around the rows; rows is
	// its Rows, for short.
	sh   *shell.Model
	rows *collection.Model
	src  Source

	styles  styled.Styles[Styles]
	look    Look
	density Density
	boxed   bool
	drawn   Styles // the styles of the layout drawn last, for its rows
	keys    key.Keys[KeyMap]

	detailLines int
	render      func(r Row) bloom.Child

	// total is how many items there are, headings and separators not
	// counted, or -1 until it's needed, as counting reads every item.
	total int

	onMove, onActivate func(Event) tea.Cmd
	onSelect           func(SelectMsg) tea.Cmd
}

// New returns a list of src, focused, with the cursor on its first item,
// nothing selected, and a filter that / opens.
func New(src Source) *Model {
	m := &Model{keys: key.NewKeys(DefaultKeyMap())}
	m.styles = styled.New(func(sc style.Scope) Styles { return StylesFor(sc, m.look, m.density) }).
		Finish(func(s Styles, sc style.Scope) Styles {
			if m.boxed {
				return boxed(s, sc)
			}
			return s
		})
	m.drawn = m.st()
	// The list places the rows' scrollbar itself, on its frame's border.
	m.rows = collection.New(nil).HideScrollbar(true).
		Render(m.content).
		StylesFunc(func(style.Scope) collection.Styles { return m.drawn.Rows }).
		OnMove(func(e collection.Event) tea.Cmd { return m.emit(e, m.onMove, moveMsg) }).
		OnActivate(func(e collection.Event) tea.Cmd { return m.emit(e, m.onActivate, activateMsg) }).
		OnSelect(m.selected)
	m.sh = shell.New(m.rows, func(style.Scope) input.Styles { return m.drawn.Filter }, m.matchSuffix)
	return m.SetID(bloom.NewID("list")).SetSource(src)
}

// ID is the list's ID, the ID of its node in the frame.
func (m *Model) ID() bloom.ID { return m.sh.ID }

// SetID sets the list's ID, such as one of the program's for [bloom.Focus]
// to focus, in place of the one [New] made.
func (m *Model) SetID(id bloom.ID) *Model {
	m.sh.SetID(id)
	return m
}

// ListID is the ID of the [bloom.List] of its rows, for [bloom.Frame.List].
func (m *Model) ListID() bloom.ID { return m.rows.ListID() }

// SetSource replaces the items. The cursor and the selection stay with
// their keys; the cursor on an item that's gone stays where it was, on the
// item now there. Selected items that are gone are no longer selected.
func (m *Model) SetSource(src Source) *Model {
	m.src = src
	m.rows.SetSource(rows{src})
	m.total = -1
	m.sh.Counted()
	return m
}

// Source returns the items.
func (m *Model) Source() Source { return m.src }

// Selection sets how many items can be selected. Changing it clears the
// selection.
func (m *Model) Selection(mode SelectionMode) *Model {
	m.sh.SetSelection(mode)
	return m
}

// Title sets the list's title: on the top border of a [Styles] Frame with
// one, or on a line above the rows, with the count of what's selected.
func (m *Model) Title(s string) *Model { m.sh.Title = s; return m }

// DetailLines sets where each item's detail, or why it's disabled, goes:
// with zero, the default, beside its title, cut with "…" as it runs out of
// room; with n, under its title, wrapped at words to at most n lines, the
// last cut with "…", and the whole of it shown as its tooltip. A row with no
// detail is a line tall either way.
func (m *Model) DetailLines(n int) *Model { m.detailLines = max(n, 0); return m }

// Render sets fn to draw each row's content, in place of the list's own
// ([Model.Content]): what goes right of the cursor's lead and the
// selection's check, which stay the list's, as does the row's fill. A row
// can be any number of lines tall, and only those in sight are drawn. Nil
// draws the list's own again.
func (m *Model) Render(fn func(r Row) bloom.Child) *Model { m.render = fn; return m }

// Look sets how the list marks the row under its cursor: [Bar] unless it's
// set.
func (m *Model) Look(l Look) *Model { m.look = l; return m.restyle() }

// Density sets how much room the rows take: [Compact] unless it's set.
func (m *Model) Density(d Density) *Model { m.density = d; return m.restyle() }

func (m *Model) restyle() *Model {
	m.styles.Reset()
	return m
}

// Boxed sets whether the list is in a box, its line brighter while the list
// has the focus, with its title and the count of what's selected on the top
// border, and its scrollbar on the right one. It goes for the styles of
// [Model.Styles] and [Model.StylesFunc] too.
func (m *Model) Boxed(enabled bool) *Model {
	m.boxed = enabled
	m.styles.Refresh()
	return m
}

// Styles sets how the list looks, whatever the theme, in place of those of its
// [Model.Look] and [Model.Density].
func (m *Model) Styles(s Styles) *Model {
	m.styles.Set(s)
	return m
}

// StylesFunc sets fn to give the styles each time the list is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Model.Look] and [Model.Density]. It runs each time, so styles
// that are slow to make are best kept until what they're made from changes.
func (m *Model) StylesFunc(fn func(sc style.Scope) Styles) *Model {
	m.styles.Func(fn)
	return m
}

func (m *Model) st() Styles { return m.styles.Get() }

// KeyMap sets the list's own keys, those of its filter.
func (m *Model) KeyMap(km KeyMap) *Model { m.keys.Set(km); return m }

// RowKeyMap sets the keys that move through the rows, and select and
// activate them, as the collection under the list takes them.
func (m *Model) RowKeyMap(km collection.KeyMap) *Model { m.sh.RowKeyMap(km); return m }

// Rebind has the list take its keys from lk, such as the user's keymap,
// by their IDs: its own, the rows', and the filter's.
func (m *Model) Rebind(lk key.Lookup) *Model {
	m.keys.Use(lk)
	m.sh.Rebind(lk)
	return m
}

// Keys adds the program's own bindings to the list's node, after its own,
// such as a key that deletes the item under the cursor, so they work while
// it has focus, and help lists them with its own. While the filter is
// open, it types the letters they're bound to.
func (m *Model) Keys(hs ...key.Handler) *Model { m.sh.Extra = append(m.sh.Extra, hs...); return m }

// Filterable sets whether / opens the filter, a line above the rows that
// shows only the items whose titles match what's typed into it. It's on by
// default. Turning it off clears the filter.
func (m *Model) Filterable(on bool) *Model { m.sh.SetFilterable(on); return m }

// Filter shows only the items whose titles match query, best first, the
// letters matched highlighted, and the headings of their groups above them,
// as [collection.Model.Filter] does, with the filter's line showing query.
// It doesn't open the filter for typing.
func (m *Model) Filter(query string) *Model { m.sh.SetFilter(query); return m }

// Query returns the filter's query.
func (m *Model) Query() string { return m.rows.Query() }

// Filtering reports whether the filter is open for typing.
func (m *Model) Filtering() bool { return m.sh.Filtering() }

// OpenFilter opens the filter for typing, as / does.
func (m *Model) OpenFilter() *Model { m.sh.OpenFilter(); return m }

// ApplyFilter closes the filter for typing, keeping what it shows, as
// enter does in it, so the keys move through the rows again.
func (m *Model) ApplyFilter() *Model { m.sh.ApplyFilter(); return m }

// ClearFilter clears the filter and closes it, as esc does.
func (m *Model) ClearFilter() *Model { m.sh.ClearFilter(); return m }

// Matcher sets how the filter matches titles: [collection.Fuzzy], the
// default, or [collection.Contains], or one of the program's own.
func (m *Model) Matcher(fn collection.Matcher) *Model {
	m.rows.Matcher(fn)
	m.sh.Counted()
	return m
}

// KeepOrder sets whether the items the filter matches keep the order of
// the source, rather than the best matches going first.
func (m *Model) KeepOrder(on bool) *Model { m.rows.KeepOrder(on); return m }

// FilterHeadings sets whether the filter keeps each heading above the
// items it matches in its group, which go best first among themselves. It's
// on by default; off, the filter shows no headings, and ranks the matches
// across the groups.
func (m *Model) FilterHeadings(on bool) *Model { m.rows.FilterHeadings(on); return m }

// Wrap sets whether a step of one row from either end goes around to the
// other.
func (m *Model) Wrap(on bool) *Model { m.rows.Wrap(on); return m }

// Free sets whether the wheel and the scrollbar scroll the rows, leaving
// the cursor where it is until it next moves, rather than take it along.
func (m *Model) Free(on bool) *Model { m.rows.Free(on); return m }

// Drag sets whether dragging across the rows takes the cursor along, and in
// a multiple selection, marks the rows dragged over. It's on by default.
func (m *Model) Drag(on bool) *Model { m.rows.Drag(on); return m }

// Typeahead sets whether typing a letter that no key is bound to moves the
// cursor to the next item whose title starts with the letters typed in the
// last second, while the filter isn't open. It takes the letters the
// program's [Model.Keys] are bound to, and the filter's /, so turn
// [Model.Filterable] off with it.
func (m *Model) Typeahead(on bool) *Model { m.sh.SetTypeahead(on); return m }

// SkipDisabled sets whether the cursor passes over disabled items, as it
// does headings. By default it rests on them, so their reasons can be read.
func (m *Model) SkipDisabled(on bool) *Model { m.rows.SkipDisabled(on); return m }

// ActivateOnDoubleClick sets whether a click only moves the cursor, and
// selects in a single selection, and a double click activates.
func (m *Model) ActivateOnDoubleClick(on bool) *Model { m.rows.ActivateOnDoubleClick(on); return m }

// WheelStep sets how many rows a step of the mouse wheel goes. Zero or
// less, the default, uses the Root's [bloom.WithWheelStep].
func (m *Model) WheelStep(rows int) *Model { m.rows.WheelStep(rows); return m }

// HideScrollbar sets whether the scrollbar is left out of the list's
// layout, such as to place [Model.Scrollbar] somewhere of the program's.
// Shown, it's on the right border of the list's frame, if it has one (see
// [Styles] Frame), and otherwise in a column beside the rows.
func (m *Model) HideScrollbar(hide bool) *Model { m.sh.NoScrollbar = hide; return m }

// Scrollbar returns the list's scrollbar, for placing somewhere other than
// where the list puts it, with [Model.HideScrollbar], such as on the edge of
// a box of the program's around it; ctx is the context of the layout it's
// placed in. Dragging it takes the cursor along, unless [Model.Free].
func (m *Model) Scrollbar(ctx bloom.Context) bloom.ScrollbarNode {
	return m.sh.Scrollbar(ctx, m.styles.Beside(ctx).Rows.Scrollbar)
}

// Empty sets what shows when there are no items, and hint, under it, what
// to do about it, such as "a adds one". An empty hint shows none.
func (m *Model) Empty(text, hint string) *Model { m.sh.Empty, m.sh.EmptyHint = text, hint; return m }

// NoMatch sets what shows before the query when the filter matches
// nothing, such as "No services match". Under it, the list says how to
// clear the filter.
func (m *Model) NoMatch(text string) *Model { m.sh.NoMatch = text; return m }

// OnMove sets fn to run when the cursor moves onto another item. Without
// it, the list sends a [MoveMsg].
func (m *Model) OnMove(fn func(e Event) tea.Cmd) *Model { m.onMove = fn; return m }

// OnActivate sets fn to run when an item is activated: enter, or a click.
// Without it, the list sends an [ActivateMsg].
func (m *Model) OnActivate(fn func(e Event) tea.Cmd) *Model { m.onActivate = fn; return m }

// OnSelect sets fn to run when the selection changes. Without it, the list
// sends a [SelectMsg].
func (m *Model) OnSelect(fn func(msg SelectMsg) tea.Cmd) *Model { m.onSelect = fn; return m }

// FocusFrom has the list take focus from f, the model's focus: it's focused
// while f has its ID, and its node can be focused, so [bloom.Root] routes
// keys to it only then, and a click focuses it, with [bloom.WithFocus].
// Without it, the list keeps its own, which only [Model.Focus] and
// [Model.Blur] move. Keeping its own, it's drawn focused only while the focus
// reaches it too: while the nearest node around it that can take the focus
// has it, if there's one (see [bloom.Context.Focus]).
func (m *Model) FocusFrom(f *bloom.Focus) *Model { m.sh.FocusFrom(f); return m }

// Focus focuses the list.
func (m *Model) Focus() tea.Cmd { m.sh.Focus(); return nil }

// Blur takes the focus from the list.
func (m *Model) Blur() { m.sh.Blur() }

// Focused reports whether the list has focus.
func (m *Model) Focused() bool { return m.sh.Focused() }

// Len returns how many rows are shown, headings and separators included.
func (m *Model) Len() int { return m.rows.Len() }

// Matched returns how many items the filter shows, and how many there are,
// headings and separators not counted.
func (m *Model) Matched() (shown, total int) {
	if m.Query() == "" {
		n := m.items()
		return n, n
	}
	return m.rows.Matches(), m.items()
}

// items is how many items there are, headings and separators not counted,
// read from the source the first time it's asked for after it changes.
func (m *Model) items() int {
	if m.total < 0 {
		m.total = 0
		for i := range (rows{m.src}).Len() {
			if !m.src.Item(i).inert {
				m.total++
			}
		}
	}
	return m.total
}

// Cursor returns the item under the cursor, its key, and whether there is
// one.
func (m *Model) Cursor() (Item, string, bool) {
	r, ok := m.rows.Cursor()
	if !ok {
		return Item{}, "", false
	}
	return m.src.Item(r.Index), r.Key, true
}

// SetCursor moves the cursor to the item with key k, if it's shown,
// reporting whether it is. It doesn't run OnMove.
func (m *Model) SetCursor(k string) bool { return m.rows.SetCursor(k) }

// Selected returns the keys of the selected items, in the order of the
// source, including those the filter hides.
func (m *Model) Selected() []string { return m.rows.Selected() }

// IsSelected reports whether the item with key k is selected.
func (m *Model) IsSelected(k string) bool { return m.rows.IsSelected(k) }

// SetSelected selects the items with keys ks, and no others: in a single
// selection, the first of them. It doesn't run OnSelect.
func (m *Model) SetSelected(ks ...string) *Model {
	m.rows.SetSelected(ks...)
	return m
}

// Collection returns the collection under the list, for what the list
// doesn't say itself, such as moving its cursor with [collection.Model.Step].
// Set its keys, styles, source, rendering and hooks through the list.
func (m *Model) Collection() *collection.Model { return m.rows }

// Update handles a message given f, the frame on screen, and reports
// whether it used it: text the terminal pastes into the open filter. Pass
// it every message: it leaves key
// presses, which reach the list's node with [bloom.Root.Update], or
// [Model.HandleKey].
func (m *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	return m.sh.Update(msg, f)
}

// HandleKey handles the list's keys, given f, the frame on screen, as
// [key.Run] does. It's for a program that routes keys itself rather than
// with [bloom.Root.Update].
func (m *Model) HandleKey(k tea.KeyPressMsg, f *bloom.Frame) (tea.Cmd, bool) {
	return m.sh.HandleKey(k, f, m.handlers)
}

// matchSuffix is how many items the filter matched, of how many there are,
// for the filter's line to say.
func (m *Model) matchSuffix() string {
	shown, total := m.Matched()
	return strconv.Itoa(shown) + " of " + strconv.Itoa(total)
}

// Event is an item of a list that something happened to.
type Event struct {
	// ID is the list's.
	ID bloom.ID
	// Key is the item's key, and Item the item.
	Key  string
	Item Item
	// Index is where the item is in the list's source.
	Index int
}

// MoveMsg is the cursor moved onto an item, as sent without
// [Model.OnMove].
type MoveMsg struct{ Event }

// ActivateMsg is an item activated, as sent without [Model.OnActivate].
type ActivateMsg struct{ Event }

// SelectMsg is the selection changed, as sent without [Model.OnSelect].
type SelectMsg struct {
	ID bloom.ID
	// Keys are the selected items' keys, in the order of the source.
	Keys []string
}

func moveMsg(e Event) tea.Msg     { return MoveMsg{e} }
func activateMsg(e Event) tea.Msg { return ActivateMsg{e} }

// emit runs fn with the list's event of e, or sends msg of it.
func (m *Model) emit(e collection.Event, fn func(Event) tea.Cmd, msg func(Event) tea.Msg) tea.Cmd {
	ev := Event{ID: m.sh.ID, Key: e.Key, Item: m.src.Item(e.Index), Index: e.Index}
	if fn != nil {
		return fn(ev)
	}
	return func() tea.Msg { return msg(ev) }
}

// selected runs OnSelect, with the list's ID.
func (m *Model) selected(msg collection.SelectMsg) tea.Cmd {
	out := SelectMsg{ID: m.sh.ID, Keys: msg.Keys}
	if m.onSelect != nil {
		return m.onSelect(out)
	}
	return func() tea.Msg { return out }
}
