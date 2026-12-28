// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"maps"
	"strconv"
	"time"

	"bloomfx.dev/petals/internal/styled"
	"bloomfx.dev/petals/internal/typeahead"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// SelectionMode is how many items of a collection can be selected.
type SelectionMode uint8

const (
	// SelectNone selects nothing: the cursor moves, and items are activated.
	SelectNone SelectionMode = iota
	// SelectSingle selects one item: the one activated, or the one space
	// selects.
	SelectSingle
	// SelectMultiple marks any number of items: space marks the item under
	// the cursor, a click marks the one clicked, and shift with a move, or
	// a click, marks every item from where marking started.
	SelectMultiple
)

var selectionModeNames = [...]string{"none", "single", "multiple"}

// String returns the mode's name, such as "multiple".
func (m SelectionMode) String() string {
	if int(m) < len(selectionModeNames) {
		return selectionModeNames[m]
	}
	return "selection(" + strconv.Itoa(int(m)) + ")"
}

// Model is a collection: the items of a [Source], with a cursor over them, a
// selection, a filter, and for a tree, what's expanded. It lays out only the
// rows in sight. Make one with [New].
type Model struct {
	view

	id, listID bloom.ID
	src        Source

	mode      SelectionMode
	render    func(r Row) bloom.Child
	arrowFn   func(r Row) bloom.Child
	underFn   func(r Row) bloom.Child
	styles    styled.Styles[Styles]
	keys      key.Keys[KeyMap]
	matcher   Matcher
	match     MatchFunc // the query, compiled by matcher; nil with none
	query     string
	empty     string
	keepOrder bool

	wrap, free, typeahead, skipDisabled, doubleClick, noScrollbar, drag, movable, cascade bool
	wheelStep                                                                             int // rows a step of the wheel goes; 0 for the Root's

	focus   *bloom.Focus
	focused bool
	extra   []key.Handler

	// cur is the row under the cursor, or -1, and curKey its item's key,
	// which the cursor follows as the items are replaced.
	cur    int
	curKey string
	hover  int // the row under the pointer, or -1

	// seen is where the frame on screen showed the rows, as last synced,
	// and off where they're scrolled to while loose, the wheel or scrollbar
	// of a free collection having scrolled them away from the cursor, or
	// pinned: a filter, or the scrollbar, put them there, the cursor kept in
	// sight, until the cursor next moves.
	seen             bloom.ListView
	off              int
	loose, pinned    bool
	held             dragState // a drag of the rows
	selected         map[string]struct{}
	marksIn          map[string]int      // how many are marked inside each branch with any
	anchor           string              // where a range of marks starts
	anchorAt         int                 // the row anchor was last found on
	base             map[string]struct{} // the marks before the range
	expanded         map[string]bool
	typed            typeahead.Buffer
	onMove, onActive func(Event) tea.Cmd
	onExpand         func(ExpandMsg) tea.Cmd
	onSelect         func(SelectMsg) tea.Cmd
	onDrop           func(DropMsg) tea.Cmd
}

// New returns a collection of src, focused, with the cursor on its first
// item, nothing selected, and nothing expanded.
func New(src Source) *Model {
	id := bloom.NewID("collection")
	m := &Model{
		id: id, listID: id.Sub("rows"), matcher: Fuzzy, empty: "nothing here", focused: true,
		headings: true, drag: true, cascade: true,
		keys: key.NewKeys(DefaultKeyMap()), cur: -1, hover: -1,
		selected: map[string]struct{}{}, marksIn: map[string]int{}, expanded: map[string]bool{},
	}
	m.styles = styled.New(DefaultStyles)
	return m.SetSource(src)
}

// ID is the collection's ID, the ID of its node in the frame.
func (m *Model) ID() bloom.ID { return m.id }

// SetID sets the collection's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [New] made.
func (m *Model) SetID(id bloom.ID) *Model {
	m.id, m.listID = id, id.Sub("rows")
	return m
}

// ListID is the ID of the [bloom.List] of its rows, for [bloom.Frame.List].
func (m *Model) ListID() bloom.ID { return m.listID }

