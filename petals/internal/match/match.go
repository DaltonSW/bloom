// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package match is how the petals match text to a query, so every petal
// that filters, finds or suggests matches as the others do: the matchers,
// [Fuzzy] and [Contains], and [Highlight], which draws where they matched.
package match

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// Func matches text, appending where it matched to pos as byte offsets into
// it, in order, and reporting whether it matched and how well: higher
// scores are better matches. A miss returns pos as it was given.
type Func func(text string, pos []int) (score int, matched []int, ok bool)

// Matcher compiles a query to match texts with.
type Matcher func(query string) Func

// Contains matches text that holds every word of query, ignoring case
// unless the query has capitals, those it holds earlier first.
func Contains(query string) Func {
	words := strings.Fields(query)
	fold := strings.ToLower(query) == query
	return func(text string, pos []int) (int, []int, bool) {
		start, score := len(pos), 0
		for _, w := range words {
			at, n := index(text, w, fold)
			if at < 0 {
				return 0, pos[:start], false
			}
			score -= at
			// Where the runes the word matched start, in text: folding case
			// can match a rune of another width.
			for i := range text[at : at+n] {
				pos = append(pos, at+i)
			}
		}
		if len(words) > 1 {
			slices.Sort(pos[start:])
			pos = append(pos[:start], slices.Compact(pos[start:])...)
		}
		return score, pos, true
	}
}

// index is where w is in s, ignoring case if fold, and how many bytes of s
// it matched, or -1.
func index(s, w string, fold bool) (at, n int) {
	if !fold {
		if at = strings.Index(s, w); at < 0 {
			return -1, 0
		}
		return at, len(w)
	}
	for i := range s {
		if size, ok := PrefixFold(s[i:], w); ok {
			return i, size
		}
	}
	return -1, 0
}

// HasPrefixFold reports whether s starts with prefix, ignoring case.
func HasPrefixFold(s, prefix string) bool {
	_, ok := PrefixFold(s, prefix)
	return ok
}

// PrefixFold reports whether s starts with prefix, ignoring case, and how
// many bytes of s that is, which can differ from prefix's own.
func PrefixFold(s, prefix string) (int, bool) {
	n := 0
	for _, p := range prefix {
		r, size := utf8.DecodeRuneInString(s[n:])
		if size == 0 || (r != p && unicode.ToLower(r) != unicode.ToLower(p)) {
			return 0, false
		}
		n += size
	}
	return n, true
}

// Highlight returns text with the letters at pos, byte offsets into it as a
// [Func] gives them, drawn in match, and the rest in base. Letters matched
// side by side are drawn as one run.
func Highlight(text string, pos []int, base, match lipgloss.Style) string {
	if len(pos) == 0 {
		return base.Render(text)
	}
	var sb strings.Builder
	at, i := 0, 0
	for i < len(pos) {
		start := pos[i]
		if start < at || start >= len(text) {
			i++
			continue
		}
		end := start
		for i < len(pos) && pos[i] == end && end < len(text) {
			_, size := utf8.DecodeRuneInString(text[end:])
			end += size
			i++
		}
		if start > at {
			sb.WriteString(base.Render(text[at:start]))
		}
		sb.WriteString(match.Render(text[start:end]))
		at = end
	}
	if at < len(text) {
		sb.WriteString(base.Render(text[at:]))
	}
	return sb.String()
}
