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
	quit  = key.New("app.quit", "quit", "q").WithWeight(1) // kept the longest
	noop  = func() tea.Cmd { return nil }
	theme = style.Default()
)

// page is a list of files, with its keys, above bar, inside the app's own
// keys.
func page(bar bloom.Child) bloom.Child {
	files := bloom.Text("README.md").ID("files").Focusable().Keys(key.Do(open, noop), key.Do(del, noop))
	return bloom.Column(bloom.Fill(files), bloom.Fixed(1, bar)).ID("app").Keys(key.Do(quit, noop))
}

// newRoot returns a root with the files focused, and no focus keys, to
// keep the bar short.
func newRoot() *bloom.Root {
	focus := &bloom.Focus{}
	focus.Set("files")
	return bloom.New(bloom.WithFocus(focus), bloom.WithFocusKeys(bloom.FocusKeyMap{}))
}

// A footer of the keys that work now, made from the bindings on the nodes
// the focus is in: the list's, then the app's. It needs no overlay.
func ExampleNewBar() {
	ui := newRoot()
	bar := help.NewBar(ui).Styles(help.DefaultBarStyles(theme.Scope))

	fmt.Println(lastLine(ui.Render(60, 2, page(bar))))
	// Output:
	// enter open · d delete · q quit
}

// Annotated, a hint that can't run is marked, with why in its tooltip.
// Where the bar is narrow, quit, of the highest weight, stays the longest,
// and the dimmed hint goes first. With no overlay to list them, "…" says
// so.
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

// With an overlay attached, ? opens it from anywhere, and the bar ends with
// it, reading "more" where hints are left out.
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

// lastLine returns the last line of s, without its styles or the spaces
// after it.
func lastLine(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	return strings.TrimRight(lines[len(lines)-1], " ")
}
