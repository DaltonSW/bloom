// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// SelectionMode is how many rows of a table can be selected.
type SelectionMode = collection.SelectionMode

const (
	// SelectNone selects nothing: the cursor moves, and rows are activated.
	SelectNone = collection.SelectNone
	// SelectSingle selects one row: the one activated, or the one space
	// selects.
	SelectSingle = collection.SelectSingle
	// SelectMultiple marks any number of rows, with space, a click, shift
	// and a move or a click, or a drag, and the table shows how many.
	SelectMultiple = collection.SelectMultiple
)

// CursorMode is what a table's cursor is on.
type CursorMode uint8

const (
	// CursorRow puts the cursor on a row: left and right scroll the
	// columns sideways, when they don't all fit.
	CursorRow CursorMode = iota
	// CursorCell puts the cursor on a cell of a row: left and right move it
	// between the columns, scrolling them to keep it in sight, and sorting,
	// resizing and editing act on its column.
	CursorCell
)

var cursorModeNames = [...]string{"row", "cell"}

// String returns the mode's name, such as "cell".
func (m CursorMode) String() string {
	if int(m) < len(cursorModeNames) {
		return cursorModeNames[m]
	}
	return "cursor(" + strconv.Itoa(int(m)) + ")"
}

// Model is a table of rows of type T: columns declared once, each with its
// header and its cells, over rows that sort, filter, select and scroll, with
// only the rows in sight laid out. Make one with [New].
type Model[T any] struct {
	// sh is the filter, the focus and the frame around the rows; rows is
	// its Rows, for short.
	sh   *shell.Model
	rows *collection.Model

	cols  []Column[T]
	data  []T
	keyFn func(row T) string
	group func(row T) string
	// detail draws what a row opens to show, and canOpen says which do, or
	// is nil when they all do.
	detail  func(row T) bloom.Child
	canOpen func(row T) bool

	styles styled.Styles[Styles]
	look   looks
	drawn  Styles // the styles of the layout drawn last
	sizes  Sizes  // the room around the values the columns were placed with
	laid   plan   // the columns as the layout drawn last placed them
	// custom is set when the layout drawn last was the program's own, made of
	// [Model.Parts], and row is how it draws a row.
	custom bool
	row    func(r Row[T]) bloom.Child
	keys   key.Keys[KeyMap]

	// view is the rows in the order shown, with the headings of groups, and
	// texts each row's text for the filter, read as they're needed.
	view    []entry
	heads   []int // where in view each group's heading is
	texts   []string
	natural []int // each column's widest value
	sample  int   // how many rows natural is measured from, or all for 0
	folded  map[string]bool
	open    map[string]bool // the keys of the rows opened

	mode    SelectionMode
	cursor  CursorMode
	col     int         // the column under a cell cursor
	hoff    int         // the first scrolled column shown, of those not pinned
	widths  map[int]int // the columns' widths, as dragged, padding not counted
	sortCol int         // -1 for the order the rows were given in
	desc    bool
	footer  int8 // 1 shown, -1 hidden, 0 shown when a column has a footer
	loading bool
	// typeahead is whether typing ahead finds rows, which, with a query,
	// reads their text.
	typeahead bool

	edit    *editing
	foot    footCache[T]
	resize  resizing
	shimmer anim.Ticker

	onMove, onActivate func(Event[T]) tea.Cmd
	onSelect           func(SelectMsg) tea.Cmd
	onSort             func(SortMsg) tea.Cmd
	onEdit             func(EditMsg[T]) tea.Cmd
	onContext          func(ContextMsg[T]) tea.Cmd
	onOpen             func(OpenMsg[T]) tea.Cmd
}

// looks is how a table's options have it look.
type looks struct {
	mark    Look
	density Density

	zebra, ruled, borderless, boxed, joined, shimmer bool
}

