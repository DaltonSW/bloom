// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"cmp"
	"maps"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// expanded runs OnExpand for a branch expanded or collapsed, and for one
// whose children aren't read yet, expanded, asks for them.
func (m *Model) expanded(msg collection.ExpandMsg) tea.Cmd {
	ev := m.event(msg.Event)
	var cmd tea.Cmd
	if m.onExpand != nil {
		cmd = m.onExpand(ExpandMsg{Event: ev, Expanded: msg.Expanded})
	} else {
		out := ExpandMsg{Event: ev, Expanded: msg.Expanded}
		cmd = func() tea.Msg { return out }
	}
	if msg.Expanded && ev.Item.unread() && !m.Loading(ev.Key) {
		cmd = tea.Batch(cmd, m.load(ev))
	}
	return cmd
}

// load asks for the children of the branch of ev, showing they're loading.
func (m *Model) load(ev Event) tea.Cmd {
	m.reads[ev.Key] = readState{}
	return tea.Batch(m.spinning(), m.emitEvent(ev, m.onLoad, loadMsg))
}

// emitEvent runs fn with ev, or sends msg of it.
func (m *Model) emitEvent(ev Event, fn func(Event) tea.Cmd, msg func(Event) tea.Msg) tea.Cmd {
	if fn != nil {
		return fn(ev)
	}
	return func() tea.Msg { return msg(ev) }
}

// spinning starts the spinner, if it isn't turning, and returns the command
// that turns it.
func (m *Model) spinning() tea.Cmd {
	if m.spin.Animating() {
		return nil
	}
	every := m.st().Spinner.Every
	if every <= 0 {
		return nil
	}
	m.spin = anim.NewTicker(anim.FPS(max(int(time.Second/every), 1)))
	return m.spin.Start()
}

// readState is where reading a branch's children is.
type readState struct {
	// failed is why they couldn't be read, or empty while they're read.
	failed string
}

// Loaded says the children of the branch with key k are read, or with err,
// why they couldn't be: the branch stops loading, and the tree reads its
// items again, which now have its children. A branch that failed is
// collapsed, and shows why; expanding it, or r, tries again.
func (m *Model) Loaded(k string, err error) *Model {
	delete(m.reads, k)
	if err != nil {
		m.reads[k] = readState{failed: cmp.Or(err.Error(), "couldn't be read")}
		m.rows.SetExpanded(k, false)
	}
	return m.SetSource(m.src)
}

// Loading reports whether the children of the branch with key k are being
// read.
func (m *Model) Loading(k string) bool {
	r, ok := m.reads[k]
	return ok && r.failed == ""
}

// Failed returns why the children of the branch with key k couldn't be
// read, or empty when they could, or haven't been tried.
func (m *Model) Failed(k string) string { return m.reads[k].failed }

// Retry reads the children of the branch with key k again, after they
// couldn't be, expanding it, as r does on it: it runs OnLoad.
func (m *Model) Retry(k string) tea.Cmd {
	if m.Failed(k) == "" {
		return nil
	}
	j := -1
	for i := range m.rows.Len() {
		if m.rows.Row(i).Key == k {
			j = i
			break
		}
	}
	if j < 0 {
		return nil
	}
	r := m.rows.Row(j)
	m.rows.SetExpanded(k, true)
	return m.load(Event{ID: m.sh.ID, Key: k, Item: item(r.Source, r.Index), Index: r.Index})
}

// settle forgets the branches loading, or that failed, that are gone, and
// stops those loading whose children are now given, and the spinner once
// none are.
func (m *Model) settle() {
	if left := len(m.reads); left > 0 {
		seen := make(map[string]bool, left)
		walk(m.src, func(it *Item) bool {
			k := it.key()
			if r, ok := m.reads[k]; ok {
				seen[k] = true
				left--
				if r.failed == "" && !it.unread() {
					delete(m.reads, k)
				}
			}
			return left > 0
		})
		maps.DeleteFunc(m.reads, func(k string, _ readState) bool { return !seen[k] })
	}
	for _, r := range m.reads {
		if r.failed == "" {
			return
		}
	}
	m.spin.Stop()
}

// arrow is what goes in a branch's arrow's place: the spinner while its
// children load, or the mark of their failing, or nil for its arrow.
func (m *Model) arrow(r collection.Row) bloom.Child {
	st := &m.drawn
	loading, failed := style.Onto(st.Loading, fillOf(r)), style.Onto(st.Failed, fillOf(r))
	if reversed(r) {
		loading, failed = r.Ink.Text.Bold(true), r.Ink.Text.Bold(true)
	}
	switch {
	case m.Loading(r.Key) && st.Spinner.Len() > 0:
		glyph := st.Spinner.Text(st.Spinner.Index(m.spin.Elapsed()))
		return bloom.Text(glyph).Style(loading).NoWrap()
	case m.Failed(r.Key) != "":
		return bloom.Text(st.FailedMark).Style(failed).NoWrap()
	}
	return nil
}

// fillOf is row r's fill, which its text carries.
func fillOf(r collection.Row) lipgloss.Style {
	return lipgloss.NewStyle().Background(r.Ink.Text.GetBackground()).Reverse(r.Ink.Text.GetReverse())
}
