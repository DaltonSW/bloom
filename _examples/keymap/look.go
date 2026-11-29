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

// look is what every component is drawn with: the theme, and the glyphs
// keys are written in, which the app changes as it runs.
type look struct {
	theme  *style.Theme
	glyphs key.Glyphs
}

func newLook() *look {
	return &look{theme: theme.New(tint.TintTokyoNight, colorprofile.TrueColor)}
}

// glyph writes the key or sequence k in the glyphs chosen.
func (l *look) glyph(k string) string { return l.glyphs.Format(k) }

// state is the style state of a part that has focus when focused is set.
func state(focused bool) style.State {
	if focused {
		return style.Focus
	}
	return style.Idle
}
