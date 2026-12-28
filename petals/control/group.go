// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
)

// Group is toggles under a select-all: the select-all is checked or
// unchecked while every item is, and [Mixed] otherwise, and
// flipping it checks every item that can be changed, or unchecks them once
// each is checked. Make one with [NewGroup].
//
// Each toggle is its own stop for tab, and runs its own
// [Toggle.OnChange], or sends its own [ToggleMsg], as the user changes it,
// through the select-all or not. A group is a [bloom.Child] that lays the
// select-all out over its items, which are indented to its label; to lay
// them out another way, place the toggles themselves.
type Group struct {
	all   *Toggle
	items []*Toggle
}

// NewGroup returns a group of items under all, the select-all, which takes
// its value from them.
func NewGroup(all *Toggle, items ...*Toggle) *Group {
	g := &Group{all: all, items: items}
	all.group = g
	for _, t := range items {
		t.group = g
	}
	all.state = g.value()
	return g
}

// All returns the select-all.
func (g *Group) All() *Toggle { return g.all }

// Items returns the toggles under the select-all.
func (g *Group) Items() []*Toggle { return g.items }

// value is what the select-all's value is from its items': checked while
// every one is, unchecked while every one is, and mixed otherwise, as an
// item that's mixed itself is.
func (g *Group) value() CheckState {
	var checked, unchecked int
	for _, t := range g.items {
		switch t.state {
		case Checked:
			checked++
		case Unchecked:
			unchecked++
		case Mixed:
		}
	}
	switch len(g.items) {
	case unchecked:
		return Unchecked
	case checked:
		return Checked
	}
	return Mixed
}

// set follows toggle t set by the program: the select-all sets every item,
// checked or not, and an item sets the select-all's value.
func (g *Group) set(t *Toggle) {
	if t == g.all && t.state != Mixed {
		for _, it := range g.items {
			it.state = t.state
			it.endSlide()
		}
	}
	g.all.state = g.value()
}

// follow changes the select-all for the user, as an item they changed
// leaves it.
func (g *Group) follow() tea.Cmd { return g.all.change(g.value()) }

// flipAll is the select-all flipped by the user: every item that can be
// changed is checked, or unchecked if each is already.
func (g *Group) flipAll() tea.Cmd {
	to := Unchecked
	for _, t := range g.items {
		if t.changeable() && t.state != Checked {
			to = Checked
			break
		}
	}
	cmds := make([]tea.Cmd, 0, len(g.items)+1)
	for _, t := range g.items {
		if t.changeable() {
			cmds = append(cmds, t.change(to))
		}
	}
	return tea.Batch(append(cmds, g.follow())...)
}

// HandleKey gives key press k to the select-all or the item with focus, for
// a program that routes keys itself, as [Toggle.HandleKey] does.
func (g *Group) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	for _, t := range append([]*Toggle{g.all}, g.items...) {
		if cmd, used := t.HandleKey(k); used {
			return cmd, true
		}
	}
	return nil, false
}

// Update passes msg to the select-all and every item, for the frames of a
// switch's knob as it slides, reporting whether one of them used it. Pass it
// every message.
func (g *Group) Update(msg tea.Msg) (tea.Cmd, bool) {
	cmd, used := g.all.Update(msg)
	for _, t := range g.items {
		c, u := t.Update(msg)
		cmd, used = tea.Batch(cmd, c), used || u
	}
	return cmd, used
}

// Layout implements [bloom.Child]: the select-all, with its items under
// it, indented to its label.
func (g *Group) Layout(ctx bloom.Context) bloom.Child {
	st := g.all.styles.In(ctx)
	indent := st.markWidth() + st.Gap
	rows := make([]bloom.Child, 0, len(g.items)+1)
	rows = append(rows, g.all)
	for _, t := range g.items {
		rows = append(rows, bloom.Row(bloom.Fixed(indent, bloom.Space()), bloom.Fill(t)))
	}
	return bloom.Column(rows...)
}
