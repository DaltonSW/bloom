// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
)

// loadMsg asks for the options of request seq, once typing has paused.
type loadMsg struct {
	id  bloom.ID
	seq int
}

// loadedMsg is the options loaded for request seq, for query.
type loadedMsg[T comparable] struct {
	id    bloom.ID
	seq   int
	query string
	opts  []Option[T]
	err   error
}

// request asks for the options of the query, after the load delay, and
// starts the spinner that says they're on their way.
func (m *Combo[T]) request() tea.Cmd {
	m.seq++
	var spin tea.Cmd
	if !m.loading {
		m.loading = true
		spin = m.spin()
	}
	id, seq := m.ID(), m.seq
	if m.loadDelay <= 0 {
		return tea.Batch(spin, m.fetch())
	}
	return tea.Batch(spin, tea.Tick(m.loadDelay, func(time.Time) tea.Msg { return loadMsg{id: id, seq: seq} }))
}

// fetch loads the options of the query, in a command.
func (m *Combo[T]) fetch() tea.Cmd {
	id, seq, q, load := m.ID(), m.seq, m.query(), m.load
	return func() tea.Msg {
		opts, err := load(q)
		return loadedMsg[T]{id: id, seq: seq, query: q, opts: opts, err: err}
	}
}