// SetSource replaces the items. The cursor, the selection, and what's
// expanded stay with their keys; the cursor on an item that's gone stays
// where it was, on the item now there. Selected items that are gone are
// no longer selected.
func (m *Model) SetSource(src Source) *Model {
	m.src = src
	m.prune()
	m.rebuild()
	m.settle()
	return m
}

// Source returns the items.
func (m *Model) Source() Source { return m.src }

// Selection sets how many items can be selected. Changing it clears the
// selection.
func (m *Model) Selection(mode SelectionMode) *Model {
	if mode != m.mode {
		m.mode = mode
		clear(m.selected)
		clear(m.marksIn)
		m.anchor, m.base = "", nil
	}
	return m
}

// Render sets fn to draw each row's content: what goes right of the cursor's
// lead, the selection's check and a tree's indent. Without it, a row is the
// item's text, with the letters a filter matched in [RowText] Match, and
// for a disabled item, its reason.
func (m *Model) Render(fn func(r Row) bloom.Child) *Model { m.render = fn; return m }

// RenderUnder sets fn to draw what goes under a row, such as the details of
// one that's opened, as tall as it asks to be, or nil for nothing. It isn't
// part of the row: the row's fill isn't under it, and a click on it only
// moves the cursor to the row, neither activating it nor marking it. It is
// kept in sight with the row while the cursor's on it, as far as they fit.
func (m *Model) RenderUnder(fn func(r Row) bloom.Child) *Model { m.underFn = fn; return m }

// RenderArrow sets fn to draw the arrow of a branch of a tree, in place of
// [Styles] Expanded and Collapsed, whenever it returns something: such as a
// spinner while the branch's children are read. A click on it still expands
// or collapses the branch. It's as wide as those arrows are.
func (m *Model) RenderArrow(fn func(r Row) bloom.Child) *Model { m.arrowFn = fn; return m }

// Styles sets how the collection looks, whatever the theme, in place of
// [DefaultStyles].
func (m *Model) Styles(s Styles) *Model { m.styles.Set(s); return m }

// StylesFunc sets fn to give the styles each time the collection is drawn, for
// the theme and the layer it's drawn on (see [bloom.Context.Theme]), in place
// of [DefaultStyles]. It runs each time, so styles that are slow to make are
// best kept until what they're made from changes.
func (m *Model) StylesFunc(fn func(sc style.Scope) Styles) *Model {
	m.styles.Func(fn)
	return m
}

// KeyMap sets the keys the collection handles.
func (m *Model) KeyMap(km KeyMap) *Model { m.keys.Set(km); return m }

// Rebind has the collection take its keys from lk, such as the user's
// keymap, by their IDs.
func (m *Model) Rebind(lk key.Lookup) *Model { m.keys.Use(lk); return m }

// Keys adds the program's own bindings to the collection's node, after
// its own, such as a key that deletes the item under the cursor, so they
// work while it has focus, and help lists them with its own.
func (m *Model) Keys(hs ...key.Handler) *Model { m.extra = append(m.extra, hs...); return m }

// Wrap sets whether a step of one row from either end goes around to the
// other.
func (m *Model) Wrap(on bool) *Model { m.wrap = on; return m }

// Free sets whether the wheel and the scrollbar scroll the rows, leaving
// the cursor where it is until it next moves, rather than take it along.
func (m *Model) Free(on bool) *Model { m.free = on; return m }

// Typeahead sets whether typing a letter that no key is bound to moves the
// cursor to the next item whose text starts with the letters typed in the last
// second, ignoring case. Typing one letter over and over goes from one item
// starting with it to the next. The default keys bind j and k; turn them
// off with [key.Binding.WithKeys] to type them ahead.
func (m *Model) Typeahead(on bool) *Model { m.typeahead = on; return m }

// SkipDisabled sets whether the cursor passes over disabled items, as it
// does inert rows. By default it rests on them, so their reasons can be read.
func (m *Model) SkipDisabled(on bool) *Model {
	m.skipDisabled = on
	if m.cur >= 0 && m.cur < m.count() && m.skip(m.cur) {
		m.place(m.cur, 1)
	}
	return m
}

