// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette_test

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/nav/palette"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	save    = key.New("file.save", "save", "ctrl+s")
	sidebar = key.New("view.sidebar", "toggle sidebar", "ctrl+b")
	quit    = key.New("app.quit", "quit", "q")
	// sc has the terminal's 16 colors and no motion, so the palette opens
	// at once.
	sc = style.New(style.Derive(style.Colors{}, style.Depth16), style.WithMotion(anim.Off)).Scope
)

// app returns the layout of an app with a few keys of its own, with the
// palette p over it.
func app(p *palette.Model, ran *string) bloom.Child {
	do := func(name string) func() tea.Cmd {
		return func() tea.Cmd { *ran = name; return nil }
	}
	page := bloom.Text("notes").Keys(
		key.Do(save, do("save")), key.Do(sidebar, do("sidebar")), key.Do(quit, do("quit")),
	)
	return p.Attach(page)
}

// typing presses each of keys, which are characters or the names "enter" and
// "down". It draws the frame after each, as a program does.
func typing(ui *bloom.Root, layout func() bloom.Child, keys ...string) {
	for _, k := range keys {
		code, _ := utf8.DecodeRuneInString(k)
		msg := tea.KeyPressMsg{Code: code, Text: k}
		switch k {
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "down":
			msg = tea.KeyPressMsg{Code: tea.KeyDown}
		}
		cmd, _ := ui.Key(msg)
		ui.Render(60, 18, layout())
		if cmd != nil {
			ui.Update(cmd())
		}
	}
}

// show prints the frame without its styles or the spaces at the ends of
// its lines.
func show(s string) {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	fmt.Println(strings.TrimRight(strings.Join(lines, "\n"), "\n"))
}

// The : key opens the palette over the app. It lists the actions that work,
// each with its key. Typing narrows them, and enter runs the best match once
// the palette has closed.
func ExampleNew() {
	ui := bloom.New()
	p := palette.New(ui).Styles(palette.DefaultStyles(sc))
	var ran string
	layout := func() bloom.Child { return app(p, &ran) }
	ui.Render(60, 18, layout())

	typing(ui, layout, ":")
	show(ui.Render(60, 18, layout()))
	typing(ui, layout, "s", "b")
	show(ui.Render(60, 18, layout()))
	typing(ui, layout, "enter")
	fmt.Println("ran:", ran, "open:", p.IsOpen())
	// Output:
	// notes
	//
	//  ╭────────────────────────────────────────────────────────╮
	//  │  Commands                                              │
	//  │ ────────────────────────────────────────────────────── │
	//  │ › Search commands                                      │
	//  │                                                        │
	//  │   Actions                                              │
	//  │ › Save  File                                  ctrl+s   │
	//  │   Toggle sidebar  View                        ctrl+b   │
	//  │   Quit  App                                        q   │
	//  │                                                        │
	//  │ ────────────────────────────────────────────────────── │
	//  │ ↑↓ select   enter run   tab complete   esc close       │
	//  ╰────────────────────────────────────────────────────────╯
	// notes
	//
	//  ╭────────────────────────────────────────────────────────╮
	//  │  Commands                                              │
	//  │ ────────────────────────────────────────────────────── │
	//  │ › sb                                                ×  │
	//  │                                                        │
	//  │   Actions                                              │
	//  │ › Toggle sidebar  View                        ctrl+b   │
	//  │                                                        │
	//  │ ────────────────────────────────────────────────────── │
	//  │ ↑↓ select   enter run   tab complete   esc clear       │
	//  ╰────────────────────────────────────────────────────────╯
	// ran: sidebar open: false
}

// A command can open a page in place of the first one, such as a list of
// themes. The theme in use is checked and under the cursor. Each theme is
// tried on while the cursor rests on it, and the change is reverted if none
// is picked.
func ExampleCommand_Page() {
	theme, shown := "Dark", "Dark"
	themes := func() palette.Page {
		var cmds []palette.Command
		for _, name := range []string{"Light", "Dark", "Dusk"} {
			cmds = append(cmds, palette.Command{
				ID: "theme." + name, Title: name, Current: name == theme,
				Preview: func() tea.Cmd { shown = name; return nil },
				Run:     func() tea.Cmd { theme = name; return nil },
			})
		}
		return palette.Page{
			Title: "Theme", Placeholder: "Pick a theme", Commands: cmds,
			Revert: func() tea.Cmd { shown = theme; return nil },
		}
	}

	ui := bloom.New()
	p := palette.New(ui).Styles(palette.DefaultStyles(sc)).Keymap(false).Commands(
		palette.Command{ID: "app.theme", Title: "Theme", Group: "Preferences", Page: themes},
	)
	var ran string
	layout := func() bloom.Child { return app(p, &ran) }
	ui.Render(60, 18, layout())

	typing(ui, layout, ":", "enter", "down")
	show(ui.Render(60, 18, layout()))
	fmt.Println("shown:", shown)
	p.Back()
	fmt.Println("page:", p.Page(), "shown:", shown)
	// Output:
	// notes
	//
	//  ╭────────────────────────────────────────────────────────╮
	//  │ Commands ›  Theme                                      │
	//  │ ────────────────────────────────────────────────────── │
	//  │ › Pick a theme                                         │
	//  │                                                        │
	//  │     Light                                              │
	//  │   ● Dark                                               │
	//  │ ›   Dusk                                               │
	//  │                                                        │
	//  │ ────────────────────────────────────────────────────── │
	//  │ ↑↓ select   enter run   tab complete   esc back        │
	//  ╰────────────────────────────────────────────────────────╯
	// shown: Dusk
	// page:  shown: Dark
}

// A mode is a page that opens when its prefix is typed, such as @ to go to a
// note. What's typed after the prefix is matched to its commands.
func ExampleModel_Mode() {
	ui := bloom.New()
	p := palette.New(ui).Styles(palette.DefaultStyles(sc)).Mode("@", "go to", func() palette.Page {
		var cmds []palette.Command
		for _, name := range []string{"README.md", "release.md", "todo.md"} {
			cmds = append(cmds, palette.Command{ID: name, Title: name})
		}
		return palette.Page{Title: "Go to", Placeholder: "Go to a note", Commands: cmds}
	})
	var ran string
	layout := func() bloom.Child { return app(p, &ran) }
	ui.Render(60, 18, layout())

	typing(ui, layout, ":", "@", "r", "e")
	show(ui.Render(60, 18, layout()))
	fmt.Printf("page: %s, query: %s\n", p.Page(), p.Query())
	// Output:
	// notes
	//
	//  ╭────────────────────────────────────────────────────────╮
	//  │  Commands                                              │
	//  │                                                        │
	//  │  All  @ Go to                                          │
	//  │ ────────────────────────────────────────────────────── │
	//  │ @ reADME.md                                         ×  │
	//  │                                                        │
	//  │ › README.md                                            │
	//  │   release.md                                           │
	//  │                                                        │
	//  │ ────────────────────────────────────────────────────── │
	//  │ ↑↓ select   enter run   tab complete   esc clear       │
	//  ╰────────────────────────────────────────────────────────╯
	// page: Go to, query: re
}
