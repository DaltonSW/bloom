// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package match

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The scores of a match, after fzf's: each letter matched scores, a gap
// between letters costs, and a letter at a word's start, after a capital's
// lowercase, or right after the one before scores more. The first letter's
// bonus counts twice, so where a match starts weighs most.
const (
	scoreMatch        = 16
	scoreGapStart     = -3
	scoreGapExtension = -1

	bonusBoundary      = scoreMatch / 2
	bonusBoundaryWhite = bonusBoundary + 2
	bonusBoundaryDelim = bonusBoundary + 1
	bonusCamel         = bonusBoundary + scoreGapExtension
	bonusConsecutive   = -(scoreGapStart + scoreGapExtension)
	bonusFirstLetter   = 2
)

// Fuzzy matches text that has the letters of each word of query in order,
// ignoring case unless the query has capitals, as fzf does: matches at the
// start of words, and runs of letters together, score best, so "cfg" finds
// "config/cfg.go" before "config/fig.go".
func Fuzzy(query string) Func { return compile(query).match }

// pattern is a fuzzy query, ready to match texts against.
type pattern struct {
	terms [][]rune
	// fold matches without regard to case: the query has no capitals.
	fold bool
}

// compile returns the pattern for query: its words, split by spaces, each
// of which must be found in a text, its letters in order. A query without
// capitals ignores case, and one with them doesn't, as smart case does.
func compile(query string) pattern {
	p := pattern{fold: true}
	for w := range strings.FieldsSeq(query) {
		p.terms = append(p.terms, []rune(w))
		if strings.ToLower(w) != w {
			p.fold = false
		}
	}
	return p
}

// match reports whether text matches the pattern, and how well: a higher
// score is a better match. It appends where each letter matched to pos, as
// byte offsets into text, in order, and returns it. An empty pattern
// matches any text with a score of zero.
func (p pattern) match(text string, pos []int) (score int, _ []int, ok bool) {
	start := len(pos)
	for _, term := range p.terms {
		s, out, found := p.term(text, term, pos)
		if !found {
			return 0, pos[:start], false
		}
		score, pos = score+s, out
	}
	if len(p.terms) > 1 {
		// Words can match out of order, or the same letters.
		slices.Sort(pos[start:])
		pos = append(pos[:start], slices.Compact(pos[start:])...)
	}
	return score, pos, true
}

// maxTries is how many places a word's match is tried from, so a long text
// full of its first letter costs no more than a few.
const maxTries = 16

// term finds term in text, trying the match from each place its first
// letter is, up to [maxTries], and keeps the best: "cfg" in "config/cfg.go"
// is the file's name rather than letters of "config".
func (p pattern) term(text string, term []rune, pos []int) (score int, _ []int, found bool) {
	start := len(pos)
	best, bestAt, lastBegin, tries := 0, -1, -1, 0
	for i, r := range text {
		if !p.eq(r, term[0]) {
			continue
		}
		tries++
		if tries > maxTries {
			break
		}
		begin, end, ok := p.span(text, term, i)
		if !ok {
			break // no match from here, so none from later
		}
		if begin == lastBegin {
			continue
		}
		lastBegin = begin
		var s int
		s, pos = p.score(text, term, begin, end, pos[:start])
		if !found || s > best {
			best, bestAt, found = s, begin, true
		}
	}
	if !found {
		return 0, pos[:start], false
	}
	// Score the best again, for its positions, unless it was the last.
	if bestAt != lastBegin {
		begin, end, _ := p.span(text, term, bestAt)
		_, pos = p.score(text, term, begin, end, pos[:start])
	}
	return best, pos, true
}

// span finds term in text from byte from: the first place it ends, then
// from there back, the latest place it starts, so the match is as short as
// it can be.
func (p pattern) span(text string, term []rune, from int) (begin, end int, ok bool) {
	// Forward, to where the first match ends.
	ti := 0
	end = -1
	for i, r := range text[from:] {
		if p.eq(r, term[ti]) {
			ti++
			if ti == len(term) {
				// The bytes it took: an invalid one decodes as a rune of three.
				_, size := utf8.DecodeRuneInString(text[from+i:])
				end = from + i + size
				break
			}
		}
	}
	if end < 0 {
		return 0, 0, false
	}
	// Back, to where the shortest match ending there starts.
	ti, begin = len(term)-1, end
	for begin > from {
		r, size := utf8.DecodeLastRuneInString(text[:begin])
		begin -= size
		if p.eq(r, term[ti]) {
			ti--
			if ti < 0 {
				break
			}
		}
	}
	return begin, end, true
}

// score scores the match of term in text[begin:end], appending where its
// letters are to pos.
func (p pattern) score(text string, term []rune, begin, end int, pos []int) (score int, _ []int) {
	ti, gap, run, first := 0, false, 0, 0
	prev := classOf(lastRune(text[:begin]))
	for i, r := range text[begin:end] {
		class := classOf(r)
		if ti < len(term) && p.eq(r, term[ti]) {
			pos = append(pos, begin+i)
			b := bonusOf(prev, class)
			switch {
			case run == 0:
				first = b
			case b >= bonusBoundary && b > first:
				// A new word starts a run of its own.
				first = b
			default:
				b = max(b, first, bonusConsecutive)
			}
			if ti == 0 {
				b *= bonusFirstLetter
			}
			score += scoreMatch + b
			ti, gap, run = ti+1, false, run+1
		} else {
			if gap {
				score += scoreGapExtension
			} else {
				score += scoreGapStart
			}
			gap, run = true, 0
		}
		prev = class
	}
	return score, pos
}

func (p pattern) eq(r, q rune) bool {
	if r == q {
		return true
	}
	return p.fold && unicode.ToLower(r) == q
}

func lastRune(s string) rune {
	if s == "" {
		return ' '
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

// class is what kind of character a rune is, for where words start.
type class uint8

const (
	classWhite class = iota
	classDelim
	classNonWord
	classLower
	classUpper
	classLetter // a letter without case
	classNumber
)

func classOf(r rune) class {
	switch {
	case unicode.IsSpace(r):
		return classWhite
	case strings.ContainsRune("/,:;|-_.", r):
		return classDelim
	case unicode.IsLower(r):
		return classLower
	case unicode.IsUpper(r):
		return classUpper
	case unicode.IsNumber(r):
		return classNumber
	case unicode.IsLetter(r):
		return classLetter
	}
	return classNonWord
}

// bonusOf is the bonus for a letter of class c after one of class prev.
func bonusOf(prev, c class) int {
	if c > classNonWord {
		switch prev {
		case classWhite:
			return bonusBoundaryWhite
		case classDelim:
			return bonusBoundaryDelim
		case classNonWord:
			return bonusBoundary
		case classLower, classUpper, classLetter, classNumber:
		}
	}
	switch {
	case prev == classLower && c == classUpper, prev != classNumber && c == classNumber:
		return bonusCamel
	case c == classNonWord, c == classDelim:
		return bonusBoundary
	case c == classWhite:
		return bonusBoundaryWhite
	}
	return 0
}
