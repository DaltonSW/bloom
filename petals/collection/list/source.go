// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
)

// Source is what a list shows: a count of items, and each of them, read
// only as they're needed, such as those in sight, or each of them while a
// filter runs, so a source can hold far more than is ever built at once.
//
// [Items] is a source of items as they are, [Strings] one of plain text,
// and [Of] one of any values.
type Source interface {
	// Len is how many items there are.
	Len() int
	// Item is item i, for i from 0 to Len()-1.
	Item(i int) Item
}

// Item is a row of a list: an item to move to and pick, or a group's
// [Heading], or a [Separator].
type Item struct {
	// Key identifies the item, unique in the list, and the same each time
	// the source is read, so the cursor and the selection stay with it as
	// the items are replaced. Empty is its Title.
	Key string
	// Title names the item: it's shown first, and it's what a filter
	// matches, and typing ahead finds. It is plain text, without styles.
	Title string
	// Detail describes the item, beside its title, or under it, wrapped, in
	// a list with [Model.DetailLines].
	Detail string
	// Hint goes at the right edge of the row, such as the item's key or a
	// version.
	Hint string
	// Badge is a short label after the title, such as "new", in Tone.
	Badge string
	Tone  style.Tone

	// Disabled items show, and the cursor can rest on them, but they can't
	// be activated or selected. Reason says why, in place of the detail.
	Disabled bool
	Reason   string
	// Danger marks an item that destroys something: its title is tinted.
	Danger bool

	inert bool
}

// Heading returns the heading of a group of items: the items after it, up
// to the next heading or separator. The cursor passes over it, and a filter
// keeps it above the items it matches in its group.
func Heading(title string) Item { return Item{Title: title, inert: true} }

// Separator returns a line between groups of items. The cursor passes
// over it, and a filter leaves it out.
func Separator() Item { return Item{inert: true} }

// Items is a source of items as they are.
type Items []Item

// Len implements [Source].
func (s Items) Len() int { return len(s) }

// Item implements [Source].
func (s Items) Item(i int) Item { return s[i] }

// Strings returns a source of items titled each of titles, each its own
// key.
func Strings(titles ...string) Items {
	out := make(Items, len(titles))
	for i, t := range titles {
		out[i] = Item{Title: t}
	}
	return out
}

// Of returns a source of values, whose items item makes, as each is asked
// for. The values aren't copied, so a change to them shows the next time
// the list reads them.
func Of[T any](values []T, item func(v T) Item) Source {
	return valueSource[T]{values: values, item: item}
}

type valueSource[T any] struct {
	values []T
	item   func(v T) Item
}

func (s valueSource[T]) Len() int        { return len(s.values) }
func (s valueSource[T]) Item(i int) Item { return s.item(s.values[i]) }

// rows is a list's source as the collection under it reads it.
type rows struct{ src Source }

func (r rows) Len() int {
	if r.src == nil {
		return 0
	}
	return r.src.Len()
}

func (r rows) Item(i int) collection.Item {
	it := r.src.Item(i)
	return collection.Item{
		Key: it.Key, Text: it.Title,
		Disabled: it.Disabled, Reason: it.Reason, Danger: it.Danger, Inert: it.inert,
	}
}
