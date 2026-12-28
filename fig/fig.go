// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package fig renders text in FIGlet and TOIlet fonts: large letters made of
// ordinary characters, as bloom nodes or as plain strings.
//
//	fig.Text("bloom").Font(fonts.Slant(), fonts.Small()).
//		Paint(fig.Gradient(rose, apricot))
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
// Package fonts holds the bundled fonts. Each is behind a function, so a
// program only carries the fonts it uses. [Parse] loads any other font.
package fig
