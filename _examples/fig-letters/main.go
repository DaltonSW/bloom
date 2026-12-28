// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command fig-letters animates FIGlet text glyph by glyph, with package fig.
// It has three parts:
//
//   - A title is revealed a letter at a time, from the middle out,
//     with [fig.TextNode.Each].
//   - A clock's digits roll over as the seconds change, with a [fig.Morph].
//     New digits slide in from the top as old ones leave from the bottom,
//     and digits that stay the same do not move.
//   - An anagram's letters fly to their places in the next word, with
//     [fig.TextNode.Animate] and [fx.Fly]. They also light up under the
//     pointer, with [fig.TextNode.OnGlyph] and a [fig.PaintFunc].
//
// Keys: space shows the next anagram, i replays the title, p pauses the
// clock, q quits. The letters of the anagram, and the words under it, can
// also be clicked.
//
// Each key is a binding with an ID, in keys.go, and the footer, a help
// bar, lists them. The styles and paints are made from a bloom/style theme
// in styles.go.
package main

import (
	"fmt"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	bar  *help.Bar // lists the keys, at the bottom

	intro   anim.Value // how much of the title is revealed, from 0 to 1
	clock   clock
	anagram anagram
}

func newModel() *model {
	m := &model{
		st:    newStyles(theme.New(tint.TintDracula, colorprofile.TrueColor)),
		keys:  defaultKeys(),
		intro: anim.NewValue(0, anim.Duration(1800*time.Millisecond), anim.Ease(anim.Linear), anim.FPS(60)),
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	m.bar = help.NewBar(m.ui).Look(help.Chips)
	m.clock = newClock()
	m.clock.setStyles(m.st)
	m.anagram = anagram{st: m.st, hover: -1}
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.ui.Init(), m.intro.Play(0, 1), tick())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg.(type) {
	case tickMsg:
		cmds = append(cmds, tick(), m.clock.advance())
	}
	cmds = append(cmds, anim.Update(msg, &m.intro, &m.clock.morph))
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// handlers returns the handlers that show the next anagram, replay the
// title, pause the clock, and quit.
func (m *model) handlers() []key.Handler {
	return []key.Handler{
		key.Do(m.keys.Next, func() tea.Cmd {
			m.anagram.word = (m.anagram.word + 1) % len(anagrams)
			return nil
		}),
		key.Do(m.keys.Replay, func() tea.Cmd { return m.intro.Play(0, 1) }),
		key.Do(m.keys.Pause, func() tea.Cmd {
			m.clock.paused = !m.clock.paused
			return nil
		}),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// layout places the title over the clock and the anagram card, then the list
// of anagrams, then the keys at the bottom. The app's bindings go on the
// outermost node.
func (m *model) layout() bloom.Child {
	title := fig.Text("letters").
		Font(fonts.Slant(), fonts.Small()).
		Paint(m.st.titlePaint).
		Each(m.intro.Float(), fx.Slide{From: fx.Top}, fx.Fade{}).
		Spread(0.6, fig.Outward)

	return bloom.Column(
		bloom.Centered(title),
		bloom.Centered(bloom.Text("FIGlet text, animated glyph by glyph").Style(m.st.dim)),
		bloom.Row(
			// The clock is not centered, so that its digits stay put when the
			// time gets wider or narrower.
			bloom.Fill(&m.clock),
			bloom.Fill(&m.anagram),
		),
		bloom.Centered(m.anagram.words()),
		bloom.Space(),
		m.bar,
	).Keys(m.handlers()...)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
