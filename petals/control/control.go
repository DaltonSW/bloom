// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// What the controls share: how long they say why, how they draw a label in
// parts, with the letter of its key marked, and how they show the focus.

// tipFor is how long why a control can't do what was asked shows: a press
// of a button whose status keeps it from running, or the choice of an
// option that can't be chosen.
const tipFor = 2500 * time.Millisecond

// redrawMsg draws the frame again, as any message does, such as to end a
// button's flash, or stop showing why something can't be done.
type redrawMsg struct{}

// redraw draws the frame again after d, as any message does.
func redraw(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return redrawMsg{} })
}

// part is a run of a label's text, drawn in the label's style, or with
// over drawn onto it, such as the letter of its key. pad is padding, which
// isn't underlined, so a focus or a hover that underlines the label marks
// its text, not a line under the whole control.
type part struct {
	s    string
	over *lipgloss.Style
	pad  bool
}

// render writes p to sb, in base, or over drawn onto base.
func render(sb *strings.Builder, p part, base lipgloss.Style) {
	if p.over != nil {
		base = style.Onto(*p.over, base)
	}
	if p.pad {
		base = base.Underline(false)
	}
	sb.WriteString(base.Render(p.s))
}

// padTo is s with spaces after it, to w cells.
func padTo(s string, w int) string {
	if n := w - ansi.StringWidth(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

// center is s in the middle of w cells of spaces.
func center(s string, w int) string {
	n := w - ansi.StringWidth(s)
	if n <= 0 {
		return s
	}
	return strings.Repeat(" ", n/2) + s + strings.Repeat(" ", n-n/2)
}

// mnemonic is where in a label the letter of a key is, as a button's key
// or an option's.
type mnemonic struct {
	at, end int
	ok      bool
}

// mnemonicIn finds the letter of key k in label, where k is one letter,
// with or without modifiers, and in the label: its first, ignoring case.
func mnemonicIn(label, k string) mnemonic {
	strokes, err := key.Parse(k)
	if err != nil || len(strokes) != 1 {
		return mnemonic{}
	}
	r, n := utf8.DecodeRuneInString(strokes[0].Key)
	if n != len(strokes[0].Key) || !unicode.IsLetter(r) && !unicode.IsDigit(r) {
		return mnemonic{}
	}
	for i, c := range label {
		if unicode.ToLower(c) == unicode.ToLower(r) {
			return mnemonic{at: i, end: i + utf8.RuneLen(c), ok: true}
		}
	}
	return mnemonic{}
}
