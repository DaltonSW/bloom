// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package typeahead finds items by typing the start of their text, for the
// petals that list items. Letters typed in quick succession build a prefix
// to find. One letter typed repeatedly steps through the items that start
// with that letter.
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

// Type adds s, typed at now, to the letters typed so far. It starts over if
// the last letter came more than [Timeout] before. It returns the prefix to
// find, as [Buffer.Prefix] does.
//
// It also returns whether to search from the item after the current one,
// rather than from the current one. That is true for the first letter and
// for a repeated letter, which move on. It is false for more letters, which
// narrow the search from where the cursor is.
func (b *Buffer) Type(now time.Time, s string) (prefix string, next bool) {
	b.typed = b.Typed(now) + s
	b.at = now
	prefix = b.Prefix(now)
	return prefix, utf8.RuneCountInString(prefix) == 1
}

// Typed returns the letters typed so far, or "" if at now it's too late for
// the next letter to add to them.
func (b *Buffer) Typed(now time.Time) string {
	if now.Sub(b.at) > Timeout {
		return ""
	}
	return b.typed
}

// Prefix returns the prefix to find at now, which is all the letters typed
// so far. If they are one letter typed repeatedly, it returns that letter
// once, to step through the items that start with it.
func (b *Buffer) Prefix(now time.Time) string {
	rs := []rune(b.Typed(now))
	if len(rs) > 1 && !slices.ContainsFunc(rs[1:], func(r rune) bool { return r != rs[0] }) {
		return string(rs[:1])
	}
	return string(rs)
}

// Find returns the index of the first of n items whose text starts with
// prefix, ignoring case, or -1 if none does. The search begins at start and
// wraps around from the last item to the first. text returns an item's text,
// and false for an item to skip.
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
