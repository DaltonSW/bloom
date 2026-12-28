// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom_test

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

var (
	exampleQuit = key.New("example.quit", "quit", "q")
	exampleDown = key.New("example.list.down", "down", "j", "down")
	exampleTop  = key.New("example.list.top", "first", "g g")
)

var _ = key.Register([]key.Binding{exampleQuit, exampleDown, exampleTop})

// Give a node its bindings with Keys. A key goes to the focused node first,
// then to the nodes around it. Root.Bindings lists the bindings, for example
// for help.
func ExampleRoot_Key() {
	var focus bloom.Focus
	ui := bloom.New(bloom.WithFocus(&focus))
	row := 0
	layout := bloom.Column(
		bloom.Text("list").ID("list").Focusable().Keys(
			key.Do(exampleDown, func() tea.Cmd { row++; return nil }),
			key.Do(exampleTop, func() tea.Cmd { row = 0; return nil }),
		),
	).ID("app").Keys(key.Do(exampleQuit, func() tea.Cmd { return tea.Quit }))

	ui.Render(20, 3, layout)
	focus.Set("list")
	for _, k := range []tea.KeyPressMsg{{Code: 'j', Text: "j"}, {Code: 'j', Text: "j"}, {Code: 'g', Text: "g"}} {
		ui.Key(k)
	}
	fmt.Println(row, ui.Pending())
	ui.Key(tea.KeyPressMsg{Code: 'g', Text: "g"})
	fmt.Println(row)

	for _, s := range ui.Bindings() {
		for _, b := range s.Bindings {
			fmt.Printf("%s: %s %s\n", s.ID, b.HelpKey(), b.Label)
		}
	}
	// Output:
	// 2 g
	// 0
	// list: j down
	// list: g g first
	// app: q quit
	// app: tab next
	// app: shift+tab previous
}
