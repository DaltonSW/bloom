// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// filterKeys are the filter's bindings, besides the text it types.
type filterKeys struct {
	Clear, Done key.Binding
}

func defaultFilterKeys() filterKeys {
	return filterKeys{
		Clear: key.New("filter.clear", "clear", "ctrl+u"),
		Done:  key.New("filter.done", "done", "esc", "enter"),
	}
}

var _ = key.Register(defaultFilterKeys())

// filterDoneMsg is the filter done with, as with esc.
type filterDoneMsg struct{}

// filterInput is a one-line text input. It captures text, so typing "q"
// types it rather than reaching the app's "q", while chords, such as the
// app's priority ctrl+c, still go around it.
type filterInput struct {
	id    bloom.ID
	look  *look
	focus *bloom.Focus
	keys  filterKeys
	query string
	// onChange is given the query each time it changes, as the key that
	// changed it is handled, so what it filters is drawn with it.
	onChange func(query string)
}

func newFilterInput(id bloom.ID, lk *look, focus *bloom.Focus, onChange func(query string)) *filterInput {
	return &filterInput{id: id, look: lk, focus: focus, keys: defaultFilterKeys(), onChange: onChange}
}

// setQuery sets the query, and gives it to onChange.
func (f *filterInput) setQuery(q string) {
	f.query = q
	f.onChange(q)
}

// typeKey types text and deletes it, and leaves every other key to the
// nodes around the input.
func (f *filterInput) typeKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.IsText(msg):
		f.setQuery(f.query + msg.Text)
	case msg.Code == tea.KeyBackspace && f.query != "":
		f.setQuery(f.query[:len(f.query)-1])
	default:
		return nil, false
	}
	return nil, true
}

func (f *filterInput) handlers() []key.Handler {
	return []key.Handler{
		key.Captures(key.CaptureText),
		key.Func(f.typeKey),
		key.Do(f.keys.Clear, func() tea.Cmd { f.setQuery(""); return nil }).
			When(func() bool { return f.query != "" }),
		key.Do(f.keys.Done, func() tea.Cmd { return func() tea.Msg { return filterDoneMsg{} } }),
	}
}

// Layout implements [bloom.Child].
func (f *filterInput) Layout(bloom.Context) bloom.Child {
	sc := f.look.theme.On(style.Inset)
	focused := f.focus.Is(f.id)
	field := sc.Field(state(focused))
	text := bloom.Text("/ " + f.query).Style(field)
	if f.query == "" && !focused {
		text = bloom.Text("/ filter").Style(style.Onto(sc.Subtle(), field))
	}
	text = text.Cursor(tea.NewCursor(2+len(f.query), 0))
	return bloom.Box(field.Padding(0, 1), text).ID(f.id).Focusable().Keys(f.handlers()...)
}