// New returns a table of the columns given, with no rows, focused, with the
// cursor on rows, nothing selected, and a filter that / opens.
func New[T any](cols ...Column[T]) *Model[T] {
	m := &Model[T]{
		keys: key.NewKeys(DefaultKeyMap()), sortCol: -1, widths: map[int]int{}, folded: map[string]bool{}, open: map[string]bool{},
		sample: measured, shimmer: anim.NewTicker(anim.FPS(20)),
	}
	m.styles = styled.New(func(sc style.Scope) Styles { return StylesFor(sc, m.look.mark, m.look.density) }).
		Finish(m.look.finish)
	m.drawn = m.st()
	m.sizes = m.drawn.sizes(m.mode, false)
	// The table places the rows' scrollbar itself, on its frame's border,
	// and draws each row's lead and check in its own gutter, so the header
	// and the footer line up with them.
	m.rows = collection.New(nil).HideScrollbar(true).KeepOrder(true).Matcher(collection.Contains).
		Render(m.content).
		RenderUnder(m.under).
		StylesFunc(m.rowStyles).
		OnMove(func(e collection.Event) tea.Cmd { return m.emit(e, m.onMove, moveMsg[T]) }).
		OnActivate(func(e collection.Event) tea.Cmd { return m.emit(e, m.onActivate, activateMsg[T]) }).
		OnSelect(m.selected).
		// Marking a group's heading marks its rows; the heading folds, as
		// the table has it, and isn't counted.
		Cascade(true).
		OnExpand(func(msg collection.ExpandMsg) tea.Cmd {
			if g, ok := groupOf(msg.Key); ok {
				m.folded[g] = !msg.Expanded
			}
			return nil
		})
	m.sh = shell.New(m.rows, func(style.Scope) input.Styles { return m.drawn.Filter }, m.matchSuffix)
	m.sh.Empty, m.sh.NoMatch = "No rows", "No rows match"
	// Left and right are the table's, which fold a group on its heading.
	m.sh.AdjustKeys(func(km *collection.KeyMap) {
		km.Expand, km.Collapse = km.Expand.WithDisabled(true), km.Collapse.WithDisabled(true)
	})
	m.sh.Selected = m.SelectedLen
	return m.SetID(bloom.NewID("table")).Columns(cols...)
}

// ID is the table's ID, the ID of its node in the frame.
func (m *Model[T]) ID() bloom.ID { return m.sh.ID }

// SetID sets the table's ID, such as one of the program's for [bloom.Focus]
// to focus, in place of the one [New] made.
func (m *Model[T]) SetID(id bloom.ID) *Model[T] {
	m.sh.SetID(id)
	return m
}

// ListID is the ID of the [bloom.List] of its rows, for [bloom.Frame.List].
func (m *Model[T]) ListID() bloom.ID { return m.rows.ListID() }

// Columns replaces the table's columns. The table stops sorting by a column
// it no longer has, and forgets the widths dragged.
func (m *Model[T]) Columns(cols ...Column[T]) *Model[T] {
	m.cols = cols
	if m.sortCol >= len(cols) {
		m.sortCol = -1
	}
	m.col = min(m.col, max(len(cols)-1, 0))
	clear(m.widths)
	return m.Refresh()
}

// SetRows replaces the rows. The cursor and the selection stay with their
// keys (see [Model.Key]); the cursor on a row that's gone stays where it
// was, on the row now there. Rows that are gone are no longer selected or
// open. The slice isn't copied: after changing its rows in place, call
// [Model.Refresh].
func (m *Model[T]) SetRows(rows []T) *Model[T] {
	m.data = rows
	return m.Refresh()
}

// Rows returns the rows, in the order they were given.
func (m *Model[T]) Rows() []T { return m.data }

// Refresh reads the rows again, after they changed in place: their values,
// the columns' widths, the sort and the groups.
func (m *Model[T]) Refresh() *Model[T] {
	m.measure()
	m.closeGone()
	m.arrange()
	return m
}

// Key sets fn to give each row's key: unique in the table, and the same
// each time the rows are given, so the cursor and the selection stay with
// it as the rows are replaced, sorted and filtered. Without it, a row's key
// is its index in the rows given.
func (m *Model[T]) Key(fn func(row T) string) *Model[T] {
	m.keyFn = fn
	return m.Refresh()
}

// keyOf is the key of row i of the rows given.
func (m *Model[T]) keyOf(i int) string {
	if m.keyFn != nil {
		return m.keyFn(m.data[i])
	}
	return strconv.Itoa(i)
}

// GroupBy sets fn to give the group of each row: rows go together under a
// heading for each group, in the order each group first appears, sorted
// within it. The cursor rests on a heading, where enter, z, left and right,
// or a click fold the group (see [Model.Fold]), and in a multiple
// selection, space marks all its rows. Nil shows no groups.
func (m *Model[T]) GroupBy(fn func(row T) string) *Model[T] {
	m.group = fn
	m.arrange()
	return m
}

