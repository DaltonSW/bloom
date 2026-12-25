// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package textedit

import "strconv"

// Motion is a way the caret moves.
type Motion uint8

const (
	Left      Motion = iota // a grapheme back, onto the line before at its start
	Right                   // a grapheme on, onto the next line at its end
	WordLeft                // to the start of the word before
	WordRight               // to the end of the word after
	LineStart               // to the line's first non-space, then its start
	LineEnd                 // to the line's end
	Up                      // a row up, keeping to the column
	Down                    // a row down, keeping to the column
	PageUp                  // a page up; see [Model.PageSize]
	PageDown                // a page down
	DocStart                // to the start of the text
	DocEnd                  // to the end of the text
)

var motionNames = [...]string{
	"left", "right", "word-left", "word-right", "line-start", "line-end", "up", "down",
	"page-up", "page-down", "doc-start", "doc-end",
}

// String returns the motion's name, such as "word-left".
func (mo Motion) String() string {
	if int(mo) < len(motionNames) {
		return motionNames[mo]
	}
	return "motion(" + strconv.Itoa(int(mo)) + ")"
}

func (mo Motion) vertical() bool {
	return mo == Up || mo == Down || mo == PageUp || mo == PageDown
}

// pageSize is how many rows PageUp and PageDown move without a size set.
const pageSize = 10

// PageSize sets how many rows PageUp and PageDown move, such as the height
// of the editor showing the text.
func (m *Model) PageSize(n int) *Model {
	m.page = max(n, 1)
	return m
}

// target returns the selection with its Head where motion moves the caret,
// and its Anchor kept.
func (m *Model) target(motion Motion) Range {
	sel := m.sel
	p := sel.Head
	line := m.Line(p.Line)
	switch motion {
	case Left:
		return sel.WithHead(m.buf.Prev(p))
	case Right:
		return sel.WithHead(m.buf.Next(p))
	case WordLeft:
		return sel.WithHead(m.buf.PrevWord(p))
	case WordRight:
		return sel.WithHead(m.buf.NextWord(p))
	case LineStart:
		indent := len(line) - len(trimLeftSpace(line))
		if p.Col != indent {
			return sel.WithHead(Pos{Line: p.Line, Col: indent})
		}
		return sel.WithHead(Pos{Line: p.Line})
	case LineEnd:
		return sel.WithHead(Pos{Line: p.Line, Col: len(line)})
	case Up, Down, PageUp, PageDown:
		return m.vertical(motion)
	case DocStart:
		return sel.WithHead(Pos{})
	case DocEnd:
		return sel.WithHead(m.buf.End())
	}
	return sel
}

// vertical moves the caret by rows, keeping to the column it was in when
// it started moving up and down.
func (m *Model) vertical(motion Motion) Range {
	n := 1
	if motion == PageUp || motion == PageDown {
		n = m.page
		if n <= 0 {
			n = pageSize
		}
	}
	if motion == Up || motion == PageUp {
		n = -n
	}
	if m.rows != nil {
		if m.goal < 0 {
			m.goal = m.rows.Column(m.sel)
		}
		return m.rows.MoveRows(m.sel, n, m.goal)
	}
	if m.goal < 0 {
		m.goal = m.Column(m.sel.Head)
	}
	switch to := m.sel.Head.Line + n; {
	case to < 0:
		return m.sel.WithHead(Pos{})
	case to >= m.Len():
		return m.sel.WithHead(m.buf.End())
	default:
		return m.sel.WithHead(m.posBefore(to, m.goal))
	}
}

// posBefore is the position on line at cell col, or before a wide grapheme
// that covers it, as keeping to a column does.
func (m *Model) posBefore(line, col int) Pos {
	s := m.Line(line)
	x, i := 0, 0
	for i < len(s) {
		next := nextBoundary(s, i)
		x += cellWidth(s[i:next])
		if x > col {
			break
		}
		i = next
	}
	return Pos{Line: line, Col: i}
}

func trimLeftSpace(s string) string {
	for i, r := range s {
		if r != ' ' && r != '\t' {
			return s[i:]
		}
	}
	return ""
}
