// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// selectWidth is the width of a select's field and of its list.
const selectWidth = 22

// selectKeys are a select's bindings, which work while its list is open.
// Enter and space pick the option under the cursor, as they press the
// focused field, and esc closes the list, as the list's float binds it.
type selectKeys struct {
	Up, Down key.Binding
}

func defaultSelectKeys() selectKeys {
	return selectKeys{
		Up:   key.New("select.up", "up", "up", "k").WithHelp("↑/k"),
		Down: key.New("select.down", "down", "down", "j").WithHelp("↓/j"),
	}
}

var _ = key.Register(defaultSelectKeys())

// selectField is a field that opens a list of options to pick one from.
type selectField struct {
	st    styles
	keys  selectKeys
	focus *bloom.Focus // the model's, to show when the field has it

	// focusKeys are the root's focus keys, which close the list as the
	// focus leaves the field.
	focusKeys func() bloom.FocusKeyMap

	// closeLists closes every select's list, and runs before this one's
	// opens, so only one is open at a time. picked runs after an option is
	// picked.
	closeLists func()
	picked     func(s *selectField)

	id      bloom.ID // made by newSelect, so no two selects share it
	label   string
	options []string
	value   int
	cursor  int // the option under the cursor while open

	// list is the float the list is in, below the field, or above it when
	// there's no room below.
	list *overlay.Float
}

// newList returns the float for the list of the select with ID id, which
// gives the focus back to focus's field as it closes. The list draws its
// own box, whose edge facing the field is open, so the float draws none.
func newList(st styles, id bloom.ID, focus *bloom.Focus) *overlay.Float {
	fst := overlay.DefaultStyles(st.theme)
	fst.Box = lipgloss.NewStyle()
	return overlay.New(id).Styles(fst).Focus(focus).Decorate(func(l bloom.LayerNode) bloom.LayerNode {
		return l.Shadow(1, 1, fx.Dim{Amount: 0.6})
	})
}

// Layout is the field of s, and its list while it is open. The float keeps
// both in an overlay of their own, with the list in a layer that floats: it
// is placed against the whole screen, and drawn over what the select is in,
// such as the dialog, rather than cut off at its edges. A click on neither
// closes the list, so a click on the field to close it doesn't open it
// again.
func (s *selectField) Layout(bloom.Context) bloom.Child {
	st := s.st.input
	if s.focus.Is(s.id) {
		st = s.st.inputOn
	}
	arrow := "▾"
	if s.list.IsOpen() {
		arrow = "▴"
	}
	// The value, then the arrow at the end of the field, inside its padding.
	value := s.options[s.value]
	value += strings.Repeat(" ", max(selectWidth-3-ansi.StringWidth(value), 0))
	in := bloom.Text(value + arrow).Style(st).
		ID(s.id).Focusable().
		On(on.Press(func() tea.Cmd {
			s.toggle()
			return nil
		})).
		Keys(s.handlers()...)
	return s.list.Attach(in, optionList{s: s})
}

// handlers are the field's bindings. While its list is open, the field
// captures every key, so the list takes up and down before the dialog
// around it does, and esc reaches the list's float before the dialog, and
// moving the focus away closes it: the focus keys run here first, and
// pass, so the focus still moves.
func (s *selectField) handlers() []key.Handler {
	open := s.list.IsOpen
	closing := func() tea.Cmd {
		s.list.Close()
		return on.Pass
	}
	fk := s.focusKeys()
	return []key.Handler{
		key.Captures(key.CaptureAll).When(open),
		key.Do(s.keys.Up, func() tea.Cmd {
			s.cursor = (s.cursor + len(s.options) - 1) % len(s.options)
			return nil
		}).When(open),
		key.Do(s.keys.Down, func() tea.Cmd {
			s.cursor = (s.cursor + 1) % len(s.options)
			return nil
		}).When(open),
		key.Do(fk.Next, closing).When(open),
		key.Do(fk.Prev, closing).When(open),
	}
}

// toggle opens the list of s, or picks the option under its cursor and
// closes it.
func (s *selectField) toggle() {
	if s.list.IsOpen() {
		s.pick(s.cursor)
		return
	}
	s.closeLists()
	s.list.Open()
	s.cursor = s.value
}

// pick picks option i, and closes the list.
func (s *selectField) pick(i int) {
	s.value = i
	s.list.Close()
	s.picked(s)
}

// optionList is the open list of a select. It is a component, to read
// from its Context which side of the field it opened on.
type optionList struct {
	s *selectField
}

func (l optionList) Layout(ctx bloom.Context) bloom.Child {
	st := &l.s.st
	rows := make([]bloom.Child, len(l.s.options))
	for i, o := range l.s.options {
		row := st.option
		switch i {
		case l.s.cursor:
			row = st.optionCursor
		case l.s.value:
			row = st.optionPicked
		}
		rows[i] = bloom.Text(o).Style(row).HoverStyle(st.optionCursor).On(on.Click(func() tea.Cmd {
			l.s.pick(i)
			return nil
		}))
	}
	// The edge facing the field is open: the list hangs from the field
	// below it, and stands on it above it.
	box := st.listBelow
	if side, _ := ctx.Side(); side == bloom.Top {
		box = st.listAbove
	}
	return bloom.Row(bloom.Fixed(selectWidth, bloom.Box(box, bloom.Column(rows...))))
}
