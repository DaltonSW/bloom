// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"slices"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// fileKeys are the file list's bindings.
type fileKeys struct {
	Up, Down, Top, Bottom, Open, Delete key.Binding
}

func defaultFileKeys() fileKeys {
	return fileKeys{
		Up:     key.New("files.up", "up", "up", "k").WithHelp("↑/k"),
		Down:   key.New("files.down", "down", "down", "j").WithHelp("↓/j"),
		Top:    key.New("files.top", "first", "g g", "home"),
		Bottom: key.New("files.bottom", "last", "G", "end"),
		Open:   key.New("files.open", "open", "enter"),
		Delete: key.New("files.delete", "delete", "d"),
	}
}

// Registered, so a key.Map can rebind the list's keys by ID.
var _ = key.Register(defaultFileKeys())

// openMsg asks the app to open a file.
type openMsg struct{ name string }

// statusMsg is something to tell the user, in the footer.
type statusMsg string

// fileList is a list of files, filtered by a query, with a cursor. Its
// bindings are on its own node, so they work only while it has focus.
type fileList struct {
	id     bloom.ID
	look   *look
	focus  *bloom.Focus
	keys   fileKeys
	files  []string
	query  string
	cursor int
}

func newFileList(id bloom.ID, lk *look, focus *bloom.Focus, files []string) *fileList {
	return &fileList{id: id, look: lk, focus: focus, keys: defaultFileKeys(), files: slices.Clone(files)}
}

// SetQuery shows only the files with q in their names.
func (l *fileList) SetQuery(q string) {
	l.query, l.cursor = q, 0
}

// shown are the files the query lets through.
func (l *fileList) shown() []string {
	var out []string
	for _, f := range l.files {
		if strings.Contains(f, l.query) {
			out = append(out, f)
		}
	}
	return out
}

func (l *fileList) move(to int) tea.Cmd {
	l.cursor = min(max(to, 0), max(len(l.shown())-1, 0))
	return nil
}

func (l *fileList) remove() tea.Cmd {
	name := l.shown()[l.cursor]
	l.files = slices.DeleteFunc(l.files, func(f string) bool { return f == name })
	l.move(l.cursor)
	return func() tea.Msg { return statusMsg("deleted " + name) }
}

func (l *fileList) handlers() []key.Handler {
	km := &l.keys
	some := func() bool { return len(l.shown()) > 0 }
	return []key.Handler{
		key.Do(km.Up, func() tea.Cmd { return l.move(l.cursor - 1) }),
		key.Do(km.Down, func() tea.Cmd { return l.move(l.cursor + 1) }),
		key.Do(km.Top, func() tea.Cmd { return l.move(0) }),
		key.Do(km.Bottom, func() tea.Cmd { return l.move(len(l.shown()) - 1) }),
		key.Do(km.Open, func() tea.Cmd {
			name := l.shown()[l.cursor]
			return func() tea.Msg { return openMsg{name: name} }
		}).When(some),
		key.Do(km.Delete, l.remove).When(some),
	}
}

// Layout implements [bloom.Child].
func (l *fileList) Layout(bloom.Context) bloom.Child {
	sc := l.look.theme.On(style.Surface)
	st := state(l.focus.Is(l.id))
	var rows []bloom.Child
	for i, f := range l.shown() {
		rst := style.Idle
		if i == l.cursor {
			rst = style.Selected | st
		}
		text := sc.Text()
		if rst.Has(style.Selected) && rst.Has(style.Focus) {
			text = l.look.theme.On(style.SelectedRow).Text()
		}
		rows = append(rows, bloom.Text(" "+f).Style(sc.Row(rst).Inherit(text)).
			HoverStyle(sc.Row(rst|style.Hover).Inherit(text)).
			On(on.Click(func() tea.Cmd { l.focus.Set(l.id); return l.move(i) })))
	}
	if len(rows) == 0 {
		rows = append(rows, bloom.Text(" no files match").Style(sc.Subtle()))
	}
	title := bloom.Text("Files").Style(sc.Heading())
	return bloom.Box(sc.Box(st).Padding(0, 1), bloom.Column(bloom.Fixed(1, title), bloom.Column(rows...))).
		ID(l.id).Focusable().Keys(l.handlers()...)
}
