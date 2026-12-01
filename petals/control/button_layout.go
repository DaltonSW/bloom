// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bloomfx.dev/petals/feedback"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// part is a run of the face's text, drawn in the face's style, or with
// over drawn onto it. pad is the face's padding, which isn't underlined,
// so a focus or a hover that underlines the face marks its text, not a
// line under the whole button.
type part struct {
	s    string
	over *lipgloss.Style
	pad  bool
}

// Layout implements [bloom.Child]: the face, between its brackets, with
// its key after it, in a box, one line tall unless the box has a frame, at
// its own size however much room it's given. It doesn't change the button;
// the handlers it makes do, when they run.
func (b *Button) Layout(bloom.Context) bloom.Child {
	st := b.st()
	sk := b.shortcut.Get()
	m := b.mnemonicAt(sk)
	k := ""
	if sk.Enabled() && !m.ok {
		k = plainKeys.Binding(*sk)
	}
	// The focus shows as a browser's :focus-visible does: not once a click
	// put it here, until a key is pressed.
	focused := b.Focused() && (b.focus == nil || b.focus.Visible())
	dim := b.dimmed(&st)
	lk := st.look(dim, b.pressing(), focused, b.hovered)

	var sb strings.Builder
	if st.Open != "" {
		sb.WriteString(lk.Bracket.Render(st.Open))
	}
	b.face(&sb, &st, lk, m, k)
	if st.Close != "" {
		sb.WriteString(lk.Bracket.Render(st.Close))
	}
	if k != "" && st.KeyFilled {
		// Joined to the face, on its own fill, with the status's suffix,
		// such as unknown's "?", on it too.
		ink := lk.Key.UnsetPadding()
		sb.WriteString(ink.Render(strings.Repeat(" ", lk.Key.GetPaddingLeft()) + k))
		if mk := st.Marks.Mark(b.status); mk.Suffix != "" {
			sb.WriteString(style.Onto(mk.SuffixStyle, ink).Render(mk.Suffix))
		}
		sb.WriteString(ink.Render(strings.Repeat(" ", lk.Key.GetPaddingRight())))
	}

	tip := b.tip
	if b.status != feedback.Allowed {
		tip = feedback.Tip(b.status, b.why)
	}
	node := bloom.Box(lk.Box, bloom.Text(sb.String()).NoWrap()).ID(b.id).Tooltip(tip, b.tipOpts...)
	if b.disabled {
		return bloom.Row(bloom.Auto(node))
	}
	node = node.TooltipOpen(b.pinned() && tip != "").On(
		on.Hover(func(over bool) tea.Cmd {
			b.hovered = over
			if !over {
				b.pinTo = time.Time{}
			}
			return nil
		}),
		on.Drag(b.drag),
	)
	press := b.pressKey()
	switch {
	case b.focus != nil:
		// A click focuses it, with the model's focus: the Root moves that
		// as the button goes down, and gives it keys while it has it.
		node = node.Keys(press).Focusable()
	case b.focused:
		// Without the model's focus, the node can't take it, so it takes
		// keys wherever the focus is: only while the button is focused.
		node = node.Keys(press)
	}
	// At its own size, however much room it's given. The key works
	// wherever the focus is, so it's on a node around the button, which
	// can't take focus.
	slot := bloom.Auto(node)
	if b.bindKey && sk.Enabled() {
		slot = slot.Keys(b.ownKey(*sk))
	}
	return bloom.Row(slot)
}

// drag follows the mouse button down on the button: pressed while it's
// down over it, or held, for a hold button, and pressed as it comes up
// over it.
func (b *Button) drag(e on.Event) tea.Cmd {
	holds := b.holdFor > 0 && b.runs()
	if !b.active() || holds && (e.Done || !e.Inside) {
		b.down = false
		if b.hold == holdMouse {
			b.endHold()
		}
		return nil
	}
	if holds {
		if b.down {
			// Once per time it goes down: still down after the hold
			// pressed it, it doesn't hold it again.
			return nil
		}
		b.down = true
		return b.startHold(holdMouse)
	}
	if !e.Done {
		b.down = e.Inside
		return nil
	}
	b.down = false
	if !e.Inside {
		return nil
	}
	return b.Press()
}

