// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"slices"
	"strconv"
	"strings"

	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/internal/match"
	tea "charm.land/bubbletea/v2"
)

// item is the row of option o, with key k.
func item[T comparable](k string, o *Option[T]) list.Item {
	return list.Item{Key: k, Title: o.Label, Detail: o.Detail, Disabled: o.Disabled, Reason: o.Why}
}

// rebuild fills the menu with the rows for the query, the cursor on the
// value picked, or the first option, and the ghost text with what it
// suggests.
func (m *Combo[T]) rebuild() {
	q := m.query()
	m.f = nil
	if q != "" && !m.ghostOnly {
		m.f = m.matcher(q)
	}
	var items list.Items
	switch {
	case q == "":
		items = m.everything()
	case m.ghostOnly:
		// What completes what's typed, in the options' order.
		for i := range m.opts {
			if o := &m.opts[i]; match.HasPrefixFold(o.Label, q) {
				items = append(items, item(m.okeys[i], o))
			}
		}
	case m.fresh():
		// As loaded.
		items = make(list.Items, 0, len(m.opts)+2)
		for i := range m.opts {
			items = append(items, item(m.okeys[i], &m.opts[i]))
		}
	default:
		items = m.matches()
	}

	switch {
	case m.ghostOnly:
	case m.loading:
		items = append(items, list.Item{Key: keyLoading, Title: m.spinner.Text(), Disabled: true})
	case m.loadErr != nil:
		items = append(items, list.Item{Key: keyFailed, Title: m.loadErr.Error(), Disabled: true})
	}
	m.creates = ""
	if t := strings.TrimSpace(q); m.creatable && !m.ghostOnly && t != "" {
		if _, _, ok := m.exact(t); !ok {
			m.creates = t
			items = append(items, list.Item{Key: keyCreate, Title: t})
		}
	}
	m.list.SetSource(items)
	m.home()
	m.ghost()
}

// everything is the rows of the recent options, under their heading, and
// then the options, in their groups, as a select's menu has them.
func (m *Combo[T]) everything() list.Items {
	items := make(list.Items, 0, len(m.opts)+len(m.recent)+4)
	recent := make(map[T]bool, len(m.recent))
	if len(m.recent) > 0 {
		h := list.Heading("Recent")
		h.Key = keyRecent
		items = append(items, h)
		for i := range m.recent {
			recent[m.recent[i].Value] = true
			items = append(items, item("r"+strconv.Itoa(i), &m.recent[i]))
		}
	}
	var prev *Option[T]
	for i := range m.opts {
		o := &m.opts[i]
		if recent[o.Value] {
			continue
		}
		if prev == nil || o.Group != prev.Group {
			if prev != nil || len(m.recent) > 0 {
				sep := list.Separator()
				sep.Key = "sep:" + strconv.Itoa(i)
				items = append(items, sep)
			}
			if o.Group != "" {
				h := list.Heading(o.Group)
				h.Key = "group:" + strconv.Itoa(i)
				items = append(items, h)
			}
		}
		prev = o
		items = append(items, item(m.okeys[i], o))
	}
	return items
}

// matches is the rows of the options matching what's typed, best first.
// The list's own filter would match them too, but it would hide the rows
// that aren't options, and the recent ones are matched here as options.
func (m *Combo[T]) matches() list.Items {
	type hit struct{ i, score int }
	hits := make([]hit, 0, len(m.opts))
	var buf []int
	for i := range m.opts {
		score, pos, ok := m.f(m.opts[i].Label, buf[:0])
		buf = pos
		if ok {
			hits = append(hits, hit{i, score})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return b.score - a.score })
	// Room for the rows rebuild adds after the options.
	items := make(list.Items, 0, len(hits)+2)
	for _, h := range hits {
		items = append(items, item(m.okeys[h.i], &m.opts[h.i]))
	}
	return items
}

// lit returns where label matches what's typed, for the rows in sight.
func (m *Combo[T]) lit(label string) []int {
	if m.f == nil {
		return nil
	}
	_, pos, _ := m.f(label, nil)
	return pos
}

// home puts the cursor on the value picked, while the menu shows every
// option, or else on the first.
func (m *Combo[T]) home() {
	if m.query() == "" && m.has {
		for _, k := range []string{m.keyOf(m.picked.Value, m.recent, "r"), m.keyOf(m.picked.Value, m.opts, "o")} {
			if k != "" && m.list.SetCursor(k) {
				m.list.SetSelected(k)
				return
			}
		}
	}
	m.list.SetSelected()
	m.list.Collection().Home()
}

// keyOf is the key of the row of the first of opts with value v, its key
// starting with prefix, or empty.
func (m *Combo[T]) keyOf(v T, opts []Option[T], prefix string) string {
	for i := range opts {
		if opts[i].Value == v {
			return prefix + strconv.Itoa(i)
		}
	}
	return ""
}

// option returns the option of the row with key k, or nil.
func (m *Combo[T]) option(k string) *Option[T] {
	if len(k) < 2 {
		return nil
	}
	i, err := strconv.Atoi(k[1:])
	if err != nil || i < 0 {
		return nil
	}
	switch {
	case k[0] == 'o' && i < len(m.opts):
		return &m.opts[i]
	case k[0] == 'r' && i < len(m.recent):
		return &m.recent[i]
	}
	return nil
}

// index returns the index in the options of o, the option of the row with
// key k, or -1 for a recent one that isn't among them.
func (m *Combo[T]) index(k string, o *Option[T]) int {
	if k[0] == 'o' {
		i, _ := strconv.Atoi(k[1:])
		return i
	}
	for i := range m.opts {
		if m.opts[i].Value == o.Value {
			return i
		}
	}
	return -1
}

