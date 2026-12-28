// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// inputKeys are the note's bindings, apart from the text typed into it. They
// are on the note's node, and work only while it is being typed in.
type inputKeys struct {
	Left, Right, Home, End                         key.Binding
	SelectLeft, SelectRight, SelectHome, SelectEnd key.Binding
	Delete, SelectAll, Done                        key.Binding
}

func defaultInputKeys() inputKeys {
	return inputKeys{
		Left:        key.New("note.left", "left", "left").WithSecondary(),
		Right:       key.New("note.right", "right", "right").WithSecondary(),
		Home:        key.New("note.home", "start", "home").WithSecondary(),
		End:         key.New("note.end", "end", "end").WithSecondary(),
		SelectLeft:  key.New("note.select-left", "select left", "shift+left").WithSecondary(),
		SelectRight: key.New("note.select-right", "select right", "shift+right").WithSecondary(),
		SelectHome:  key.New("note.select-home", "select to start", "shift+home").WithSecondary(),
		SelectEnd:   key.New("note.select-end", "select to end", "shift+end").WithSecondary(),
		Delete:      key.New("note.delete", "delete", "backspace").WithSecondary(),
		SelectAll:   key.New("note.select-all", "select all", "ctrl+a").WithSecondary(),
		Done:        key.New("note.done", "stop typing", "esc"),
	}
}

var _ = key.Register(defaultInputKeys())

// noteEditedMsg is sent when the note's text or its selection changes.
type noteEditedMsg struct{}

// noteDoneMsg is sent when typing in the note stops, which esc does.
type noteDoneMsg struct{}

// input is a one-line field of ASCII text, one byte to a cell. It implements
// bloom.Editable, so it keeps its own selection. The Head of that selection
// is the caret. The arrows move the caret, shift with the arrows extends the
// selection, and the mouse sets it through Select. Typing replaces what is
// selected.
//
// The input is placed in the layout by pointer, so that Select changes the
// model's copy. While it is being typed in, its node captures text, so that
// "q" types a letter instead of quitting.
type input struct {
	st     styles
	keys   inputKeys
	id     bloom.ID
	typing bool
	text   string
	sel    bloom.Range
}

func (f *input) View() string {
	if !f.typing {
		return f.st.value.Render(f.text)
	}
	s, at := f.text+" ", f.sel.Head.Col
	return f.st.value.Render(s[:at]) + f.st.caret.Render(s[at:at+1]) + f.st.value.Render(s[at+1:])
}

func (f *input) col(p bloom.Pos) int {
	if p.Line > 0 {
		return len(f.text)
	}
	return min(max(p.Col, 0), len(f.text))
}

// PosAt implements bloom.TextMap.
func (f *input) PosAt(cell image.Point, _ bloom.Size) bloom.Pos {
	return bloom.Pos{Col: f.col(bloom.Pos{Col: cell.X})}
}

// Cells implements bloom.TextMap.
func (f *input) Cells(from, to bloom.Pos, _ bloom.Size, cells func(y, x0, x1 int)) {
	cells(0, f.col(from), f.col(to))
}

// Text implements bloom.TextMap.
func (f *input) Text(from, to bloom.Pos) string { return f.text[f.col(from):f.col(to)] }

// Selection implements bloom.Editable.
func (f *input) Selection() bloom.Range { return f.sel }

// Select implements bloom.Editable.
func (f *input) Select(r bloom.Range) {
	f.sel = bloom.Range{Anchor: bloom.Pos{Col: f.col(r.Anchor)}, Head: bloom.Pos{Col: f.col(r.Head)}}
}

// edited tells the app that the field changed.
func edited() tea.Msg { return noteEditedMsg{} }

// move moves the caret to col, extending the selection when extend is set.
func (f *input) move(col int, extend bool) tea.Cmd {
	f.sel.Head = bloom.Pos{Col: min(max(col, 0), len(f.text))}
	if !extend {
		f.sel.Anchor = f.sel.Head
	}
	return edited
}

// step moves the caret one character left or right. If there is a selection,
// it moves the caret to the selection's edge on that side instead.
func (f *input) step(left bool) tea.Cmd {
	from, to, head := f.sel.From().Col, f.sel.To().Col, f.sel.Head.Col
	switch {
	case from != to && left:
		return f.move(from, false)
	case from != to:
		return f.move(to, false)
	case left:
		return f.move(head-1, false)
	}
	return f.move(head+1, false)
}

// typeKey handles a key that types text, by replacing the selection with it.
// It leaves every other key to the field's bindings and to the nodes around
// it.
func (f *input) typeKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.IsText(msg) {
		return nil, false
	}
	f.replace(f.sel.From().Col, f.sel.To().Col, msg.Text)
	return edited, true
}

// handlers returns the field's key handlers, which work only while it is
// being typed in.
func (f *input) handlers() []key.Handler {
	km := f.keys
	head := func() int { return f.sel.Head.Col }
	hs := []key.Handler{
		key.Captures(key.CaptureText),
		key.Func(f.typeKey),
		key.Do(km.Left, func() tea.Cmd { return f.step(true) }),
		key.Do(km.Right, func() tea.Cmd { return f.step(false) }),
		key.Do(km.Home, func() tea.Cmd { return f.move(0, false) }),
		key.Do(km.End, func() tea.Cmd { return f.move(len(f.text), false) }),
		key.Do(km.SelectLeft, func() tea.Cmd { return f.move(head()-1, true) }),
		key.Do(km.SelectRight, func() tea.Cmd { return f.move(head()+1, true) }),
		key.Do(km.SelectHome, func() tea.Cmd { return f.move(0, true) }),
		key.Do(km.SelectEnd, func() tea.Cmd { return f.move(len(f.text), true) }),
		key.Do(km.Delete, func() tea.Cmd {
			from, to := f.sel.From().Col, f.sel.To().Col
			if from == to && from > 0 {
				from--
			}
			f.replace(from, to, "")
			return edited
		}),
		// A selection that the field makes itself becomes the program's
		// selection at once.
		key.Do(km.SelectAll, func() tea.Cmd {
			f.sel = bloom.Range{Head: bloom.Pos{Col: len(f.text)}}
			return edited
		}),
		key.Do(km.Done, func() tea.Cmd {
			f.typing = false
			return func() tea.Msg { return noteDoneMsg{} }
		}),
	}
	typing := func() bool { return f.typing }
	for i := range hs {
		hs[i] = hs[i].When(typing)
	}
	return hs
}

// Layout implements [bloom.Child]. The field draws its own cells, so it is
// placed with bloom.View. Its key handlers are on its node, and a click on it
// starts typing.
func (f *input) Layout(bloom.Context) bloom.Child {
	return bloom.Row(bloom.Fill(bloom.View(f)).ID(f.id).Keys(f.handlers()...).
		On(on.Click(func() tea.Cmd { f.typing = true; return nil })))
}

// replace replaces text[from:to] with s, and leaves the caret after s.
func (f *input) replace(from, to int, s string) {
	f.text = f.text[:from] + s + f.text[to:]
	f.sel = bloom.Range{Anchor: bloom.Pos{Col: from + len(s)}, Head: bloom.Pos{Col: from + len(s)}}
}
