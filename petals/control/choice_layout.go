// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"math"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// optionState is what's happening to an option as it's drawn.
type optionState struct {
	chosen, disabled, off, focused, hovered bool
}

// stateOf returns option i's state, with the keyboard's focus on the
// option at cursor, if focused is set.
func (c *Choice[T]) stateOf(i, cursor int, focused bool) optionState {
	o := c.opts[i]
	return optionState{
		chosen:   i == c.chosen,
		disabled: c.disabled || o.Disabled,
		off:      c.disabled && !o.Disabled,
		focused:  focused && i == cursor,
		hovered:  i == c.hovered,
	}
}

// Layout implements [bloom.Child]: the options, laid out as the styles'
// [ChoiceLook] says, down or across, at their own size, however much room
// they're given, but for the details of radios and cards laid out down,
// which wrap to it. It doesn't change the choice; the handlers it makes
// do, when they run.
func (c *Choice[T]) Layout(bloom.Context) bloom.Child {
	st := c.st()
	// The focus shows as a browser's :focus-visible does: not once a click
	// put it here, until a key is pressed. With none chosen, it's on the
	// option the next key chooses.
	focused := c.Focused() && (c.focus == nil || c.focus.Visible())
	cursor := c.chosen
	if cursor < 0 {
		cursor = c.step(-1, 1)
	}

	var body bloom.Child
	switch st.Look {
	case Segments:
		body = c.bar(&st, cursor, focused)
	case Cycle:
		body = c.cycle(&st, focused)
	case Radios, Cards:
		body = c.list(&st, cursor, focused)
	}
	node := bloom.Auto(body).ID(c.id)
	switch {
	case c.disabled:
	case c.focus != nil:
		// A click focuses it, with the model's focus: the Root moves that
		// as the button goes down, and gives it keys while it has it.
		node = node.Keys(c.handlers(&st)...).Focusable()
	case c.focused:
		// Without the model's focus, the node can't take it, so it takes
		// keys wherever the focus is: only while the choice is focused.
		node = node.Keys(c.handlers(&st)...)
	}
	// At its own size both ways, as rows and columns stretch what's in
	// them the other way, with the error under it.
	rows := []bloom.Child{bloom.Auto(bloom.Row(node))}
	if c.ShowsErr() {
		msg := c.Err().Error()
		if st.ErrorMark != "" {
			msg = st.ErrorMark + " " + msg
		}
		rows = append(rows, bloom.Auto(bloom.Text(msg).Style(st.Error)))
	}
	return bloom.Column(rows...)
}

// events gives an option's node its click, its pointer, and the tooltip
// saying why it can't be chosen.
func (c *Choice[T]) events(i int) []on.Handler {
	if c.disabled {
		return nil
	}
	return []on.Handler{
		on.Click(func() tea.Cmd { return c.choose(i) }),
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				c.hovered = i
			case c.hovered == i:
				c.hovered = -1
			}
			return nil
		}),
	}
}

// why is option i's tooltip, saying why it can't be chosen, and whether
// it's open, after a click or its key.
func (c *Choice[T]) why(i int) (string, bool) {
	if c.disabled || !c.opts[i].Disabled {
		return "", false
	}
	return c.opts[i].Why, c.pinnedAt(i)
}

// labelParts is option i's label, cut either side of its key's letter,
// which is drawn over in the styles' Mnemonic.
func (c *Choice[T]) labelParts(i int, st *ChoiceStyles) []part {
	o := c.opts[i]
	m := mnemonicIn(o.Label, o.Key)
	if !m.ok {
		return []part{{s: o.Label}}
	}
	return []part{{s: o.Label[:m.at]}, {s: o.Label[m.at:m.end], over: &st.Mnemonic}, {s: o.Label[m.end:]}}
}

