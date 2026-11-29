// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fig"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	panel      lipgloss.Style // the frame of the font list
	stage      lipgloss.Style // the frame of the font shown
	title      lipgloss.Style // a title on a frame's border
	dim        lipgloss.Style // notes, and the keys' descriptions
	item       lipgloss.Style // a font in the list
	selected   lipgloss.Style // the font shown, in the list
	paintLabel lipgloss.Style // the label before the paints
	chip       lipgloss.Style // a paint
	chipOn     lipgloss.Style // the paint in use
	keycap     lipgloss.Style // a key in the footer

	// paints are the paints shown, in order.
	paints []paint
}

// paint is one of fig's paints, by name.
type paint struct {
	name  string
	paint fig.Paint
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// Text styles set no background, and these are drawn on a frame's
	// border too, so they paint the page's fill themselves.
	title := t.Filled(t.ToneText(style.Primary).Bold(true))
	muted := t.Filled(t.Muted())

	// The figures are painted in the tones' colors, as text on the page,
	// which fig blends, so it takes them from the palette.
	g := t.Palette().Background
	c := func(tn style.Tone) color.Color { return g.Tone(tn).Text.Color }
	pink, peach := c(style.Danger), c(style.Warning)
	sky, violet := c(style.Info), c(style.Primary)

	return styles{
		theme:      t,
		panel:      t.Box(style.Idle),
		stage:      t.Box(style.Focus).Padding(0, 2),
		title:      title,
		dim:        muted,
		item:       t.Fill().Padding(0, 1),
		selected:   t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		paintLabel: title.PaddingRight(1),
		chip:       muted.Padding(0, 1),
		chipOn:     t.Tone(style.Secondary, style.Solid, style.Idle).Padding(0, 1),
		keycap:     t.On(style.Raised).Fill().Padding(0, 1),
		paints: []paint{
			{"column", fig.Gradient(pink, peach)},
			{"diagonal", fig.Gradient(sky, violet, pink).By(fig.ByDiagonal)},
			{"row", fig.Gradient(peach, pink, violet).By(fig.ByRow)},
			{"glyph", fig.Gradient(sky, pink).By(fig.ByGlyph)},
			{"palette", fig.Palette(pink, peach, c(style.Success), sky, violet)},
			{"rainbow", fig.Rainbow()},
			{"metal", fig.Metal()},
			{"filled", fig.Fill(g.Primary.Soft.Color, fig.Solid(peach))},
		},
	}
}

// keys is a footer of keys and what they do. Each entry is one binding, or
// two shown as one, such as the up and down that change the font.
func (st *styles) keys(entries ...footerKey) bloom.Child {
	parts := make([]bloom.Child, 0, len(entries))
	for _, e := range entries {
		parts = append(parts, bloom.Row(
			bloom.Text(e.key).Style(st.keycap),
			bloom.Text(" "+e.label).Style(st.dim),
		))
	}
	return bloom.Wrap(parts...).Gap(2, 0)
}

// footerKey is an entry in the footer: keys, and what they do.
type footerKey struct{ key, label string }

// pair is the footer's entry for two bindings that go either way, as
// prev and next do, shown as one with label.
func pair(prev, next key.Binding, label string) footerKey {
	return footerKey{prev.HelpKey() + next.HelpKey(), label}
}

// single is the footer's entry for binding b.
func single(b key.Binding) footerKey { return footerKey{b.HelpKey(), b.Label} }
