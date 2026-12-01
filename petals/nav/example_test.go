// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// show draws c, without its styles, trimming the spaces at the ends of its
// lines.
func show(c bloom.Child, w, h int) string {
	lines := strings.Split(ansi.Strip(bloom.Render(w, h, c)), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// Tabs over a page, switched by ] and [, and the digits, wherever the
// focus is.
func Example() {
	pages := nav.NewTabs(
		nav.Tab[string]{Value: "services", Label: "Services"},
		nav.Tab[string]{Value: "deploys", Label: "Deploys", Badge: "3", Tone: style.Warning},
		nav.Tab[string]{Value: "logs", Label: "Logs"},
	).OnChange(func(msg nav.TabMsg[string]) tea.Cmd {
		fmt.Println("showing", msg.Value)
		return nil
	})

	// A program that routes keys itself passes them on; one that routes
	// them with Root.Key needn't.
	pages.Update(tea.KeyPressMsg{Code: ']', Text: "]"})
	pages.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
	fmt.Println(show(pages, 40, 2))
	// Output:
	// showing deploys
	// showing logs
	//  Services  Deploys 3  Logs
	// ─────────────────────━━━━━━─────────────
}

// Every look but those on a border and down a sidebar, with the second tab
// active.
func ExampleTabsStylesFor() {
	sc := style.Default().Scope
	tabs := []nav.Tab[int]{{Value: 1, Label: "Services"}, {Value: 2, Label: "Deploys"}, {Value: 3, Label: "Logs"}}
	for _, look := range []nav.TabsLook{nav.Underline, nav.Pill, nav.CompactPill, nav.Folder, nav.Powerline} {
		t := nav.NewTabs(tabs...).Styles(nav.TabsStylesFor(sc, look, style.Primary)).Select(1)
		fmt.Println(show(t, 36, 3))
	}
	// Output:
	//  Services  Deploys  Logs
	// ──────────━━━━━━━━━─────────────────
	//  Services   Deploys   Logs
	// Services  Deploys  Logs
	//              ╭─────────╮
	//    Services  │ Deploys │  Logs
	// ─────────────╯         ╰────────────
	//  Services   Deploys  Logs
}

// Tabs on a box's border.
func ExampleTabsStylesFor_onBorder() {
	sc := style.Default().Scope
	views := nav.NewTabs(
		nav.Tab[string]{Value: "all", Label: "all"},
		nav.Tab[string]{Value: "kv", Label: "kv"},
		nav.Tab[string]{Value: "pki", Label: "pki"},
	).Styles(nav.TabsStylesFor(sc, nav.OnBorder, style.Primary)).Select(1)
	box := bloom.Box(lipgloss.NewStyle().Border(lipgloss.RoundedBorder()), bloom.Text("kv/app/db")).
		Edge(bloom.Top, bloom.Start, views)
	fmt.Println(show(box, 24, 3))
	// Output:
	// ╭─ all [kv] pki ───────╮
	// │kv/app/db             │
	// ╰──────────────────────╯
}

// Tabs down a sidebar, more than fit in its height.
func ExampleTabsStylesFor_vertical() {
	sc := style.Default().Scope
	settings := nav.NewTabs(
		nav.Tab[string]{Value: "general", Label: "General"},
		nav.Tab[string]{Value: "network", Label: "Network", Badge: "2", Tone: style.Danger},
		nav.Tab[string]{Value: "storage", Label: "Storage"},
		nav.Tab[string]{Value: "billing", Label: "Billing"},
		nav.Tab[string]{Value: "about", Label: "About"},
	).Styles(nav.TabsStylesFor(sc, nav.Vertical, style.Primary))
	fmt.Println(show(settings, 16, 4))
	// Output:
	// ▌ General
	//   Network     2
	//   Storage
	//   ↓ 2
}

// Closable tabs, which the owner removes when asked to close one.
func ExampleTabs_OnClose() {
	files := nav.NewTabs(
		nav.Tab[string]{Value: "main.go", Label: "main.go", Closable: true},
		nav.Tab[string]{Value: "go.mod", Label: "go.mod", Closable: true, Modified: true},
		nav.Tab[string]{Value: "README.md", Label: "README.md", Closable: true},
	)
	files.OnClose(func(msg nav.CloseMsg[string]) tea.Cmd {
		files.Remove(msg.Index)
		return nil
	})
	fmt.Println(show(files, 40, 1))
	files.Update(tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl})
	fmt.Println(show(files, 40, 1))
	// Output:
	//  main.go ×  go.mod ●  README.md ×
	//  go.mod ●  README.md ×
}
