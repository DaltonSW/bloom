// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"reflect"
	"strconv"

	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// Handler is what a bloom node does with keys, made by [Do], [Show], [Func],
// [Swallow] or [Captures], and given to the node with its Keys method. A node's
// handlers take a key in the order they were given.
type Handler struct {
	kind    handlerKind
	b       Binding
	run     func() tea.Cmd
	fn      func(tea.KeyPressMsg) (tea.Cmd, bool)
	when    func() bool
	capture Capture
	swallow bool
}

type handlerKind uint8

const (
	kindDo handlerKind = iota + 1
	kindShow
	kindFunc
	kindCapture
)

// Do runs fn when b is pressed. fn can return [on.Pass] to leave the key to
// the nodes around it, as though b weren't bound here, such as for a "down"
// already at the last row of a list inside a form that scrolls.
func Do(b Binding, fn func() tea.Cmd) Handler {
	return Handler{kind: kindDo, b: b, run: fn}
}

// Show lists b with the node's bindings, for help, which-key and the
// palette, without taking its keys, for a node whose Update matches b
// itself. A key that presses it goes on to the nodes around it, and then
// back to the program.
func Show(b Binding) Handler { return Handler{kind: kindShow, b: b} }

// Func gives the node every key press that reaches it, in its turn among
// the node's handlers, such as for a text input to type with. fn reports
// whether it used the key; one it didn't goes on to the nodes around it,
// and the command fn returned with it still runs, as a component's Update
// returns one, such as for its cursor to blink, whether it used the key or
// not. A widget's Update can often be given as it is:
//
//	key.Func(func(msg tea.KeyPressMsg) (tea.Cmd, bool) { return in.Update(msg, frame) })
func Func(fn func(tea.KeyPressMsg) (tea.Cmd, bool)) Handler {
	return Handler{kind: kindFunc, fn: fn}
}

// Swallow takes every key that reaches it, in its turn among the node's
// handlers, so none goes on to the handlers after it or the nodes around
// it, such as for a search field that keeps the app's keys from running
// while it's typed in:
//
//	search.Keys(
//		key.Captures(key.CaptureAll),
//		key.Do(cancel, stopSearch),
//		key.Swallow(), // every other key stops here
//	)
//
// Unlike a [Func] that uses every key, which help can't see into, it says
// so: bloom's Root.Bindings lists the bindings it keeps keys from as
// shadowed, so help doesn't offer them. A [Binding.Priority] binding takes
// its keys before it, unless the node captures every key
// ([CaptureAll]).
func Swallow() Handler {
	return Handler{kind: kindFunc, fn: func(tea.KeyPressMsg) (tea.Cmd, bool) { return nil, true }, swallow: true}
}

// Capture is how far ahead of the nodes around it a node takes keys, while
// it's on the path keys take: while it or a node inside it has focus, or,
// for a node that can't take focus, wherever the focus is (see bloom's
// Root.Key).
type Capture uint8

const (
	// CaptureNone takes keys in turn: the focused node first, then the
	// nodes it is inside, after the bindings with [Binding.Priority].
	CaptureNone Capture = iota
	// CaptureText takes text first, such as letters and space, even before
	// bindings with [Binding.Priority] that are on text; chords such as
	// ctrl+s still go to those first. It is for text inputs, so typing "q"
	// doesn't quit.
	CaptureText
	// CaptureAll takes every key first, esc and priority bindings too, such
	// as an open dropdown's list or completions. A key the node doesn't use
	// still goes on, in turn.
	CaptureAll
)

var captureNames = [...]string{"none", "text", "all"}

// String returns the capture's name, such as "text".
func (c Capture) String() string {
	if int(c) < len(captureNames) {
		return captureNames[c]
	}
	return "capture(" + strconv.Itoa(int(c)) + ")"
}

// Captures makes the node capture keys as c says. Of the nodes on the path
// keys take, the first that captures decides.
func Captures(c Capture) Handler { return Handler{kind: kindCapture, capture: c} }

// When makes h work only while fn reports true, such as "delete" only with
// a row selected. Help lists what works now, so a binding whose fn is false
// is listed as inactive. fn is called as keys come and as bindings are
// listed, so it should be quick.
func (h Handler) When(fn func() bool) Handler {
	h.when = fn
	return h
}

// Binding returns the binding of a handler made by [Do] or [Show], and
// whether it has one.
func (h Handler) Binding() (Binding, bool) {
	return h.b, h.kind == kindDo || h.kind == kindShow
}

// Shows reports whether h only lists its binding, as made by [Show].
func (h Handler) Shows() bool { return h.kind == kindShow }

// Active reports whether h works now: it has no [Handler.When], or its
// function reports true.
func (h Handler) Active() bool { return h.when == nil || h.when() }

// Capture returns how a handler made by [Captures] captures keys, or
// [CaptureNone].
func (h Handler) Capture() Capture { return h.capture }

// Run runs a handler made by [Do], returning its command, and whether it
// used the key: false when it returned [on.Pass], and for every other kind
// of handler. bloom calls it; it is exported for routing keys some other
// way, and for tests.
func (h Handler) Run() (tea.Cmd, bool) {
	if h.kind != kindDo || h.run == nil {
		return nil, false
	}
	cmd := h.run()
	if passes(cmd) {
		return nil, false
	}
	return cmd, true
}

// Handle gives msg to a handler made by [Func], returning its command and
// whether it used msg. For any other kind of handler it does nothing.
func (h Handler) Handle(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if h.kind != kindFunc || h.fn == nil {
		return nil, false
	}
	return h.fn(msg)
}

// IsFunc reports whether h was made by [Func], or by [Swallow], which is
// one.
func (h Handler) IsFunc() bool { return h.kind == kindFunc }

// Swallows reports whether h was made by [Swallow].
func (h Handler) Swallows() bool { return h.swallow }

// pass is where the code of [on.Pass] is.
var pass = reflect.ValueOf(on.Pass).Pointer()

// passes reports whether cmd is [on.Pass].
func passes(cmd tea.Cmd) bool { return cmd != nil && reflect.ValueOf(cmd).Pointer() == pass }
