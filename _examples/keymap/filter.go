// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// filterKeys are the bindings the app adds to the filter's own.
type filterKeys struct {
	Done key.Binding
}

func defaultFilterKeys() filterKeys {
	return filterKeys{
		Done: key.New("filter.done", "done", "esc", "enter"),
	}
}

var _ = key.Register(defaultFilterKeys())

// filterDoneMsg says that the user is done with the filter, for example
// after esc.
type filterDoneMsg struct{}

// newFilter returns the input that filters the files.
//
// It calls onChange with the query while it handles the key that changed the
// query, so the next frame shows the query and the filtered files together.
//
// The input captures text, so typing "q" types it instead of running the
// app's binding for "q". Chords still go to the app's priority bindings
// first, such as ctrl+c.
func newFilter(id bloom.ID, focus *bloom.Focus, onChange func(query string)) *input.Text {
	// ctrl+u clears the filter while it holds a query. Enter and esc belong
	// to Done.
	km := input.DefaultTextKeyMap()
	km.Clear = km.Clear.WithKeys("ctrl+u")
	km.Submit = km.Submit.WithDisabled(true)
	done := defaultFilterKeys().Done
	return input.NewText().SetID(id).FocusFrom(focus).KeyMap(km).
		Prefix("/").Placeholder("filter").Clearable(true).
		OnChange(func(msg input.ChangeMsg) tea.Cmd { onChange(msg.Value); return nil }).
		Keys(key.Do(done, func() tea.Cmd { return func() tea.Msg { return filterDoneMsg{} } }))
}
