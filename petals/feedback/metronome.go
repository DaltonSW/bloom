// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
)

// parkFor is the longest a beat waits for a spinner to be drawn, or to
// change, before it comes anyway, so spinners that finished, or that are
// hidden, let it go.
const parkFor = 5 * time.Second

// blurGap is the least time between beats while the terminal isn't focused.
const blurGap = time.Second / 5

// Metronome gives spinners one beat at a time to share, so a page of them
// is drawn as often as one is, rather than once for each of them. A
// [Progress] bar moves on beats too, as it sweeps, or shows a time, and
// shares them as a spinner does.
//
// Spinners don't need one given: those in a program share beats on their
// own. Each starts with a metronome of its own, and as it's passed another
// spinner's beat, which only spinners in the same program are, it joins
// that spinner's, leaving its own, which then beats no more. Give spinners
// one with
// [Spinner.Metronome] to set how often it beats, or to keep a group of them
// apart from the rest.
//
// It beats only as what a spinner on it draws changes: as a spinner is
// laid out, it says how long what it drew stays as it is, such as until
// its spin's next frame, and the beat comes then. Spinners of the same
// pace change together, as their frames turn on the clock, so they share
// each beat. A spinner that isn't laid out, such as in a tab that isn't
// shown, asks for no beats at all, and as it's drawn again, it moves on.
//
// However often its spinners change, it beats at most 20 times a second,
// or as [Metronome.FPS] sets, and 5 times a second while the terminal isn't
// focused, which it learns of from the [tea.FocusMsg] and [tea.BlurMsg] its
// spinners are passed. It stops once none of them is spinning, and starts
// again with the first that is.
type Metronome struct {
	gap     time.Duration // the least time between beats, focused
	blurred bool

	// A spinner's own metronome, which others join, counts the spinners on
	// it. Once none are, it's quit, and the beat on its way is dropped.
	own     bool
	members int
	quit    chan struct{}

	gen     uint64        // the beat asked for last
	armedAt time.Time     // when it was asked for, while it's on its way
	due     atomic.Int64  // when it comes, in Unix nanoseconds, as spinners drawn ask
	poke    chan struct{} // tells it to look at due again
}

// beatMsg is a beat of a [Metronome].
type beatMsg struct {
	m   *Metronome
	gen uint64
}

// NewMetronome returns a metronome for spinners to share.
func NewMetronome() *Metronome {
	return &Metronome{gap: time.Second / 20, quit: make(chan struct{}), poke: make(chan struct{}, 1)}
}

// ownMetronome returns a metronome for a spinner of its own, which others
// may join.
func ownMetronome() *Metronome {
	m := NewMetronome()
	m.own, m.members = true, 1
	return m
}

// joins reports whether a spinner on c, of its own, moves to o, as it's
// passed o's beat: o's another spinner's own, and not yet quit, as a beat
// of it may come after its spinners left it. As messages come one at a
// time, the first beat passed to them all gathers them on one.
func (c *Metronome) joins(o *Metronome) bool {
	return c.own && o.own && o != c && o.members > 0
}

// join moves a spinner from c to o, returning o.
func (c *Metronome) join(o *Metronome) *Metronome {
	c.leave()
	o.members++
	return o
}

// leave takes a spinner off the metronome, quitting it once none is left.
func (c *Metronome) leave() {
	c.members--
	if c.members == 0 {
		close(c.quit)
	}
}

// FPS sets the most beats a second the metronome gives while the terminal
// is focused, such as 30. The spins of the package change at most 17 times
// a second, and spinners of the same pace change together, so it matters
// only for many spinners of different paces.
func (c *Metronome) FPS(n int) *Metronome {
	c.gap = time.Second / time.Duration(max(n, 1))
	return c
}

// armed reports whether a beat is on its way. One asked for longer ago
// than it can take has come, and gone to no spinner on the metronome, such
// as one that's no longer passed messages: it's gone for good.
func (c *Metronome) armed() bool {
	return !c.armedAt.IsZero() && time.Since(c.armedAt) < parkFor+time.Second
}

// want asks for the next beat, unless one is on its way already. It comes
// once a spinner on it, laid out, asks for it, or at the latest, after
// parkFor, and never sooner than the least time between beats.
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
	// Commands run on their own goroutines, so it can wait for as long as
	// it takes, and the spinners laid out meanwhile, on the program's, can
	// bring it sooner.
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
				// Its spinners joined another: nothing comes.
				return nil
			}
		}
	}
}

// laidOut notes that a spinner on it is laid out, to be drawn, and that what
// it draws changes in d, or for 0, not until something else changes, such
// as its label: the beat on its way comes by then.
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

// note notes msg, reporting whether it's one of the metronome's beats: the
// first spinner to see the one asked for last finds none on its way any
// more, so it, or the next to want one, asks for the next.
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

// beats is the place on a [Metronome] of what moves on one, a spinner or a
// progress bar: the one it was given, or else its own, or that of those it
// joined.
type beats struct{ m *Metronome }

// metronome returns the metronome it moves on, making its own the first
// time.
func (b *beats) metronome() *Metronome {
	if b.m == nil {
		b.m = ownMetronome()
	}
	return b.m
}

// setMetronome moves it to m, leaving its own, or nil to go back to
// sharing the program's beats.
func (b *beats) setMetronome(m *Metronome) {
	if b.m != nil && b.m.own {
		b.m.leave()
	}
	b.m = m
}

// beat notes msg, reporting whether it's a beat of its metronome. Passed
// the beat of another's own metronome, in the same program, it joins that
// one, so they share beats from then on.
func (b *beats) beat(msg tea.Msg) bool {
	m := b.metronome()
	if bm, ok := msg.(beatMsg); ok && m.joins(bm.m) {
		m = m.join(bm.m)
		b.m = m
	}
	return m.note(msg)
}
