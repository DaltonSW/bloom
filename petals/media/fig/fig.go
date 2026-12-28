// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package fig shows text in large letters made of ordinary characters: titles,
// clocks and metrics, and text in FIGlet and TOIlet fonts. Draw it as a petal,
// as a bloom node, or as a plain string.
//
// # Large letters and digits
//
// [Display] is a petal for a title, a clock or a metric. It comes in the
// styles of a [Look], such as solid blocks or the digits of a clock radio, and
// steps down to smaller letters as space runs short. It takes its colors from
// the theme, and can reveal its letters, roll over the digits that change, and
// move light over them:
//
//	m.clock = fig.NewDisplay("12:48").Look(fig.Segment).Tone(style.Primary, style.Info)
//	cmd := m.clock.To("12:49")
//
// # FIGlet text
//
// [Text] returns a node that shows text in FIGlet fonts:
//
//	fig.Text("bloom").Font(fonts.Slant(), fonts.Small()).
//		Paint(fig.Tones(theme.Scope, style.Primary, style.Info))
//
// Package fonts holds the bundled fonts. Each is behind a function, so a
// program only carries the fonts it uses. [Parse] loads any other font.
//
// A [Font] lays text out into a [Figure] exactly as C figlet does, byte for
// byte. That covers full width, fitted, and smushed layouts, both by the
// font's rules and universal, as well as hardblanks, right-to-left fonts,
// word wrapping, and justification. Lines of text can also be smushed
// vertically, which figlet does not do.
//
// For every cell, a Figure records which letter of the text drew it. For
// every cell where two letters overlap, it records both letters and the rule
// that merged them. [TextNode] uses these records to color letters, to
// animate them one at a time with bloom's effects, and to pull overlapping
// letters apart without losing strokes.
//
// # Plain strings
//
// A program that isn't built with bloom can use a font on its own.
// [Figure.String] returns the text without styles, and [Figure.Render] with
// the colors of a [Paint]:
//
//	fmt.Println(fonts.Slant().Figure("bloom", fig.Options{}))
package fig
