// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"cmp"
	"slices"
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	tea "charm.land/bubbletea/v2"
)

// Order is the order that glyphs start animating in. Set it
// with [TextNode.Spread].
type Order uint64

const (
	// Forward starts glyphs from the first to the last.
	Forward Order = iota
	// Backward starts glyphs from the last to the first.
	Backward
	// Outward starts glyphs from the middle out to both ends.
	Outward
	// Inward starts glyphs from both ends in to the middle.
	Inward
)

// Random starts glyphs in a random order. The order is always the same for
// the same seed.
func Random(seed uint32) Order { return Order(uint64(seed)<<8 | 0xff) }

var orderNames = [...]string{"forward", "backward", "outward", "inward"}

// String returns the order's name, such as "outward". For an order made by
// [Random], it is "random" with the seed, such as "random(7)".
func (o Order) String() string {
	if o < Order(len(orderNames)) {
		return orderNames[o]
	}
	if seed := uint32(o >> 8); o == Random(seed) { //nolint:gosec // compared with the whole of it.
		return "random(" + strconv.FormatUint(uint64(seed), 10) + ")"
	}
	return "order(" + strconv.FormatUint(uint64(o), 10) + ")"
}

// ranks returns when each of n parts starts, as its place in the order.
// Parts that start together have the same rank.
func (o Order) ranks(n int) []int {
	out := make([]int, n)
	mid := float64(n-1) / 2
	for i := range out {
		switch o {
		case Forward:
			out[i] = i
		case Backward:
			out[i] = n - 1 - i
		case Outward, Inward:
			// Rank by distance from the middle, so that both halves
			// move together.
			d := int(abs(float64(i)-mid) * 2)
			if o == Inward {
				d = n - 1 - d
			}
			out[i] = d
		}
	}
	if o <= Inward {
		return out
	}
	// Shuffle 0..n-1 by sorting the parts by a hash of their index and the
	// seed. Each part's rank is its place in the sorted order.
	seed := uint64(o >> 8)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(hash(uint64(a), seed), hash(uint64(b), seed)), cmp.Compare(a, b)) //nolint:gosec // indexes are never negative.
	})
	for r, i := range order {
		out[i] = r
	}
	return out
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func hash(x, seed uint64) uint64 {
	h := x*0x9e3779b97f4a7c15 ^ seed*0xc2b2ae3d27d4eb4f
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	return h
}

// Keying is how glyphs are matched between the text before and after a
// change. Matched glyphs are treated as the same glyph, which moves if its
// place changed.
type Keying uint8

const (
	// ByOccurrence matches the nth of each character to the nth of the same
	// character. Changing "listen" to "silent" moves every letter. It
	// suits words.
	ByOccurrence Keying = iota
	// ByPosition matches characters at the same index in the text, if they
	// are the same character. Changing "12:59" to "13:00" keeps the "1" and
	// the ":", and replaces the other characters. It suits numbers
	// and clocks.
	ByPosition
)

var keyingNames = [...]string{"occurrence", "position"}

// String returns the keying's name, such as "position".
func (k Keying) String() string {
	if int(k) < len(keyingNames) {
		return keyingNames[k]
	}
	return "keying(" + strconv.Itoa(int(k)) + ")"
}

// glyphKey identifies a glyph across changes to the text. n is the glyph's
// index, or how many of the same character came before it, depending on
// the [Keying].
type glyphKey struct {
	r rune
	n int
}

// keys returns the key of each glyph in f, using the node's [Keying].
func (n TextNode) keys(f *Figure) []glyphKey {
	keys := make([]glyphKey, len(f.glyphs))
	seen := map[rune]int{}
	for i, g := range f.glyphs {
		if n.keying == ByPosition {
			keys[i] = glyphKey{r: g.Rune, n: i}
			continue
		}
		keys[i] = glyphKey{r: g.Rune, n: seen[g.Rune]}
		seen[g.Rune]++
	}
	return keys
}

