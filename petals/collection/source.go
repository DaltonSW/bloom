// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

// Source gives a collection its items: how many there are, and each of them.
// Item is called only for the items the collection needs: those in sight,
// the one under the cursor, or every item while it filters. A source can
// therefore hold far more than it builds at once.
//
// [Items] is a source of items as they are, [Strings] makes one from plain
// text, and [Of] makes one from any values.
type Source interface {
	// Len returns how many items there are.
	Len() int
	// Item returns item i, for i from 0 to Len()-1.
	Item(i int) Item
}

// Item is an item of a collection.
type Item struct {
	// Key identifies the item. It must be unique in the collection, and the
	// same each time the source is read, so that the cursor, the selection
	// and what's expanded stay with the item when the items are replaced. If
	// it's empty, Text is the key.
	Key string
	// Text is the item's text, in plain text without styles. It's what a
	// filter matches and typing ahead finds. It's also what the row shows,
	// unless the collection draws rows another way.
	Text string

	// Disabled items show, and the cursor can rest on them, but they can't
	// be activated or selected. Reason says why, and shows beside the text.
	Disabled bool
	Reason   string
	// Danger marks an item that does something destructive.
	Danger bool
	// Inert marks a row that isn't an item. With text it's a heading, and
	// without text it's a separator. The cursor passes over it. A filter
	// leaves it out, except for a heading above items that match (see
	// [Model.FilterHeadings]).
	Inert bool

	// Children are the item's children. An item with children is a branch of
	// a tree, which can be expanded to show them.
	Children Source
	// Branch makes the item a branch whose children aren't known yet, for
	// example a directory that hasn't been read. Expanding it tells the
	// program to read them (see [ExpandMsg]).
	Branch bool
}

// key returns the item's key, which is its Key, or its Text if Key is empty.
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
// them shows the next time the collection reads them.
func Of[T any](values []T, item func(v T) Item) Source {
	return valueSource[T]{values: values, item: item}
}

type valueSource[T any] struct {
	values []T
	item   func(v T) Item
}

func (s valueSource[T]) Len() int        { return len(s.values) }
func (s valueSource[T]) Item(i int) Item { return s.item(s.values[i]) }
