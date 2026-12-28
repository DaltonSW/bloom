// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
)

// Source gives a tree the items of one level: how many there are, and each
// of them. The children of an item are a source of their own. Items are read
// only when they're needed, for example those in sight, or every item while
// a filter runs. A source can therefore hold far more than is ever built at
// once.
//
// [Items] is a source of items as they are, [Strings] makes one from plain
// text, and [Of] makes one from any values.
type Source interface {
	// Len returns how many items there are.
	Len() int
	// Item returns item i, for i from 0 to Len()-1.
	Item(i int) Item
}

// Item is an item of a tree. It's a branch if it has children, or has
// children still to be read, and otherwise a leaf.
type Item struct {
	// Key identifies the item. It must be unique in the whole tree, and the
	// same each time the source is read, so that the cursor, the selection
	// and what's expanded stay with the item when the items are replaced. If
	// it's empty, Text is the key.
	Key string
	// Text names the item, in plain text without styles. It shows after the
	// icon, and it's what a filter matches.
	Text string
	// Icon goes before the text, for example to mark what kind of item it
	// is. It is drawn in Tone.
	Icon string
	Tone style.Tone
	// Detail goes after the text in a quieter style, for example how many
	// children a branch has. Hint goes at the right edge of the row, for
	// example a size.
	Detail, Hint string

	// Disabled items show, and the cursor can rest on them, but they can't
	// be activated, selected or moved. Reason says why, and shows in place
	// of the detail.
	Disabled bool
	Reason   string
	// Danger marks an item that does something destructive. Its text is
	// tinted.
	Danger bool

	// Children are the item's children, which make it a branch.
	Children Source
	// Lazy marks a branch whose children aren't known yet, for example a
	// directory that hasn't been read. Expanding it asks the program for
	// them (see [Model.OnLoad]), and it shows that they're loading until
	// [Model.Loaded]. Once they're known, give them as Children.
	Lazy bool
}

// key returns the item's key, which is its Key, or its Text if Key is empty.
func (it *Item) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Text
}

// unread reports whether the item's children still have to be read.
func (it *Item) unread() bool { return it.Lazy && (it.Children == nil || it.Children.Len() == 0) }

// Items is a source of items as they are.
type Items []Item

// Len implements [Source].
func (s Items) Len() int { return len(s) }

// Item implements [Source].
func (s Items) Item(i int) Item { return s[i] }

// Strings returns a source with an item for each of texts. Each text is also
// its item's key.
func Strings(texts ...string) Items {
	out := make(Items, len(texts))
	for i, t := range texts {
		out[i] = Item{Text: t}
	}
	return out
}

// Of returns a source with an item for each of values. It calls item to make
// each one when it's asked for. The values aren't copied, so a change to
// them shows the next time the tree reads them.
func Of[T any](values []T, item func(v T) Item) Source {
	return valueSource[T]{values: values, item: item}
}

type valueSource[T any] struct {
	values []T
	item   func(v T) Item
}

func (s valueSource[T]) Len() int        { return len(s.values) }
func (s valueSource[T]) Item(i int) Item { return s.item(s.values[i]) }

// nodes adapts one level of a tree's source for the collection under it.
type nodes struct{ src Source }

func (n nodes) Len() int {
	if n.src == nil {
		return 0
	}
	return n.src.Len()
}

func (n nodes) Item(i int) collection.Item {
	it := n.src.Item(i)
	out := collection.Item{
		Key: it.Key, Text: it.Text,
		Disabled: it.Disabled, Reason: it.Reason, Danger: it.Danger,
		Branch: it.unread(),
	}
	if it.Children != nil {
		out.Children = nodes{it.Children}
	}
	return out
}

// item returns the tree's item for row i of src, a source of the collection.
func item(src collection.Source, i int) Item {
	if n, ok := src.(nodes); ok {
		return n.src.Item(i)
	}
	return Item{}
}

// walk calls fn with every item of src and their children, depth first. It
// stops when fn returns false, and returns false if it stopped.
func walk(src Source, fn func(it *Item) bool) bool {
	if src == nil {
		return true
	}
	for i := range src.Len() {
		it := src.Item(i)
		if !fn(&it) {
			return false
		}
		if it.Children != nil && !walk(it.Children, fn) {
			return false
		}
	}
	return true
}

// path returns the keys of the ancestors of the item with key k in src,
// outermost first, after those in above. It reports whether the item is in
// src.
func path(src Source, k string, above []string) ([]string, bool) {
	if src == nil {
		return nil, false
	}
	for i := range src.Len() {
		it := src.Item(i)
		if it.key() == k {
			return above, true
		}
		if it.Children != nil {
			if p, ok := path(it.Children, k, append(above, it.key())); ok {
				return p, true
			}
		}
	}
	return nil, false
}
