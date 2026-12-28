// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"strings"
	"sync"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// The fonts of a [Look] are drawn by this package rather than read from
// files. Each glyph has its own spacing, as blank columns at its right. The
// spacing after the last glyph of a line is trimmed.

// drawnFont returns a font called name, whose glyphs are rows tall. draw is
// called the first time the font is used, and calls add for each glyph.
func drawnFont(name string, rows int, draw func(add func(r rune, lines ...string))) *Font {
	return &Font{name: name, parse: sync.OnceValues(func() (*face, error) {
		fc := newFace(rows)
		fc.baseline, fc.trim = rows, true
		p := parser{face: fc, index: map[string]sub{}}
		var err error
		draw(func(r rune, lines ...string) {
			g := &glyph{rows: make([][]sub, rows)}
			for i, line := range lines {
				row, rerr := p.row(line)
				if rerr != nil {
					err = rerr
				}
				g.rows[i] = row
			}
			g.width = len(g.rows[0])
			fc.glyphs[r] = g
		})
		if err != nil {
			return newFace(rows), err
		}
		return fc, p.ruled()
	})}
}

// plainRunes calls fn for each character that a drawn font can show as
// itself: those one cell wide in the scripts that most terminal fonts have.
func plainRunes(fn func(r rune)) {
	for _, block := range [...][2]rune{
		{'!', '~'},
		{0x00a1, 0x024f}, // Latin
		{0x0370, 0x052f}, // Greek and Cyrillic
		{0x2010, 0x2027}, // dashes, quotes and dots
		{0x2030, 0x205e}, // more punctuation
		{0x20a0, 0x20bf}, // currencies
		{0x2100, 0x22ff}, // letterlike signs, arrows and math
	} {
		for r := block[0]; r <= block[1]; r++ {
			if unicode.IsGraphic(r) && !unicode.IsMark(r) && ansi.StringWidth(string(r)) == 1 {
				fn(r)
			}
		}
	}
}

// spacedFont is one row of capitals with a space between them.
var spacedFont = drawnFont("spaced", 1, func(add func(rune, ...string)) {
	add(' ', "  ")
	plainRunes(func(r rune) { add(r, string(unicode.ToUpper(r))+" ") })
})

// plainFont is one row of the text as it is. It's a font so that plain text
// can be painted and animated as the larger fonts are.
var plainFont = drawnFont("plain", 1, func(add func(rune, ...string)) {
	add(' ', " ")
	plainRunes(func(r rune) { add(r, string(r)) })
})

// smallCaps are the small capitals for the letters a to z.
var smallCaps = []rune("ᴀʙᴄᴅᴇꜰɢʜɪᴊᴋʟᴍɴᴏᴘǫʀꜱᴛᴜᴠᴡxʏᴢ")

// smallCapsFont returns a font of small capitals called name, with gap after
// each character.
func smallCapsFont(name, gap string) *Font {
	return drawnFont(name, 1, func(add func(rune, ...string)) {
		add(' ', " "+gap)
		plainRunes(func(r rune) {
			c := r
			if r >= 'a' && r <= 'z' {
				c = smallCaps[r-'a']
			}
			add(r, string(c)+gap)
		})
	})
}

var (
	wideCapsFont   = smallCapsFont("small-caps-spaced", " ")
	narrowCapsFont = smallCapsFont("small-caps", "")
)

// The segments of a digit, named as on a data sheet: a is the top, b and c
// are the upper and lower right, d is the bottom, e and f are the lower and
// upper left, and g is the middle.
const (
	segA = 1 << iota
	segB
	segC
	segD
	segE
	segF
	segG
)

// segments holds which segments are lit for each character drawn with them.
var segments = map[rune]int{
	'0': segA | segB | segC | segD | segE | segF,
	'1': segB | segC,
	'2': segA | segB | segD | segE | segG,
	'3': segA | segB | segC | segD | segG,
	'4': segB | segC | segF | segG,
	'5': segA | segC | segD | segF | segG,
	'6': segA | segC | segD | segE | segF | segG,
	'7': segA | segB | segC,
	'8': segA | segB | segC | segD | segE | segF | segG,
	'9': segA | segB | segC | segD | segF | segG,
	'-': segG,
	'_': segD,
}

// boxLines holds the box-drawing character that joins lines going up, right,
// down and left, by those four bits from the lowest.
var boxLines = [16]string{" ", "╵", "╶", "└", "╷", "│", "┌", "├", "╴", "┘", "─", "┴", "┐", "┤", "┬", "┼"}

const (
	goUp = 1 << iota
	goRight
	goDown
	goLeft
)

// segmentFont is three rows of digits drawn with thin lines, each three
// cells wide. Any other character shows as itself. It's on the bottom row,
// as suits a unit after a number.
var segmentFont = drawnFont("segment", 3, func(add func(rune, ...string)) {
	add(' ', " ", " ", " ")
	plainRunes(func(r rune) { add(r, " ", " ", string(r)) })
	add(':', "  ", "· ", "· ")
	add('.', "  ", "  ", ". ")
	add(',', "  ", "  ", ", ")
	add('+', "  ", "+ ", "  ")
	add('°', "°", " ", " ")
	for r, on := range segments {
		// arms returns the line at a corner, where the segments given are
		// those that leave it.
		arms := func(up, right, down, left int) string {
			bits := 0
			for i, seg := range [...]int{up, right, down, left} {
				if on&seg != 0 {
					bits |= 1 << i
				}
			}
			return boxLines[bits]
		}
		bar := func(seg int) string { return arms(0, seg, 0, seg) }
		add(r,
			arms(0, segA, segF, 0)+bar(segA)+arms(0, 0, segB, segA)+" ",
			arms(segF, segG, segE, 0)+bar(segG)+arms(segB, 0, segC, segG)+" ",
			arms(segE, segD, 0, 0)+bar(segD)+arms(segC, 0, 0, segD)+" ",
		)
	}
})

// segmentTallFont is five rows of digits drawn with thick lines that don't
// meet at the corners, as on an LCD, each five cells wide.
var segmentTallFont = drawnFont("segment-tall", 5, func(add func(rune, ...string)) {
	add(' ', "  ", "  ", "  ", "  ", "  ")
	plainRunes(func(r rune) { add(r, " ", " ", " ", " ", string(r)) })
	add(':', "  ", "• ", "  ", "• ", "  ")
	add('.', "  ", "  ", "  ", "  ", "• ")
	add(',', "  ", "  ", "  ", "  ", ", ")
	add('+', "    ", " ╻  ", "╺╋╸ ", " ╹  ", "    ")
	add('°', "°", " ", " ", " ", " ")
	for r, on := range segments {
		bar := func(seg int) string {
			if on&seg != 0 {
				return " ━━━  "
			}
			return "      "
		}
		sides := func(left, right int) string {
			row := []string{" ", "   ", " ", " "}
			if on&left != 0 {
				row[0] = "┃"
			}
			if on&right != 0 {
				row[2] = "┃"
			}
			return strings.Join(row, "")
		}
		add(r, bar(segA), sides(segF, segB), bar(segG), sides(segE, segC), bar(segD))
	}
})
