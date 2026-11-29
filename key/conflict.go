// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"slices"
	"strings"
)

// Conflict is a key that more than one binding of a scope is on.
type Conflict struct {
	// Key is the key or sequence the bindings share, or for a prefix, the
	// shorter one.
	Key string
	// Bindings are those on Key, in the order they were given, each with
	// its own ID.
	Bindings []Binding
	// Prefix is set when Key is the whole of one binding's key and the start
	// of another's sequence, as "g" and "g g" are. That works, the shorter
	// one waiting for the next key, but is slower to press, so it is
	// reported apart from a key bound twice.
	Prefix bool
}

// Conflicts returns the keys that more than one of bs are on, as for the
// bindings of one scope, which a rebinding screen can warn about before
// saving. Bindings that share an ID mean the same thing and don't conflict,
// nor do those that are not enabled. A key bound twice is listed before the
// prefixes, each in the order of the first binding on it.
//
// Bindings in different scopes, such as a list's "g" and an app's "g g",
// don't conflict: the inner one takes the key while it has focus.
func Conflicts(bs ...Binding) []Conflict {
	type bound struct {
		key     string // normalized, single spaces
		strokes []string
		b       int
	}
	var all []bound
	for i, b := range bs {
		if !b.Enabled() {
			continue
		}
		for _, k := range b.Keys {
			s := strings.Fields(k)
			if len(s) > 0 {
				all = append(all, bound{key: strings.Join(s, " "), strokes: s, b: i})
			}
		}
	}

	var out []Conflict
	add := func(k string, prefix bool, i, j int) {
		for c := range out {
			if out[c].Key == k && out[c].Prefix == prefix {
				for _, n := range [...]int{i, j} {
					if !slices.ContainsFunc(out[c].Bindings, func(o Binding) bool { return o.ID == bs[n].ID }) {
						out[c].Bindings = append(out[c].Bindings, bs[n])
					}
				}
				return
			}
		}
		out = append(out, Conflict{Key: k, Bindings: []Binding{bs[i], bs[j]}, Prefix: prefix})
	}
	for _, prefix := range []bool{false, true} {
		for x := range all {
			for y := x + 1; y < len(all); y++ {
				a, b := all[x], all[y]
				if bs[a.b].ID == bs[b.b].ID {
					continue
				}
				switch {
				case !prefix && a.key == b.key:
					add(a.key, false, a.b, b.b)
				case prefix && len(a.strokes) < len(b.strokes) && slices.Equal(a.strokes, b.strokes[:len(a.strokes)]):
					add(a.key, true, a.b, b.b)
				case prefix && len(b.strokes) < len(a.strokes) && slices.Equal(b.strokes, a.strokes[:len(b.strokes)]):
					add(b.key, true, b.b, a.b)
				}
			}
		}
	}
	return out
}

// HandlerConflicts returns the keys that more than one of hs, the key
// handlers of one node, always takes: bindings made by [Do] without
// [Handler.When] that share a key, other than a sequence and a binding on
// its start. Bindings with When, such as enter to open a file and enter to
// open a folder, can take turns, and one made by [Show] takes no keys.
// bloom checks every node's in test binaries.
func HandlerConflicts(hs ...Handler) []Conflict {
	var bs []Binding
	for _, h := range hs {
		if b, ok := h.Binding(); ok && h.when == nil && !h.Shows() {
			bs = append(bs, b)
		}
	}
	var out []Conflict
	for _, c := range Conflicts(bs...) {
		if !c.Prefix {
			out = append(out, c)
		}
	}
	return out
}
