// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
)

// Source is what a tree shows at one level: a count of items, and each of
// them, read only as they're needed, such as those in sight, or each of them
// while a filter runs, so a source can hold far more than is ever built at
// once. An item's children are a source of their own.
//
// [Items] is a source of items as they are, [Strings] one of plain text,
// and [Of] one of any values.
type Source interface {
	// Len is how many items there are.
	Len() int
	// Item is item i, for i from 0 to Len()-1.
	Item(i int) Item
}

// Item is an item of a tree: a leaf, or a branch, with children or children
// still to read.
type Item struct {
	// Key identifies the item, unique in the whole tree, and the same each
	// time the source is read, so the cursor, the selection and what's
	// expanded stay with it as the items are replaced. Empty is its Text.
	Key string
	// Text names the item: it's shown after its icon, and it's what a filter
	// matches. It is plain text, without styles.
	Text string
	// Icon goes before the text, such as a mark of what the item is, in
	// Tone.
	Icon string
	Tone style.Tone
	// Detail goes after the text, quieter, such as how many children a
	// branch has; Hint goes at the right edge of the row, such as a size.
	Detail, Hint string

	// Disabled items show, and the cursor can rest on them, but they can't
	// be activated, selected or moved. Reason says why, in place of the
	// detail.
	Disabled bool
	Reason   string
	// Danger marks an item that destroys something: its text is tinted.
	Danger bool

	// Children are the item's children, which make it a branch.
	Children Source
	// Lazy marks a branch whose children aren't known yet, such as a
	// directory not yet read: expanding it asks the program for them (see
	// [Model.OnLoad]), and it shows they're loading until [Model.Loaded].
	// Once they're known, give them as Children.
	Lazy bool
}

// key is the item's key: its Key, or its Text.
func (it *Item) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Text
}

// unread reports whether the item's children are still to be read.
func (it *Item) unread() bool { return it.Lazy && (it.Children == nil || it.Children.Len() == 0) }

// Items is a source of items as they are.
type Items []Item

// Len implements [Source].
func (s Items) Len() int { return len(s) }

// Item implements [Source].
func (s Items) Item(i int) Item { return s[i] }

// Strings returns a source of items of text, each its own key.
func Strings(texts ...string) Items {
	out := make(Items, len(texts))
	for i, t := range texts {
		out[i] = Item{Text: t}
	}
	return out
}

// Of returns a source of values, whose items item makes, as each is asked
// for. The values aren't copied, so a change to them shows the next time
// the tree reads them.
func Of[T any](values []T, item func(v T) Item) Source {
	return valueSource[T]{values: values, item: item}
}

type valueSource[T any] struct {
	values []T
	item   func(v T) Item
}

func (s valueSource[T]) Len() int        { return len(s.values) }
func (s valueSource[T]) Item(i int) Item { return s.item(s.values[i]) }

// nodes is a level of a tree's source as the collection under it reads it.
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

// item is the tree's item of a row of the collection.
func item(src collection.Source, i int) Item {
	if n, ok := src.(nodes); ok {
		return n.src.Item(i)
	}
	return Item{}
}

// walk calls fn with every item of src and their children, depth first,
// until it reports false.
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
// outermost first, and whether it's there.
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
