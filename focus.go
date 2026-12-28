// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"slices"

	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// Focus is which node has the keyboard focus, by its [ID]. Keep it in the
// model: the layout only says which nodes can be focused, with Focusable, and
// where focus scopes are.
//
//	const (
//		fieldName  bloom.ID = "name"
//		fieldEmail bloom.ID = "email"
//		buttonSave bloom.ID = "save"
//	)
//
//	type model struct {
//		focus bloom.Focus
//	}
//
// [Focus.Push] confines focus to a scope, such as a modal [Layer], until
// [Focus.Pop] puts it back where it was:
//
//	case openConfirmMsg:
//		m.focus.Push(dialogConfirm)
//		m.focus.Set(buttonOK)
//	case closeConfirmMsg:
//		m.focus.Pop()
//	case tea.KeyPressMsg:
//		if msg.String() == "tab" {
//			m.focus.Next(m.ui.Frame())
//		}
//
// Focus is state, read where it's needed rather than reported as it changes:
// a node's style, the keys it takes, and the cursor it shows follow it, as
// the frame is drawn. State that only lasts while the focus stays put, such
// as an open dropdown's list or an edit in progress, keeps a
// [FocusSession], and is gone as soon as the focus moves, whatever moved
// it:
//
//	func (n *nameField) edit() { n.editing = n.focus.Session() }
//	func (n *nameField) Editing() bool {
//		return n.focus.Is(n.id) && n.focus.Holds(n.editing)
//	}
//
// A program that acts as the focus moves, such as to check a field the
// focus left, keeps a session too, and looks at the end of Update, by which
// time a click, a key, and the program itself have each moved the focus,
// and no frame has been drawn since:
//
//	if !m.focus.Holds(m.seen) {
//		if m.seen.ID() == fieldEmail {
//			m.checkEmail()
//		}
//		m.seen = m.focus.Session()
//	}
type Focus struct {
	current ID
	scopes  []FocusScope
	moves   uint64 // how many times current has changed, for FocusSession
	// clicked is set once a click, or its handlers, focused the current
	// node, until a key is pressed or moves the focus, for Visible.
	clicked bool
}

// FocusSession is the focus as [Focus.Session] found it, which
// [Focus.Holds] tells whether it still is. The zero FocusSession never
// holds.
type FocusSession struct {
	id    ID
	moves uint64
	ok    bool
}

// ID returns the ID of the node that was focused when the session began,
// or "" when none was.
func (s FocusSession) ID() ID { return s.id }

// FocusScope is a scope the focus is confined to, as [Focus.Push] adds and
// [Focus.SetScopes] sets.
type FocusScope struct {
	// ID is the ID of the scope.
	ID ID
	// Return is the ID of the node that [Focus.Pop] focuses as it leaves
	// the scope, or "" for none.
	Return ID
}

// Current returns the ID of the focused node, or "" when no node is focused.
func (f *Focus) Current() ID { return f.current }

// Visible reports whether the focus should be drawn, as a browser's
// :focus-visible does: not once a click focused the node, itself or with
// Set, Push or Pop in a handler it ran, until a key is pressed, and
// otherwise so, as after tab moved it there. Focus moved with them anywhere
// else keeps whichever it was, so a dialog a click opened doesn't mark the
// node it focuses, and one a key opened does. It decides
// only how the focus looks: keys reach the focused node either way. A text
// input, which a click focuses to type in, shows its focus whatever this
// says, as it does in a browser.
//
//	look := st.Idle
//	if m.focus.Is(id) && m.focus.Visible() {
//		look = st.Focused
//	}
//
// The root sees the clicks when it has the focus from [WithFocus], and
// [Root.Update], [Root.Key] and [Focus.HandleKey] see the keys.
func (f *Focus) Visible() bool { return !f.clicked }

// sawKey notes a key pressed, which shows the focus again.
func (f *Focus) sawKey() { f.clicked = false }