// Selection sets how many rows can be selected. Changing it clears the
// selection.
func (m *Model[T]) Selection(mode SelectionMode) *Model[T] {
	m.mode = mode
	m.sh.SetSelection(mode)
	return m
}

// Cursor sets what the cursor is on: rows, the default, or cells.
func (m *Model[T]) Cursor(mode CursorMode) *Model[T] {
	m.cursor = mode
	// With a cell cursor, a click moves it to the cell clicked, and a
	// double click activates the row.
	m.rows.ActivateOnDoubleClick(mode == CursorCell)
	return m
}

// Title sets the table's title: on the top border of a [Styles] Frame with
// one, or on a line above the header, with the count of what's selected.
func (m *Model[T]) Title(s string) *Model[T] { m.sh.Title = s; return m }

// Footer sets whether a line under the rows says how many there are, and
// gives each column's [Column.Footer]. Until it's set, the footer shows only
// when a column has a footer of its own; set, it shows or not as it says.
func (m *Model[T]) Footer(on bool) *Model[T] {
	m.footer = -1
	if on {
		m.footer = 1
	}
	return m
}

// Loading sets whether the rows are being read: while there are none, rows
// of a skeleton stand in for them, the shape of what's coming. Return the
// command, which with the [Styles] Shimmer set, sweeps a shine across them;
// pass the table every message, with [Model.Update], for it to move.
func (m *Model[T]) Loading(on bool) tea.Cmd {
	m.loading = on
	if on && m.st().Shimmer > 0 {
		return m.shimmer.Start()
	}
	m.shimmer.Stop()
	return nil
}

// Measure sets how many rows, from the first given, a column's natural
// width is measured from: 2000, by default, so a table of a million rows is
// measured as fast as one of a few thousand. A wider value further down is
// cut with "…", and shows whole as its tooltip. Zero or less measures every
// row, each time the rows are given. [Column.Width] fixes a column's width
// instead.
func (m *Model[T]) Measure(rows int) *Model[T] {
	m.sample = max(rows, 0)
	m.measure()
	return m
}

// IsLoading reports whether the table is set as loading.
func (m *Model[T]) IsLoading() bool { return m.loading }

// Look sets how the table marks the row under its cursor: [Bar] unless it's
// set.
func (m *Model[T]) Look(l Look) *Model[T] { m.look.mark = l; return m.restyle() }

// Density sets how much room the rows take: [Compact] unless it's set.
func (m *Model[T]) Density(d Density) *Model[T] {
	m.look.density = d
	return m.restyle()
}

// Zebra sets whether every other row is shaded, a step off the layer the
// table is on, where shades show: with 16 colors or none, rows aren't.
func (m *Model[T]) Zebra(enabled bool) *Model[T] { m.look.zebra = enabled; return m.refresh() }

// Ruled sets whether a line goes between columns, crossing the rule under the
// header.
func (m *Model[T]) Ruled(enabled bool) *Model[T] { m.look.ruled = enabled; return m.refresh() }

// Borderless sets whether the table has no lines at all: none under the
// header, over the footer, or between columns.
func (m *Model[T]) Borderless(enabled bool) *Model[T] {
	m.look.borderless = enabled
	return m.refresh()
}

// Boxed sets whether the table is in a box, its line brighter while the table
// has the focus, with its title and the count of what's selected on the top
// border, and its scrollbar on the right one.
func (m *Model[T]) Boxed(enabled bool) *Model[T] { m.look.boxed = enabled; return m.refresh() }

// Joined sets whether the rules and the lines between columns are joined to
// the border of a [Model.Boxed] table: ├ and ┤ where a rule meets the sides,
// ┬ and ┴ where a line between columns meets the top and the bottom, in the
// border's own weight.
func (m *Model[T]) Joined(enabled bool) *Model[T] { m.look.joined = enabled; return m.refresh() }

// Shimmer sets whether a shine sweeps across the skeleton that stands in for
// rows while they're read, as [Model.Loading] draws it.
func (m *Model[T]) Shimmer(enabled bool) *Model[T] { m.look.shimmer = enabled; return m.refresh() }

func (m *Model[T]) restyle() *Model[T] { m.styles.Reset(); return m }

