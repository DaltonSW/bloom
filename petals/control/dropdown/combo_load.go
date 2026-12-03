// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"context"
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
// starts the spinner that says they're on their way. The request on its
// way, if any, is canceled: its answer would be dropped.
func (m *Combo[T]) request() tea.Cmd {
	m.cancel()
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
	ctx, stop := context.WithCancel(context.Background()) //nolint:gosec // cancel calls it, as the next request goes out or this one comes back.
	m.stop = stop
	id, seq, q, load := m.ID(), m.seq, m.query(), m.load
	return func() tea.Msg {
		opts, err := load(ctx, q)
		return loadedMsg[T]{id: id, seq: seq, query: q, opts: opts, err: err}
	}
}

// cancel cancels the request on its way, if any, and forgets it, so its
// context isn't held, and a second call does nothing.
func (m *Combo[T]) cancel() {
	if m.stop != nil {
		m.stop()
		m.stop = nil
	}
}