// ActivateOnDoubleClick sets whether a click only moves the cursor, and
// selects in a single selection, and a double click activates. Use it where moving does
// something of its own, such as a preview, that a click should show before
// committing to the item.
func (m *Model) ActivateOnDoubleClick(on bool) *Model { m.doubleClick = on; return m }

// Drag sets whether dragging across the rows takes the cursor along, row by
// row, and past the top or the bottom, scrolls them a row at a time as the
// pointer moves; in a multiple selection, it marks every row from the one
// the drag started on, as shift and a click do. It's on by default.
func (m *Model) Drag(on bool) *Model {
	m.drag = on
	if !on {
		m.held = dragState{} // a drag going on won't hear its end
	}
	return m
}

// WheelStep sets how many rows a step of the mouse wheel goes: the cursor
// moves that many, or a [Model.Free] collection's rows scroll that many. Zero
// or less, the default, uses the Root's [bloom.WithWheelStep], 3 unless set.
func (m *Model) WheelStep(rows int) *Model { m.wheelStep = max(rows, 0); return m }

// HideScrollbar sets whether the scrollbar is left out of the collection's
// layout, such as to place [Model.Scrollbar] on the edge of a box around it.
func (m *Model) HideScrollbar(hide bool) *Model { m.noScrollbar = hide; return m }

// Empty sets what shows when there are no rows, or none match the filter.
func (m *Model) Empty(text string) *Model { m.empty = text; return m }

// OnMove sets fn to run when the cursor moves onto another item. Without
// it, the collection sends a [MoveMsg].
func (m *Model) OnMove(fn func(e Event) tea.Cmd) *Model { m.onMove = fn; return m }

// OnActivate sets fn to run when an item is activated: enter, or a click.
// Without it, the collection sends an [ActivateMsg]. Activating a branch of
// a tree expands or collapses it instead.
func (m *Model) OnActivate(fn func(e Event) tea.Cmd) *Model { m.onActive = fn; return m }

// OnExpand sets fn to run when a branch is expanded or collapsed. Without
// it, the collection sends an [ExpandMsg].
func (m *Model) OnExpand(fn func(msg ExpandMsg) tea.Cmd) *Model { m.onExpand = fn; return m }

// OnSelect sets fn to run when the selection changes. Without it, the
// collection sends a [SelectMsg].
func (m *Model) OnSelect(fn func(msg SelectMsg) tea.Cmd) *Model { m.onSelect = fn; return m }

// FocusFrom has the collection take focus from f, the model's focus: it's
// focused while f has its ID, and its node can be focused, so [bloom.Root]
// routes keys to it only then, and a click focuses it, with
// [bloom.WithFocus]. Without it, the collection keeps its own, which only
// [Model.Focus] and [Model.Blur] move: share the model's focus once anything
// else on screen can take it. Keeping its own, it's drawn focused only while
// the focus reaches it too: while the nearest node around it that can take
// the focus has it, if there is one (see [bloom.Context.Focus]), as the rows
// of a list do as part of the list.
func (m *Model) FocusFrom(f *bloom.Focus) *Model { m.focus = f; return m }

// Focus focuses the collection.
func (m *Model) Focus() tea.Cmd {
	if m.focus != nil {
		m.focus.Set(m.id)
	}
	m.focused = true
	return nil
}

// Blur takes the focus from the collection.
func (m *Model) Blur() {
	if m.focus != nil && m.focus.Is(m.id) {
		m.focus.Clear()
	}
	m.focused = false
}

// Focused reports whether the collection has focus.
func (m *Model) Focused() bool {
	if m.focus != nil {
		return m.focus.Is(m.id)
	}
	return m.focused
}

// Len returns how many rows are shown, which a filter or collapsed
// branches leave fewer of, inert rows included.
func (m *Model) Len() int { return m.count() }

// Row returns row j of those shown, for j from 0 to [Model.Len]-1.
func (m *Model) Row(j int) Row {
	r := m.rowAt(j)
	it := r.src.Item(r.i)
	return m.describe(j, &r, it)
}

