// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	open  = key.New("files.open", "open", "enter")
	del   = key.New("files.delete", "delete", "d")
	quit  = key.New("app.quit", "quit", "q").WithWeight(1) // left out last
	noop  = func() tea.Cmd { return nil }
	theme = style.Default()
)

// page returns a list of files with its keys, above bar, inside a node with
// the app's own keys.
func page(bar bloom.Child) bloom.Child {
	files := bloom.Text("README.md").ID("files").Focusable().Keys(key.Do(open, noop), key.Do(del, noop))
	return bloom.Column(bloom.Fill(files), bloom.Fixed(1, bar)).ID("app").Keys(key.Do(quit, noop))
}

// newRoot returns a root with the files focused. It has no focus keys, to
// keep the bar short.
func newRoot() *bloom.Root {
	focus := &bloom.Focus{}
	focus.Set("files")
	return bloom.New(bloom.WithFocus(focus), bloom.WithFocusKeys(bloom.FocusKeyMap{}))
}

// A footer of the keys that work now. They are the bindings on the nodes the
// focus is in: the list's, then the app's. It needs no overlay.
func ExampleNewBar() {
	ui := newRoot()
	bar := help.NewBar(ui).Styles(help.DefaultBarStyles(theme.Scope))

	fmt.Println(lastLine(ui.Render(60, 2, page(bar))))
	// Output:
	// enter open · d delete · q quit
}

// Annotate marks a hint that can't run, and the tooltip says why. In a
// narrow bar, the dimmed hint is left out first, and quit stays the longest
// because it has the highest weight. With no overlay to list the missing
// hints, the bar ends with "…".
func ExampleBar_Annotate() {
	ui := newRoot()
	bar := help.NewBar(ui).Styles(help.DefaultBarStyles(theme.Scope)).Annotate(func(h *help.Hint) {
		if h.ID == "files.delete" {
			h.Status, h.Why = feedback.Denied, "README.md is protected"
		}
	})

	fmt.Println(lastLine(ui.Render(60, 2, page(bar))))
	fmt.Println(lastLine(ui.Render(24, 2, page(bar))))
	// Output:
	// enter open · ⊘ d delete · q quit
	// enter open · q quit · …
}

// With an overlay attached, ? opens it from anywhere. The bar ends with the
// overlay's hint, which reads "more" while other hints are left out.
func ExampleOverlay_Attach() {
	ui := newRoot()
	bar := help.NewBar(ui).Styles(help.DefaultBarStyles(theme.Scope))
	keys := help.NewOverlay(ui)
	layout := keys.Attach(page(bar))

	fmt.Println(lastLine(ui.Render(60, 2, layout)))
	fmt.Println(lastLine(ui.Render(30, 2, layout)))
	// Output:
	// enter open · d delete · q quit · ? help
	// enter open · q quit · ? more
}

// A which-key over the app. It opens once "space" has waited the delay,
// which is zero here, and lists the keys that can come next. One of them,
// "g", opens a group of git keys, named for the start of their IDs. The app
// only has to render the which-key, because the root routes the keys.
func ExampleWhichKey() {
	ui := newRoot()
	which := help.NewWhichKey(ui).Delay(0).Styles(help.WhichKeyStylesFor(theme.Scope, help.Popup))
	app := func() bloom.Child {
		return which.Attach(bloom.Text("main.go").ID("app").Keys(
			key.Do(key.New("files.find", "find file", "space f"), noop),
			key.Do(key.New("git.status", "status", "space g s"), noop),
			key.Do(key.New("git.push", "push", "space g p"), noop),
		))
	}
	press := func(k string) {
		ui.Render(40, 8, app())
		strokes, _ := key.Parse(k)
		ui.Key(strokes[0].Msg())
	}

	press("space")
	fmt.Println(strip(ui.Render(30, 7, app())))
	press("g")
	fmt.Println(strip(ui.Render(30, 7, app())))
	// Output:
	// main.go
	//
	//              ╭─ space ──────╮
	//              │ f  find file │
	//              │ g  +git      │
	//              ╰─ esc cancel ─╯
	//
	// main.go
	//
	//          ╭─ space › g ──────╮
	//          │ p  push          │
	//          │ s  status        │
	//          ╰─ backspace back ─╯
}

// strip returns s without its styles or the spaces at the ends of its lines.
func strip(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}

// lastLine returns the last line of s, without its styles or the spaces at
// its end.
func lastLine(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	return strings.TrimRight(lines[len(lines)-1], " ")
}
