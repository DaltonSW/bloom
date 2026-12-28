// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"slices"
	"strings"
)

// Conflict is a key that more than one binding of a scope has.
type Conflict struct {
	// Key is the key or sequence that the bindings share. For a prefix, it
	// is the shorter one.
	Key string
	// Bindings are the bindings that have Key, in the order they were given.
	// Each has a different ID. For a prefix, a binding on Key itself comes
	// first, and the bindings whose sequences start with Key are included.
	Bindings []Binding
	// Prefix is set when Key is the whole key of one binding and the start
	// of another binding's sequence, such as "g" and "g g". Both bindings
	// work, but the shorter one has to wait for the next key, so it is
	// slower to press. Prefixes are therefore reported separately from a key
	// that is bound twice.
	Prefix bool
}

// Conflicts returns the keys that more than one of bs has. Call it with the
// bindings of one scope, for example so that a rebinding screen can warn
// before saving.
//
// Bindings that share an ID mean the same thing and don't conflict. Bindings
// that aren't enabled don't conflict either. Keys that are bound twice are
// listed before prefixes, each in the order of the first binding involved.
//
// Bindings in different scopes don't conflict, so don't pass them together.
// For example, a list's "g" takes the key before an app's "g g" while the
// list has focus.
func Conflicts(bs ...Binding) []Conflict {
	type bound struct {
		key     string // normalized to single spaces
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

// HandlerConflicts returns the keys that more than one of hs always takes.
// hs are the key handlers of one node. bloom checks every node this way in
// test binaries.
//
// Only bindings made by [Do] without [Handler.When] can conflict. Bindings
// with When can take turns, such as enter to open a file and enter to open a
// folder. A binding made by [Show] takes no keys. A sequence and a binding
// on the start of it don't conflict here.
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
