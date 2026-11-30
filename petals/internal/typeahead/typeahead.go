// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package typeahead finds items by typing the start of their text, as the
// petals that list items do: the letters typed in quick succession build a
// prefix to find, and one letter typed over and over steps from one item
// starting with it to the next.
package typeahead

import (
	"slices"
	"time"

	"bloomfx.dev/petals/internal/match"
)

// Timeout is how long a [Buffer] waits for the next letter before it starts
// over.
const Timeout = time.Second

// Buffer is the letters typed so far. Its zero value is empty.
type Buffer struct {
	typed string
	at    time.Time
}

// Type adds s, typed now, starting over if the last letter came more than
// [Timeout] before. It returns the prefix to find, and whether to look
// from the item after the current one, rather than the current one: the
// first letter, and a letter repeated, move on, while more letters narrow
// what's found from where the cursor is.
func (b *Buffer) Type(s string) (prefix string, next bool) {
	now := time.Now()
	if now.Sub(b.at) > Timeout {
		b.typed = ""
	}
	b.at = now
	b.typed += s
	rs := []rune(b.typed)
	switch {
	case len(rs) == 1:
		return b.typed, true
	case !slices.ContainsFunc(rs[1:], func(r rune) bool { return r != rs[0] }):
		return string(rs[:1]), true
	}
	return b.typed, false
}

// Find returns the first of n items, from start and going round from the
// last to the first, whose text starts with prefix, ignoring case, or -1.
// text gives an item's text, and false for an item to pass over.
func Find(n, start int, prefix string, text func(i int) (string, bool)) int {
	if n <= 0 {
		return -1
	}
	start = max(start, 0)
	for d := range n {
		i := (start + d) % n
		if t, ok := text(i); ok && match.HasPrefixFold(t, prefix) {
			return i
		}
	}
	return -1
}
