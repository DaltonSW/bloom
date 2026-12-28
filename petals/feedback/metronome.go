// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
)

// parkFor is the longest a beat waits for a spinner to be drawn or to
// change. After that it comes anyway, so that spinners that finished or are
// hidden don't hold it forever.
const parkFor = 5 * time.Second

// blurGap is the least time between beats while the terminal isn't focused.
const blurGap = time.Second / 5

// Metronome sets when spinners and progress bars are drawn again. Everything
// on a metronome shares its beats, so a page of spinners is drawn as often
// as one spinner is, rather than once for each. A [Progress] bar uses beats
// too, for example while it sweeps or shows a time.
//
// You don't usually need to make one, because the spinners in a program
// share beats on their own. Give spinners a metronome with
// [Spinner.Metronome] to set how often they're drawn, or to keep a group of
// them apart from the rest.
//
// A metronome beats only when something on it changes. When a spinner is
// laid out, it reports how long its drawing stays the same, for example
// until the next frame of its spin. The next beat comes then. Spinners with
// the same pace change at the same moments, because their frames follow the
// clock, so they share each beat. A spinner that isn't laid out, such as one
// in a hidden tab, asks for no beats. It moves again once it's laid out.
//
// There are at most 20 beats a second, or as many as [Metronome.FPS] sets,
// and at most 5 a second while the terminal isn't focused. The metronome
// learns of the terminal's focus from the [tea.FocusMsg] and [tea.BlurMsg]
// passed to its spinners. It stops once none of its spinners is spinning,
// and starts again when one starts.
//
// Each spinner starts with a metronome of its own. When it's passed a beat
// from another spinner's own metronome, it joins that metronome and stops
// using its own. Only spinners in the same program are passed each other's
// beats, so only those join.
type Metronome struct {
	gap     time.Duration // the least time between beats while the terminal is focused
	blurred bool

	// own is set for a metronome that a spinner made for itself, which other
	// spinners can join. members counts the spinners on it. When none are
	// left, quit is closed, which drops the beat on its way.
	own     bool
	members int
	quit    chan struct{}

	gen     uint64        // the number of the last beat asked for
	armedAt time.Time     // when that beat was asked for, or zero if none is on its way
	due     atomic.Int64  // when it comes, in Unix nanoseconds, moved earlier as spinners are laid out
	poke    chan struct{} // tells the waiting beat to read due again
}

// beatMsg is beat number gen of the [Metronome] m.
type beatMsg struct {
	m   *Metronome
	gen uint64
}

// NewMetronome returns a metronome for spinners to share.
func NewMetronome() *Metronome {
	return &Metronome{gap: time.Second / 20, quit: make(chan struct{}), poke: make(chan struct{}, 1)}
}

// ownMetronome returns a metronome that a spinner makes for itself, which
// other spinners can join.
func ownMetronome() *Metronome {
	m := NewMetronome()
	m.own, m.members = true, 1
	return m
}

// joins reports whether a spinner on c moves to o when it's passed o's beat.
// It does if both are metronomes that spinners made for themselves, and o
// still has spinners on it. A beat of o can arrive after all of its spinners
// left it.
//
// Messages come one at a time, so the first beat passed to all of a
// program's spinners gathers them on one metronome.
func (c *Metronome) joins(o *Metronome) bool {
	return c.own && o.own && o != c && o.members > 0
}

// join moves a spinner from c to o, and returns o.
func (c *Metronome) join(o *Metronome) *Metronome {
	c.leave()
	o.members++
	return o
}

// leave takes a spinner off the metronome, and closes quit once none
// is left.
func (c *Metronome) leave() {
	c.members--
	if c.members == 0 {
		close(c.quit)
	}
}

// FPS sets the most beats a second while the terminal is focused, such as
// 30. The default is 20.
//
// It matters only for many spinners of different paces. The package's
// spins change at most 17 times a second, and spinners of the same pace
// change together.
func (c *Metronome) FPS(n int) *Metronome {
	c.gap = time.Second / time.Duration(max(n, 1))
	return c
}