// face draws the face into sb: its padding, its mark, glyph and label, and
// a hold's fill growing across it. m is where the key is in the label, and
// k the key as it shows after it.
func (b *Button) face(sb *strings.Builder, st *Styles, lk *Look, m mnemonic, k string) {
	faceStyle := lk.Face
	padL, padR := faceStyle.GetPaddingLeft(), faceStyle.GetPaddingRight()
	faceStyle = faceStyle.UnsetPadding()

	parts := make([]part, 0, 8)
	add := func(s string, over *lipgloss.Style) {
		if s != "" {
			parts = append(parts, part{s: s, over: over})
		}
	}
	pad := func(n int) {
		if n > 0 {
			parts = append(parts, part{s: strings.Repeat(" ", n), pad: true})
		}
	}
	pad(padL)
	add(st.Marks.Mark(b.status).Prefix, nil)

	label := b.label
	spinner := ""
	if b.loading && len(st.Spinner) > 0 {
		i := 0
		if every := st.SpinnerEvery; every > 0 {
			i = int(b.spin.Elapsed()/every) % len(st.Spinner)
		}
		spinner = st.Spinner[i]
	}
	// The glyph keeps a space from the label, if there is one.
	gap := " "
	if label == "" {
		gap = ""
	}
	switch {
	case b.glyph != "" && spinner != "":
		add(padTo(spinner, ansi.StringWidth(b.glyph))+gap, nil)
	case b.glyph != "":
		add(b.glyph+gap, nil)
	case spinner != "":
		// No glyph to take its place: it's over the label, which keeps its
		// cells.
		label = center(spinner, ansi.StringWidth(label))
	}

	if m.ok && label == b.label {
		add(label[:m.at], nil)
		add(label[m.at:m.end], &st.Mnemonic)
		add(label[m.end:], nil)
	} else {
		add(label, nil)
	}
	// The key, in the face after the label, unless it has a fill of its
	// own, with the status's suffix, such as unknown's "?".
	if k != "" && !st.KeyFilled {
		if label != "" || b.glyph != "" {
			pad(1) // not underlined, as a link is
		}
		add(k, &lk.Key)
		if mk := st.Marks.Mark(b.status); mk.Suffix != "" {
			suffix := mk.SuffixStyle.Underline(false)
			add(mk.Suffix, &suffix)
		}
	}
	pad(padR)

	// A hold fills the face from its left as it's held, over its track,
	// with the face's own attributes, such as bold, but not its colors.
	fill, rest := faceStyle, faceStyle
	cut := -1
	if b.held() {
		ink := faceStyle.UnsetForeground().UnsetBackground().UnsetReverse()
		fill, rest = style.Onto(st.HoldFill, ink), style.Onto(st.HoldTrack, ink)
		w := 0
		for _, p := range parts {
			w += ansi.StringWidth(p.s)
		}
		cut = int(math.Round(b.Holding() * float64(w)))
	}

	x := 0
	for _, p := range parts {
		pw := ansi.StringWidth(p.s)
		switch {
		case cut < 0 || x+pw <= cut:
			render(sb, p, fill)
		case x >= cut:
			render(sb, p, rest)
		default:
			n := cut - x
			render(sb, part{ansi.Cut(p.s, 0, n), p.over, p.pad}, fill)
			render(sb, part{ansi.Cut(p.s, n, pw), p.over, p.pad}, rest)
		}
		x += pw
	}
}

func render(sb *strings.Builder, p part, base lipgloss.Style) {
	if p.over != nil {
		base = style.Onto(*p.over, base)
	}
	if p.pad {
		base = base.Underline(false)
	}
	sb.WriteString(base.Render(p.s))
}

// plainKeys writes keys in the program's glyphs, without styles, for the
// button to style as a part of itself.
var plainKeys = key.Kbd{Then: " ", Or: "/"}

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

// mnemonic is where in the label the letter of the button's key is.
type mnemonic struct {
	at, end int
	ok      bool
}

// mnemonicAt finds the letter of sk in the label, for a [Button.Mnemonic]
// button whose key is one letter, with or without modifiers, and in the
// label: its first, ignoring case.
func (b *Button) mnemonicAt(sk *key.Binding) mnemonic {
	if !b.mnemonic || !sk.Enabled() {
		return mnemonic{}
	}
	strokes, err := key.Parse(sk.Keys[0])
	if err != nil || len(strokes) != 1 {
		return mnemonic{}
	}
	r, n := utf8.DecodeRuneInString(strokes[0].Key)
	if n != len(strokes[0].Key) || !unicode.IsLetter(r) && !unicode.IsDigit(r) {
		return mnemonic{}
	}
	for i, c := range b.label {
		if unicode.ToLower(c) == unicode.ToLower(r) {
			return mnemonic{at: i, end: i + utf8.RuneLen(c), ok: true}
		}
	}
	return mnemonic{}
}
