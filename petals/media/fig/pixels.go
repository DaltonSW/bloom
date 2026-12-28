// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// pixelRows is the height of the letters in [pixelGlyphs].
const pixelRows = 5

// pixelGlyphs holds a character on each line, followed by its five rows from
// the top. A "#" is a pixel. Small letters are drawn as capitals.
const pixelGlyphs = `
A .##. #..# #### #..# #..#
B ###. #..# ###. #..# ###.
C .### #... #... #... .###
D ###. #..# #..# #..# ###.
E #### #... ###. #... ####
F #### #... ###. #... #...
G .### #... #.## #..# .###
H #..# #..# #### #..# #..#
I ### .#. .#. .#. ###
J ...# ...# ...# #..# .##.
K #..# #.#. ##.. #.#. #..#
L #... #... #... #... ####
M #...# ##.## #.#.# #...# #...#
N #...# ##..# #.#.# #..## #...#
O .##. #..# #..# #..# .##.
P ###. #..# ###. #... #...
Q .##. #..# #..# #.#. .#.#
R ###. #..# ###. #.#. #..#
S .### #... .##. ...# ###.
T ##### ..#.. ..#.. ..#.. ..#..
U #..# #..# #..# #..# .##.
V #...# #...# #...# .#.#. ..#..
W #...# #...# #.#.# ##.## #...#
X #...# .#.#. ..#.. .#.#. #...#
Y #...# .#.#. ..#.. ..#.. ..#..
Z #### ...# .##. #... ####
0 #### #..# #..# #..# ####
1 .##. ..#. ..#. ..#. .###
2 #### ...# #### #... ####
3 #### ...# .### ...# ####
4 #..# #..# #### ...# ...#
5 #### #... #### ...# ####
6 #### #... #### #..# ####
7 #### ...# ..#. .#.. .#..
8 #### #..# #### #..# ####
9 #### #..# #### ...# ####
! # # # . #
" #.# #.# ... ... ...
# .#.#. ##### .#.#. ##### .#.#.
$ .#### #.#.. .###. ..#.# ####.
% ##..# ##.#. ..#.. .#.## #..##
& .##.. #..#. .##.# #..#. .##.#
' # # . . .
( .# #. #. #. .#
) #. .# .# .# #.
* ... #.# .#. #.# ...
+ ... .#. ### .#. ...
, .. .. .. .# #.
- ... ... ### ... ...
. . . . . #
/ ..# ..# .#. #.. #..
: . # . # .
; .. .# .. .# #.
< ..# .#. #.. .#. ..#
= ... ### ... ### ...
> #.. .#. ..# .#. #..
? ###. ...# .##. .... .#..
@ .###. #.#.# #.### #.... .###.
[ ## #. #. #. ##
\ #.. #.. .#. ..# ..#
] ## .# .# .# ##
^ .#. #.# ... ... ...
_ .... .... .... .... ####
{ .## .#. ##. .#. .##
| # # # # #
} ##. .#. .## .#. ##.
~ ..... .#..# #.##. ..... .....
° ### #.# ### ... ...
` + "` #. .# .. .. ..\n" +
	"’ # # . . .\n" +
	"– ... ... ### ... ...\n" +
	"— ..... ..... ##### ..... .....\n" +
	"… ..... ..... ..... ..... #.#.#\n" +
	"× ... #.# .#. #.# ...\n" +
	"• .. ## ## .. ..\n" +
	"· . . # . .\n"

// outlineGlyphs replaces some of [pixelGlyphs] in the outline fonts. In
// these, no two pixels touch only at their corners, where the lines around
// them would cross.
const outlineGlyphs = `
A #### #..# #### #..# #..#
B ###. #.#. #### #..# ####
C #### #... #... #... ####
D ###. #.## #..# #.## ###.
G #### #... #.## #..# ####
J ...# ...# ...# #..# ####
K #..# #.## ###. #.## #..#
M #...# ##.## ##### #.#.# #...#
N #..# ##.# #### #.## #..#
O #### #..# #..# #..# ####
P #### #..# #### #... #...
Q #### #..# #..# #### ...#
R #### #..# #### #.#. #.##
S #### #... #### ...# ####
U #..# #..# #..# #..# ####
V #..# #..# #..# #### .##.
W #...# #.#.# #.#.# ##### .#.#.
X #..# #### .##. #### #..#
Y #...# ##.## .###. ..#.. ..#..
Z #### ..## .##. ##.. ####
7 #### ...# ..## ..#. ..#.
? #### ...# .### .... .#..
/ ..# .## .#. ##. #..
\ #.. ##. .#. .## ..#
( .## ##. #.. ##. .##
) ##. .## ..# .## ##.
< ..# .## ##. .## ..#
> #.. ##. .## ##. #..
, .. .. .. .# ##
; .. .# .. .# ##
`

// pixels is a glyph made of pixels, by row and column.
type pixels [pixelRows]string