// refresh is restyle for the options that go for the program's styles too.
func (m *Model[T]) refresh() *Model[T] { m.styles.Refresh(); return m }

// Styles sets how the table looks, whatever the theme, in place of those of
// its [Model.Look] and [Model.Density]. The options that only add to a
// look, such as [Model.Zebra] and [Model.Boxed], still change them.
func (m *Model[T]) Styles(s Styles) *Model[T] {
	m.styles.Set(s)
	return m
}

// StylesFunc sets fn to give the styles each time the table is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Model.Look] and [Model.Density]. It runs each time, so styles
// that are slow to make are best kept until what they're made from changes.
func (m *Model[T]) StylesFunc(fn func(sc style.Scope) Styles) *Model[T] {
	m.styles.Func(fn)
	return m
}

func (m *Model[T]) st() Styles { return m.styles.Get() }

// KeyMap sets the table's own keys: those of its columns, its cells and its
// filter.
func (m *Model[T]) KeyMap(km KeyMap) *Model[T] { m.keys.Set(km); return m }

// RowKeyMap sets the keys that move through the rows, and select and
// activate them, as the collection under the table takes them.
func (m *Model[T]) RowKeyMap(km collection.KeyMap) *Model[T] { m.sh.RowKeyMap(km); return m }

// Rebind has the table take its keys from lk, such as the user's keymap,
// by their IDs: its own, the rows', and the filter's.
func (m *Model[T]) Rebind(lk key.Lookup) *Model[T] {
	m.keys.Use(lk)
	m.sh.Rebind(lk)
	return m
}

// Keys adds the program's own bindings to the table's node, after its own,
// such as a key that deletes the row under the cursor, so they work while
// it has focus, and help lists them with its own. While the filter is open,
// or a cell is edited, it types the letters they're bound to.
func (m *Model[T]) Keys(hs ...key.Handler) *Model[T] {
	m.sh.Extra = append(m.sh.Extra, hs...)
	return m
}

// Filterable sets whether / opens the filter, a line above the rows that
// shows only those with a value matching what's typed into it. It's on by
// default. Turning it off clears the filter.
func (m *Model[T]) Filterable(on bool) *Model[T] { m.sh.SetFilterable(on); return m }

// Filter shows only the rows with a value matching query, in the table's
// order, the letters matched highlighted, as [collection.Model.Filter] does,
// with the filter's line showing query. It doesn't open the filter for
// typing.
func (m *Model[T]) Filter(query string) *Model[T] { m.sh.SetFilter(query); return m }

// Query returns the filter's query.
func (m *Model[T]) Query() string { return m.rows.Query() }

// Filtering reports whether the filter is open for typing.
func (m *Model[T]) Filtering() bool { return m.sh.Filtering() }

// OpenFilter opens the filter for typing, as / does.
func (m *Model[T]) OpenFilter() *Model[T] { m.sh.OpenFilter(); return m }

// ApplyFilter closes the filter for typing, keeping what it shows, as
// enter does in it, so the keys move through the rows again.
func (m *Model[T]) ApplyFilter() *Model[T] { m.sh.ApplyFilter(); return m }

// ClearFilter clears the filter and closes it, as esc does.
func (m *Model[T]) ClearFilter() *Model[T] { m.sh.ClearFilter(); return m }

// Matcher sets how the filter matches values: [collection.Contains], the
// default, or [collection.Fuzzy], or one of the program's own.
func (m *Model[T]) Matcher(fn collection.Matcher) *Model[T] {
	m.rows.Matcher(fn)
	m.foot = footCache[T]{} // the same query may now show other rows
	m.sh.Counted()
	return m
}

// Wrap sets whether a step of one row from either end goes around to the
// other.
func (m *Model[T]) Wrap(on bool) *Model[T] { m.rows.Wrap(on); return m }

// Free sets whether the wheel and the scrollbar scroll the rows, leaving
// the cursor where it is until it next moves, rather than take it along.
func (m *Model[T]) Free(on bool) *Model[T] { m.rows.Free(on); return m }

// Drag sets whether dragging across the rows takes the cursor along, and in
// a multiple selection, marks the rows dragged over. It's on by default.
func (m *Model[T]) Drag(on bool) *Model[T] { m.rows.Drag(on); return m }