// armed reports whether a beat is on its way. A beat asked for longer ago
// than it can take to arrive is taken to be lost. That happens if it went to
// no spinner on the metronome, for example because its spinner is no longer
// passed messages.
func (c *Metronome) armed() bool {
	return !c.armedAt.IsZero() && time.Since(c.armedAt) < parkFor+time.Second
}

// want returns a command for the next beat, or nil if one is already on its
// way. The beat comes when a spinner that's been laid out needs it, or
// after parkFor at the latest. It never comes sooner than the least time
// between beats.
func (c *Metronome) want() tea.Cmd {
	if c.armed() {
		return nil
	}
	c.gen++
	msg := beatMsg{m: c, gen: c.gen}
	now := time.Now()
	gap := c.gap
	if c.blurred {
		gap = max(gap, blurGap)
	}
	earliest := now.Add(gap)
	c.armedAt = now
	c.due.Store(now.Add(parkFor).UnixNano())
	// A command runs on its own goroutine, so it can wait for as long as it
	// needs to. Meanwhile, spinners laid out on the program's goroutine can
	// make it finish sooner.
	return func() tea.Msg {
		t := time.NewTimer(parkFor)
		defer t.Stop()
		for {
			at := time.Unix(0, c.due.Load())
			if at.Before(earliest) {
				at = earliest
			}
			t.Reset(time.Until(at))
			select {
			case <-t.C:
				return msg
			case <-c.poke:
			case <-c.quit:
				// Its spinners left for another metronome, so no beat comes.
				return nil
			}
		}
	}
}

// laidOut notes that a spinner on the metronome was laid out, and that what
// it draws changes after d. The beat on its way then comes by that time. If
// d is 0, the drawing doesn't change until something else does, such as the
// spinner's label, and laidOut does nothing.
func (c *Metronome) laidOut(d time.Duration) {
	if !c.armed() || d <= 0 {
		return
	}
	at := time.Now().Add(d).UnixNano()
	if at >= c.due.Load() {
		return
	}
	c.due.Store(at)
	select {
	case c.poke <- struct{}{}:
	default:
	}
}

// note handles msg, and reports whether it's one of the metronome's beats.
// When the last beat asked for arrives, note records that no beat is on its
// way. The spinner that got it, or the next one to call want, can then ask
// for another.
func (c *Metronome) note(msg tea.Msg) bool {
	switch m := msg.(type) {
	case tea.FocusMsg:
		c.blurred = false
	case tea.BlurMsg:
		c.blurred = true
	case beatMsg:
		if m.m != c {
			return false
		}
		if m.gen == c.gen {
			c.armedAt = time.Time{}
		}
		return true
	}
	return false
}

// beats holds the [Metronome] that a spinner, progress bar or checklist
// moves on. That's the one the program gave it, the one it made for itself,
// or another's that it joined.
type beats struct{ m *Metronome }

// metronome returns the metronome in use, and makes one the first time if
// none was given.
func (b *beats) metronome() *Metronome {
	if b.m == nil {
		b.m = ownMetronome()
	}
	return b.m
}

// setMetronome switches to m, leaving the metronome made or joined so far.
// Nil goes back to sharing the program's beats.
func (b *beats) setMetronome(m *Metronome) {
	if b.m != nil && b.m.own {
		b.m.leave()
	}
	b.m = m
}

// beat handles msg, and reports whether it's a beat of the metronome in use.
// If msg is a beat of a metronome that another spinner made for itself, beat
// joins that metronome, so the two share beats from then on.
func (b *beats) beat(msg tea.Msg) bool {
	m := b.metronome()
	if bm, ok := msg.(beatMsg); ok && m.joins(bm.m) {
		m = m.join(bm.m)
		b.m = m
	}
	return m.note(msg)
}
