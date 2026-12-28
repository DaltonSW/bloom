// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"image/color"
	"testing"

	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/x/ansi"
)

func themeAt(d style.Depth) *style.Theme {
	return style.New(style.Derive(style.Colors{
		Bg: color.RGBA{0x1a, 0x1b, 0x26, 0xff},
		Fg: color.RGBA{0xc0, 0xca, 0xf5, 0xff},
	}, d))
}

func TestKbd(t *testing.T) {
	t.Parallel()
	sc := themeAt(style.DepthTrue).On(style.Raised)
	tests := []struct {
		name string
		kbd  Kbd
		want map[string]string
	}{
		{"chips", Chips(sc, style.Idle), map[string]string{
			"ctrl+shift+p": " ctrl+shift+p ",
			"g d":          " g  then  d ",
		}},
		{"brackets", Brackets(sc, style.Idle), map[string]string{
			"ctrl+shift+p": "[ctrl+shift+p]",
			"g d":          "[g] then [d]",
		}},
		{"bare", Bare(sc, style.Idle), map[string]string{
			"ctrl+shift+p": "ctrl+shift+p",
			"g d":          "g d",
		}},
		{"symbols", Chips(sc, style.Idle).WithGlyphs(Symbols), map[string]string{
			"ctrl+shift+p": " ⌃⇧P ",
			"enter":        " ↵ ",
		}},
		{"compact", Bare(sc, style.Idle).WithGlyphs(Compact), map[string]string{
			"ctrl+p":    "^P",
			"alt+x g g": "M-x g g",
		}},
	}
	for _, tt := range tests {
		for k, want := range tt.want {
			if got := ansi.Strip(tt.kbd.Render(k)); got != want {
				t.Errorf("%s: Render(%q) = %q, want %q", tt.name, k, got, want)
			}
		}
	}

	if got := ansi.Strip(Brackets(sc, style.Idle).Keys("up", "k")); got != "[up] / [k]" {
		t.Errorf("Brackets.Keys = %q", got)
	}
	if got := ansi.Strip(Bare(sc, style.Idle).WithGlyphs(Symbols).Keys("up", "k")); got != "↑/k" {
		t.Errorf("Bare.Keys = %q", got)
	}
	b := New("x", "save", "ctrl+s", "f2")
	if got := ansi.Strip(Brackets(sc, style.Idle).Binding(b)); got != "[ctrl+s]" {
		t.Errorf("Binding = %q", got)
	}
	if got := ansi.Strip(Brackets(sc, style.Idle).Binding(b.WithHelp("↑/k"))); got != "[↑/k]" {
		t.Errorf("Binding with help = %q", got)
	}
	if got := Brackets(sc, style.Idle).Binding(New("x", "none")); got != "" {
		t.Errorf("Binding with no keys = %q", got)
	}
}

// TestKbdChipsDegrade checks that keycaps get brackets where their fill
// can't show, so that a key is still recognizable with 16 colors or none.
func TestKbdChipsDegrade(t *testing.T) {
	t.Parallel()
	for _, d := range []style.Depth{style.DepthTrue, style.Depth256, style.Depth16, style.DepthNone} {
		for _, l := range style.Layers() {
			sc := themeAt(d).On(l)
			got := ansi.Strip(Chips(sc, style.Idle).Render("ctrl+s"))
			want := " ctrl+s "
			if d >= style.Depth16 {
				want = "[ctrl+s]"
			}
			if got != want {
				t.Errorf("%v on %v: Chips.Render = %q, want %q", d, l, got, want)
			}
		}
	}
	if got := ansi.Strip(Chips(style.Default().Scope, style.Idle).Render("g")); got != "[g]" {
		t.Errorf("Chips on the default theme = %q, want [g]", got)
	}
}

// TestKbdStates checks that keys show the state of what they're part of, at
// every color depth, without changing the text drawn.
func TestKbdStates(t *testing.T) {
	t.Parallel()
	looks := map[string]func(style.Scope, style.State) Kbd{"chips": Chips, "brackets": Brackets, "bare": Bare}
	for _, d := range []style.Depth{style.DepthTrue, style.Depth16, style.DepthNone} {
		sc := themeAt(d).On(style.Raised)
		for name, look := range looks {
			idle := look(sc, style.Idle).Render("ctrl+s")
			for _, st := range []style.State{style.Hover, style.Focus, style.Disabled} {
				got := look(sc, st).Render("ctrl+s")
				if got == idle {
					t.Errorf("%v %s: %v draws as idle: %q", d, name, st, got)
				}
				if ansi.Strip(got) != ansi.Strip(idle) {
					t.Errorf("%v %s: %v draws %q, idle %q", d, name, st, ansi.Strip(got), ansi.Strip(idle))
				}
			}
		}
	}
}