// Typeahead sets whether typing a letter that no key is bound to moves the
// cursor to the next row whose first value starts with the letters typed in
// the last second, while the filter isn't open.
func (m *Model[T]) Typeahead(on bool) *Model[T] {
	m.typeahead = on
	m.sh.SetTypeahead(on)
	return m
}

// WheelStep sets how many rows a step of the mouse wheel goes. Zero or
// less, the default, uses the Root's [bloom.WithWheelStep].
func (m *Model[T]) WheelStep(rows int) *Model[T] { m.rows.WheelStep(rows); return m }

// HideScrollbar sets whether the scrollbar is left out of the table's
// layout, such as to place [Model.Scrollbar] somewhere of the program's, or
// draw one of its own from [Model.Scrolled]. Shown, it's on the right
// border of the table's frame beside the rows, if the frame has one (see
// [Styles] Frame and [Boxed]), and otherwise in a column beside the rows.
func (m *Model[T]) HideScrollbar(hide bool) *Model[T] { m.sh.NoScrollbar = hide; return m }

// Scrollbar returns the table's scrollbar, for placing somewhere other than
// where the table puts it, with [Model.HideScrollbar]; ctx is the context of
// the layout it's placed in. It's as tall as it's given room for: beside the
// rows, it's in step with them. Dragging it takes the cursor along.
func (m *Model[T]) Scrollbar(ctx bloom.Context) bloom.ScrollbarNode {
	return m.sh.Scrollbar(ctx, m.styles.Beside(ctx).Rows.Scrollbar)
}

// Scrolled reports where the rows are scrolled to, with f the frame on
// screen: the first shown, how many are shown, and how many there are, for
// a scrollbar of the program's own, with [Model.HideScrollbar]. A group's
// heading is a row. It's false before the rows are first drawn.
func (m *Model[T]) Scrolled(f *bloom.Frame) (bloom.ListView, bool) { return m.rows.Scrolled(f) }

// ScrollTo scrolls the rows so row first is at the top, with f the frame on
// screen, as a scrollbar of the program's own does once dragged, with the
// cursor coming along to stay in sight.
func (m *Model[T]) ScrollTo(first int, f *bloom.Frame) tea.Cmd { return m.rows.ScrollTo(first, f) }

// Empty sets what shows when there are no rows, and hint, under it, what to
// do about it. An empty hint shows none.
func (m *Model[T]) Empty(text, hint string) *Model[T] {
	m.sh.Empty, m.sh.EmptyHint = text, hint
	return m
}

// NoMatch sets what shows before the query when the filter matches nothing.
func (m *Model[T]) NoMatch(text string) *Model[T] { m.sh.NoMatch = text; return m }

// OnMove sets fn to run when the cursor moves onto another row, or with a
// cell cursor, another cell. Without it, the table sends a [MoveMsg].
func (m *Model[T]) OnMove(fn func(e Event[T]) tea.Cmd) *Model[T] { m.onMove = fn; return m }

// OnActivate sets fn to run when a row is activated: enter, or a click, or
// with a cell cursor, a double click. Without it, the table sends an
// [ActivateMsg].
func (m *Model[T]) OnActivate(fn func(e Event[T]) tea.Cmd) *Model[T] { m.onActivate = fn; return m }

// OnSelect sets fn to run when the selection changes. Without it, the table
// sends a [SelectMsg].
func (m *Model[T]) OnSelect(fn func(msg SelectMsg) tea.Cmd) *Model[T] { m.onSelect = fn; return m }

// OnSort sets fn to run when the table is sorted by a click or a key.
// Without it, the table sends a [SortMsg].
func (m *Model[T]) OnSort(fn func(msg SortMsg) tea.Cmd) *Model[T] { m.onSort = fn; return m }

// OnEdit sets fn to run when an edit of a cell is committed, for the
// program to change the row and give the rows back. Without it, the table
// sends an [EditMsg].
func (m *Model[T]) OnEdit(fn func(msg EditMsg[T]) tea.Cmd) *Model[T] { m.onEdit = fn; return m }

// FocusFrom has the table take focus from f, the model's focus: it's
// focused while f has its ID, and its node can be focused, so [bloom.Root]
// routes keys to it only then, and a click focuses it, with
// [bloom.WithFocus]. Without it, the table keeps its own, which only
// [Model.Focus] and [Model.Blur] move.
func (m *Model[T]) FocusFrom(f *bloom.Focus) *Model[T] { m.sh.FocusFrom(f); return m }

