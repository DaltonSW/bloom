// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// show draws c without styles, and trims the spaces at the end of each line.
func show(c bloom.Child, w, h int) string {
	lines := strings.Split(ansi.Strip(bloom.Render(w, h, c)), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

// This moves the cursor of a collection of plain text with one of its keys.
func Example() {
	fruits := collection.New(collection.Strings("apple", "banana", "cherry", "durian"))

	fruits.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown}, nil)
	fmt.Println(fruits.Selected(), fruits.Row(1).Cursor)
	fmt.Println(show(fruits, 20, 4))
	// Output:
	// [] true
	//   apple
	// ▎ banana
	//   cherry
	//   durian
}

// Items can be headings and separators, disabled with a reason, or
// dangerous.
func ExampleItems() {
	menu := collection.New(collection.Items{
		{Text: "File", Inert: true},
		{Key: "open", Text: "Open…"},
		{Key: "save", Text: "Save", Disabled: true, Reason: "nothing changed"},
		{Inert: true},
		{Key: "quit", Text: "Quit", Danger: true},
	})
	fmt.Println(show(menu, 32, 5))
	// Output:
	//   File
	// ▎ Open…
	//   Save  ⊘ nothing changed
	// ───────────────────────────────
	//   Quit
}

// A filter shows the items that match, best first. Matches tells where each
// one matched.
func ExampleModel_Filter() {
	files := collection.New(collection.Strings("config/fig.go", "config/cfg.go", "main.go"))
	files.Filter("cfg")
	for j := range files.Len() {
		r := files.Row(j)
		fmt.Println(r.Item.Text, r.Matches)
	}
	// Output:
	// config/cfg.go [7 8 9]
	// config/fig.go [0 3 5]
}

// Items with children make a tree. Its branches are expanded by key, and
// stay expanded when the items are read again.
func ExampleItem_children() {
	files := collection.Items{
		{Key: "src", Text: "src", Children: collection.Items{
			{Key: "src/main.go", Text: "main.go"},
		}},
		{Key: "go.mod", Text: "go.mod"},
	}
	tree := collection.New(files).SetExpanded("src", true)
	tree.SetSource(files)
	fmt.Println(show(tree, 20, 3))
	// Output:
	// ▎ ▾ src
	//       main.go
	//     go.mod
}

// In a multiple selection, space marks an item, and shift with a move marks
// a range.
func ExampleModel_Selection() {
	m := collection.New(collection.Strings("a", "b", "c", "d")).Selection(collection.SelectMultiple)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, nil)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}, nil)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}, nil)
	fmt.Println(m.Selected())
	// Output: [a b c]
}

// Of makes a source from any values, and Render draws each row's content.
func ExampleOf() {
	type user struct{ id, name, role string }
	users := []user{{"1", "ada", "admin"}, {"2", "grace", "dev"}}
	m := collection.New(collection.Of(users, func(u user) collection.Item {
		return collection.Item{Key: u.id, Text: u.name}
	})).Render(func(r collection.Row) bloom.Child {
		return bloom.Row(
			bloom.Fill(bloom.Text(r.Item.Text).Style(r.TextStyle())),
			bloom.Text(users[r.Index].role).Style(r.Ink.Muted),
		)
	})
	fmt.Println(show(m, 20, 2))
	// Output:
	// ▎ ada        admin
	//   grace        dev
}

// The highlight glides to the row the cursor moves to, rather than going
// there at once.
func ExampleStyles_glide() {
	files := collection.New(collection.Strings("go.mod", "main.go", "README.md")).
		StylesFunc(func(sc style.Scope) collection.Styles {
			st := collection.DefaultStyles(sc)
			st.Glide = sc.Theme().Motion(style.MotionChange)
			return st
		})

	fmt.Println(show(files, 20, 3))
	// Output:
	// ▎ go.mod
	//   main.go
	//   README.md
}
