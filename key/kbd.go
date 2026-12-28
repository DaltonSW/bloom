// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"strings"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Kbd draws keys for people to read. Use it wherever keys are shown, such as
// in help, menus, buttons, tooltips, or a command palette, so that they all
// look the same. Each key press is drawn as a keycap ([Chips]), in brackets
// ([Brackets]), or as bold text ([Bare]). Keys are written in the program's
// glyphs (see [SetGlyphs]):
//
//	chips:     ctrl+shift+p    g  then  d    (on a keycap's fill)
//	brackets: [ctrl+shift+p]  [g] then [d]
//	bare:      ctrl+shift+p    g d           (bold)
//
// A widget that shows keys keeps a Kbd among its styles. It builds the Kbd
// from the scope it draws on, so that a theme changes the look of its
// keys too.
type Kbd struct {
	// Key is the style of each key press: a keycap's fill and padding, or
	// bold text.
	Key lipgloss.Style
	// Open and Close are written around each key press, in the Bracket
	// style, such as "[" and "]".
	Open, Close string
	// Bracket is the style of Open and Close.
	Bracket lipgloss.Style
	// Then is written between the key presses of a sequence, in the Sep
	// style, such as " then " or " ".
	Then string
	// Or is written between keys that do the same thing, in the Sep style,
	// such as "/".
	Or string
	// Sep is the style of Then and Or.
	Sep lipgloss.Style

	glyphs *GlyphSet
}

// Chips returns a Kbd that draws keys as keycaps on sc, in state st. Each
// key press is filled with a soft, neutral shade from [style.Scope.Tone].
// The keys of a sequence are separated by "then".
//
// The shade can't show with 16 colors or none. Chips then returns the same
// as [Brackets], so that a key is still recognizable.
//
// st is the state of whatever the keys are part of, so that the keys match
// it. Examples are a hint under the pointer and a menu item that can't
// be used.
func Chips(sc style.Scope, st style.State) Kbd {
	if !sc.SoftShaded(style.Neutral, st) {
		return Brackets(sc, st)
	}
	return Kbd{
		Key:  sc.Tone(style.Neutral, style.Soft, st).Bold(false).Padding(0, 1),
		Then: " then ", Or: " / ",
		Sep: sc.Subtle(),
	}
}

// Brackets returns a Kbd that draws keys on sc in subtle brackets, such as
// "[ctrl+s]". The keys of a sequence are separated by "then". Keys are drawn
// in the neutral ghost style of [style.Scope.Tone], which is body text that
// gets a shade when hovered or pressed. See [Chips] for the state st.
func Brackets(sc style.Scope, st style.State) Kbd {
	return Kbd{
		Key:  sc.Tone(style.Neutral, style.Ghost, st),
		Open: "[", Close: "]",
		Bracket: sc.Subtle(),
		Then:    " then ", Or: " / ",
		Sep: sc.Subtle(),
	}
}

// Bare returns a Kbd that draws keys on sc as bold text, such as "ctrl+s".
// The keys of a sequence are separated by spaces. Use it where many keys are
// shown close together, such as in a footer. Disabled keys are subtle and
// not bold. See [Chips] for the state st.
func Bare(sc style.Scope, st style.State) Kbd {
	key := sc.Tone(style.Neutral, style.Ghost, st)
	if !st.Has(style.Disabled) {
		key = key.Bold(true)
	}
	return Kbd{
		Key:  key,
		Then: " ", Or: "/",
		Sep: sc.Subtle(),
	}
}

// WithGlyphs returns k with keys written in g instead of the program's
// glyphs. Use it, for example, to show every set side by side.
func (k Kbd) WithGlyphs(g GlyphSet) Kbd {
	k.glyphs = &g
	return k
}

// set returns the glyphs that k writes keys in.
func (k Kbd) set() *GlyphSet {
	if k.glyphs != nil {
		return k.glyphs
	}
	return glyphs()
}

// Render draws keys, which is one key or sequence such as "ctrl+s" or "g d",
// in the form that [Valid] accepts.
func (k Kbd) Render(keys string) string {
	var sb strings.Builder
	k.render(&sb, k.set(), keys)
	return sb.String()
}

// Keys draws several keys that do the same thing, such as "↑/k". Each of
// keys is a key or sequence. They are separated by [Kbd.Or].
func (k Kbd) Keys(keys ...string) string {
	g := k.set()
	var sb strings.Builder
	for i, ks := range keys {
		if i > 0 {
			sb.WriteString(k.Sep.Render(k.Or))
		}
		k.render(&sb, g, ks)
	}
	return sb.String()
}

// Binding draws b's key as help shows it. It draws [Binding.Help] as
// written, or else the first of b's keys. It returns "" if b has neither. To
// get the key as plain text, use [Binding.Glyph].
func (k Kbd) Binding(b Binding) string {
	if b.Help != "" {
		var sb strings.Builder
		k.keycap(&sb, b.Help)
		return sb.String()
	}
	if len(b.Keys) == 0 {
		return ""
	}
	return k.Render(b.Keys[0])
}

func (k Kbd) render(sb *strings.Builder, g *GlyphSet, keys string) {
	first := true
	for s := range strings.FieldsSeq(keys) {
		if !first {
			sb.WriteString(k.Sep.Render(k.Then))
		}
		first = false
		k.keycap(sb, g.Stroke(parseStroke(s)))
	}
}

// keycap draws one key press. s is already written in glyphs.
func (k Kbd) keycap(sb *strings.Builder, s string) {
	if k.Open != "" {
		sb.WriteString(k.Bracket.Render(k.Open))
	}
	sb.WriteString(k.Key.Render(s))
	if k.Close != "" {
		sb.WriteString(k.Bracket.Render(k.Close))
	}
}
