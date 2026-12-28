// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package textsel works out the text of cells selected with the mouse. It
// finds the words of a row, reads the text of rows of cells, and joins the
// rows of wrapped text again when they are copied. It also finds where the
// ends of a selection are among leaves of text and the lists between them,
// counts double and triple clicks, and draws selected cells.
package textsel

import (
	"image"
	"image/color"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/clipperhouse/uax29/v2/words"
)

// Words finds the words of rows of cells, for selecting a word with a double
// click. It finds them in the text of the row as [Word] does. It reuses its
// buffers from one call to the next.
type Words struct {
	// Chars are the characters that are part of a word besides letters,
	// digits, and symbols. With "/" and ".", a file path is one word.
	Chars string

	row  []byte
	offs []int
}

// At returns the first and last columns of the word at column p, and whether
// there is a word there. The row is w cells wide, and cell returns the cell
// at a column.
func (ws *Words) At(w, p int, cell func(x int) *uv.Cell) (x0, x1 int, ok bool) {
	if w <= 0 || p >= w {
		return 0, 0, false
	}
	row, offs := ws.row[:0], ws.offs[:0]
	for x := range w {
		c := cell(x)
		offs = append(offs, len(row))
		switch {
		case c == nil || c.Content == "" && c.Width != 0:
			row = append(row, ' ')
		case c.Width == 0:
			// The second half of a wide character has the offset of the
			// first.
			offs[x] = offs[max(x-1, 0)]
		default:
			row = append(row, c.Content...)
		}
	}
	ws.row, ws.offs = row, offs

	from, to, ok := Word(string(row), offs[p], ws.Chars)
	if !ok {
		return 0, 0, false
	}
	x0 = -1
	for x, off := range offs {
		if off >= from && off < to {
			if x0 < 0 {
				x0 = x
			}
			x1 = x
		}
	}
	return x0, x1, x0 >= 0
}

// Word returns the word of s that byte i is in, from byte from up to to. It
// reports false when i is not in a word.
//
// Words are built from the segments of Unicode text segmentation (UAX #29).
// A segment is part of a word when it holds a letter, digit, mark, or symbol
// such as an emoji, or when it is made only of chars, such as "_" or "/".
// Adjacent segments that are part of a word form one word, so chars join the
// words on either side of them.
//
// A word never runs across whitespace. Only the text from the nearest
// whitespace before i to the nearest after it is therefore segmented, which
// keeps finding a word in a long line cheap. That whitespace is included, so
// that the text is segmented as it would be within s.
func Word(s string, i int, chars string) (from, to int, ok bool) {
	if i < 0 || i >= len(s) {
		return 0, 0, false
	}
	from, to, ok = wordAfter(s, i, chars, false)
	return from, to, ok && from <= i
}

// WordEnd returns the end of the word of s that byte i is in, or of the
// first word after i. It reports false when there is none. Words are the
// same as for [Word]. Only the text from the nearest whitespace before i to
// the whitespace after that word is segmented.
func WordEnd(s string, i int, chars string) (int, bool) {
	_, to, ok := wordAfter(s, min(max(i, 0), len(s)), chars, true)
	return to, ok
}

// WordStart returns the start of the last word of s that starts before byte
// i. It reports false when there is none. Words are the same as for [Word].
// Only the text from the whitespace before that word to the nearest
// whitespace after i is segmented.
func WordStart(s string, i int, chars string) (int, bool) {
	limit := min(max(i, 0), len(s))
	lo, hi := spaceBefore(s, limit), spaceAfter(s, limit)
	for {
		at := -1
		eachWord(s[:hi], lo, chars, func(from, _ int) bool {
			if from >= limit {
				return false
			}
			at = from
			return true
		})
		switch {
		case at >= 0 && (at > lo || lo == 0):
			return at, true
		case at >= 0:
			// The word starts where the segmented text starts. It may really
			// start earlier, because a mark on a space joins the space to a
			// word. Segment again from further back.
			lo = spaceBefore(s, lo)
			continue
		case lo == 0:
			return 0, false
		}
		// No word starts between the whitespace and limit, so continue with
		// the text before the whitespace.
		j := strings.LastIndexFunc(s[:lo], func(r rune) bool { return !unicode.IsSpace(r) })
		if j < 0 {
			return 0, false
		}
		limit, lo, hi = lo, spaceBefore(s, j+1), spaceAfter(s, j)
	}
}