// label draws option i's label in lk, its key's letter marked.
func (c *Choice[T]) label(i int, st *ChoiceStyles, lk OptionLook) string {
	var sb strings.Builder
	for _, p := range c.labelParts(i, st) {
		if p.s != "" {
			render(&sb, p, lk.Label)
		}
	}
	return sb.String()
}

// list lays out radios or cards, down or across.
func (c *Choice[T]) list(st *ChoiceStyles, cursor int, focused bool) bloom.Child {
	markW := max(ansi.StringWidth(st.On), ansi.StringWidth(st.Off))
	indent := 0
	if markW > 0 {
		indent = markW + 1
	}

	// Cards are all as wide as the widest, across; down, the column
	// stretches them to it.
	across := c.isAcross(st)
	cardW := 0
	if st.Look == Cards && across {
		frame := st.Idle.Box.GetHorizontalFrameSize()
		for _, o := range c.opts {
			w := max(indent+ansi.StringWidth(o.Label), indent+widest(o.Detail))
			cardW = max(cardW, w+frame)
		}
	}

	items := make([]bloom.Child, 0, len(c.opts))
	for i, o := range c.opts {
		s := c.stateOf(i, cursor, focused)
		lk := st.look(s)

		head := make([]bloom.Child, 0, 2)
		if markW > 0 {
			mark := st.Off
			if s.chosen {
				mark = st.On
			}
			head = append(head, bloom.Auto(bloom.Text(lk.Mark.Render(padTo(mark, markW))+" ").NoWrap()))
		}
		head = append(head, bloom.Fill(bloom.Text(c.label(i, st, lk)).Truncate()))
		rows := []bloom.Child{bloom.Row(head...)}
		if o.Detail != "" {
			detail := bloom.Text(o.Detail).Style(lk.Detail)
			if indent > 0 {
				rows = append(rows, bloom.Row(bloom.Fixed(indent, bloom.Space()), bloom.Fill(detail)))
			} else {
				rows = append(rows, detail)
			}
		}

		var item bloom.Child
		tip, open := c.why(i)
		if st.Look == Cards {
			item = bloom.Box(lk.Box, bloom.Column(rows...)).On(c.events(i)...).Tooltip(tip).TooltipOpen(open)
		} else {
			item = bloom.Column(rows...).On(c.events(i)...).Tooltip(tip).TooltipOpen(open)
		}
		if cardW > 0 {
			item = bloom.Row(bloom.Fixed(cardW, item))
		}
		items = append(items, item)
	}
	if across {
		// Too many for the room, they wrap onto more rows.
		return bloom.Wrap(items...).Gap(st.Gap, 0)
	}
	return bloom.Column(items...)
}

// widest is the width of the widest line of s.
func widest(s string) int {
	w := 0
	for line := range strings.SplitSeq(s, "\n") {
		w = max(w, ansi.StringWidth(line))
	}
	return w
}