// Morph is text that animates its glyphs when it changes:
//
//   - Glyphs that leave the text are drawn where they were, and go out with
//     the effects of [TextNode.Leave].
//   - Glyphs that join the text come in with the effects
//     of [TextNode.Enter].
//   - Glyphs in both texts move to their new places. They glide there if
//     [TextNode.Animate] is set.
//
// Keep a Morph in the model, pass it messages, and draw [Morph.Text]:
//
//	m.clock = fig.NewMorph("12:59", anim.Duration(400*time.Millisecond))
//	cmd := m.clock.Set("13:00")
//	// in View:
//	m.clock.Text().Font(fonts.Big()).Key(fig.ByPosition).ID("clock").Animate()
//
// Setting new text while a change is still animating starts a new change,
// from the text that was set last.
type Morph struct {
	text, prev string
	v          anim.Value
}

// NewMorph returns a Morph showing text. Changes are animated with opts,
// which have the same defaults as in [anim.NewValue].
func NewMorph(text string, opts ...anim.Option) Morph {
	return Morph{text: text, v: anim.NewValue(1, opts...)}
}

// Set changes the text and starts animating from the current text to the new
// one. Setting the same text again does nothing.
func (m *Morph) Set(text string) tea.Cmd {
	if text == m.text {
		return nil
	}
	m.prev, m.text = m.text, text
	return m.v.Play(0, 1)
}

// Update advances the animation. It implements [anim.Animation].
func (m *Morph) Update(msg tea.Msg) tea.Cmd { return m.v.Update(msg) }

// Animating reports whether a change is still animating.
func (m *Morph) Animating() bool { return m.v.Animating() }

// Current returns the text that was set last, even while the change to it is
// still animating.
func (m *Morph) Current() string { return m.text }

// Text returns a node showing the text, in the middle of a change if one
// is animating.
func (m *Morph) Text() TextNode {
	n := Text(m.text)
	n.morph = &morphState{prev: m.prev, t: min(max(m.v.Float(), 0), 1)}
	return n
}

type morphState struct {
	prev string
	t    float64
}

func (s *morphState) moving() bool { return s.t < 1 }

// morphed draws the change of text from old to f, which are laid out with
// the same options. Glyphs are matched by their keys. While the change runs,
// merged characters are shown only between glyphs that are at rest.
func (n TextNode) morphed(f, old *Figure) bloom.Child {
	nowKeys, oldKeys := n.keys(f), n.keys(old)
	oldAt := make(map[glyphKey]int, len(oldKeys))
	for i, k := range oldKeys {
		oldAt[k] = i
	}
	enter, leave := orFade(n.enter), orFade(n.leave)
	t := n.morph.t

	// A glyph that was in the text before has a progress of -1. A glyph that
	// is entering has its own progress.
	progress := n.stagger(f, t, func(i int) bool {
		_, was := oldAt[nowKeys[i]]
		return !was
	})
	// A glyph is at rest once it has entered. A glyph that was there before
	// is at rest if it is in the same place as before.
	rest := n.restFor(f, func(i int) bool {
		if progress[i] >= 0 {
			return progress[i] >= 1
		}
		return old.marks[oldAt[nowKeys[i]]].at(f.marks[i])
	})

	var layers []bloom.LayerNode
	for _, i := range f.order() {
		effects, gt := []fx.Effect(nil), 1.0
		if progress[i] >= 0 {
			effects, gt = enter, progress[i]
		}
		if l, ok := n.layer(f, i, rest[i], nowKeys[i], gt, effects); ok {
			layers = append(layers, l)
		}
	}
	inNow := make(map[glyphKey]bool, len(nowKeys))
	for _, k := range nowKeys {
		inNow[k] = true
	}
	leaving := n.stagger(old, t, func(i int) bool { return !inNow[oldKeys[i]] })
	for _, i := range old.order() {
		if leaving[i] < 0 {
			continue
		}
		if l, ok := n.layer(old, i, false, oldKeys[i], 1-leaving[i], leave); ok {
			layers = append(layers, l)
		}
	}
	w, h := f.Size()
	ow, oh := old.Size()
	return bloom.Overlay(blankBlock(max(w, ow), max(h, oh)), layers...)
}

func orFade(effects []fx.Effect) []fx.Effect {
	if len(effects) == 0 {
		return []fx.Effect{fx.Fade{}}
	}
	return effects
}
