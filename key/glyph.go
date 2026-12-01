// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"maps"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// Stroke is one key press of a key or sequence, in parts: the modifiers
// held, and the key pressed, as "ctrl+shift+p" is [tea.ModCtrl] and
// [tea.ModShift] with "p".
type Stroke struct {
	// Mod is the modifiers held.
	Mod tea.KeyMod
	// Key is the key pressed, a single character or a key's name, such as
	// "p", "G", "enter" or "space".
	Key string
}

// String writes s as [Valid] takes it, such as "ctrl+shift+p".
func (s Stroke) String() string {
	var sb strings.Builder
	for _, m := range modifiers {
		if s.Mod.Contains(m.mod) {
			sb.WriteString(m.prefix)
		}
	}
	sb.WriteString(s.Key)
	return sb.String()
}

// Msg returns the key press s is, as a terminal sends it, such as to press
// a key from a click: its String is s's, and [Binding.Matches] takes it as
// s.
func (s Stroke) Msg() tea.KeyPressMsg {
	k := tea.KeyPressMsg{Mod: s.Mod}
	text := s.Mod&^tea.ModShift == 0
	if s.Key == spaceKey {
		k.Code = tea.KeySpace
		if s.Mod == 0 {
			k.Text = " "
		}
		return k
	}
	for c, name := range names() {
		if name == s.Key {
			k.Code = c
			return k
		}
	}
	r, n := utf8.DecodeRuneInString(s.Key)
	switch {
	case n == len(s.Key) && n > 0:
		k.Code = r
		if text && unicode.IsPrint(r) {
			k.Text = s.Key
		}
	case n > 0:
		k.Code, k.Text = tea.KeyExtended, s.Key
	}
	return k
}

// Parse splits the key or sequence k, as [Valid] takes it, into its key
// presses, in the order they are pressed: "ctrl+shift+p" is one, "g g" two.
func Parse(k string) ([]Stroke, error) {
	if err := Valid(k); err != nil {
		return nil, err
	}
	out := make([]Stroke, 0, strings.Count(k, " ")+1)
	for s := range strings.FieldsSeq(k) {
		out = append(out, parseStroke(s))
	}
	return out, nil
}

// parseStroke splits one key press into its modifiers and key, taking
// modifiers in any order, so a key that isn't [Valid] still reads.
func parseStroke(s string) Stroke {
	var st Stroke
	for {
		j := modifierOf(s)
		if j < 0 {
			break
		}
		st.Mod |= modifiers[j].mod
		s = s[len(modifiers[j].prefix):]
	}
	st.Key = s
	return st
}

// GlyphSet is how keys are written for people to read: the modifiers and
// named keys as words, as symbols, or in caret notation. [Text], [Symbols]
// and [Compact] are the sets bloom has; an app can make its own, such as to
// write "cmd" for super on macOS.
//
// The program writes keys in one set, from [SetGlyphs], so every widget
// that shows a key changes with it.
type GlyphSet struct {
	// Ctrl, Alt, Shift, Meta, Hyper and Super are written before a key
	// for each modifier held, in that order, such as "ctrl+" or "⌃".
	Ctrl, Alt, Shift, Meta, Hyper, Super string
	// Names are keys written another way, by the name [Valid] takes, such
	// as "enter": "↵". Keys not in it are written as they are.
	Names map[string]string
	// Upper is the modifiers after which a single letter is written in
	// upper case, as in ⌃S and ^S.
	Upper tea.KeyMod
}