// bar lays out segments: one bar between its ends, the thumb drawn over
// the cells it's on, as it slides between them.
func (c *Choice[T]) bar(st *ChoiceStyles, cursor int, focused bool) bloom.FlexNode {
	xs, _ := c.segments(st)
	// The thumb's cells, [t0, t1).
	t0, t1 := -1, -1
	var thumb lipgloss.Style
	if x, w, ok := c.thumb(st); ok {
		t0, t1 = int(math.Round(x)), int(math.Round(x+w))
		thumbLook := st.look(c.stateOf(c.chosen, cursor, focused))
		thumb = style.Onto(thumbLook.Label, thumbLook.Box.UnsetPadding())
	}
	ink := func(lk OptionLook) lipgloss.Style { return style.Onto(lk.Label, lk.Box.UnsetPadding()) }

	parts := make([]bloom.Child, 0, 2*len(c.opts)+2)
	if st.Open != "" {
		parts = append(parts, bloom.Text(st.Bracket.Render(st.Open)).NoWrap())
	}
	for i := range c.opts {
		if i > 0 && st.Gap > 0 {
			var sb strings.Builder
			paint(&sb, part{s: strings.Repeat(" ", st.Gap), pad: true}, xs[i]-st.Gap, t0, t1, thumb, ink(st.Idle))
			parts = append(parts, bloom.Text(sb.String()).NoWrap())
		}
		// Out from under the thumb, the option chosen is drawn as any
		// other, as the thumb slides to it.
		s := c.stateOf(i, cursor, focused)
		s.chosen = false
		lk := st.look(s)
		out := ink(lk)

		runs := make([]part, 0, 5)
		if n := lk.Box.GetPaddingLeft(); n > 0 {
			runs = append(runs, part{s: strings.Repeat(" ", n), pad: true})
		}
		runs = append(runs, c.labelParts(i, st)...)
		if n := lk.Box.GetPaddingRight(); n > 0 {
			runs = append(runs, part{s: strings.Repeat(" ", n), pad: true})
		}

		var sb strings.Builder
		x := xs[i]
		for _, p := range runs {
			if p.s == "" {
				continue
			}
			paint(&sb, p, x, t0, t1, thumb, out)
			x += ansi.StringWidth(p.s)
		}
		tip, open := c.why(i)
		parts = append(parts, bloom.Text(sb.String()).NoWrap().On(c.events(i)...).Tooltip(tip).TooltipOpen(open))
	}
	if st.Close != "" {
		parts = append(parts, bloom.Text(st.Bracket.Render(st.Close)).NoWrap())
	}
	return bloom.Row(parts...)
}

// cycle lays out the option chosen alone, between its arrows, which step
// to the one before or after it. It's as wide as the widest option, its
// label in the middle, so the arrows stay put.
func (c *Choice[T]) cycle(st *ChoiceStyles, focused bool) bloom.Child {
	w := 0
	for _, o := range c.opts {
		w = max(w, ansi.StringWidth(o.Label))
	}
	var lk OptionLook
	label, tip, open := "", "", false
	if c.chosen >= 0 {
		lk = st.look(c.stateOf(c.chosen, c.chosen, focused))
		label = c.label(c.chosen, st, lk)
		tip, open = c.why(c.chosen)
	} else {
		lk = st.look(optionState{disabled: c.disabled, focused: focused})
	}
	label = center(label, w)

	arrow := func(s string, dir int) bloom.Child {
		if s == "" {
			return nil
		}
		n := bloom.Text(lk.Mark.Render(s)).NoWrap()
		if c.disabled {
			return n
		}
		return n.On(on.Click(func() tea.Cmd { return c.move(dir) }))
	}
	parts := make([]bloom.Child, 0, 3)
	if a := arrow(st.Open, -1); a != nil {
		parts = append(parts, a)
	}
	parts = append(parts, bloom.Text(label).NoWrap().Tooltip(tip).TooltipOpen(open))
	if a := arrow(st.Close, 1); a != nil {
		parts = append(parts, a)
	}
	return bloom.Row(parts...).Gap(st.Gap)
}

// paint draws p, whose first cell is x from the bar's start, in in where
// it's in cells [t0, t1), and in out elsewhere.
func paint(sb *strings.Builder, p part, x, t0, t1 int, in, out lipgloss.Style) {
	w := ansi.StringWidth(p.s)
	// Where the run is cut, relative to its start: at the thumb's edges
	// inside it.
	cuts := []int{0}
	for _, t := range []int{t0, t1} {
		if t > x && t < x+w {
			cuts = append(cuts, t-x)
		}
	}
	cuts = append(cuts, w)
	for k := 1; k < len(cuts); k++ {
		a, b := cuts[k-1], cuts[k]
		if a == b {
			continue
		}
		base := out
		if x+a >= t0 && x+a < t1 {
			base = in
		}
		render(sb, part{s: ansi.Cut(p.s, a, b), over: p.over, pad: p.pad}, base)
	}
}
