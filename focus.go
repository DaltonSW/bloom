// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"slices"

	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// Focus records which node has the keyboard focus, by its [ID]. Keep it in
// the model. The layout only says which nodes can be focused, with
// Focusable, and where the focus scopes are.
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
// Focus is state to read where it's needed. It doesn't report changes. As
// each frame is drawn, the focus decides a node's style, the keys the node
// takes, and the cursor it shows.
//
// Some state should last only while the focus stays put, such as an open
// dropdown's list or an edit in progress. Keep a [FocusSession] for it. The
// session ends as soon as the focus moves, whatever moved it:
//
//	func (n *nameField) edit() { n.editing = n.focus.Session() }
//	func (n *nameField) Editing() bool {
//		return n.focus.Is(n.id) && n.focus.Holds(n.editing)
//	}
//
// Keep a session as well in a program that acts when the focus moves, for
// example to check the field the focus left. Compare it at the end of
// Update. By then a click, a key, and the program itself have each had their
// chance to move the focus, and no frame has been drawn since:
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
	// clicked is set when a click, or a handler it ran, focused the current
	// node. It is cleared when a key is pressed or moves the focus. Visible
	// reads it.
	clicked bool
}

// FocusSession is a snapshot of the focus, taken by [Focus.Session].
// [Focus.Holds] reports whether the focus has stayed put since. The zero
// FocusSession never holds.
type FocusSession struct {
	id    ID
	moves uint64
	ok    bool
}

// ID returns the ID of the node that was focused when the session began,
// or "" when none was.
func (s FocusSession) ID() ID { return s.id }

// FocusScope is a scope that confines the focus. [Focus.Push] adds one, and
// [Focus.SetScopes] sets them all.
type FocusScope struct {
	// ID is the ID of the scope.
	ID ID
	// Return is the ID of the node that [Focus.Pop] focuses when it leaves
	// the scope, or "" for none.
	Return ID
}

// Current returns the ID of the focused node, or "" when no node is focused.
func (f *Focus) Current() ID { return f.current }

// Visible reports whether to draw the focused node as focused, like a
// browser's :focus-visible. It is false after a click focuses a node,
// until a key is pressed. Otherwise it is true, for example after tab
// moved the focus.
//
// A click counts whether it focused the node itself, or ran a handler that
// moved the focus with Set, Push or Pop. Moving the focus with those
// methods anywhere else leaves Visible as it was. A dialog opened by a
// click therefore doesn't mark the node it focuses, and a dialog opened by
// a key does.
//
// Visible decides only how the focus looks. Keys reach the focused node
// either way. A text input, which people click to type in, shows its focus
// whatever Visible says, as it does in a browser.
//
//	look := st.Idle
//	if m.focus.Is(id) && m.focus.Visible() {
//		look = st.Focused
//	}
//
// The root sees clicks when it was given the focus with [WithFocus]. Keys
// are seen by [Root.Update], [Root.Key] and [Focus.HandleKey].
func (f *Focus) Visible() bool { return !f.clicked }

// sawKey notes that a key was pressed, which makes the focus visible again.
func (f *Focus) sawKey() { f.clicked = false }

// Is reports whether the node with ID id is focused.
func (f *Focus) Is(id ID) bool { return !id.IsZero() && f.current == id }

// Set focuses the node with ID id. Setting "" clears the focus. Setting
// the node that is already focused doesn't move the focus, so sessions
// still hold.
func (f *Focus) Set(id ID) {
	if id != f.current {
		f.current = id
		f.moves++
	}
}

// Session returns a session of the current focus. It holds until the
// focus moves.
func (f *Focus) Session() FocusSession {
	return FocusSession{id: f.current, moves: f.moves, ok: true}
}

// Holds reports whether the focus hasn't moved since s began. The focus
// must be on the same node as then, or still on none, and must not have
// been anywhere else in between. Moving away and back with tab ends the
// session, and so does entering and leaving a scope with [Focus.Push]
// and [Focus.Pop].
func (f *Focus) Holds(s FocusSession) bool { return s.ok && s.moves == f.moves && s.id == f.current }

// Clear removes the focus, as Set("") does. The scopes pushed stay, so a
// dialog still confines the focus. To remove the scopes, call
// [Focus.SetScopes] with no arguments.
func (f *Focus) Clear() { f.Set("") }

