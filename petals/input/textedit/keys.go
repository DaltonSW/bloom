// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package textedit

import (
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// KeyMap is the keys a [Model] handles. Disable a binding, or leave it
// empty, to turn that key off. Up, Down, PageUp, PageDown, SelectUp,
// SelectDown and Newline only work on multiline models.
type KeyMap struct {
	Left, Right, WordLeft, WordRight     key.Binding
	LineStart, LineEnd, DocStart, DocEnd key.Binding
	Up, Down, PageUp, PageDown           key.Binding

	// The Select keys move the caret as the keys above do, selecting as
	// they go.
	SelectLeft, SelectRight, SelectWordLeft, SelectWordRight key.Binding
	SelectLineStart, SelectLineEnd, SelectUp, SelectDown     key.Binding
	SelectAll                                                key.Binding

	Backspace, Delete, DeleteWordBack, DeleteWordForward key.Binding
	// DeleteToLineStart and DeleteToLineEnd delete from the caret to the
	// start or end of its line.
	DeleteToLineStart, DeleteToLineEnd key.Binding
	Newline                            key.Binding

	// Undo and Redo go back and forward an edit, and only take their keys
	// while there is one. Cut takes the selection out, onto the clipboard
	// (see [Model.OnCut]), and only takes its keys while something is
	// selected. Copying is bloom's, which copies the selection wherever it
	// is.
	Undo, Redo, Cut key.Binding
	// Paste asks for the clipboard, and inserts it once it arrives; see
	// [Model.OnPaste]. Text pasted by the terminal is inserted whatever the
	// keys.
	Paste key.Binding
}

// DefaultKeyMap returns the keys most terminal programs share: the arrows,
// readline's ctrl and alt keys, shift to select, and ctrl+z to undo. Help
// lists the editing keys a reminder is worth, such as undo and ctrl+w,
// leaving them out of short help, as [key.Binding.Secondary] ones.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Left:      key.New("textedit.left", "left", "left", "ctrl+b").WithHidden(),
		Right:     key.New("textedit.right", "right", "right", "ctrl+f").WithHidden(),
		WordLeft:  key.New("textedit.word-left", "word left", "alt+left", "ctrl+left", "alt+b").WithHidden(),
		WordRight: key.New("textedit.word-right", "word right", "alt+right", "ctrl+right", "alt+f").WithHidden(),
		LineStart: key.New("textedit.line-start", "line start", "home", "ctrl+a").WithHidden(),
		LineEnd:   key.New("textedit.line-end", "line end", "end", "ctrl+e").WithHidden(),
		DocStart:  key.New("textedit.doc-start", "start", "ctrl+home").WithHidden(),
		DocEnd:    key.New("textedit.doc-end", "end", "ctrl+end").WithHidden(),
		Up:        key.New("textedit.up", "up", "up").WithHidden(),
		Down:      key.New("textedit.down", "down", "down").WithHidden(),
		PageUp:    key.New("textedit.page-up", "page up", "pgup").WithHidden(),
		PageDown:  key.New("textedit.page-down", "page down", "pgdown").WithHidden(),

		SelectLeft:      key.New("textedit.select-left", "select left", "shift+left").WithHidden(),
		SelectRight:     key.New("textedit.select-right", "select right", "shift+right").WithHidden(),
		SelectWordLeft:  key.New("textedit.select-word-left", "select word left", "ctrl+shift+left", "alt+shift+left").WithHidden(),
		SelectWordRight: key.New("textedit.select-word-right", "select word right", "ctrl+shift+right", "alt+shift+right").WithHidden(),
		SelectLineStart: key.New("textedit.select-line-start", "select to line start", "shift+home").WithHidden(),
		SelectLineEnd:   key.New("textedit.select-line-end", "select to line end", "shift+end").WithHidden(),
		SelectUp:        key.New("textedit.select-up", "select up", "shift+up").WithHidden(),
		SelectDown:      key.New("textedit.select-down", "select down", "shift+down").WithHidden(),
		SelectAll:       key.New("textedit.select-all", "select all", "alt+a").WithSecondary(),

		Backspace:         key.New("textedit.backspace", "delete back", "backspace", "ctrl+h", "shift+backspace").WithHidden(),
		Delete:            key.New("textedit.delete", "delete", "delete", "ctrl+d").WithHidden(),
		DeleteWordBack:    key.New("textedit.delete-word-back", "delete word back", "ctrl+w", "alt+backspace", "ctrl+backspace").WithSecondary(),
		DeleteWordForward: key.New("textedit.delete-word-forward", "delete word", "alt+delete", "alt+d", "ctrl+delete").WithHidden(),
		DeleteToLineStart: key.New("textedit.delete-to-line-start", "delete to line start", "ctrl+u").WithSecondary(),
		DeleteToLineEnd:   key.New("textedit.delete-to-line-end", "delete to line end", "ctrl+k").WithHidden(),
		Newline:           key.New("textedit.newline", "new line", "enter", "shift+enter").WithHidden(),

		Undo:  key.New("textedit.undo", "undo", "ctrl+z").WithSecondary(),
		Redo:  key.New("textedit.redo", "redo", "ctrl+y", "ctrl+shift+z").WithSecondary(),
		Cut:   key.New("textedit.cut", "cut", "ctrl+x").WithSecondary(),
		Paste: key.New("textedit.paste", "paste", "ctrl+v").WithSecondary(),
	}
}

