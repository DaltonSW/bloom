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

// loadMsg says that the wait for typing to pause is over, so request seq can
// load its options.
type loadMsg struct {
	id  bloom.ID
	seq int
}

// loadedMsg holds the options that request seq loaded for query, or
// its error.
type loadedMsg[T comparable] struct {
	id    bloom.ID
	seq   int
	query string
	opts  []Option[T]
	err   error
}

// request starts a request for the options of the query, after the load
// delay, and the spinner that shows while they load. It cancels the request
// in progress, if any, because that request's answer would be dropped.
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

// fetch returns a command that loads the options of the query.
func (m *Combo[T]) fetch() tea.Cmd {
	ctx, stop := context.WithCancel(context.Background()) //nolint:gosec // cancel calls it when the next request goes out or this one comes back.
	m.stop = stop
	id, seq, q, load := m.ID(), m.seq, m.query(), m.load
	return func() tea.Msg {
		opts, err := load(ctx, q)
		return loadedMsg[T]{id: id, seq: seq, query: q, opts: opts, err: err}
	}
}

// cancel cancels the request in progress, if any. It also forgets the
// request, so that its context isn't held and calling cancel again
// does nothing.
func (m *Combo[T]) cancel() {
	if m.stop != nil {
		m.stop()
		m.stop = nil
	}
}