func (p *pixels) width() int { return len(p[0]) }

// at reports whether there's a pixel at x, y. There are none outside
// the glyph.
func (p *pixels) at(x, y int) bool {
	return y >= 0 && y < pixelRows && x >= 0 && x < len(p[y]) && p[y][x] == '#'
}

// pixelFont returns a font called name, rows tall, that shows each pixel
// glyph as cells returns it. A space is as wide as a glyph of two pixels. The
// glyphs in replace, if any, are used in place of those in [pixelGlyphs].
func pixelFont(name string, rows int, replace string, cells func(p *pixels) []string) *Font {
	return drawnFont(name, rows, func(add func(rune, ...string)) {
		blank := pixels{"..", "..", "..", "..", ".."}
		add(' ', cells(&blank)...)
		for line := range strings.Lines(pixelGlyphs + replace) {
			f := strings.Fields(line)
			if len(f) == 0 {
				continue
			}
			r, _ := utf8.DecodeRuneInString(f[0])
			glyph := cells((*pixels)(f[1:]))
			add(r, glyph...)
			if low := unicode.ToLower(r); low != r {
				add(low, glyph...)
			}
		}
	})
}

// fullPixels returns a function that draws each pixel as w full blocks side
// by side.
func fullPixels(w int) func(p *pixels) []string {
	on, off := strings.Repeat("█", w), strings.Repeat(" ", w)
	return func(p *pixels) []string {
		out := make([]string, pixelRows)
		for y := range out {
			out[y] = strings.NewReplacer("#", on, ".", off).Replace(p[y]) + off
		}
		return out
	}
}

// halfPixels draws two rows of pixels in each row of cells.
func halfPixels(p *pixels) []string {
	out := make([]string, (pixelRows+1)/2)
	for y := range out {
		var row strings.Builder
		for x := range p.width() {
			row.WriteString([...]string{" ", "▀", "▄", "█"}[bit(p.at(x, 2*y))|bit(p.at(x, 2*y+1))<<1])
		}
		out[y] = row.String() + " "
	}
	return out
}

// quadrants holds the block that fills the upper left, upper right, lower
// left and lower right quarters of a cell, by those bits from the lowest.
var quadrants = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

// quarterPixels draws two by two pixels in each cell. At least one column of
// pixels is left blank after the glyph.
func quarterPixels(p *pixels) []string {
	out := make([]string, (pixelRows+1)/2)
	for y := range out {
		var row strings.Builder
		for x := 0; x <= p.width(); x += 2 {
			row.WriteString(quadrants[bit(p.at(x, 2*y))|bit(p.at(x+1, 2*y))<<1|bit(p.at(x, 2*y+1))<<2|bit(p.at(x+1, 2*y+1))<<3])
		}
		out[y] = row.String()
	}
	return out
}

func bit(on bool) int {
	if on {
		return 1
	}
	return 0
}

// outlines returns a function that draws a line around the pixels, each w
// cells wide. The lines run along the edges of the pixels, so a glyph is a
// row taller than its pixels.
func outlines(w int) func(p *pixels) []string {
	return func(p *pixels) []string {
		out := make([]string, pixelRows+1)
		for y := range out {
			var row strings.Builder
			for x := range p.width() + 1 {
				// The pixels around the corner at x, y. A line leaves the
				// corner between two pixels if only one of them is there.
				ul, ur, dl, dr := p.at(x-1, y-1), p.at(x, y-1), p.at(x-1, y), p.at(x, y)
				lines := 0
				if ul != ur {
					lines |= goUp
				}
				if ur != dr {
					lines |= goRight
				}
				if dl != dr {
					lines |= goDown
				}
				if ul != dl {
					lines |= goLeft
				}
				row.WriteString(rounded[lines])
				side := " "
				if lines&goRight != 0 {
					side = "─"
				}
				if x < p.width() {
					row.WriteString(strings.Repeat(side, w-1))
				}
			}
			out[y] = row.String()
		}
		return out
	}
}

// rounded is [boxLines] with rounded corners.
var rounded = func() [16]string {
	r := boxLines
	r[goUp|goRight], r[goRight|goDown], r[goDown|goLeft], r[goLeft|goUp] = "╰", "╭", "╮", "╯"
	return r
}()

var (
	blockWideFont    = pixelFont("block-wide", pixelRows, "", fullPixels(2))
	blockTallFont    = pixelFont("block-tall", pixelRows, "", fullPixels(1))
	blockHalfFont    = pixelFont("block-half", (pixelRows+1)/2, "", halfPixels)
	blockQuarterFont = pixelFont("block-quarter", (pixelRows+1)/2, "", quarterPixels)
	outlineWideFont  = pixelFont("outline-wide", pixelRows+1, outlineGlyphs, outlines(3))
	outlineFont      = pixelFont("outline", pixelRows+1, outlineGlyphs, outlines(2))
)