// describe is row j, r, of item it, with its states.
func (m *Model) describe(j int, r *row, it Item) Row {
	k := it.key()
	out := Row{
		Item: it, Key: k, Index: r.i, Source: r.src, At: j, Depth: r.depth,
		Branch: r.has(rowBranch), Expanded: r.has(rowExpanded),
		Cursor: j == m.cur, Hovered: j == m.hover, Focused: m.Focused(),
		Matches:  m.pos[r.pos : r.pos+r.npos : r.pos+r.npos],
		Ancestor: r.has(rowAncestor),
		lines:    r.lines,
	}
	if m.mode != SelectNone {
		_, out.Selected = m.selected[k]
		out.Inside = m.marksIn[k]
		out.Partial = m.cascading() && !out.Selected && out.Inside > 0
	}
	return out
}

// Cursor returns the row under the cursor, and whether there is one.
func (m *Model) Cursor() (Row, bool) {
	if m.cur < 0 || m.cur >= m.count() {
		return Row{}, false
	}
	return m.Row(m.cur), true
}

// SetCursor moves the cursor to the item with key k, if it's shown,
// reporting whether it is. It doesn't run OnMove.
func (m *Model) SetCursor(k string) bool {
	j := m.find(k)
	if j < 0 {
		return false
	}
	m.cur, m.curKey, m.loose, m.pinned = j, k, false, false
	return true
}

// Expanded reports whether the branch with key k shows its children.
func (m *Model) Expanded(k string) bool { return m.expanded[k] }

// SetExpanded expands or collapses the branch with key k. Collapsing one
// with the cursor inside moves the cursor onto it. It doesn't run OnExpand.
func (m *Model) SetExpanded(k string, expanded bool) *Model {
	if expanded != m.expanded[k] {
		m.setExpanded(k, m.find(k), expanded)
	}
	return m
}

// SetExpandedKeys expands or collapses the branches with keys ks at once,
// working out the rows shown once for them all, rather than once each as
// [Model.SetExpanded] does. A cursor inside a branch collapsed stays on
// the row now in its place. It doesn't run OnExpand.
func (m *Model) SetExpandedKeys(expanded bool, ks ...string) *Model {
	changed := false
	for _, k := range ks {
		switch {
		case k == "" || expanded == m.expanded[k]:
		case expanded:
			m.expanded[k], changed = true, true
		default:
			delete(m.expanded, k)
			changed = true
		}
	}
	if changed {
		m.rebuild()
	}
	return m
}

// Filter shows only the items that match query, as the [Matcher] has it,
// best first, unless [Model.KeepOrder]; a tree keeps its order, and shows
// the ancestors of each item that matches, and all the children of a branch
// that matches once it's expanded. A heading stays above the items that
// match under it, which go best first among themselves, unless
// [Model.FilterHeadings] turns that off; other inert rows show only without
// a query. A new query moves the cursor to the first row.
func (m *Model) Filter(query string) *Model {
	if query != m.query {
		m.filter(query)
	}
	return m
}

// filter shows only the items matching query, as the matcher matches
// them, the cursor on the first.
func (m *Model) filter(query string) {
	m.query = query
	m.match = nil
	if query != "" {
		m.match = m.matcher(query)
	}
	m.build(m.src, m.match, m.expanded, !m.keepOrder)
	m.cur = -1
	if !m.direct && m.query != "" {
		// In a tree, onto the first match rather than its ancestors.
		for j := range m.rows {
			if m.rows[j].has(rowMatched) && !m.skip(j) {
				m.cur = j
				break
			}
		}
	}
	if m.cur < 0 {
		m.home()
	}
	m.keepCurKey()
	m.seen.First, m.off, m.loose, m.pinned = 0, 0, false, true
}

// Query returns the filter's query.
func (m *Model) Query() string { return m.query }

// Matches returns how many items the filter's query matched, which in a
// tree leaves out the ancestors shown for them, or 0 without a query.
func (m *Model) Matches() int { return m.matched }

// Matcher sets how a filter matches items: [Fuzzy], the default, or
// [Contains], or one of the program's own.
func (m *Model) Matcher(fn Matcher) *Model {
	m.matcher = fn
	if m.query != "" {
		m.filter(m.query)
	}
	return m
}

