// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"slices"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
)

// fileKeys are the file list's bindings. They are the collection's, with IDs
// of the list's own, so that a keymap can rebind this list without affecting
// any other. There is also a key to delete the file under the cursor.
type fileKeys struct {
	List   collection.KeyMap
	Delete key.Binding
}

func defaultFileKeys() fileKeys {
	km := collection.DefaultKeyMap()
	km.Up = key.New("files.up", "up", "up", "k").WithHelp("↑/k")
	km.Down = key.New("files.down", "down", "down", "j").WithHelp("↓/j")
	km.Home = key.New("files.top", "first", "g g", "home")
	km.End = key.New("files.bottom", "last", "G", "end")
	km.Activate = key.New("files.open", "open", "enter")
	return fileKeys{List: km, Delete: key.New("files.delete", "delete", "d")}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultFileKeys())

// openMsg asks the app to open a file.
type openMsg struct{ name string }

// statusMsg is a message for the user, shown in the footer.
type statusMsg string

// fileList is a list of files in a panel, filtered by a query. Its bindings
// are on the list's own node, which takes the focus, so they work only while
// the list has focus.
type fileList struct {
	look  *look
	files []string
	list  *collection.Model
}

func newFileList(id bloom.ID, lk *look, focus *bloom.Focus, files []string) *fileList {
	keys := defaultFileKeys()
	l := &fileList{look: lk, files: slices.Clone(files)}
	l.list = collection.New(collection.Strings(l.files...)).
		SetID(id).
		FocusFrom(focus).
		KeyMap(keys.List).
		HideScrollbar(true). // on the panel's border instead
		Empty("no files match").
		OnActivate(func(e collection.Event) tea.Cmd {
			return func() tea.Msg { return openMsg{name: e.Key} }
		}).
		Keys(key.Do(keys.Delete, l.remove).When(func() bool { return l.list.Len() > 0 }))
	return l
}

// SetQuery shows only the files matching q.
func (l *fileList) SetQuery(q string) { l.list.Filter(q) }

func (l *fileList) remove() tea.Cmd {
	r, ok := l.list.Cursor()
	if !ok {
		return nil
	}
	l.files = slices.DeleteFunc(l.files, func(f string) bool { return f == r.Key })
	l.list.SetSource(collection.Strings(l.files...))
	return func() tea.Msg { return statusMsg("deleted " + r.Key) }
}

// Layout implements [bloom.Child]. It returns the list in a panel, with the
// list's scrollbar on the panel's right border.
func (l *fileList) Layout(ctx bloom.Context) bloom.Child {
	sc := l.look.theme.On(style.Surface)
	title := bloom.Text("Files").Style(sc.Heading())
	return bloom.Box(sc.Box(state(l.list.Focused())).Padding(0, 1), bloom.Column(bloom.Fixed(1, title), bloom.Fill(l.list))).Theme(sc).
		Edge(bloom.Right, bloom.Stretch, l.list.Scrollbar(ctx))
}