// Push confines the focus to the scope with ID scope. It clears the focus
// until a node in the scope is focused, and remembers the old focus for
// [Focus.Pop] to go back to.
func (f *Focus) Push(scope ID) {
	// Clipping makes append copy the scopes, so a copy of the model that
	// still holds the old slice is not changed.
	f.scopes = append(slices.Clip(f.scopes), FocusScope{ID: scope, Return: f.current})
	f.Clear()
}

// Pop leaves the innermost scope and focuses the node that was focused when
// the scope was pushed.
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

// SetScopes replaces every scope pushed with scopes, outermost first. With
// no arguments it removes them all.
//
// Use it to go straight to a node that would take several calls to
// [Focus.Push] to reach, such as a file clicked in another part of a
// tree. [Focus.Pop] then goes back out a scope at a time, as if each had
// been pushed:
//
//	var scopes []bloom.FocusScope
//	for dir := file.parent; dir != nil; dir = dir.parent {
//		scopes = append(scopes, bloom.FocusScope{ID: dir.scope, Return: dir.id})
//	}
//	slices.Reverse(scopes)
//	m.focus.SetScopes(scopes...)
//	m.focus.Set(file.id)
//
// Unlike Push and Pop, SetScopes doesn't move the focus. Follow it with
// [Focus.Set] when the focused node is outside the new innermost scope. To
// keep outer scopes, such as that of a dialog the tree is in, read them with
// [Focus.Scopes] and pass them too.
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

// Next focuses the next focusable node inside the innermost scope pushed, in
// the order of frame, wrapping around at the end. It reports whether there
// was one. It can focus a node that a [Scroll] moved out of sight. The
// program can then scroll to the node with [Frame.Reveal].
func (f *Focus) Next(frame *Frame) bool { return f.step(frame, 1) }

// Prev focuses the previous focusable node, by the same rules
// as [Focus.Next].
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

// click focuses the innermost node of chain that can be focused. The root
// calls it for a click when it was given [WithFocus].
func (f *Focus) click(frame *Frame, chain []int) {
	for _, i := range chain {
		if f.focusable(frame, i) {
			f.Set(frame.entries[i].id)
			f.clicked = true
			return
		}
	}
}

// clicking notes that the handlers of a click are about to run, so that a
// focus they move counts as moved by the click. It returns a func to call
// after them, which undoes the note if they left the focus where it was.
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

// focusable reports whether entry i of frame can take focus now. The entry
// must be marked focusable, have an ID, be inside the innermost scope
// pushed, and be on screen or in a scroll that can bring it there.
func (f *Focus) focusable(frame *Frame, i int) bool {
	e := &frame.entries[i]
	if e.id.IsZero() || !e.focusable || (e.vis.Empty() && !e.scrolled) {
		return false
	}
	scope := f.Scope()
	return scope.IsZero() || frame.inScope(i, scope)
}

// HandleKey handles the keys of [DefaultFocusKeyMap]. Tab and shift+tab move
// the focus. Enter and space run the [on.Press] handlers of the focused node
// in frame. It returns the handlers' commands, and reports whether it
// handled k.
//
// Tab keys are handled even when frame has no focusable nodes. Enter and
// space are handled only when the focused node has a Press handler that
// takes the key. A handler can pass the key on with [on.Pass], for example
// when a disabled button leaves enter to the form. To move the focus with
// clicks, use [WithFocus].
//
// Use HandleKey only in a program that gives its keys to neither
// [Root.Update] nor [Root.Key]. Those handle the focus keys too, as the
// keymap has them, after the bindings of the layout. If the Root has the
// focus, giving a key to both would move the focus twice.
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

// pressable reports whether a key can press the focused node: it has
// [on.Press] handlers and can take focus now.
func (f *Focus) pressable(frame *Frame) bool {
	i := frame.index(f.current)
	// The focused node may no longer be able to take focus, for example when
	// it is outside the innermost scope.
	return i >= 0 && has(frame.handlers[i], kindsOf(on.KindPress)) && f.focusable(frame, i)
}

// press runs the [on.Press] handlers of the focused node in frame, for a key
// press, and reports whether one took the key.
func (f *Focus) press(frame *Frame) (tea.Cmd, bool) {
	if !f.pressable(frame) {
		return nil, false
	}
	t := frame.target(frame.index(f.current))
	cmds, took := runTook(nil, t.handlers, kindsOf(on.KindPress), on.Event{W: t.rect.Dx(), H: t.rect.Dy()})
	return tea.Batch(cmds...), took
}