// Focus focuses the table.
func (m *Model[T]) Focus() tea.Cmd { m.sh.Focus(); return nil }

// Blur takes the focus from the table, putting back a cell being edited.
func (m *Model[T]) Blur() {
	m.CancelEdit()
	m.sh.Blur()
}

// Focused reports whether the table has focus.
func (m *Model[T]) Focused() bool { return m.sh.Focused() }

// Len returns how many rows are shown, the headings of groups included.
func (m *Model[T]) Len() int { return m.rows.Len() }

// Matched returns how many rows the filter shows, and how many there are,
// the headings of groups not counted.
func (m *Model[T]) Matched() (shown, total int) {
	if m.Query() == "" {
		return len(m.data), len(m.data)
	}
	return m.rows.Matches(), len(m.data)
}

// CursorRow returns the row under the cursor, its key, and whether there
// is one.
func (m *Model[T]) CursorRow() (row T, k string, ok bool) {
	r, ok := m.rows.Cursor()
	if !ok {
		return row, "", false
	}
	e, ok := m.entryOf(r.Source, r.Index)
	if !ok || e.row < 0 {
		return row, "", false
	}
	return m.data[e.row], r.Key, true
}

// CursorColumn returns the column under a cell cursor, as an index into
// the columns given.
func (m *Model[T]) CursorColumn() int { return m.col }

// SetCursor moves the cursor to the row with key k, if it's shown,
// reporting whether it is. It doesn't run OnMove.
func (m *Model[T]) SetCursor(k string) bool { return m.rows.SetCursor(k) }

// SetCursorColumn moves a cell cursor to column c, an index into the
// columns given. It doesn't run OnMove.
func (m *Model[T]) SetCursorColumn(c int) *Model[T] {
	if c >= 0 && c < len(m.cols) {
		m.col = c
	}
	return m
}

// Selected returns the keys of the selected rows, in the order shown,
// including those the filter hides.
func (m *Model[T]) Selected() []string { return rowKeys(m.rows.Selected()) }

// SelectedLen returns how many rows are selected, including those the filter
// hides, without reading them all.
func (m *Model[T]) SelectedLen() int {
	n := m.rows.SelectedLen() // the headings of groups marked, too
	for _, h := range m.heads {
		if m.rows.IsSelected(groupKey(m.view[h].group)) {
			n--
		}
	}
	return n
}

// skeletal reports whether a skeleton stands in for the rows: while they're
// read, until there are any.
func (m *Model[T]) skeletal() bool { return m.loading && len(m.data) == 0 }

// SelectedRows returns the selected rows, in the order shown, including
// those the filter hides.
func (m *Model[T]) SelectedRows() []T {
	if m.rows.SelectedLen() == 0 {
		return nil
	}
	out := make([]T, 0, m.rows.SelectedLen())
	for _, e := range m.view {
		if e.row >= 0 && m.rows.IsSelected(m.keyOf(e.row)) {
			out = append(out, m.data[e.row])
		}
	}
	return out
}

// IsSelected reports whether the row with key k is selected.
func (m *Model[T]) IsSelected(k string) bool { return m.rows.IsSelected(k) }

// SetSelected selects the rows with keys ks, and no others: in a single
// selection, the first of them. It doesn't run OnSelect.
func (m *Model[T]) SetSelected(ks ...string) *Model[T] {
	m.rows.SetSelected(ks...)
	return m
}

// Collection returns the collection under the table, for what the table
// doesn't say itself, such as moving its cursor with
// [collection.Model.Step]. Set its keys, styles, rows and hooks through the
// table.
func (m *Model[T]) Collection() *collection.Model { return m.rows }

// Update handles a message given f, the frame on screen, and reports
// whether it used it: the frames of the skeleton's shimmer, and text the
// terminal pastes into the open filter or the cell being edited. Pass it
// every message: it leaves key
// presses, which reach the table's node with [bloom.Root.Update], or
// [Model.HandleKey].
func (m *Model[T]) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if !m.skeletal() {
		m.shimmer.Stop() // the skeleton's gone
	}
	if cmd := m.shimmer.Update(msg); cmd != nil {
		return cmd, true
	}
	if m.edit != nil {
		if cmd, used := m.edit.in.Update(msg, f); used {
			return cmd, true
		}
	}
	return m.sh.Update(msg, f)
}

