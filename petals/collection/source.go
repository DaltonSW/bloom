// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

// Source is what a collection shows: a count of items, and each of them.
// Item is called only for the items a collection needs, such as those in
// sight, the one under the cursor, or each of them while it filters, so a
// source can hold far more than it builds at once.
//
// [Items] is a source of items as they are, [Strings] one of plain text, and
// [Of] one of any values.
type Source interface {
	// Len is how many items there are.
	Len() int
	// Item is item i, for i from 0 to Len()-1.
	Item(i int) Item
}

// Item is an item of a collection.
type Item struct {
	// Key identifies the item, unique in the collection, and the same each
	// time the source is read, so the cursor, the selection and what's
	// expanded stay with it as the items are replaced. Empty is its Text.
	Key string
	// Text is the item's text: what it shows unless the collection draws it
	// another way, what a filter matches and typing ahead finds. It is
	// plain text, without styles.
	Text string

	// Disabled items show, and the cursor can rest on them, but they can't
	// be activated or selected. Reason says why, beside the text.
	Disabled bool
	Reason   string
	// Danger marks an item that destroys something.
	Danger bool
	// Inert marks a row that isn't an item, such as a heading, which has
	// text, or a separator, which hasn't: the cursor passes over it, and a
	// filter leaves it out, but for a heading above items it matches (see
	// [Model.FilterHeadings]).
	Inert bool

	// Children are the item's children, which makes it a branch of a tree
	// that can be expanded to show them.
	Children Source
	// Branch makes the item a branch whose children aren't known yet, such
	// as a directory not yet read: it can be expanded, which tells the
	// program to read them (see [ExpandMsg]).
	Branch bool
}

// key is the item's key: its Key, or its Text.
func (it *Item) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Text
}

// branch reports whether the item has children, or may have.
func (it *Item) branch() bool {
	return it.Branch || (it.Children != nil && it.Children.Len() > 0)
}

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
// the collection reads them.
func Of[T any](values []T, item func(v T) Item) Source {
	return valueSource[T]{values: values, item: item}
}

type valueSource[T any] struct {
	values []T
	item   func(v T) Item
}

func (s valueSource[T]) Len() int        { return len(s.values) }
func (s valueSource[T]) Item(i int) Item { return s.item(s.values[i]) }