// KeepOrder sets whether the items a filter matches keep the order of the
// source, rather than the best matches going first.
func (m *Model) KeepOrder(on bool) *Model {
	if m.keepOrder != on {
		m.keepOrder = on
		if m.query != "" {
			m.rebuild()
		}
	}
	return m
}

// FilterHeadings sets whether a filter keeps each heading, an inert row with
// text, above the items it matches under it, up to the next inert row, so
// matches stay in their groups. It's on by default; off, a filter shows no
// inert rows, and ranks the matches across the groups.
func (m *Model) FilterHeadings(on bool) *Model {
	if m.headings != on {
		m.headings = on
		if m.query != "" {
			m.rebuild()
		}
	}
	return m
}

// rebuild works the rows out again, and puts the cursor back on the item it
// was on.
func (m *Model) rebuild() {
	m.build(m.src, m.match, m.expanded, !m.keepOrder)
	n := m.count()
	j := m.cur
	if j < 0 || j >= n || m.keyAt(j) != m.curKey {
		j = m.find(m.curKey)
	}
	switch {
	case n == 0:
		m.cur = -1
	case j >= 0 && !m.skip(j):
		m.cur = j
	case j >= 0:
		m.place(j, 1) // it's there, but can't be rested on now
	case m.cur >= 0:
		m.place(min(m.cur, n-1), 1)
	default:
		m.home()
	}
	m.keepCurKey()
}

// keepCurKey notes the key of the item under the cursor.
func (m *Model) keepCurKey() {
	m.curKey = ""
	if m.cur >= 0 && m.cur < m.count() {
		m.curKey = m.keyAt(m.cur)
	}
}

// keyAt is the key of row j.
func (m *Model) keyAt(j int) string {
	var it Item
	if m.direct {
		it = m.src.Item(j)
	} else {
		r := &m.rows[j]
		it = r.src.Item(r.i)
	}
	return it.key()
}

// find returns the row of the item with key k, or -1.
func (m *Model) find(k string) int {
	if k == "" {
		return -1
	}
	for j := range m.count() {
		if m.keyAt(j) == k {
			return j
		}
	}
	return -1
}

// prune forgets the selection and expansion of items no longer in the
// source.
func (m *Model) prune() {
	if m.src == nil {
		clear(m.selected)
		clear(m.expanded)
		m.anchor, m.base = "", nil
		return
	}
	// The keys still to find: the selected, the expanded and the anchor.
	// The walk stops once it's found them all, and those left are gone.
	gone := maps.Clone(m.selected)
	for k := range m.expanded {
		gone[k] = struct{}{}
	}
	if m.anchor != "" {
		gone[m.anchor] = struct{}{}
	}
	if len(gone) > 0 {
		walkKeys(m.src, func(k string) bool {
			delete(gone, k)
			return len(gone) > 0
		})
	}
	for k := range gone {
		delete(m.selected, k)
		delete(m.expanded, k)
		if k == m.anchor {
			m.anchor, m.base = "", nil
		}
	}
	// The range's marks are on top of base, which is some of the selection:
	// what's gone from one is gone from the other.
	maps.DeleteFunc(m.base, func(k string, _ struct{}) bool {
		_, ok := m.selected[k]
		return !ok
	})
}

// walkKeys calls fn with the key of every item of src and their children,
// depth first, until it reports false.
func walkKeys(src Source, fn func(k string) bool) bool {
	for i := range src.Len() {
		it := src.Item(i)
		if !fn(it.key()) {
			return false
		}
		if it.Children != nil && !walkKeys(it.Children, fn) {
			return false
		}
	}
	return true
}

// Event is an item of a collection that something happened to.
type Event struct {
	// ID is the collection's.
	ID bloom.ID
	// Key is the item's key, and Item the item.
	Key  string
	Item Item
	// Index is where the item is in Source, which is the collection's, or
	// for a child in a tree, its parent's Children.
	Index  int
	Source Source
}

// MoveMsg is the cursor moved onto an item, as sent without
// [Model.OnMove].
type MoveMsg struct{ Event }

// ActivateMsg is an item activated, as sent without [Model.OnActivate].
type ActivateMsg struct{ Event }

