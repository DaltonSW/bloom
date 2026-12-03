// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// KeyMap is the tree's own keys: those of its filter, and to read a
// branch's children again. The keys that move through the rows, expand and
// collapse them, select, activate and move them are the collection's (see
// [Model.RowKeyMap]).
type KeyMap struct {
	// Filter opens the filter for typing.
	Filter key.Binding
	// Apply closes the filter for typing, keeping what it shows, so the
	// keys move through the rows again.
	Apply key.Binding
	// Clear clears the filter and closes it.
	Clear key.Binding
	// Retry reads the children of the branch under the cursor again, after
	// they couldn't be.
	Retry key.Binding
}

// DefaultKeyMap returns / to open the filter, enter to apply it, esc to
// clear it, and r to try reading a branch's children again.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Filter: key.New("tree.filter", "filter", "/"),
		Apply:  key.New("tree.apply-filter", "apply filter", "enter"),
		Clear:  key.New("tree.clear-filter", "clear filter", "esc"),
		Retry:  key.New("tree.retry", "retry", "r"),
	}
}

// Registered, so a [key.Map] knows the tree's IDs.
var _ = key.Register(DefaultKeyMap())

// handlers are the tree's bindings, for its node, after those of its rows
// and its filter, and the program's after them.
func (m *Model) handlers() []key.Handler {
	km := m.keys.Get()
	hs := []key.Handler{
		key.Do(km.Filter, func() tea.Cmd { m.OpenFilter(); return nil }).When(func() bool {
			return m.filterable && !m.filtering
		}),
		key.Do(km.Apply, func() tea.Cmd { m.ApplyFilter(); return nil }).When(func() bool { return m.filtering }),
		key.Do(km.Clear, func() tea.Cmd { m.ClearFilter(); return nil }).When(func() bool {
			return m.filtering || m.Query() != ""
		}),
		key.Do(km.Retry, func() tea.Cmd {
			_, k, _ := m.Cursor()
			return m.Retry(k)
		}).When(func() bool {
			_, k, ok := m.Cursor()
			return ok && !m.filtering && m.Failed(k) != ""
		}),
	}
	return append(hs, m.extra...)
}
