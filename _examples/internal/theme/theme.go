// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package theme makes the examples' bloom/style themes from bubbletint
// tints. bubbletint's roles fill a style.Palette by its role tags, with
// nothing imported either way; this is those few lines, once.
package theme

import (
	"image/color"

	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/colorprofile"
	"github.com/lrstanley/bubbletint/roles/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

// New returns the theme of tint t, fitted to profile p.
func New(t *tint.Tint, p colorprofile.Profile) *style.Theme {
	f := roles.Derive(t).Fit(roles.Target{Profile: p})
	pal := style.Palette{Depth: style.DepthOf(p), Dark: f.Palette().Dark()}
	// Scan fails only on role tags it can't read, a mistake in the program
	// that the styles example's scan_test catches.
	if err := f.Scan(&pal); err != nil {
		panic(err)
	}
	return style.New(pal)
}

// Colors returns the text and background colors of th, for
// bloom.WithColors and a view's colors.
func Colors(th *style.Theme) (fg, bg color.Color) {
	g := th.Palette().Background
	return g.Text.Color, g.Fill.Color
}
