// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection/list"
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

// An item can have a detail beside its title, a hint at the right edge, and
// a badge. It can be disabled with a reason, or dangerous. Headings put
// items in groups.
func Example() {
	services := list.New(list.Items{
		list.Heading("Deployed"),
		{Key: "gw", Title: "api-gateway", Detail: "12 replicas", Hint: "v2.4.1"},
		{Key: "router", Title: "apps-router", Hint: "v1.9.0", Badge: "new", Tone: style.Info},
		list.Separator(),
		list.Heading("Staging"),
		{Key: "mock", Title: "api-mock", Disabled: true, Reason: "read-only"},
	})
	fmt.Println(show(services, 40, 6))
	// Output:
	//   Deployed
	// ▎ api-gateway  12 replicas      v2.4.1
	//   apps-router new               v1.9.0
	// ───────────────────────────────────────
	//   Staging
	//   api-mock  ⊘ read-only
}

// The / key opens the filter. It shows the items that match what's typed,
// under the headings of their groups, and says how many match.
func ExampleModel_Filter() {
	fruits := list.New(list.Items{
		list.Heading("Pome"),
		{Title: "apple"},
		{Title: "pear"},
		list.Heading("Stone"),
		{Title: "apricot"},
		{Title: "cherry"},
	})
	fruits.HandleKey(tea.KeyPressMsg{Code: '/', Text: "/"}, nil)
	fruits.HandleKey(tea.KeyPressMsg{Code: 'a', Text: "a"}, nil)
	fruits.HandleKey(tea.KeyPressMsg{Code: 'p', Text: "p"}, nil)
	fmt.Println(fruits.Matched())
	fmt.Println(show(fruits, 24, 5))
	// Output:
	// 2 4
	// / ap              2 of 4
	//   Pome
	// ▎ apple
	//   Stone
	//   apricot
}

// A multiple selection marks items with space, and shows how many.
func ExampleModel_Selection() {
	m := list.New(list.Strings("alpha", "bravo", "charlie")).Title("Pick some").
		Selection(list.SelectMultiple)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, nil)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown}, nil)
	m.HandleKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, nil)
	fmt.Println(m.Selected())
	fmt.Println(show(m, 30, 4))
	// Output:
	// [alpha bravo]
	// Pick some           2 selected
	//   [x] alpha
	// ▎ [x] bravo
	//   [ ] charlie
}

// DetailLines puts each item's detail under its title, wrapped to at most
// the given number of lines.
func ExampleModel_DetailLines() {
	m := list.New(list.Items{
		{Title: "ledger-sync", Detail: "ok · 12 replicas"},
		{Title: "notifier", Detail: "degraded: 3 of 5 replicas ready, 2 crash looping on a missing secret"},
		{Title: "search"},
	}).DetailLines(2)
	fmt.Println(show(m, 30, 6))
	// Output:
	// ▎ ledger-sync
	// ▎ ok · 12 replicas
	//   notifier
	//   degraded: 3 of 5 replicas
	//   ready, 2 crash looping on…
	//   search
}

// Of makes a list from any values.
func ExampleOf() {
	type user struct{ id, name, role string }
	users := []user{{"1", "ada", "admin"}, {"2", "grace", "dev"}}
	m := list.New(list.Of(users, func(u user) list.Item {
		return list.Item{Key: u.id, Title: u.name, Hint: u.role}
	}))
	fmt.Println(show(m, 20, 2))
	// Output:
	// ▎ ada        admin
	//   grace        dev
}

// Render lets the program draw its own rows. These have the list's own
// content inside them, and the row under the cursor is an extra line tall.
func ExampleModel_Render() {
	jobs := list.New(list.Items{
		{Key: "build", Title: "build", Hint: "2m"},
		{Key: "deploy", Title: "deploy", Hint: "queued"},
	})
	jobs.Render(func(r list.Row) bloom.Child {
		mark := "✓ "
		if r.Item.Hint == "queued" {
			mark = "· "
		}
		row := bloom.Row(bloom.Text(mark), bloom.Fill(jobs.Content(r)))
		if !r.Cursor {
			return row
		}
		return bloom.Column(bloom.Fixed(1, row), bloom.Fixed(1, bloom.Text("  logs: 214 lines").Style(r.Ink.Muted)))
	})
	fmt.Println(show(jobs, 24, 3))
	// Output:
	// ▎ ✓ build           2m
	// ▎   logs: 214 lines
	//   · deploy      queued
}