// Registered, so a [key.Map] knows the model's IDs.
var _ = key.Register(DefaultKeyMap())

// motionKey is a binding that moves the caret.
type motionKey struct {
	b      *key.Binding
	motion Motion
	extend bool
}

// motions are the bindings that move the caret, those that move between
// lines only for a multiline model.
func (m *Model) motions() []motionKey {
	k := &m.keys
	out := []motionKey{
		{&k.Left, Left, false},
		{&k.Right, Right, false},
		{&k.WordLeft, WordLeft, false},
		{&k.WordRight, WordRight, false},
		{&k.LineStart, LineStart, false},
		{&k.LineEnd, LineEnd, false},
		{&k.DocStart, DocStart, false},
		{&k.DocEnd, DocEnd, false},
		{&k.SelectLeft, Left, true},
		{&k.SelectRight, Right, true},
		{&k.SelectWordLeft, WordLeft, true},
		{&k.SelectWordRight, WordRight, true},
		{&k.SelectLineStart, LineStart, true},
		{&k.SelectLineEnd, LineEnd, true},
	}
	if m.multiline {
		out = append(out,
			motionKey{&k.Up, Up, false},
			motionKey{&k.Down, Down, false},
			motionKey{&k.PageUp, PageUp, false},
			motionKey{&k.PageDown, PageDown, false},
			motionKey{&k.SelectUp, Up, true},
			motionKey{&k.SelectDown, Down, true},
		)
	}
	return out
}

// Handlers returns the model's bindings, for the node of the petal it
// edits, with typing last, which takes whatever text no binding before it
// did. The petal puts [key.Captures] with [key.CaptureText] on its node, so
// a letter is typed rather than reaching a binding around it.
//
// after runs once a binding or typing has done something, given whether it
// changed the text, such as for the petal to keep its caret in sight and
// tell its owner of the change; its command is returned with the key's.
// It may be nil.
func (m *Model) Handlers(after func(changed bool) tea.Cmd) []key.Handler {
	k := &m.keys
	done := func(before uint64, cmd tea.Cmd) tea.Cmd {
		if after == nil {
			return cmd
		}
		return tea.Batch(cmd, after(m.version != before))
	}
	do := func(b key.Binding, fn func()) key.Handler {
		return key.Do(b, func() tea.Cmd {
			before := m.version
			fn()
			return done(before, nil)
		})
	}
	hs := make([]key.Handler, 0, 32)
	for _, mv := range m.motions() {
		hs = append(hs, do(*mv.b, func() { m.Move(mv.motion, mv.extend) }))
	}
	hs = append(hs,
		do(k.SelectAll, m.SelectAll),
		do(k.Backspace, func() { m.DeleteMotion(Left) }),
		do(k.Delete, func() { m.DeleteMotion(Right) }),
		do(k.DeleteWordBack, func() { m.DeleteMotion(WordLeft) }),
		do(k.DeleteWordForward, func() { m.DeleteMotion(WordRight) }),
		do(k.DeleteToLineStart, func() { m.deleteTo(Pos{Line: m.sel.Head.Line}) }),
		do(k.DeleteToLineEnd, func() { m.deleteTo(Pos{Line: m.sel.Head.Line, Col: len(m.Line(m.sel.Head.Line))}) }),
		do(k.Undo, func() { m.Undo() }).When(m.CanUndo),
		do(k.Redo, func() { m.Redo() }).When(m.CanRedo),
		key.Do(k.Cut, func() tea.Cmd {
			before := m.version
			return done(before, m.Cut())
		}).When(func() bool { return !m.sel.Empty() && m.onCut != nil }),
		key.Do(k.Paste, func() tea.Cmd {
			m.pasting = true
			return m.onPaste()
		}).When(func() bool { return m.onPaste != nil }),
	)
	if m.multiline {
		hs = append(hs, do(k.Newline, func() { m.Insert("\n") }))
	}
	return append(hs, key.Func(func(msg tea.KeyPressMsg) (tea.Cmd, bool) {
		if !key.IsText(msg) {
			return nil, false
		}
		before := m.version
		m.Insert(msg.Text)
		return done(before, nil), true
	}))
}

// Update handles pasted text, and the clipboard's text the paste key asked
// for. It reports whether it used msg; [Model.Version] tells whether it
// changed the text. Pass it every message: it leaves key presses, which
// reach the [Model.Handlers] on the petal's node, or [Model.HandleKey].
func (m *Model) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		// It may be the answer to the paste key, as [Model.OnPaste] allows.
		m.pasting = false
		m.Insert(msg.Content)
		return nil, true
	case tea.ClipboardMsg:
		if !m.pasting {
			return nil, false
		}
		m.pasting = false
		m.Insert(msg.Content)
		return nil, true
	}
	return nil, false
}

// HandleKey handles the keys of the [KeyMap] and typing, as [key.Run] does,
// for a program that routes keys itself.
func (m *Model) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	return key.Run(k, m.Handlers(nil)...)
}
