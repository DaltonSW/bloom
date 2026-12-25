// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"context"
	"slices"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
)

// LoadDelay sets how long typing pauses before a page's [Page.Load] is
// asked for commands, 120ms by default, so it isn't asked for each letter
// typed.
func (m *Model) LoadDelay(d time.Duration) *Model { m.loadDelay = max(d, 0); return m }

// LoadingText sets what the palette says while a page's commands load,
// "Searching…" by default.
func (m *Model) LoadingText(s string) *Model { m.spinner.Label(s); return m }

// Loading reports whether the page on top is loading commands.
func (m *Model) Loading() bool { return m.loading }

// loadMsg asks for the load seq once typing has paused.
type loadMsg struct {
	id  bloom.ID
	seq int
}

// streamMsg is commands of the load seq, as they arrive, or its end, with
// done set, and err, why it failed. next waits for what comes after them.
type streamMsg struct {
	id   bloom.ID
	seq  int
	cmds []Command
	done bool
	err  error
	next tea.Cmd
}

// request asks the page on top for its commands, for the query, in place
// of those it loaded before: at once, as a page opens, or once typing
// pauses.
func (m *Model) request(now bool) tea.Cmd {
	lv := m.top()
	m.cancelLoad()
	if n := len(lv.page.Commands); len(lv.cmds) > n {
		lv.cmds = lv.cmds[:n]
		if m.command(m.previewed) == nil {
			// Another command may be loaded in its place.
			m.previewed = ""
		}
	}
	if lv.page.Load == nil {
		return nil
	}
	m.loading = true
	spin := m.spin()
	if now || m.loadDelay <= 0 {
		return tea.Batch(spin, m.fetch())
	}
	msg := loadMsg{id: m.id, seq: m.seq}
	return tea.Batch(spin, tea.Tick(m.loadDelay, func(time.Time) tea.Msg { return msg }))
}

// cancelLoad stops the load on its way, if any: what it sends from now on
// is dropped.
func (m *Model) cancelLoad() {
	m.seq++
	if m.stop != nil {
		m.stop()
		m.stop = nil
	}
	if m.loading {
		m.loading = false
		m.spinner.Finish(feedback.Running)
	}
	m.loadErr = nil
}

// fetch returns the command that runs the page on top's Load on a
// goroutine of its own, and waits for the first of what it sends. What's
// sent faster than the palette takes it arrives together, as the rows are
// built anew each time.
func (m *Model) fetch() tea.Cmd {
	lv := m.top()
	load, query := lv.page.Load, m.in.Value()
	ctx, cancel := context.WithCancel(context.Background())
	m.stop = cancel
	id, seq := m.id, m.seq
	ch := make(chan streamMsg, 64)

	var next tea.Cmd
	next = func() tea.Msg {
		select {
		case msg := <-ch:
			for range cap(ch) {
				if msg.done || len(ch) == 0 {
					break
				}
				more := <-ch // there's no one else to take it
				msg.cmds = append(msg.cmds, more.cmds...)
				msg.done, msg.err = more.done, more.err
			}
			msg.id, msg.seq = id, seq
			if !msg.done {
				msg.next = next
			}
			return msg
		case <-ctx.Done():
			return nil
		}
	}
	return func() tea.Msg {
		go func() {
			send := func(cmds ...Command) {
				if len(cmds) == 0 {
					return
				}
				select {
				case ch <- streamMsg{cmds: slices.Clone(cmds)}:
				case <-ctx.Done():
				}
			}
			err := load(ctx, query, send)
			select {
			case ch <- streamMsg{done: true, err: err}:
			case <-ctx.Done():
			}
		}()
		return next()
	}
}

// updateLoad handles the messages of the palette's loads, and its
// spinner's, reporting whether msg was one.
func (m *Model) updateLoad(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case loadMsg:
		if msg.id != m.id {
			return nil, false
		}
		if msg.seq == m.seq {
			return m.fetch(), true
		}
		return nil, true
	case streamMsg:
		if msg.id != m.id {
			return nil, false
		}
		if msg.seq != m.seq {
			return nil, true
		}
		return m.arrived(msg), true
	}
	return m.spinner.Update(msg)
}

// arrived adds the commands of msg to the page on top, or ends its load,
// returning what waits for more.
func (m *Model) arrived(msg streamMsg) tea.Cmd {
	lv := m.top()
	lv.cmds = append(lv.cmds, msg.cmds...)
	if msg.done {
		m.cancelLoad()
		m.loadErr = msg.err
	}
	m.rebuild()
	if !m.moved {
		m.home()
	}
	return tea.Batch(msg.next, m.syncPreview())
}
