// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"slices"
	"strings"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/collection"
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

// typingKeys are the rows' keys while the filter is open, which take the
// keys before it: only those that move the cursor, and mark a range, and
// of them only the keys that don't type, so the filter types letters and
// spaces, edits with home and end, and takes enter and esc.
func typingKeys(km collection.KeyMap) collection.KeyMap {
	for _, b := range []*key.Binding{&km.Up, &km.Down, &km.PageUp, &km.PageDown, &km.ExtendUp, &km.ExtendDown} {
		*b = untyped(*b)
	}
	for _, b := range []*key.Binding{
		&km.Home, &km.End, &km.Expand, &km.Collapse, &km.Activate, &km.Toggle,
		&km.ExtendHome, &km.ExtendEnd, &km.SelectAll, &km.ClearSelection,
	} {
		*b = b.WithDisabled(true)
	}
	return km
}

// untyped is b without the keys that type, and its help without them too,
// such as "↑/k" without k.
func untyped(b key.Binding) key.Binding {
	var gone []string
	keys := slices.DeleteFunc(slices.Clone(b.Keys), func(k string) bool {
		if key.TypesText(k) {
			gone = append(gone, k)
			return true
		}
		return false
	})
	if b.Help != "" && len(gone) > 0 {
		parts := slices.DeleteFunc(strings.Split(b.Help, "/"), func(p string) bool { return slices.Contains(gone, p) })
		b.Help = strings.Join(parts, "/")
	}
	return b.WithKeys(keys...)
}
