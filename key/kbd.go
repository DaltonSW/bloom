// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"strings"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Kbd draws keys for people to read, the same way wherever they're shown:
// help, menus, buttons, tooltips, a command palette. Each key press is
// drawn as a keycap ([Chips]), in brackets ([Brackets]), or as bold text
// ([Bare]), in the glyphs the program writes keys in (see [SetGlyphs]):
//
//	chips:     ctrl+shift+p    g  then  d    (on a keycap's fill)
//	brackets: [ctrl+shift+p]  [g] then [d]
//	bare:      ctrl+shift+p    g d           (bold)
//
// A widget that shows keys keeps a Kbd among its styles, built from the
// scope it draws on, so a theme restyles its keys with the rest of it.
type Kbd struct {
	// Key is each key press: a keycap's fill and padding, or bold text.
	Key lipgloss.Style
	// Open and Close are written around each key press, in Bracket, such
	// as "[" and "]".
	Open, Close string
	// Bracket is Open and Close.
	Bracket lipgloss.Style
	// Then is written between the key presses of a sequence, in Sep, such
	// as " then " or " ".
	Then string
	// Or is written between keys that do the same thing, in Sep, such as
	// "/".
	Or string
	// Sep is Then and Or.
	Sep lipgloss.Style

	glyphs *GlyphSet
}

// Chips draws keys as keycaps on sc, in state st: each key press filled
// with a soft, neutral shade, as [style.Scope.Tone] draws it, the
// sequence's keys split by "then". Where the shade can't show, as with 16
// colors or none, the keycaps take brackets instead, as [Brackets] draws
// them, so a key still reads as one.
//
// The state is that of what the keys are part of, such as a hint under the
// pointer or a menu item that can't be used, so the keys match it.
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

// Brackets draws keys on sc, in state st, in quiet brackets, as
// "[ctrl+s]", the sequence's keys split by "then". The keys are drawn as a
// neutral ghost, as [style.Scope.Tone] draws it: body text, shaded under
// the pointer or pressed. See [Chips] for the state.
func Brackets(sc style.Scope, st style.State) Kbd {
	return Kbd{
		Key:  sc.Tone(style.Neutral, style.Ghost, st),
		Open: "[", Close: "]",
		Bracket: sc.Subtle(),
		Then:    " then ", Or: " / ",
		Sep: sc.Subtle(),
	}
}

// Bare draws keys on sc, in state st, as bold text, as "ctrl+s", the
// sequence's keys split by spaces, for where keys are dense, such as a
// footer. Disabled, they're subtle and not bold. See [Chips] for the state.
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

// WithGlyphs returns k writing keys in glyphs g, rather than in those the
// program writes keys in, such as to show every set side by side.
func (k Kbd) WithGlyphs(g GlyphSet) Kbd {
	k.glyphs = &g
	return k
}

// set is the glyphs k writes keys in.
func (k Kbd) set() *GlyphSet {
	if k.glyphs != nil {
		return k.glyphs
	}
	return glyphs()
}

// Render draws the key or sequence keys, as [Valid] takes it, such as
// "ctrl+s" or "g d".
func (k Kbd) Render(keys string) string {
	var sb strings.Builder
	k.render(&sb, k.set(), keys)
	return sb.String()
}

// Keys draws keys that do the same thing, each a key or sequence, split by
// [Kbd.Or], such as "↑/k".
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

// Binding draws b's key as help shows it: its [Binding.Help], as it is, or
// else the first of its keys. It is "" for a binding with neither. See
// [Binding.Glyph] for the key as plain text.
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

// keycap draws one key press, already written in glyphs.
func (k Kbd) keycap(sb *strings.Builder, s string) {
	if k.Open != "" {
		sb.WriteString(k.Bracket.Render(k.Open))
	}
	sb.WriteString(k.Key.Render(s))
	if k.Close != "" {
		sb.WriteString(k.Bracket.Render(k.Close))
	}
}