// ExpandMsg is a branch of a tree expanded or collapsed, as sent without
// [Model.OnExpand]. A branch whose children aren't known yet ([Item.Branch])
// is expanded before they are: give them with [Model.SetSource].
type ExpandMsg struct {
	Event

	Expanded bool
}

// SelectMsg is the selection changed, as sent without [Model.OnSelect].
type SelectMsg struct {
	ID bloom.ID
	// Keys are the selected items' keys, in the order of the source.
	Keys []string
}

// eventAt is the event of row j.
func (m *Model) eventAt(j int) Event {
	r := m.rowAt(j)
	it := r.src.Item(r.i)
	return Event{ID: m.id, Key: it.key(), Item: it, Index: r.i, Source: r.src}
}

func send(msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }

func (m *Model) moved() tea.Cmd {
	if m.cur < 0 {
		return nil
	}
	e := m.eventAt(m.cur)
	if m.onMove != nil {
		return m.onMove(e)
	}
	return send(MoveMsg{e})
}

// skip reports whether the cursor passes over row j.
func (m *Model) skip(j int) bool {
	r := m.rowAt(j)
	return r.has(rowInert) || (m.skipDisabled && r.has(rowDisabled))
}

// nearest is the row nearest j that the cursor can rest on, toward dir
// first.
func (m *Model) nearest(j, dir int) (int, bool) {
	if dir == 0 {
		dir = 1
	}
	for _, d := range [2]int{dir, -dir} {
		if i, ok := m.nearestFrom(j, d); ok {
			return i, true
		}
	}
	return 0, false
}

// place puts the cursor on row j, or the nearest it can rest on, toward
// dir first, reporting whether it moved onto another item.
func (m *Model) place(j, dir int) bool {
	n := m.count()
	if n == 0 {
		m.cur = -1
		return false
	}
	to, ok := m.nearest(min(max(j, 0), n-1), dir)
	if !ok {
		m.cur = -1
		return false
	}
	m.loose, m.pinned = false, false
	if to == m.cur {
		return false
	}
	m.cur = to
	m.keepCurKey()
	return true
}

// MoveTo moves the cursor to row j, or the nearest row it can rest on,
// toward dir first.
func (m *Model) MoveTo(j, dir int) tea.Cmd {
	if m.place(j, dir) {
		return m.moved()
	}
	return nil
}

// Step moves the cursor n rows, past those it can't rest on.
func (m *Model) Step(n int) tea.Cmd {
	c := m.count()
	if c == 0 || n == 0 {
		return nil
	}
	dir := 1
	if n < 0 {
		dir = -1
	}
	to := m.cur + n
	if m.cur < 0 {
		to = 0
		if n < 0 {
			to = c - 1
		}
	}
	if n == 1 || n == -1 {
		// One row on, past those it can't rest on: from an end, around to the
		// other when it wraps, and otherwise the cursor stays.
		j, ok := m.nearestFrom(to, dir)
		if !ok && m.wrap {
			from := 0
			if dir < 0 {
				from = c - 1
			}
			j, ok = m.nearestFrom(from, dir)
		}
		if !ok {
			return nil
		}
		return m.MoveTo(j, dir)
	}
	return m.MoveTo(to, dir)
}

// nearestFrom is the first row from j toward dir that the cursor can rest
// on.
func (m *Model) nearestFrom(j, dir int) (int, bool) {
	for i := j; i >= 0 && i < m.count(); i += dir {
		if !m.skip(i) {
			return i, true
		}
	}
	return 0, false
}

// Home moves the cursor to the first row.
func (m *Model) Home() tea.Cmd { return m.MoveTo(0, 1) }

// End moves the cursor to the last row.
func (m *Model) End() tea.Cmd { return m.MoveTo(m.count()-1, -1) }

func (m *Model) home() { m.place(0, 1) }

// Page is how far a page goes: a row short of what's in sight, so the last
// row stays in sight.
func (m *Model) Page() int {
	if v, _ := m.listView(); v.Visible > 0 {
		return max(v.Visible-1, 1)
	}
	return 10
}

