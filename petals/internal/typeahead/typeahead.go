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
	"unicode/utf8"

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

// Type adds s, typed at now, starting over if the last letter came more
// than [Timeout] before. It returns the prefix to find, as [Buffer.Prefix]
// does, and whether to look from the item after the current one, rather
// than the current one: the first letter, and a letter repeated, move on,
// while more letters narrow what's found from where the cursor is.
func (b *Buffer) Type(now time.Time, s string) (prefix string, next bool) {
	b.typed = b.Typed(now) + s
	b.at = now
	prefix = b.Prefix(now)
	return prefix, utf8.RuneCountInString(prefix) == 1
}

// Typed returns the letters typed, at now, while the next still adds to
// them, or "".
func (b *Buffer) Typed(now time.Time) string {
	if now.Sub(b.at) > Timeout {
		return ""
	}
	return b.typed
}

// Prefix returns what the letters typed find, at now: all of them, or the
// first where it's one letter typed over and over, to step through the
// items starting with it.
func (b *Buffer) Prefix(now time.Time) string {
	rs := []rune(b.Typed(now))
	if len(rs) > 1 && !slices.ContainsFunc(rs[1:], func(r rune) bool { return r != rs[0] }) {
		return string(rs[:1])
	}
	return string(rs)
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