// exact returns the option that can be picked whose label is s, ignoring
// case, of the options, or else the recent ones.
func (m *Combo[T]) exact(s string) (Option[T], int, bool) {
	if s = strings.TrimSpace(s); s == "" {
		return Option[T]{}, -1, false
	}
	for i, o := range m.opts {
		if !o.Disabled && strings.EqualFold(o.Label, s) {
			return o, i, true
		}
	}
	for _, o := range m.recent {
		if !o.Disabled && strings.EqualFold(o.Label, s) {
			return o, -1, true
		}
	}
	return Option[T]{}, -1, false
}

// cursor returns the key of the row under the menu's cursor, or empty.
func (m *Combo[T]) cursor() string {
	if _, k, ok := m.list.Cursor(); ok {
		return k
	}
	return ""
}

// pickable reports whether the row under the cursor can be picked: an
// option that isn't disabled, or the one that creates what's typed.
func (m *Combo[T]) pickable() bool {
	k := m.cursor()
	if k == keyCreate {
		return true
	}
	o := m.option(k)
	return o != nil && !o.Disabled
}

// ghost sets the ghost text after what's typed: the rest of the label of
// the option under the cursor, while it starts with what's typed, and the
// menu is open, or the combo suggests with ghost text alone.
func (m *Combo[T]) ghost() {
	q := m.query()
	if q == "" || (!m.ghostOnly && !m.menu.IsOpen()) {
		m.in.SetSuggestion("")
		return
	}
	o := m.option(m.cursor())
	if o == nil || o.Disabled {
		m.in.SetSuggestion("")
		return
	}
	n, ok := match.PrefixFold(o.Label, q)
	if !ok || n >= len(o.Label) {
		m.in.SetSuggestion("")
		return
	}
	// What's typed keeps its case, and the rest is the label's.
	m.in.SetSuggestion(q + o.Label[n:])
}

// step moves the cursor n rows, or opens the menu for n > 0 while it's
// closed.
func (m *Combo[T]) step(n int) tea.Cmd {
	if !m.listing() {
		if n > 0 {
			return m.Open()
		}
		return nil
	}
	m.moved = true
	cmd := m.list.Collection().Step(n)
	m.ghost()
	return cmd
}

// listing reports whether the keys that move go through the options: the
// menu is open, or ghost text alone goes through what completes what's
// typed.
func (m *Combo[T]) listing() bool {
	return m.menu.IsOpen() || (m.ghostOnly && m.query() != "")
}

// accept picks the option whose ghost text shows.
func (m *Combo[T]) accept() tea.Cmd {
	if m.in.Ghost() == "" {
		return nil
	}
	return m.activate(m.cursor())
}

// activate picks the row with key k: an option, or the one that creates
// what's typed.
func (m *Combo[T]) activate(k string) tea.Cmd {
	if k == keyCreate {
		return m.create()
	}
	o := m.option(k)
	if o == nil || o.Disabled {
		return nil
	}
	return m.pick(*o, m.index(k, o))
}

// pick picks o, option i, for the user, closing the menu, and sends what
// changed.
func (m *Combo[T]) pick(o Option[T], i int) tea.Cmd {
	changed := !m.has || m.picked.Value != o.Value || m.committed != o.Label
	m.remember(o)
	m.take(o)
	closed := m.menu.Close()
	if !changed {
		return closed
	}
	return tea.Batch(closed, m.changed(i))
}

// remember puts o first of the recent options.
func (m *Combo[T]) remember(o Option[T]) {
	if m.keep == 0 {
		return
	}
	m.recent = slices.DeleteFunc(m.recent, func(r Option[T]) bool { return r.Value == o.Value })
	m.recent = slices.Insert(m.recent, 0, o)
	m.recent = m.recent[:min(len(m.recent), m.keep)]
	m.measure()
}

// commit takes what's typed, once it's been edited: the option whose label
// it is, or in free text, the text itself, and in a strict combo,
// otherwise, the value picked before, its label put back, or none, for
// nothing typed.
func (m *Combo[T]) commit() tea.Cmd {
	if !m.filtering {
		return nil
	}
	t := m.in.Value()
	if o, i, ok := m.exact(t); ok {
		return m.pick(o, i)
	}
	switch {
	case m.strict && (strings.TrimSpace(t) != "" || !m.has):
		// Not an option, or emptied with none picked: nothing changes.
		m.reset(m.committed)
		return nil
	case m.strict:
		t = ""
	case !m.has && t == m.committed:
		m.reset(t)
		return nil
	}
	m.drop(t)
	return m.changed(-1)
}

// create sends what's typed, for the program to add an option of it, and
// in free text, takes it as the value.
func (m *Combo[T]) create() tea.Cmd {
	t := strings.TrimSpace(m.in.Value())
	if t == "" {
		return nil
	}
	cmds := []tea.Cmd{m.menu.Close()}
	if !m.strict {
		m.drop(t)
		cmds = append(cmds, m.changed(-1))
	} else {
		// The field keeps what's typed until the program picks the option
		// it adds.
		m.filtering = false
		m.rebuild()
	}
	msg := CreateMsg{ID: m.ID(), Text: t}
	if m.onCreate != nil {
		cmds = append(cmds, m.onCreate(msg))
	} else {
		cmds = append(cmds, func() tea.Msg { return msg })
	}
	return tea.Batch(cmds...)
}

// changed sends the value, as the user changed it, option i or none.
func (m *Combo[T]) changed(i int) tea.Cmd {
	msg := ChangeMsg[T]{ID: m.ID(), Index: i, Value: m.picked.Value, Text: m.committed}
	if m.onChange != nil {
		return m.onChange(msg)
	}
	return func() tea.Msg { return msg }
}