// Reveal scrolls back to the cursor, after the wheel or the scrollbar of a
// free collection scrolled away from it.
func (m *Model) Reveal() { m.loose = false }

// Scrolled reports where the rows are scrolled to, with f the frame on
// screen, which says: the first shown, how many are shown, and how many
// there are, for a scrollbar of the program's own, or a count such as
// "12-20 of 300". It's false before the rows are first drawn.
func (m *Model) Scrolled(f *bloom.Frame) (bloom.ListView, bool) {
	m.sync(f)
	return m.listView()
}

// ScrollTo scrolls the rows so row first is at the top, with f the frame on
// screen, as dragging the scrollbar does: the cursor comes along to stay in
// sight, unless the collection is [Model.Free].
func (m *Model) ScrollTo(first int, f *bloom.Frame) tea.Cmd {
	m.sync(f)
	return m.scrollTo(first)
}

// listView is where the frame on screen shows the rows.
func (m *Model) listView() (bloom.ListView, bool) {
	return m.seen, m.seen.Count > 0
}

// sync notes where f shows the rows.
func (m *Model) sync(f *bloom.Frame) {
	if f == nil {
		return
	}
	if v, ok := f.List(m.listID); ok {
		m.seen = v
		// Scrolled further than the rows drawn now can go, such as since the
		// collection grew taller, it's as far as they go.
		m.off = min(m.off, max(v.Count-v.Visible, 0))
	}
}

// offset is the first row to scroll from: where the rows were scrolled to,
// or where the frame on screen shows them, so the cursor moving scrolls as
// little as it can.
func (m *Model) offset() int {
	if m.loose || m.pinned {
		return m.off
	}
	v, _ := m.listView()
	return v.First
}

// wheel scrolls the rows, or moves the cursor along them, step rows a step
// of the wheel, leaving the wheel to what the collection is in once it
// can't.
func (m *Model) wheel(dy, step int) tea.Cmd {
	if m.free {
		if m.scroll(m.offset() + dy*step) {
			return nil
		}
		return passCmd
	}
	was := m.cur
	if cmd := m.Step(dy * step); cmd != nil || m.cur != was {
		return cmd
	}
	return passCmd // at its end: what it's in scrolls
}

// scroll scrolls a free collection's rows so top is first, reporting
// whether they moved.
func (m *Model) scroll(top int) bool {
	was := m.offset()
	v, _ := m.listView()
	m.off, m.loose = min(max(top, 0), max(v.Count-v.Visible, 0)), true
	return m.off != was
}

// scrollTo scrolls to top for the scrollbar, taking the cursor along to the
// edge it scrolls toward, or on a free collection, leaving it.
func (m *Model) scrollTo(top int) tea.Cmd {
	if m.free {
		m.scroll(top)
		return nil
	}
	v, ok := m.listView()
	n := m.count()
	if !ok || n == 0 {
		return nil
	}
	top = min(max(top, 0), n-1)
	if top == v.First {
		return nil
	}
	// The rows go where the scrollbar puts them, with the cursor kept in
	// sight. Down, the rows from the top to the cursor fit before, so it
	// stays unless it's above the top. Up, which rows fit isn't known until
	// they're drawn, but the top's always in sight, so it goes there.
	j := max(m.cur, top)
	if top < v.First {
		j = top
	}
	cmd := m.MoveTo(j, 1)
	m.off, m.pinned = top, true
	return cmd
}

// Activate activates the item under the cursor, if it can be: a branch
// expands or collapses, and in a single selection, the item is selected.
func (m *Model) Activate() tea.Cmd {
	if m.cur < 0 || m.cur >= m.count() {
		return nil
	}
	r := m.rowAt(m.cur)
	if r.has(rowDisabled) || r.has(rowInert) {
		return nil
	}
	if r.has(rowBranch) {
		return m.toggleExpand(m.cur)
	}
	// The event first: selecting runs OnSelect, which can change the rows.
	e := m.eventAt(m.cur)
	var cmds []tea.Cmd
	if m.mode == SelectSingle {
		cmds = append(cmds, m.choose(m.cur))
	}
	if m.onActive != nil {
		cmds = append(cmds, m.onActive(e))
	} else {
		cmds = append(cmds, send(ActivateMsg{e}))
	}
	return tea.Batch(cmds...)
}