// Is reports whether the node with ID id is focused.
func (f *Focus) Is(id ID) bool { return !id.IsZero() && f.current == id }

// Set focuses the node with ID id. Setting "" clears the focus. Setting
// the focused node again doesn't move the focus, so sessions still hold.
func (f *Focus) Set(id ID) {
	if id != f.current {
		f.current = id
		f.moves++
	}
}

// Session begins a session of the focus as it is now, which holds until
// the focus moves.
func (f *Focus) Session() FocusSession {
	return FocusSession{id: f.current, moves: f.moves, ok: true}
}

// Holds reports whether the focus hasn't moved since s began: it's on the
// node it was on then, or on none, and hasn't been anywhere else between,
// such as away and back with tab, or into a scope and out with
// [Focus.Push] and [Focus.Pop].
func (f *Focus) Holds(s FocusSession) bool { return s.ok && s.moves == f.moves && s.id == f.current }

// Clear removes the focus, as Set("") does. The scopes pushed stay, so a
// dialog still confines the focus; [Focus.SetScopes] with none removes them.
func (f *Focus) Clear() { f.Set("") }

// Push confines focus to the scope with ID scope, clearing it until a node
// there is focused, and remembers the focus to go back to on [Focus.Pop].
func (f *Focus) Push(scope ID) {
	// Clipping makes append copy, so a copy of the model that still holds
	// the old scopes is not changed by this one.
	f.scopes = append(slices.Clip(f.scopes), FocusScope{ID: scope, Return: f.current})
	f.Clear()
}

// Pop leaves the innermost scope, focusing what was focused when it was
// pushed.
func (f *Focus) Pop() {
	if n := len(f.scopes); n > 0 {
		f.Set(f.scopes[n-1].Return)
		f.scopes = f.scopes[:n-1]
	}
}

// Scope returns the ID of the innermost scope pushed, or "".
func (f *Focus) Scope() ID {
	if n := len(f.scopes); n > 0 {
		return f.scopes[n-1].ID
	}
	return ""
}

// Scopes returns a copy of the scopes pushed, outermost first.
func (f *Focus) Scopes() []FocusScope { return slices.Clone(f.scopes) }

// SetScopes replaces every scope pushed with scopes, outermost first, or
// with none removes them all. It's for going straight to a node that
// [Focus.Push] would take several steps to reach, such as one clicked
// elsewhere in a tree, with [Focus.Pop] then going back out a scope at a
// time, as if each had been pushed:
//
//	var scopes []bloom.FocusScope
//	for dir := file.parent; dir != nil; dir = dir.parent {
//		scopes = append(scopes, bloom.FocusScope{ID: dir.scope, Return: dir.id})
//	}
//	slices.Reverse(scopes)
//	m.focus.SetScopes(scopes...)
//	m.focus.Set(file.id)
//
// Unlike Push and Pop, it doesn't move the focus, so follow it with
// [Focus.Set] when the focused node is outside the new innermost scope.
// To keep the scopes around the ones replaced, such as of a dialog the tree
// is in, pass them too, from [Focus.Scopes].
func (f *Focus) SetScopes(scopes ...FocusScope) { f.scopes = slices.Clone(scopes) }

// Within reports whether the focused node is inside the scope with ID scope
// in frame.
func (f *Focus) Within(frame *Frame, scope ID) bool {
	if f.current.IsZero() {
		return false
	}
	i := frame.index(f.current)
	return i >= 0 && frame.inScope(i, scope)
}

// Next focuses the next node that can be focused, in the order of frame,
// inside the innermost scope pushed, wrapping around. It reports whether
// there was one. A node a [Scroll] moved out of sight can be focused too,
// for the program to scroll to with [Frame.Reveal].
func (f *Focus) Next(frame *Frame) bool { return f.step(frame, 1) }

