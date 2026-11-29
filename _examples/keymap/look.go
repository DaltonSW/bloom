// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/colorprofile"
	"github.com/lrstanley/bubbletint/roles/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

// look is what every component is drawn with: the theme, and the glyphs
// keys are written in, which the app changes as it runs.
type look struct {
	theme  *style.Theme
	glyphs key.Glyphs
}

func newLook() *look {
	// The tint's roles fill the theme's palette by its role tags. Scan fails
	// only on tags it can't read, a mistake in the program.
	f := roles.Derive(tint.TintTokyoNight).Fit(roles.Target{Profile: colorprofile.TrueColor})
	p := style.Palette{Depth: style.DepthOf(colorprofile.TrueColor), Dark: f.Palette().Dark()}
	if err := f.Scan(&p); err != nil {
		panic(err)
	}
	return &look{theme: style.New(p)}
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
