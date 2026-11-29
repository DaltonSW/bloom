// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key_test

import (
	"fmt"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// KeyMap is a widget's keymap, a struct of bindings with stable IDs.
type KeyMap struct {
	Up, Down, Top key.Binding
}

// DefaultKeyMap returns the widget's default keys.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:   key.New("example.up", "up", "up", "k").WithHelp("↑/k"),
		Down: key.New("example.down", "down", "down", "j").WithHelp("↓/j"),
		Top:  key.New("example.top", "first", "g g", "home"),
	}
}

// Registering the keymap lets a Map rebind it by ID.
var _ = key.Register(DefaultKeyMap())

func ExampleNewMap() {
	km, err := key.NewMap(map[string][]string{
		"example.down": {"ctrl+n"},
		"example.uup":  {"ctrl+p"}, // a typo
	})
	fmt.Println(err)

	down := km.Resolve(DefaultKeyMap().Down)
	fmt.Println(down.Keys, down.Matches(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}))
	// Output:
	// key: unknown binding "example.uup"
	// [ctrl+n] true
}

func ExampleBinding_Match() {
	top := DefaultKeyMap().Top
	g := tea.KeyPressMsg{Code: 'g', Text: "g"}
	fmt.Println(top.Match(g) == key.Partial, top.Match(g, g) == key.Full)
	// Output: true true
}

func ExampleGlyphSet_Format() {
	for _, g := range []key.GlyphSet{key.Text, key.Symbols, key.Compact} {
		fmt.Println(g.Format("ctrl+s"), g.Format("shift+tab"), g.Format("space f"))
	}
	// Output:
	// ctrl+s shift+tab space f
	// ⌃S ⇧⇥ ␣ f
	// ^S S-tab spc f
}

func ExampleParse() {
	strokes, _ := key.Parse("ctrl+shift+p g")
	for _, s := range strokes {
		fmt.Println(s.Mod.Contains(tea.ModCtrl), s.Mod.Contains(tea.ModShift), s.Key)
	}
	// Output:
	// true true p
	// false false g
}

func ExampleKbd() {
	// A widget keeps a Kbd among its styles, built from the scope it draws
	// on. Keys are drawn in the glyphs the program writes them in, which
	// key.SetGlyphs sets for every widget at once.
	sc := style.Default().On(style.Raised)
	kbds := []key.Kbd{key.Brackets(sc, style.Idle), key.Bare(sc, style.Idle), key.Bare(sc, style.Idle).WithGlyphs(key.Symbols)}
	for i := range kbds {
		kbd := &kbds[i]
		fmt.Println(ansi.Strip(kbd.Render("ctrl+s")), ansi.Strip(kbd.Render("g d")), ansi.Strip(kbd.Keys("up", "k")))
	}
	// Output:
	// [ctrl+s] [g] then [d] [up] / [k]
	// ctrl+s g d up/k
	// ⌃S g d ↑/k
}

func ExampleConflicts() {
	km := DefaultKeyMap()
	goTo := key.New("example.goto", "go to line", "g")
	for _, c := range key.Conflicts(km.Up, km.Down, km.Top, goTo, key.New("example.prev", "previous", "k")) {
		fmt.Printf("%q prefix=%v: %s and %s\n", c.Key, c.Prefix, c.Bindings[0].ID, c.Bindings[1].ID)
	}
	// Output:
	// "k" prefix=false: example.up and example.prev
	// "g" prefix=true: example.goto and example.top
}

func ExampleKeys() {
	km, _ := key.NewMap(map[string][]string{"example.up": {"w"}})

	// A widget that matches keys in its Update keeps its keymap as Keys,
	// following the app's keymap.
	keys := key.NewKeys(DefaultKeyMap())
	keys.Use(km)
	fmt.Println(keys.Get().Up.Keys, keys.Get().Down.Keys)

	_ = km.Bind("example.down", "s")
	fmt.Println(keys.Get().Up.Keys, keys.Get().Down.Keys)
	// Output:
	// [w] [down j]
	// [w] [s]
}
