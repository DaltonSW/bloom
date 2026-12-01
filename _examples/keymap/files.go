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

// fileKeys are the file list's bindings: the collection's, with IDs of the
// list's own, so a keymap rebinds this list apart from any other, and a key
// to delete the file under the cursor.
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

// Registered, so a key.Map can rebind the list's keys by ID.
var _ = key.Register(defaultFileKeys())

// openMsg asks the app to open a file.
type openMsg struct{ name string }

// statusMsg is something to tell the user, in the footer.
type statusMsg string

// fileStyles are the list's styles, built once per theme.
var fileStyles = style.Memo(func(t *style.Theme) collection.Styles {
	return collection.DefaultStyles(t.On(style.Surface))
})

// fileList is a list of files, filtered by a query, in a panel. Its
// bindings are on the list's own node, which takes the focus, so they work
// only while it has it.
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
		StylesFunc(func() collection.Styles { return fileStyles(lk.theme) }).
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

// Layout implements [bloom.Child]: the list in a panel, its scrollbar on
// the panel's right border.
func (l *fileList) Layout(ctx bloom.Context) bloom.Child {
	sc := l.look.theme.On(style.Surface)
	title := bloom.Text("Files").Style(sc.Heading())
	return bloom.Box(sc.Box(state(l.list.Focused())).Padding(0, 1), bloom.Column(bloom.Fixed(1, title), bloom.Fill(l.list))).
		Edge(bloom.Right, bloom.Stretch, l.list.Scrollbar(ctx))
}
