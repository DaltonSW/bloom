// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// ChecklistKeyMap is the keys of a [Checklist], which work while it has
// focus.
type ChecklistKeyMap struct {
	// Up and Down move the cursor to the step before or after, of those
	// shown, and First and Last to the first or last of them. At the first
	// or last, Up and Down leave the key to the nodes around the checklist.
	Up, Down, First, Last key.Binding
	// Toggle shows what's under the step at the cursor, what it printed and
	// its sub-steps, or hides it, as a click on it does.
	Toggle key.Binding
	// Open shows what's under the step at the cursor, or, where it shows
	// already, moves to its first sub-step. Close hides it, or, where it's
	// hidden already, moves to the step it's under.
	Open, Close key.Binding
	// PageUp and PageDown scroll what the step at the cursor printed, while
	// it's expanded, by a page.
	PageUp, PageDown key.Binding
}

// DefaultChecklistKeyMap returns the arrows, j and k, and h and l, home and
// end, enter and space to show or hide what's under a step, and page up and
// down to scroll what it printed.
func DefaultChecklistKeyMap() ChecklistKeyMap {
	return ChecklistKeyMap{
		Up:     key.New("checklist.up", "previous step", "up", "k").WithHelp("↑/k").WithGroup("move"),
		Down:   key.New("checklist.down", "next step", "down", "j").WithHelp("↓/j").WithGroup("move"),
		First:  key.New("checklist.first", "first step", "home").WithSecondary(),
		Last:   key.New("checklist.last", "last step", "end").WithSecondary(),
		Toggle: key.New("checklist.toggle", "show output", "enter", "space").WithHelp("enter"),
		Open:   key.New("checklist.open", "expand", "right", "l").WithHelp("→/l").WithSecondary(),
		Close:  key.New("checklist.close", "collapse", "left", "h").WithHelp("←/h").WithSecondary(),
		PageUp: key.New("checklist.page-up", "scroll output up", "pgup").WithSecondary(),
		PageDown: key.New("checklist.page-down", "scroll output down", "pgdown").
			WithSecondary(),
	}
}

// Registered, so a [key.Map] knows the checklist's IDs.
var _ = key.Register(DefaultChecklistKeyMap())

// handlers are the checklist's bindings, while it has focus.
func (c *Checklist) handlers() []key.Handler {
	km := c.km()
	return []key.Handler{
		key.Do(km.Up, func() tea.Cmd { return c.move(-1) }),
		key.Do(km.Down, func() tea.Cmd { return c.move(1) }),
		key.Do(km.First, func() tea.Cmd { return c.moveTo(c.edge(1)) }),
		key.Do(km.Last, func() tea.Cmd { return c.moveTo(c.edge(-1)) }),
		key.Do(km.Toggle, func() tea.Cmd {
			c.toggle(c.cur())
			return nil
		}).When(func() bool { return c.expandable(c.cur()) }),
		key.Do(km.Open, c.open),
		key.Do(km.Close, c.close),
		key.Do(km.PageUp, func() tea.Cmd { return c.page(-1) }),
		key.Do(km.PageDown, func() tea.Cmd { return c.page(1) }),
	}
}

// page scrolls what the step at the cursor printed by a page, by dir, from
// where the frame on screen shows it, or leaves the key to the nodes around
// the checklist, where it isn't expanded.
func (c *Checklist) page(dir int) tea.Cmd {
	i := c.cur()
	if i < 0 || c.frame == nil || c.steps[i].open != openShown {
		return on.Pass
	}
	f := c.frame()
	if f == nil {
		return on.Pass
	}
	v, ok := f.Viewport(c.outID(i))
	if !ok {
		return on.Pass
	}
	c.steps[i].at = pick(dir < 0, v.PageUp(), v.PageDown())
	return nil
}

// shown reports whether the step at i shows: whether each step it's under
// shows what's under it.
func (c *Checklist) shown(i int) bool {
	for p := c.steps[i].parent; p >= 0; p = c.steps[p].parent {
		if !c.opened(p) {
			return false
		}
	}
	return true
}

// cur returns the step under the cursor, putting it on a step that shows,
// if it isn't: the step it's under, the running step, or else the first.
func (c *Checklist) cur() int {
	if len(c.steps) == 0 {
		return -1
	}
	if c.cursor >= 0 && c.cursor < len(c.steps) {
		for !c.shown(c.cursor) {
			c.cursor = c.steps[c.cursor].parent
		}
		return c.cursor
	}
	c.cursor = 0
	for i := range c.steps {
		if c.steps[i].state == StepRunning && c.shown(i) {
			c.cursor = i
			break
		}
	}
	return c.cursor
}

// nextShown returns the step after i that shows, going by dir, or -1 for none.
func (c *Checklist) nextShown(i, dir int) int {
	for j := i + dir; j >= 0 && j < len(c.steps); j += dir {
		if c.shown(j) {
			return j
		}
	}
	return -1
}

// edge returns the first step that shows, from the start for dir 1, or the
// end for -1.
func (c *Checklist) edge(dir int) int {
	if dir > 0 {
		return c.nextShown(-1, 1)
	}
	return c.nextShown(len(c.steps), -1)
}

// moveTo puts the cursor on step i.
func (c *Checklist) moveTo(i int) tea.Cmd {
	if i >= 0 {
		c.cursor = i
	}
	return nil
}

// move moves the cursor to the step after, by dir, that shows, or leaves
// the key to the nodes around the checklist past either end.
func (c *Checklist) move(dir int) tea.Cmd {
	j := c.nextShown(c.cur(), dir)
	if j < 0 {
		return on.Pass
	}
	return c.moveTo(j)
}

// open shows what's under the step at the cursor, or moves to its first
// sub-step, once they show.
func (c *Checklist) open() tea.Cmd {
	i := c.cur()
	switch {
	case i < 0 || !c.expandable(i):
		return on.Pass
	case !c.opened(i):
		c.steps[i].open = openShown
	case c.steps[i].group(i):
		c.cursor = i + 1
	default:
		return on.Pass
	}
	return nil
}

// close hides what's under the step at the cursor, or moves to the step
// it's under, once it's hidden.
func (c *Checklist) close() tea.Cmd {
	i := c.cur()
	switch {
	case i < 0:
		return on.Pass
	case c.expandable(i) && c.opened(i):
		c.steps[i].open = openHidden
	case c.steps[i].parent >= 0:
		c.cursor = c.steps[i].parent
	default:
		return on.Pass
	}
	return nil
}
