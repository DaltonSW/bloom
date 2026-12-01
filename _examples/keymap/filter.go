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

// filterKeys are the filter's bindings, besides the input's own.
type filterKeys struct {
	Done key.Binding
}

func defaultFilterKeys() filterKeys {
	return filterKeys{
		Done: key.New("filter.done", "done", "esc", "enter"),
	}
}

var _ = key.Register(defaultFilterKeys())

// filterDoneMsg is the filter done with, as with esc.
type filterDoneMsg struct{}

// newFilter returns the input the files are filtered with, which gives
// onChange the query each time it changes, as the key that changed it is
// handled, so what it filters is drawn with it. The input captures text, so
// typing "q" types it rather than reaching the app's "q", while chords,
// such as the app's priority ctrl+c, still go around it.
func newFilter(id bloom.ID, lk *look, focus *bloom.Focus, onChange func(query string)) *input.Text {
	// ctrl+u clears it, while it holds a query; enter and esc are done's.
	km := input.DefaultTextKeyMap()
	km.Clear = km.Clear.WithKeys("ctrl+u")
	km.Submit = km.Submit.WithDisabled(true)
	done := defaultFilterKeys().Done
	return input.NewText().SetID(id).FocusFrom(focus).KeyMap(km).
		Prefix("/").Placeholder("filter").Clearable(true).
		StylesFunc(func() input.Styles { return input.DefaultStyles(lk.theme.Scope) }).
		OnChange(func(msg input.ChangeMsg) tea.Cmd { onChange(msg.Value); return nil }).
		Keys(key.Do(done, func() tea.Cmd { return func() tea.Msg { return filterDoneMsg{} } }))
}