// wordAfter returns the first word of s that ends after byte i, from byte
// from up to to, and whether there is one. It searches the text around i, up
// to the whitespace on either side. With further set, it also searches the
// text after that.
func wordAfter(s string, i int, chars string, further bool) (from, to int, ok bool) {
	lo, hi := spaceBefore(s, i), spaceAfter(s, i)
	for {
		from, to, ok = 0, 0, false
		eachWord(s[:hi], lo, chars, func(f, t int) bool {
			if t > i {
				from, to, ok = f, t, true
				return false
			}
			return true
		})
		switch {
		case ok && from == lo && lo > 0:
			// The word starts where the segmented text starts. It may really
			// start earlier, because a mark on a space joins the space to a
			// word. Segment again from further back.
			lo = spaceBefore(s, lo)
			continue
		case ok || !further || hi >= len(s):
			return from, to, ok
		}
		// No word ends between i and the whitespace, so continue with the
		// text after the whitespace.
		j := strings.IndexFunc(s[hi:], func(r rune) bool { return !unicode.IsSpace(r) })
		if j < 0 {
			return 0, 0, false
		}
		lo, hi = spaceBefore(s, hi+j), spaceAfter(s, hi+j)
	}
}

// spaceBefore returns the index in s where the last whitespace before byte i
// starts, or 0 when there is none. Segmenting s to find a word at i can
// start there.
func spaceBefore(s string, i int) int {
	return max(strings.LastIndexFunc(s[:min(i, len(s))], unicode.IsSpace), 0)
}

// spaceAfter returns the index in s just past the first whitespace at or
// after byte i, or the end of s when there is none. Segmenting s to find a
// word at i can stop there, because a word never continues past it.
//
// A space followed by a mark or a joiner is skipped. The space forms one
// segment with them, and that segment may be part of a word.
func spaceAfter(s string, i int) int {
	for j := max(i, 0); j < len(s); {
		r, n := utf8.DecodeRuneInString(s[j:])
		j += n
		if !unicode.IsSpace(r) {
			continue
		}
		if next, _ := utf8.DecodeRuneInString(s[j:]); j >= len(s) || !unicode.IsMark(next) && !unicode.Is(unicode.Cf, next) {
			return j
		}
	}
	return len(s)
}

// eachWord calls fn with the start and end of each word of s from byte lo
// on, in order, until fn returns false. It segments s only as far as it
// needs to.
func eachWord(s string, lo int, chars string, fn func(from, to int) bool) {
	from, to := -1, 0
	for it := words.FromString(s[lo:]); it.Next(); {
		if wordish(it.Value(), chars) {
			if from < 0 {
				from = lo + it.Start()
			}
			to = lo + it.End()
			continue
		}
		if from >= 0 && !fn(from, to) {
			return
		}
		from = -1
	}
	if from >= 0 {
		fn(from, to)
	}
}

// wordish reports whether seg, a segment found by Unicode text segmentation,
// is part of a word. It is when it holds a letter, digit, mark, or symbol
// such as an emoji. It also is when it holds only chars, which join the
// words around them.
func wordish(seg, chars string) bool {
	if strings.TrimSpace(seg) == "" {
		return false
	}
	for _, c := range seg {
		if unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.IsMark(c) || unicode.Is(unicode.So, c) {
			return true
		}
	}
	for _, c := range seg {
		if !strings.ContainsRune(chars, c) {
			return false
		}
	}
	return true
}

// RowText returns the text of the cells of row y from x0 to x1, inclusive. A
// missing cell gives a space. When x0 is the second half of a wide
// character, the whole character is included.
func RowText(cell func(x, y int) *uv.Cell, x0, x1, y int) string {
	for x0 > 0 {
		if c := cell(x0, y); c == nil || c.Width != 0 {
			break
		}
		x0--
	}
	var b strings.Builder
	for x := x0; x <= x1; x++ {
		switch c := cell(x, y); {
		case c == nil || c.Content == "" && c.Width != 0:
			b.WriteByte(' ')
		case c.Width == 0:
			// The second half of a wide character.
		default:
			b.WriteString(c.Content)
		}
	}
	return b.String()
}

