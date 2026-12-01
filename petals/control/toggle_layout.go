// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"math"
	"strings"
	"time"

	"bloomfx.dev/petals/feedback"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the mark, or the switch, then the label,
// with the detail under it, wrapped to the room it's given, at its own
// size otherwise. A click anywhere on it, the label too, flips it. It
// doesn't change the toggle; the handlers it makes do, when they run.
func (t *Toggle) Layout(bloom.Context) bloom.Child {
	st := t.st()
	// The focus shows as a browser's :focus-visible does: not once a click
	// put it here, until a key is pressed.
	focused := t.Focused() && (t.focus == nil || t.focus.Visible())
	mk := st.Marks.Mark(t.status)
	dim := t.disabled || mk.Dim
	labeled := t.label != "" || mk.Prefix != ""

	var mark strings.Builder
	if st.Look.Switch() {
		t.track(&mark, &st, dim, focused && !labeled)
	} else {
		t.box(&mark, &st, dim, focused && !labeled)
	}
	indent := st.markWidth()
	if labeled || t.detail != "" {
		mark.WriteString(strings.Repeat(" ", st.Gap))
		indent += st.Gap
	}
	head := []bloom.Child{bloom.Auto(bloom.Text(mark.String()).NoWrap())}
	if labeled {
		head = append(head, bloom.Fill(bloom.Text(t.labelText(&st, mk, dim, focused)).Truncate()))
	}
	rows := []bloom.Child{bloom.Row(head...)}
	if t.detail != "" {
		detail := st.Detail
		if dim {
			detail = st.DetailDisabled
		}
		rows = append(rows, bloom.Row(bloom.Fixed(indent, bloom.Space()), bloom.Fill(bloom.Text(t.detail).Style(detail))))
	}

	tip := feedback.Tip(t.status, t.why)
	node := bloom.Auto(bloom.Column(rows...)).ID(t.id).Tooltip(tip)
	if !t.disabled {
		node = t.interactive(node.TooltipOpen(t.pinned() && tip != ""))
	}
	// At its own size both ways, as rows and columns stretch what's in
	// them the other way.
	return bloom.Column(bloom.Auto(bloom.Row(node)))
}

// interactive gives the toggle's node its click, its pointer, and its keys.
func (t *Toggle) interactive(node bloom.SlotNode) bloom.SlotNode {
	node = node.On(
		on.Click(t.Flip),
		on.Hover(func(over bool) tea.Cmd {
			t.hovered = over
			if !over {
				t.pinTo = time.Time{}
			}
			return nil
		}),
	)
	// With the model's focus, a click focuses it: the Root moves that as
	// the button goes down, and gives it keys while it has it. Without it,
	// the node can't take focus, so it takes keys wherever the focus is:
	// only while the toggle is focused.
	if t.focus != nil || t.focused {
		node = node.Keys(t.handlers()...)
	}
	if t.focus != nil {
		node = node.Focusable()
	}
	return node
}

// labelText is the label, after the status's mark, mk, in its style.
func (t *Toggle) labelText(st *ToggleStyles, mk feedback.Mark, dim, focused bool) string {
	label := st.Label
	switch {
	case dim && t.disabled:
		// Disabled for now, rather than kept from being changed, it isn't
		// struck through.
		label = st.LabelDisabled.Strikethrough(false)
	case dim:
		label = st.LabelDisabled
	case focused:
		label = st.LabelFocused
	}
	var sb strings.Builder
	if mk.Prefix != "" {
		sb.WriteString(mk.PrefixStyle.Render(mk.Prefix))
	}
	sb.WriteString(label.Render(t.label))
	return sb.String()
}

// markStyle is the style of the mark, or a switch's track, for the
// toggle's value.
func (t *Toggle) markStyle(st *ToggleStyles, dim bool) lipgloss.Style {
	switch {
	case dim:
		return st.MarkDisabled
	case t.state == Checked:
		return st.MarkOn
	case t.state == Mixed:
		return st.MarkMixed
	case t.hovered:
		return st.MarkHover
	}
	return st.MarkOff
}

// box draws a checkbox's mark into sb, padded to the width of the widest,
// with the focus on it, if focus is set.
func (t *Toggle) box(sb *strings.Builder, st *ToggleStyles, dim, focus bool) {
	mark := t.markText(st)
	ms := t.markStyle(st, dim)
	if focus {
		ms = style.Focused(ms)
	}
	sb.WriteString(ms.Render(padTo(mark, st.markWidth())))
}

// track draws a switch into sb: its ends, and its knob where it is on the
// rail between them, with the focus on it, if focus is set.
func (t *Toggle) track(sb *strings.Builder, st *ToggleStyles, dim, focus bool) {
	rail := t.markStyle(st, dim)
	knob := st.KnobOff
	switch {
	case dim:
		knob = st.KnobDisabled
	case t.state == Checked:
		knob = st.KnobOn
	case t.state == Unchecked && t.hovered:
		knob = st.KnobHover
	}
	knob = style.Onto(knob, rail)
	// Ahead of the knob, the rail is the one it's coming from: quiet, while
	// it's on.
	ahead, ends := rail, st.Bracket
	if t.state == Checked && !dim {
		ahead = st.MarkOff
	}
	if focus {
		rail, ahead, knob, ends = style.Focused(rail), style.Focused(ahead), style.Focused(knob), style.Focused(ends)
	}
	if st.Open != "" {
		sb.WriteString(ends.Render(st.Open))
	}
	if st.Look == OnOff {
		t.word(sb, st, rail, knob)
	} else {
		t.rail(sb, st, rail, ahead, knob)
	}
	if st.Close != "" {
		sb.WriteString(ends.Render(st.Close))
	}
}

// markText is what a checkbox's mark, a switch's knob, or the word of
// [OnOff] shows for the toggle's value.
func (t *Toggle) markText(st *ToggleStyles) string {
	switch t.state {
	case Checked:
		return st.On
	case Mixed:
		return st.Mixed
	case Unchecked:
	}
	return st.Off
}

// rail draws a switch's rail, its knob in the cell it's in now. While it's
// on, the rail behind the knob is RailOn, in rail, so it fills in behind
// the knob as it slides there; ahead of it is RailOff, in ahead.
func (t *Toggle) rail(sb *strings.Builder, st *ToggleStyles, rail, ahead, knob lipgloss.Style) {
	w := max(st.Width, 1)
	k := int(math.Round(t.knobAt() * float64(w-1)))
	if k > 0 {
		glyph := st.RailOff
		if t.state == Checked {
			glyph = st.RailOn
		}
		sb.WriteString(rail.Render(strings.Repeat(glyph, k)))
	}
	sb.WriteString(knob.Render(t.markText(st)))
	if n := w - 1 - k; n > 0 {
		sb.WriteString(ahead.Render(strings.Repeat(st.RailOff, n)))
	}
}

// word draws the well of [OnOff], its word where it is now, a cell before
// it in its fill.
func (t *Toggle) word(sb *strings.Builder, st *ToggleStyles, well, word lipgloss.Style) {
	x := int(math.Round(t.knobAt() * float64(st.Width)))
	if x > 0 {
		sb.WriteString(well.Render(strings.Repeat(" ", x)))
	}
	s := t.markText(st)
	n := st.wordWidth() - ansi.StringWidth(s)
	sb.WriteString(word.Render(strings.Repeat(" ", n-n/2) + s + strings.Repeat(" ", n/2)))
	if r := st.Width - x; r > 0 {
		sb.WriteString(well.Render(strings.Repeat(" ", r)))
	}
}
