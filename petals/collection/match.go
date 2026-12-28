// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"bloomfx.dev/petals/internal/match"
	"charm.land/lipgloss/v2"
)

// MatchFunc matches text against a query. It reports whether the text
// matched and how well, where a higher score is a better match. It appends
// where the text matched to pos, as byte offsets into the text, in order.
// Every petal that filters uses one to match.
type MatchFunc = match.Func

// Matcher compiles a filter's query into a function that matches texts.
type Matcher = match.Matcher

// Fuzzy matches text that has the letters of each word of the query in
// order, as fzf does. It ignores case unless the query has capitals. Matches
// at the start of words and runs of adjacent letters score best, so "cfg"
// finds "config/cfg.go" before "config/fig.go".
func Fuzzy(query string) MatchFunc { return match.Fuzzy(query) }

// Contains matches text that contains every word of the query. It ignores
// case unless the query has capitals. Text that contains the words nearer
// its start scores better.
func Contains(query string) MatchFunc { return match.Contains(query) }

// Highlight returns text with the letters at pos drawn in matched, and the
// others in base. pos holds byte offsets into text, as a [MatchFunc] returns
// them.
func Highlight(text string, pos []int, base, matched lipgloss.Style) string {
	return match.Highlight(text, pos, base, matched)
}