// CutText returns the text that the cells from x0 to x1 select in row y of
// src, when that row shows the line full cut to fit with "…". It reports
// false when the row was not cut. A selection that includes the "…" takes
// the rest of the line. A selection that ends just before the "…" takes the
// rest of the word that was cut.
func CutText(src *canvas.Canvas, full string, y, x0, x1 int) (string, bool) {
	if y < 0 || y >= src.Height() {
		return "", false
	}
	cut := -1
	for x := src.Width() - 1; x >= 0; x-- {
		c := src.CellAt(x, y)
		if c.Content == "…" {
			cut = x
			break
		}
		if c.Content != "" && c.Content != " " {
			break
		}
	}
	if cut < 0 {
		return "", false
	}
	// The text shown before the "…" gives where the row starts in full.
	// Padding from its style comes before that text, and is skipped.
	start := 0
	for start < cut {
		if c := src.CellAt(start, y); c.Content != "" && c.Content != " " {
			break
		}
		start++
	}
	shown := RowText(src.CellAt, start, cut-1, y)
	at := strings.Index(full, shown)
	if at < 0 {
		return "", false
	}
	offset := func(x int) int {
		if x <= start {
			return at
		}
		return at + len(RowText(src.CellAt, start, min(x, cut)-1, y))
	}
	from, to := offset(x0), len(full)
	if x1 < cut {
		to = offset(x1 + 1)
		if x1 == cut-1 {
			for to < len(full) && full[to] != ' ' {
				to++
			}
		}
	}
	return strings.TrimRight(full[from:max(to, from)], " "), true
}

// Join is what separates two rows of a text node in the copied text.
type Join uint8

const (
	JoinBreak Join = iota // a line break in the text itself
	JoinSpace             // a space: the text wrapped at one
	JoinNone              // nothing: the text wrapped in the middle of a word
)

// WrapJoins returns what ends each row of src in the copied text, where src
// is the text s as drawn. Rows that s was wrapped into are joined back into
// the lines of s. To do this, WrapJoins finds the text of each row in s, in
// order. A row that is not found in s, such as a border drawn by its style,
// ends with a line break.
func WrapJoins(src *canvas.Canvas, s string) []Join {
	plain := strings.ReplaceAll(ansi.Strip(s), "\t", "    ")
	joins := make([]Join, src.Height())
	at, prev := 0, -1
	for y := range joins {
		row := strings.TrimSpace(RowText(src.CellAt, 0, src.Width()-1, y))
		if row == "" {
			prev = -1
			continue
		}
		gap := at
		for gap < len(plain) && (plain[gap] == ' ' || plain[gap] == '\n') {
			gap++
		}
		if !strings.HasPrefix(plain[gap:], row) {
			prev = -1
			continue
		}
		if prev >= 0 && prev == y-1 {
			switch skipped := plain[at:gap]; {
			case strings.Contains(skipped, "\n"):
			case skipped != "":
				joins[prev] = JoinSpace
			default:
				joins[prev] = JoinNone
			}
		}
		at, prev = gap+len(row), y
	}
	return joins
}

// RowSpan returns the first and last columns of row y in a run of cells from
// from to to, in an area w cells wide.
func RowSpan(from, to image.Point, y, w int) (x0, x1 int) {
	x0, x1 = 0, w-1
	if y == from.Y {
		x0 = from.X
	}
	if y == to.Y {
		x1 = to.X
	}
	return x0, x1
}

// EdgeStep returns which way to scroll content while the pointer is at p,
// for a drag past an edge of it. The content runs from start to end, and the
// part from lo to hi is shown.
//
// EdgeStep returns -1 when p is before lo and some content is out of sight
// there. It returns 1 when p is at or past hi and some content is out of
// sight there. Otherwise it returns 0.
func EdgeStep(p, lo, hi, start, end int) int {
	switch {
	case p < lo && start < lo:
		return -1
	case p >= hi && end > hi:
		return 1
	}
	return 0
}

// Contrast returns the contrast ratio of a and b, as WCAG measures it. The
// ratio runs from 1 for the same luminance to 21 for black and white.
func Contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// luminance returns the relative luminance of c, as WCAG defines it.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint32) float64 {
		s := float64(v) / 0xffff
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}
