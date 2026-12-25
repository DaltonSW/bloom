// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/collection/internal/shell"
	tea "charm.land/bubbletea/v2"
)

// KeyMap is the table's own keys: those of its columns, its cells, and its
// filter. The keys that move through the rows, and select and activate
// them, are the collection's (see [Model.RowKeyMap]).
type KeyMap struct {
	// Left and Right move a cell cursor to the column beside it, or with a
	// row cursor, scroll the columns sideways while they don't all fit.
	Left, Right key.Binding
	// Sort sorts by the column under a cell cursor, or with a row cursor,
	// the next column that can be sorted by; again, on the column sorted
	// by, it reverses the order, and once more, puts back the order the rows
	// were given in. Reverse reverses the order.
	Sort, Reverse key.Binding
	// Narrow and Widen make the column under a cell cursor a cell narrower
	// or wider, and Fit gives it back the width of its values.
	Narrow, Widen, Fit key.Binding
	// Edit edits the cell under a cell cursor, in a column that can be
	// edited; Commit commits what's typed, and Cancel puts the cell back.
	Edit, Commit, Cancel key.Binding
	// Fold folds the group the cursor is in, or shows its rows again, and
	// FoldAll folds every group, or once all are, shows them all. On a
	// group's heading, Left folds it, and Right shows its rows.
	Fold, FoldAll key.Binding
	// Open opens the row under the cursor, showing its details under it, or
	// closes it, in a table whose rows open (see [Model.Detail]).
	Open key.Binding
	// Menu asks for a menu of the row or the cell under the cursor, as a
	// right click does (see [Model.OnContext]).
	Menu key.Binding
	// Filter opens the filter for typing, Apply closes it, keeping what it
	// shows, and Clear clears it and closes it.
	Filter, Apply, Clear key.Binding
}

// DefaultKeyMap returns left and right (h and l) to move along the cells
// or scroll the columns, s to sort and S to reverse, - and + to resize a
// column and = to fit it, e or f2 to edit a cell, enter to commit and esc to
// cancel, z and Z to fold groups, o to open a row's details, shift+f10 or the menu key for a menu, and
// / to open the filter, enter to apply it, and esc to clear it.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Left:    key.New("table.left", "left", "left", "h").WithHelp("←/h").WithGroup("column"),
		Right:   key.New("table.right", "right", "right", "l").WithHelp("→/l").WithGroup("column"),
		Sort:    key.New("table.sort", "sort", "s"),
		Reverse: key.New("table.reverse", "reverse", "S").WithSecondary(),
		Narrow:  key.New("table.narrow", "narrower", "-").WithSecondary(),
		Widen:   key.New("table.widen", "wider", "+").WithSecondary(),
		Fit:     key.New("table.fit", "fit column", "=").WithSecondary(),
		Edit:    key.New("table.edit", "edit", "e", "f2"),
		Commit:  key.New("table.commit", "save", "enter"),
		Cancel:  key.New("table.cancel", "cancel", "esc"),
		Fold:    key.New("table.fold", "fold", "z").WithGroup("groups"),
		FoldAll: key.New("table.fold-all", "fold all", "Z").WithSecondary().WithGroup("groups"),
		Open:    key.New("table.open", "details", "o"),
		Menu:    key.New("table.menu", "menu", "shift+f10", "menu").WithSecondary(),
		Filter:  key.New("table.filter", "filter", "/"),
		Apply:   key.New("table.apply-filter", "apply filter", "enter"),
		Clear:   key.New("table.clear-filter", "clear filter", "esc"),
	}
}

// Registered, so a [key.Map] knows the table's IDs.
var _ = key.Register(DefaultKeyMap())

// shell is the keys of km the filter takes.
func (km *KeyMap) shell() shell.Keys {
	return shell.Keys{Filter: km.Filter, Apply: km.Apply, Clear: km.Clear}
}

// handlers are the table's bindings, for its node, after those of its
// filter, and the program's after them, each placing the columns for the
// frame on screen, as frame finds it, before it runs.
func (m *Model[T]) handlers(frame func() *bloom.Frame) []key.Handler {
	km := m.keys.Get()
	k := km.shell()
	idle := func() bool { return m.edit == nil && m.rows.Len() > 0 }
	cells := func() bool { return idle() && m.cursor == CursorCell }
	do := func(b key.Binding, fn func() tea.Cmd) key.Handler {
		return key.Do(b, func() tea.Cmd {
			m.sync(frame())
			return fn()
		})
	}
	own := []key.Handler{
		do(km.Left, func() tea.Cmd { return m.side(-1) }).When(func() bool { return idle() && m.canSide(-1) }),
		do(km.Right, func() tea.Cmd { return m.side(1) }).When(func() bool { return idle() && m.canSide(1) }),
		do(km.Sort, m.sortKey).When(func() bool { return idle() && m.sortable() }),
		do(km.Reverse, m.reverse).When(func() bool { return idle() && m.sortCol >= 0 }),
		do(km.Narrow, func() tea.Cmd { m.nudge(-1); return nil }).When(cells),
		do(km.Widen, func() tea.Cmd { m.nudge(1); return nil }).When(cells),
		do(km.Fit, func() tea.Cmd { m.SetWidth(m.col, 0); return nil }).When(func() bool {
			return cells() && m.widths[m.col] > 0
		}),
		do(km.Edit, m.Edit).When(func() bool { return cells() && m.editable() }),
		key.Do(km.Cancel, func() tea.Cmd { m.CancelEdit(); return nil }).When(func() bool { return m.edit != nil }),
		do(km.Fold, m.foldKey).When(func() bool { return idle() && m.group != nil }),
		do(km.FoldAll, m.foldAllKey).When(func() bool { return idle() && len(m.heads) > 0 }),
		do(km.Open, m.openKey).When(func() bool { return idle() && m.canOpenKey() }),
		key.Do(km.Menu, func() tea.Cmd {
			f := frame()
			m.sync(f)
			return m.menu(f)
		}).When(func() bool { return idle() && m.onContext != nil }),
	}
	return m.sh.Handlers(&k, own...)
}
