// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package drawfocus says whether a petal is drawn focused.
package drawfocus

import "bloomfx.dev/bloom"

// Shown reports whether a petal that says it's focused, laid out in ctx, is
// drawn focused. One that takes the model's focus, shared, is as it says. One
// that keeps its own is focused only while the model's focus reaches it too:
// while the nearest node around it that can take the focus has it, if there's
// one (see [bloom.Context.Focus]), so a petal in a pane looks focused only
// while the pane is.
func Shown(ctx bloom.Context, focused bool, shared *bloom.Focus) bool {
	if !focused || shared != nil {
		return focused
	}
	in, ok := ctx.Focus()
	return !ok || in
}

// Visible reports whether a control, such as a button, shows that it's
// focused: as [Shown] says, and with the model's focus, as a browser's
// :focus-visible does, not once a click put it there, until a key is
// pressed (see [bloom.Focus.Visible]). Text, whose caret shows where typing
// goes, shows its focus as Shown says.
func Visible(ctx bloom.Context, focused bool, shared *bloom.Focus) bool {
	return Shown(ctx, focused, shared) && (shared == nil || shared.Visible())
}
