// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// anagrams are the words shown, one after another.
var anagrams = []string{"listen", "silent", "enlist", "tinsel", "inlets"}

// anagram is a card that shows one of the anagrams. Its letters fly to their
// places in the next word, and light up under the pointer.
type anagram struct {
	st     styles
	word   int
	hover  int // the index of the glyph under the pointer, or -1
	clicks int
}

func (a *anagram) Layout(bloom.Context) bloom.Child {
	word := fig.Text(anagrams[a.word]).
		Font(fonts.Big(), fonts.Small()).
		Paint(a.wordPaint()).
		ID("anagram").
		Animate(anim.Duration(900*time.Millisecond), anim.Ease(anim.Linear)).
		MoveWith(fx.Fly{Seed: 3}).
		OnGlyph(a.glyphHandlers)

	return a.st.card("anagram", bloom.Centered(word)).
		Edge(bloom.Top, bloom.End, bloom.Text(fmt.Sprintf(" %d/%d ", a.word+1, len(anagrams))).Style(a.st.dim)).
		Edge(bloom.Bottom, bloom.End, bloom.Text(fmt.Sprintf(" hover or click a letter · %d clicks ", a.clicks)).Style(a.st.dim))
}

// words returns the list of anagrams, with the one shown highlighted. A
// click on a word shows it.
func (a *anagram) words() bloom.Child {
	chips := make([]bloom.Child, len(anagrams))
	for i, w := range anagrams {
		st := a.st.chip
		if i == a.word {
			st = a.st.chipOn
		}
		chips[i] = bloom.Text(w).Style(st).On(on.Click(func() tea.Cmd {
			a.word = i
			return nil
		}))
	}
	return bloom.Row(chips...).Gap(1)
}

// glyphHandlers returns the handlers of one letter of the anagram. They
// light it up while the pointer is over it, and count clicks on it.
func (a *anagram) glyphHandlers(g fig.Glyph) []on.Handler {
	return []on.Handler{
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				a.hover = g.Index
			case a.hover == g.Index:
				a.hover = -1
			}
			return nil
		}),
		on.Click(func() tea.Cmd {
			a.clicks++
			return nil
		}),
	}
}

// wordPaint returns the paint that colors each letter of the anagram. The
// letter under the pointer is bold, in the body text's color.
func (a *anagram) wordPaint() fig.Paint {
	if a.hover < 0 {
		return a.st.wordPaint
	}
	hover := a.hover
	return fig.PaintFunc(func(f *fig.Figure, c fig.Cell) uv.Style {
		st := a.st.wordPaint.Shade(f, c)
		if c.Glyph == hover {
			st.Fg = a.st.lit
			st.Attrs |= uv.AttrBold
		}
		return st
	})
}