// HandleKey handles the table's keys, given f, the frame on screen, as
// [key.Run] does. It's for a program that routes keys itself rather than
// with [bloom.Root.Update].
func (m *Model[T]) HandleKey(k tea.KeyPressMsg, f *bloom.Frame) (tea.Cmd, bool) {
	if m.edit != nil {
		if cmd, used := m.edit.in.HandleKey(k, f); used {
			return cmd, true
		}
	}
	return m.sh.HandleKey(k, f, func() []key.Handler { return m.handlers(func() *bloom.Frame { return f }) })
}

// matchSuffix is how many rows the filter matched, of how many there are,
// for the filter's line to say.
func (m *Model[T]) matchSuffix() string {
	shown, total := m.Matched()
	return strconv.Itoa(shown) + " of " + strconv.Itoa(total)
}

// Event is a row of a table that something happened to.
type Event[T any] struct {
	// ID is the table's.
	ID bloom.ID
	// Key is the row's key, and Row the row.
	Key string
	Row T
	// Index is where the row is in the rows given.
	Index int
	// Group is the row's group, with [Model.GroupBy]. For a group's heading,
	// it's the group's name, with no Key or Row, and an Index of -1.
	Group string
	// Column is the column under a cell cursor, an index into the columns
	// given, or -1 with a row cursor.
	Column int
}

// MoveMsg is the cursor moved onto a row, or a cell, as sent without
// [Model.OnMove].
type MoveMsg[T any] struct{ Event[T] }

// ActivateMsg is a row activated, as sent without [Model.OnActivate].
type ActivateMsg[T any] struct{ Event[T] }

// SelectMsg is the selection changed, as sent without [Model.OnSelect].
type SelectMsg struct {
	ID bloom.ID
	// Keys are the selected rows' keys, in the order shown.
	Keys []string
}

// SortMsg is the table sorted by a click or a key, as sent without
// [Model.OnSort].
type SortMsg struct {
	ID bloom.ID
	// Column is the column sorted by, an index into the columns given, or
	// -1 for the order the rows were given in, and Desc whether the order is
	// reversed.
	Column int
	Desc   bool
}

// EditMsg is an edit of a cell committed, as sent without [Model.OnEdit]:
// the program changes the row to hold Value, and gives the rows back, with
// [Model.SetRows] or [Model.Refresh].
type EditMsg[T any] struct {
	Event[T]

	// Value is what was typed into the cell of column Event.Column.
	Value string
}

func moveMsg[T any](e Event[T]) tea.Msg     { return MoveMsg[T]{e} }
func activateMsg[T any](e Event[T]) tea.Msg { return ActivateMsg[T]{e} }

// event is the table's event of the row shown as e: with a cell cursor,
// in its column.
func (m *Model[T]) event(e entry) Event[T] {
	ev := Event[T]{ID: m.sh.ID, Index: -1, Column: -1, Group: e.group}
	if e.row >= 0 {
		ev.Key, ev.Row, ev.Index = m.keyOf(e.row), m.data[e.row], e.row
		if m.cursor == CursorCell {
			ev.Column = m.col
		}
	}
	return ev
}

// emit runs fn with the table's event of e, or sends msg of it.
func (m *Model[T]) emit(e collection.Event, fn func(Event[T]) tea.Cmd, msg func(Event[T]) tea.Msg) tea.Cmd {
	en, ok := m.entryOf(e.Source, e.Index)
	if !ok {
		return nil
	}
	ev := m.event(en)
	if fn != nil {
		return fn(ev)
	}
	return func() tea.Msg { return msg(ev) }
}

// moved runs OnMove for the row under the cursor, as a cell cursor moves
// along it.
func (m *Model[T]) moved() tea.Cmd {
	r, ok := m.rows.Cursor()
	if !ok {
		return nil
	}
	return m.emit(collection.Event{Index: r.Index, Source: r.Source}, m.onMove, moveMsg[T])
}

// selected runs OnSelect, with the table's ID.
func (m *Model[T]) selected(msg collection.SelectMsg) tea.Cmd {
	out := SelectMsg{ID: m.sh.ID, Keys: rowKeys(msg.Keys)}
	if m.onSelect != nil {
		return m.onSelect(out)
	}
	return func() tea.Msg { return out }
}
