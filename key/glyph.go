// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// Glyphs is how help writes keys.
type Glyphs uint8

const (
	// Text writes keys as they are written: "ctrl+s", "shift+tab", "enter".
	Text Glyphs = iota
	// Symbols writes keys with the symbols printed on keyboards: "⌃S",
	// "⇧⇥", "↵". It needs a font that has them, as most do.
	Symbols
	// Compact writes keys short, in the style of emacs and nano: "^S",
	// "S-tab", "ret".
	Compact
)

// glyphSet is how one of [Glyphs] writes modifiers and named keys.
type glyphSet struct {
	mods  [len(modifiers)]string // by modifiers' order
	names map[string]string
	// upper is the modifiers after which a character is written in upper
	// case, as with ⌃S and ^S.
	upper tea.KeyMod
}

//nolint:goconst // the keys are named as tea names them, once per set.
var glyphSets = [...]glyphSet{
	Text: {},
	Symbols: {
		mods: [...]string{"⌃", "⌥", "⇧", "◆", "✦", "⌘"},
		names: map[string]string{
			"enter": "↵", "tab": "⇥", "esc": "⎋", "backspace": "⌫", "delete": "⌦",
			"up": "↑", "down": "↓", "left": "←", "right": "→",
			"pgup": "⇞", "pgdown": "⇟", "home": "⇱", "end": "⇲", "space": "␣",
		},
		upper: tea.ModCtrl | tea.ModAlt | tea.ModShift | tea.ModMeta | tea.ModHyper | tea.ModSuper,
	},
	Compact: {
		mods: [...]string{"^", "M-", "S-", "m-", "H-", "s-"},
		names: map[string]string{
			"enter": "ret", "esc": "esc", "backspace": "bs", "delete": "del",
			"up": "↑", "down": "↓", "left": "←", "right": "→",
			"pgup": "pgup", "pgdown": "pgdn", "space": "spc", "insert": "ins",
		},
		upper: tea.ModCtrl,
	},
}

// Format writes the key or sequence k, as [Valid] takes it, in glyphs g.
// The keys of a sequence are split by spaces. Text gives k as it is.
func (g Glyphs) Format(k string) string {
	if g == Text || int(g) >= len(glyphSets) {
		return k
	}
	set := &glyphSets[g]
	var sb strings.Builder
	first := true
	for s := range strings.FieldsSeq(k) {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		set.stroke(&sb, s)
	}
	return sb.String()
}

func (set *glyphSet) stroke(sb *strings.Builder, s string) {
	var mods tea.KeyMod
	for {
		j := modifierOf(s)
		if j < 0 {
			break
		}
		sb.WriteString(set.mods[j])
		s = s[len(modifiers[j].prefix):]
		mods |= modifiers[j].mod
	}
	if name, ok := set.names[s]; ok {
		sb.WriteString(name)
		return
	}
	if r, n := utf8.DecodeRuneInString(s); mods&set.upper != 0 && n == len(s) {
		sb.WriteRune(unicode.ToUpper(r))
		return
	}
	sb.WriteString(s)
}
