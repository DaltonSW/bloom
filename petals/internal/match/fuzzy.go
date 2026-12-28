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

// The scores of a match, modeled on fzf's. Each matched letter adds to the
// score, and a gap between letters subtracts from it. A letter scores more
// at the start of a word, as a capital after a lowercase letter, or right
// after the previous match. The first letter's bonus counts twice, so where
// a match starts weighs most.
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

// Fuzzy matches text that has the letters of each word of query in order, as
// fzf does. It ignores case unless the query has capitals. Matches at the
// start of words and runs of adjacent letters score best, so "cfg" ranks
// "config/cfg.go" above "config/fig.go".
func Fuzzy(query string) Func { return compile(query).match }

// pattern is a fuzzy query, ready to match texts against.
type pattern struct {
	terms [][]rune
	// fold ignores case when matching. It is set when the query has
	// no capitals.
	fold bool
}

// compile returns the pattern for query. It splits the query into words at
// spaces, and a text must have the letters of every word, in order. A query
// without capitals ignores case, and one with capitals doesn't (smart case).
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
// score is a better match. It appends the byte offset in text of each
// matched letter to pos, in order, and returns pos. An empty pattern matches
// any text with a score of zero.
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
		// Words can match out of order, or match the same letters.
		slices.Sort(pos[start:])
		pos = append(pos[:start], slices.Compact(pos[start:])...)
	}
	return score, pos, true
}

// maxTries is how many starting places are tried when matching a word. It
// limits the cost of a long text that repeats the word's first letter.
const maxTries = 16

// term finds term in text. It tries a match from each place its first letter
// appears, up to [maxTries], and keeps the best. "cfg" in "config/cfg.go"
// therefore matches the file's name rather than letters of "config".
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
			break // no match from here, so none from later places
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
	// If the best match wasn't the last one scored, score it again to get
	// its positions.
	if bestAt != lastBegin {
		begin, end, _ := p.span(text, term, bestAt)
		_, pos = p.score(text, term, begin, end, pos[:start])
	}
	return best, pos, true
}

// span finds term in text[from:]. It finds the first place a match ends,
// then searches back from there for the latest place it can start, so the
// match is as short as it can be.
func (p pattern) span(text string, term []rune, from int) (begin, end int, ok bool) {
	// Search forward for where the first match ends.
	ti := 0
	end = -1
	for i, r := range text[from:] {
		if p.eq(r, term[ti]) {
			ti++
			if ti == len(term) {
				// Use the bytes read from text, because an invalid byte
				// decodes as a rune that encodes to three.
				_, size := utf8.DecodeRuneInString(text[from+i:])
				end = from + i + size
				break
			}
		}
	}
	if end < 0 {
		return 0, 0, false
	}
	// Search back for where the shortest match ending there starts.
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

// score returns the score of the match of term in text[begin:end], and
// appends the byte offsets of its letters to pos.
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
				// The start of a new word begins a new run.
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

// class is the kind of character a rune is, used to find where words start.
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

// bonusOf returns the bonus for a letter of class c that follows one of
// class prev.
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
