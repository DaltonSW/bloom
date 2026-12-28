// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"
	"testing"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/lrstanley/bubbletint/roles/v2"
)

// sameColor reports whether a and b draw the same: either both are the
// terminal's default, or both are the same color. Lip Gloss returns
// [lipgloss.NoColor] for a color that a style doesn't set.
func sameColor(a, b color.Color) bool {
	if _, ok := a.(lipgloss.NoColor); ok {
		a = nil
	}
	if _, ok := b.(lipgloss.NoColor); ok {
		b = nil
	}
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

// TestScanPalette checks that the role tags of bloom/style's palette and of
// bubbletint stay in step. It fills the palette from bubbletint's roles by
// those tags, at every depth, painted and unpainted, and compares the result
// with what the roles package draws.
func TestScanPalette(t *testing.T) {
	t.Parallel()
	for _, pal := range palettes[1:] {
		for _, prof := range profiles {
			for _, unpainted := range []bool{false, true} {
				name := pal.name + "/" + prof.String()
				if unpainted {
					name += "/unpainted"
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					f := roles.Derive(pal.tint).Fit(roles.Target{Profile: prof, Unpainted: unpainted})
					p := style.Palette{Depth: style.DepthOf(prof), Dark: f.Palette().Dark()}
					if err := f.Scan(&p); err != nil {
						t.Fatal(err)
					}

					checkFg := func(what string, got style.Swatch, want lipgloss.Style) {
						t.Helper()
						if !sameColor(got.Color, want.GetForeground()) {
							t.Errorf("%s: color %v, want %v", what, got.Color, want.GetForeground())
						}
					}
					checkBg := func(what string, got style.Swatch, want lipgloss.Style) {
						t.Helper()
						if !sameColor(got.Color, want.GetBackground()) {
							t.Errorf("%s: color %v, want %v", what, got.Color, want.GetBackground())
						}
					}
					raised := f.On(roles.Raised)
					checkFg("muted on raised", p.Raised.Muted, raised.Text(roles.Muted))
					checkFg("danger on raised", p.Raised.Danger.Text, raised.Text(roles.Danger))
					checkBg("raised", p.Raised.Fill, f.Fill(roles.Raised))
					checkBg("accent soft", p.Background.Primary.Soft, f.Fill(roles.Accent.Soft()))
					checkFg("text on danger", p.Background.Danger.OnFill, f.Fill(roles.Danger))
					checkBg("overlay hover", p.Overlay.Hover, f.Fill(roles.Overlay.Hover()))
					checkFg("muted on the selected row", p.SelectedRow.Muted, f.On(roles.Bg.Selected()).Text(roles.Muted))

					// On the selected row, the roles package draws something
					// selected the same as the row itself. The theme uses the row's
					// pressed shade instead.
					th := style.New(p)
					sr := th.On(style.SelectedRow)
					if sr.Row(style.Selected|style.Focus).String() == sr.Fill().String() {
						t.Error("a selected row on the selected row doesn't show")
					}

					// Check that every tone and variant can be drawn on every layer,
					// whichever roles were filled.
					for _, l := range style.Layers() {
						for _, tn := range style.Tones() {
							for _, v := range style.Variants() {
								_ = th.On(l).Tone(tn, v, style.Hover|style.Focus)
							}
						}
					}
				})
			}
		}
	}
}
