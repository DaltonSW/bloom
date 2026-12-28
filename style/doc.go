// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package style is the style contract widgets are drawn with. A widget asks
// for a role, never a color: a [Tone] (what it's about), a [Variant] (how
// loud it is) and a [State] (what's happening to it), on a [Layer] (what it's
// drawn on). Any palette, whether the terminal's own, a bubbletint tint, a
// brand's colors, light or dark, restyles every widget at once.
//
//	t := style.Default() // the terminal's own 16 colors, no setup
//
//	save := t.Tone(style.Primary, style.Solid, style.Idle)
//	hint := t.Subtle()
//
//	dialog := t.On(style.Raised)
//	box := dialog.Box(style.Idle).Padding(1, 2)
//	cancel := dialog.Tone(style.Neutral, style.Outline, style.Focus)
//	remove := dialog.Tone(style.Danger, style.Soft, style.Hover)
//
// # Layers
//
// Surfaces stack by shade, from the [Background] up: a [Surface] for bars and
// side panels, [Raised] for dialogs and toasts, an [Overlay] for menus that
// float over those, and an [Inset] well for inputs. Everything drawn on a
// layer is worked out for it, so muted text on a dialog reads on the dialog.
// Where the shades can't show, as with 16 colors, lines come back:
// [Scope.Box] draws a border only where the shade alone wouldn't set a box
// apart, and takes the same room either way.
//
// # Palettes and depth
//
// A [Theme] is made of a [Palette]: a plain struct of [Swatch]es, a color and
// the attributes that stand in for it, for every layer. [Derive] works one
// out from a background, its text and the 16 ANSI colors, fitted to the
// terminal's [Depth]: in true color or 256, surfaces are shaded and text is
// kept readable; with 16 the terminal's own palette shows through; with none,
// bold, faint, underline and reverse carry state. Color is never the only
// signal.
//
// Any other source of colors fills a palette in, with nothing imported
// either way: each swatch's role tag names it in bubbletint's roles, for a
// source that maps them by reflection. See [Palette].
//
// # Widgets
//
// Each widget has a Styles struct of named slots, such as Item, ItemSelected
// and Border, built from a theme by its DefaultStyles function, and draws in
// those of the theme the bloom.Root has. Its Styles method sets others, and
// StylesFunc makes others from the theme each time it's drawn; [Memo] builds
// them once per theme. A widget's motion comes
// from its styles too, as a [Transition] from [Theme.Motion], so one setting
// reduces or turns off all of it.
package style
