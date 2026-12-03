// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// KeyMap is the list's own keys, those of its filter. The keys that move
// through the rows, and select and activate them, are the collection's
// (see [Model.RowKeyMap]).
type KeyMap struct {
	// Filter opens the filter for typing.
	Filter key.Binding
	// Apply closes the filter for typing, keeping what it shows, so the
	// keys move through the rows again.
	Apply key.Binding
	// Clear clears the filter and closes it.
	Clear key.Binding
}

// DefaultKeyMap returns / to open the filter, enter to apply it, and esc to
// clear it.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Filter: key.New("list.filter", "filter", "/"),
		Apply:  key.New("list.apply-filter", "apply filter", "enter"),
		Clear:  key.New("list.clear-filter", "clear filter", "esc"),
	}
}

// Registered, so a [key.Map] knows the list's IDs.
var _ = key.Register(DefaultKeyMap())

// handlers are the list's bindings, for its node, after those of its rows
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
	}
	return append(hs, m.extra...)
}