//nolint:gochecknoglobals,goconst // the sets are values to pick from; keys are named as tea names them, once per set.
var (
	// Text writes keys as they are written: "ctrl+s", "shift+tab",
	// "enter". It needs nothing of the terminal's font, and is the default.
	Text = GlyphSet{
		Ctrl: "ctrl+", Alt: "alt+", Shift: "shift+",
		Meta: "meta+", Hyper: "hyper+", Super: "super+",
	}

	// Symbols writes keys with the symbols printed on keyboards and in
	// macOS menus: "⌃S", "⇧⇥", "↵". Keys with no symbol common fonts have,
	// such as home and end, and the meta and hyper modifiers, which have no
	// symbol most keyboards share, are written as words.
	//
	// It's for an app to choose, as a terminal can't be asked what its font
	// has: most monospace fonts have these, and most terminals borrow the
	// rest from another font. ⇧ and the arrows are ambiguous in width: a
	// terminal set to draw them two cells wide, as for CJK text, draws them
	// wider than bloom lays them out, which misaligns what follows.
	Symbols = GlyphSet{
		Ctrl: "⌃", Alt: "⌥", Shift: "⇧", Meta: Text.Meta, Hyper: Text.Hyper, Super: "⌘",
		Names: map[string]string{
			"enter": "↵", "tab": "⇥", "esc": "⎋", "backspace": "⌫", "delete": "⌦",
			"up": "↑", "down": "↓", "left": "←", "right": "→",
			"pgup": "⇞", "pgdown": "⇟", "space": "␣",
		},
		Upper: tea.ModCtrl | tea.ModAlt | tea.ModShift | tea.ModSuper,
	}

	// Compact writes keys short, in the caret notation of emacs and nano:
	// "^S", "M-x", "S-tab", "ret".
	Compact = GlyphSet{
		Ctrl: "^", Alt: "M-", Shift: "S-", Meta: "m-", Hyper: "H-", Super: "s-",
		Names: map[string]string{
			"enter": "ret", "esc": "esc", "backspace": "bs", "delete": "del",
			"up": "↑", "down": "↓", "left": "←", "right": "→",
			"pgup": "pgup", "pgdown": "pgdn", "space": "spc", "insert": "ins",
		},
		Upper: tea.ModCtrl,
	}
)

var (
	current atomic.Pointer[GlyphSet]
	// textGlyphs is [Text] as the program writes keys until [SetGlyphs],
	// kept apart so a change to the exported Text doesn't reach it.
	textGlyphs = Text
)

// SetGlyphs sets the glyphs the whole program writes keys in, which every
// widget that shows a key follows from its next frame. It is [Text] by
// default. Pick it for the app, or for the terminal: [Symbols] needs a font
// that has them.
func SetGlyphs(g GlyphSet) {
	g.Names = maps.Clone(g.Names)
	current.Store(&g)
}

// Glyphs returns the glyphs the program writes keys in. See [SetGlyphs].
func Glyphs() GlyphSet {
	g := *glyphs()
	g.Names = maps.Clone(g.Names)
	return g
}

// glyphs is the program's glyphs, to write keys with: unlike [Glyphs], it
// shares their names, which nothing changes once they're set.
func glyphs() *GlyphSet {
	if g := current.Load(); g != nil {
		return g
	}
	return &textGlyphs
}

// Format writes the key or sequence k, as [Valid] takes it, in the glyphs
// the program writes keys in. See [GlyphSet.Format].
func Format(k string) string { return glyphs().Format(k) }

// Format writes the key or sequence k, as [Valid] takes it, in glyphs g.
// The keys of a sequence are split by spaces, as k splits them. Draw keys
// as keycaps or in brackets with [Kbd].
func (s GlyphSet) Format(k string) string {
	var sb strings.Builder
	first := true
	for st := range strings.FieldsSeq(k) {
		if !first {
			sb.WriteByte(' ')
		}
		first = false
		s.stroke(&sb, parseStroke(st))
	}
	return sb.String()
}

// Stroke writes the key press st in glyphs s.
func (s GlyphSet) Stroke(st Stroke) string {
	var sb strings.Builder
	s.stroke(&sb, st)
	return sb.String()
}

func (s GlyphSet) stroke(sb *strings.Builder, st Stroke) {
	mods := [len(modifiers)]string{s.Ctrl, s.Alt, s.Shift, s.Meta, s.Hyper, s.Super}
	for i, m := range modifiers {
		if st.Mod.Contains(m.mod) {
			sb.WriteString(mods[i])
		}
	}
	if name, ok := s.Names[st.Key]; ok {
		sb.WriteString(name)
		return
	}
	if r, n := utf8.DecodeRuneInString(st.Key); st.Mod&s.Upper != 0 && n == len(st.Key) {
		sb.WriteRune(unicode.ToUpper(r))
		return
	}
	sb.WriteString(st.Key)
}
