// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"bloomfx.dev/petals/internal/match"
	"charm.land/lipgloss/v2"
)

// MatchFunc matches text, appending where it matched to pos as byte offsets
// into it, in order, and reporting whether it matched and how well: higher
// scores are better matches. Every petal that filters matches with one.
type MatchFunc = match.Func

// Matcher compiles a filter's query to match texts with.
type Matcher = match.Matcher

// Fuzzy matches text that has the letters of each word of the query in
// order, ignoring case unless the query has capitals, as fzf does: matches
// at the start of words, and runs of letters together, score best, so
// "cfg" finds "config/cfg.go" before "config/fig.go".
func Fuzzy(query string) MatchFunc { return match.Fuzzy(query) }

// Contains matches text that holds every word of the query, ignoring case
// unless the query has capitals, those it holds earlier first.
func Contains(query string) MatchFunc { return match.Contains(query) }

// Highlight returns text with the letters at pos, byte offsets into it as a
// [MatchFunc] gives them, drawn in matched, and the rest in base.
func Highlight(text string, pos []int, base, matched lipgloss.Style) string {
	return match.Highlight(text, pos, base, matched)
}
