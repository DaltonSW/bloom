// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package drawfocus reports whether a petal is drawn focused.
package drawfocus

import "bloomfx.dev/bloom"

// Shown reports whether a petal laid out in ctx is drawn focused. The
// focused argument is whether the petal says it's focused, and shared is the
// model's focus, or nil if the petal doesn't use it.
//
// With shared set, the result is focused. With shared nil, the petal keeps
// its own focus, and is drawn focused only while the model's focus reaches
// it too. That is when the nearest node around it that can take the focus
// has it, or when there is no such node (see [bloom.Context.Focus]). A petal
// in a pane therefore looks focused only while the pane is.
func Shown(ctx bloom.Context, focused bool, shared *bloom.Focus) bool {
	if !focused || shared != nil {
		return focused
	}
	in, ok := ctx.Focus()
	return !ok || in
}

// Visible reports whether a control, such as a button, shows that it's
// focused. [Shown] must report true. If the control uses the model's
// focus, a click must not have put the focus there, unless a key was
// pressed since (see [bloom.Focus.Visible]). A browser's :focus-visible
// works the same way.
//
// Use Shown instead for text inputs, whose caret shows where typing goes.
func Visible(ctx bloom.Context, focused bool, shared *bloom.Focus) bool {
	return Shown(ctx, focused, shared) && (shared == nil || shared.Visible())
}