// Prev focuses the previous node that can be focused, as [Focus.Next] does.
func (f *Focus) Prev(frame *Frame) bool { return f.step(frame, -1) }

func (f *Focus) step(frame *Frame, dir int) bool {
	if frame == nil {
		return false
	}
	var order []ID
	at := -1
	for i := range frame.entries {
		if f.focusable(frame, i) {
			id := frame.entries[i].id
			if f.Is(id) {
				at = len(order)
			}
			order = append(order, id)
		}
	}
	if len(order) == 0 {
		return false
	}
	switch {
	case at >= 0:
		at = (at + dir + len(order)) % len(order)
	case dir > 0:
		at = 0
	default:
		at = len(order) - 1
	}
	f.Set(order[at])
	f.clicked = false
	return true
}

// click focuses the innermost node of chain that can be focused, for
// [WithFocus].
func (f *Focus) click(frame *Frame, chain []int) {
	for _, i := range chain {
		if f.focusable(frame, i) {
			f.Set(frame.entries[i].id)
			f.clicked = true
			return
		}
	}
}

// clicking notes that the handlers of a click are about to run, so focus
// they move is focus a click moved, and returns a func to call after them,
// which undoes that if they left the focus where it was.
func (f *Focus) clicking() (done func()) {
	if f == nil || f.clicked {
		return func() {}
	}
	f.clicked = true
	moves := f.moves
	return func() {
		if f.moves == moves {
			f.clicked = false
		}
	}
}

// focusable reports whether entry i of frame can take focus now: it can be
// focused, has an ID, is on screen or in a scroll that can bring it there,
// and is inside the innermost scope pushed.
func (f *Focus) focusable(frame *Frame, i int) bool {
	e := &frame.entries[i]
	if e.id.IsZero() || !e.focusable || (e.vis.Empty() && !e.scrolled) {
		return false
	}
	scope := f.Scope()
	return scope.IsZero() || frame.inScope(i, scope)
}

// HandleKey handles the keys of [DefaultFocusKeyMap]: tab and shift+tab, which
// move the focus, and enter and space, which run the [on.Press] handlers of
// the focused node in frame. It returns their commands, and reports whether
// it handled k: tab keys are handled even when frame has no focusable
// nodes, and enter and space only when the focused node has a Press handler
// that takes the key, rather than passing it on with [on.Pass], such as a
// button that is disabled leaving enter to the form. Clicks move the focus
// with [WithFocus].
//
// [Root.Update] and [Root.Key] handle these keys too, as the keymap has them,
// after the bindings of the layout, so this is for a program that gives its
// keys to neither: with a focus the Root has, a key given to both would move
// it twice.
func (f *Focus) HandleKey(k tea.KeyPressMsg, frame *Frame) (tea.Cmd, bool) {
	f.sawKey()
	switch km := &defaultFocusKeys; {
	case km.Next.Matches(k):
		f.Next(frame)
		return nil, true
	case km.Prev.Matches(k):
		f.Prev(frame)
		return nil, true
	case km.Press.Matches(k):
		return f.press(frame)
	}
	return nil, false
}

// pressable reports whether the focused node has [on.Press] handlers and can
// take focus now, so a key can press it.
func (f *Focus) pressable(frame *Frame) bool {
	i := frame.index(f.current)
	// It can't take focus now, such as from outside the scope pushed.
	return i >= 0 && has(frame.handlers[i], kindsOf(on.KindPress)) && f.focusable(frame, i)
}

// press runs the [on.Press] handlers of the focused node in frame, as a key
// does, reporting whether one took the key.
func (f *Focus) press(frame *Frame) (tea.Cmd, bool) {
	if !f.pressable(frame) {
		return nil, false
	}
	t := frame.target(frame.index(f.current))
	cmds, took := runTook(nil, t.handlers, kindsOf(on.KindPress), on.Event{W: t.rect.Dx(), H: t.rect.Dy()})
	return tea.Batch(cmds...), took
}
