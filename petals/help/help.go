// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/feedback"
)

// Hint is a binding as help shows it. The Annotate of [Bar] and of
// [Overlay] fills in what the bindings don't say themselves: whether it can
// run, how much it matters, and whether the bar shows it.
type Hint struct {
	bloom.KeyBinding

	// Scope is the ID of the node the binding is on.
	Scope bloom.ID
	// Status is whether its action can run, marked as the
	// [bloomfx.dev/petals/feedback] petal marks it, with Why, the app's own
	// reason, in its tooltip. A binding that doesn't work now (see
	// [bloom.KeyBinding.Active]) is [feedback.Unavailable].
	Status feedback.Status
	Why    string
	// Members are the hints a hint of a [key.Binding.Group] joins, in the
	// order keys reach them, each of whose keys a click runs. It's nil for
	// a hint of no group.
	Members []Hint
}

// hintOf returns b, on the node with ID scope, as a hint, annotated by fn,
// if it isn't nil.
func hintOf(b bloom.KeyBinding, scope bloom.ID, fn func(*Hint)) Hint {
	h := Hint{KeyBinding: b, Scope: scope}
	if !b.Active {
		h.Status = feedback.Unavailable
	}
	if fn != nil {
		fn(&h)
	}
	return h
}

// shown reports whether help lists b: it isn't hidden, and no binding
// before it takes every one of its keys.
func shown(b bloom.KeyBinding) bool { return !b.Hidden && !b.Shadowed }

// scopeName returns the default name of s: its first binding's ID up to its
// first dot, such as "Files" for "files.up", or else its own ID.
func scopeName(s bloom.KeyScope) string {
	name := string(s.ID)
	if len(s.Bindings) > 0 {
		name, _, _ = strings.Cut(s.Bindings[0].ID, ".")
	}
	r, n := utf8.DecodeRuneInString(name)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + name[n:]
}
