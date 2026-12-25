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

// Hint is a binding as help shows it. An Annotate function (see
// [Bar.Annotate]) fills in what the bindings don't say themselves: whether
// it can run, how much it matters, and whether it's listed.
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

// HintOf returns b, a binding on the node with ID scope, as a hint, and
// reports whether to list it: not if it's [key.Binding.Hidden], or if
// bindings before it take all its keys. If annotate isn't nil, it fills in
// the hint (see [Bar.Annotate]), and can hide it.
//
// It's for listing bindings another way than this package does, such as in
// a menu, by the same rule.
func HintOf(b bloom.KeyBinding, scope bloom.ID, annotate func(*Hint)) (Hint, bool) {
	if b.Hidden || b.Shadowed {
		return Hint{}, false
	}
	h := Hint{KeyBinding: b, Scope: scope}
	if !b.Active {
		h.Status = feedback.Unavailable
	}
	if annotate != nil {
		annotate(&h)
	}
	return h, !h.Hidden
}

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
