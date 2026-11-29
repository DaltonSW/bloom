// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// look is what every component is drawn with: the theme, and how keys are
// drawn, which the app changes as it runs. The glyphs keys are written in
// are the program's, from key.SetGlyphs, so every component follows them
// without being told.
type look struct {
	theme *style.Theme
	kbd   int // which of kbdLooks
}

func newLook() *look {
	return &look{theme: theme.New(tint.TintTokyoNight, colorprofile.TrueColor)}
}

// kbdLooks are the ways keys are drawn, which ctrl+l cycles through.
var kbdLooks = []struct {
	name string
	kbd  func(style.Scope, style.State) key.Kbd
}{
	{"chips", key.Chips},
	{"brackets", key.Brackets},
	{"bare", key.Bare},
}

// keys draws keys on sc, in state st, the way chosen.
func (l *look) keys(sc style.Scope, st style.State) key.Kbd { return kbdLooks[l.kbd].kbd(sc, st) }

// state is the style state of a part that has focus when focused is set.
func state(focused bool) style.State {
	if focused {
		return style.Focus
	}
	return style.Idle
}