// choose selects row j alone, for a single selection.
func (m *Model) choose(j int) tea.Cmd {
	k := m.keyAt(j)
	if _, ok := m.selected[k]; ok && len(m.selected) == 1 {
		return nil
	}
	clear(m.selected)
	m.selected[k] = struct{}{}
	return m.selectionChanged()
}

// setExpanded stores whether the branch with key k, on row j, or -1 when
// it isn't shown, is expanded, and reports whether it's shown open after: a
// filter keeps a branch open while there are matches under it. Collapsing
// it takes the cursor from inside it onto it.
func (m *Model) setExpanded(k string, j int, open bool) (shown bool) {
	inside := !open && j >= 0 && m.cur > j && m.inside(m.cur, j)
	if open {
		m.expanded[k] = true
	} else {
		delete(m.expanded, k)
	}
	m.rebuild() // rows up to j stay as they are
	shown = j >= 0 && j < m.count() && m.rowAt(j).has(rowExpanded)
	if inside && !shown && !m.skip(j) {
		m.cur, m.curKey = j, k
	}
	return shown
}

// toggleExpand expands or collapses the branch on row j.
func (m *Model) toggleExpand(j int) tea.Cmd {
	return m.expand(j, !m.rowAt(j).has(rowExpanded))
}

// expand expands or collapses the branch on row j. Collapsing one with the
// cursor inside moves the cursor onto it.
func (m *Model) expand(j int, open bool) tea.Cmd {
	r := m.rowAt(j)
	if !r.has(rowBranch) || r.has(rowExpanded) == open {
		return nil
	}
	e := m.eventAt(j)
	// A branch a filter opened to show the matches under it stays open.
	if open == m.expanded[e.Key] || m.setExpanded(e.Key, j, open) != open {
		return nil
	}
	msg := ExpandMsg{Event: e, Expanded: open}
	if m.onExpand != nil {
		return m.onExpand(msg)
	}
	return send(msg)
}

// inside reports whether row j is a descendant of row p.
func (m *Model) inside(j, p int) bool {
	for j >= 0 {
		j = m.rowAt(j).parent
		if j == p {
			return true
		}
	}
	return false
}

// Expand expands the branch under the cursor, or moves into the one it is
// on when it's expanded already.
func (m *Model) Expand() tea.Cmd {
	if m.cur < 0 {
		return nil
	}
	r := m.rowAt(m.cur)
	switch {
	case !r.has(rowBranch):
		return nil
	case !r.has(rowExpanded):
		return m.expand(m.cur, true)
	}
	// Into it, onto the first of its children the cursor can rest on,
	// past the rows of any child that can't take it.
	for j := m.cur + 1; j < m.count() && m.rowAt(j).depth > r.depth; j++ {
		if m.rowAt(j).parent == m.cur && !m.skip(j) {
			return m.MoveTo(j, 1)
		}
	}
	return nil
}

// Collapse collapses the branch under the cursor, or moves to the parent of
// the item it is on.
func (m *Model) Collapse() tea.Cmd {
	if m.cur < 0 {
		return nil
	}
	r := m.rowAt(m.cur)
	// A branch the filter opened to show the matches under it, rather than
	// one that was expanded, stays open.
	if r.has(rowExpanded) && m.expanded[m.keyAt(m.cur)] {
		return m.expand(m.cur, false)
	}
	if r.parent >= 0 {
		return m.MoveTo(r.parent, -1)
	}
	return nil
}

// typeAhead moves the cursor to the next item starting with what's been
// typed, with s typed now, reporting whether it took s.
func (m *Model) typeAhead(s string) (tea.Cmd, bool) {
	prefix, next := m.typed.Type(time.Now(), s)
	from := m.cur
	if next {
		from++
	}
	j := typeahead.Find(m.count(), from, prefix, func(j int) (string, bool) {
		if m.skip(j) {
			return "", false
		}
		r := m.rowAt(j)
		return r.src.Item(r.i).Text, true
	})
	if j < 0 {
		return nil, true
	}
	return m.MoveTo(j, 1), true
}
