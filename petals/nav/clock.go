// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"fmt"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Clock is the text of the time of day, or of the time left until something,
// such as when a session ends. It draws nothing itself. Put its
// [Clock.Text] in a [Segment], or anywhere else.
//
// Start it, return the command, and pass it every message. The program is
// then drawn again each time the text changes, which is once a minute for
// most clocks, and not in between.
type Clock struct {
	layout string
	until  time.Time // zero for the time of day
	now    func() time.Time
	run    int // counts the calls to Start, so that only the last one's ticks count
}

// clockMsg says that the text of clock c changed.
type clockMsg struct {
	c   *Clock
	run int
}

// NewClock returns a clock of the time of day, such as "14:02".
func NewClock() *Clock { return &Clock{layout: "15:04", now: time.Now} }

// NewCountdown returns a clock of the time left until t, such as "3d",
// "1h05m", "28m" or "42s". It stops at "0s".
func NewCountdown(t time.Time) *Clock { return NewClock().Until(t) }

// Format sets the layout of the time of day, as for [time.Time.Format]. The
// default is "15:04". The text is updated each second if the layout shows
// seconds, and otherwise each minute.
func (c *Clock) Format(layout string) *Clock { c.layout = layout; return c }

// Until makes the clock count down to t, for example once a session is
// renewed. If the clock has started, start it again.
func (c *Clock) Until(t time.Time) *Clock {
	// Without t's monotonic reading, the time that the computer sleeps
	// counts too.
	c.until = t.Round(0)
	return c
}

// Start starts the clock. Return the command, which keeps the text up
// to date.
func (c *Clock) Start() tea.Cmd {
	c.run++
	return c.tick()
}

// Update handles the clock's ticks, and reports whether it used msg. Pass it
// every message.
func (c *Clock) Update(msg tea.Msg) (tea.Cmd, bool) {
	if m, ok := msg.(clockMsg); !ok || m.c != c || m.run != c.run {
		return nil, false
	}
	return c.tick(), true
}

// Left returns the time left until the time the clock counts down to. It is
// 0 once that has passed, and for a clock of the time of day. Use it, for
// example, to pick a [Segment.Tone] once little is left.
func (c *Clock) Left() time.Duration {
	if c.until.IsZero() {
		return 0
	}
	return max(c.until.Sub(c.now()), 0)
}

// Text returns the time now, or the time left.
func (c *Clock) Text() string {
	if c.until.IsZero() {
		return c.now().Format(c.layout)
	}
	text, _ := timeLeft(c.Left())
	return text
}

// tick returns a command for when the text next changes, or nil if it won't.
func (c *Clock) tick() tea.Cmd {
	wait := c.next()
	if wait <= 0 {
		return nil
	}
	msg := clockMsg{c: c, run: c.run}
	return tea.Tick(wait, func(time.Time) tea.Msg { return msg })
}

// next returns how long until the text changes, or 0 if it won't.
func (c *Clock) next() time.Duration {
	if !c.until.IsZero() {
		_, wait := timeLeft(c.Left())
		return wait
	}
	now := c.now()
	into := time.Duration(now.Nanosecond())
	minute := now.Add(-into - time.Duration(now.Second())*time.Second)
	if minute.Format(c.layout) != minute.Add(time.Second).Format(c.layout) {
		return time.Second - into
	}
	return minute.Add(time.Minute).Sub(now)
}

// timeLeft returns the text for d, and how long it stays the same, or 0 if d
// is over. A part of a second counts as a whole one, so that "0s" means that
// no time is left. Otherwise, the text never says more than is left.
func timeLeft(d time.Duration) (text string, lasts time.Duration) {
	if d <= 0 {
		return "0s", 0
	}
	sec := int((d + time.Second - 1) / time.Second)
	unit := 60
	switch {
	case sec < 60:
		text, unit = strconv.Itoa(sec)+"s", 1
	case sec < 3600:
		text = strconv.Itoa(sec/60) + "m"
	case sec < 48*3600:
		text = fmt.Sprintf("%dh%02dm", sec/3600, sec/60%60)
	default:
		text, unit = strconv.Itoa(sec/86400)+"d", 86400
	}
	// The text changes once a second less than the unit's start is left.
	return text, d - time.Duration(sec-sec%unit-1)*time.Second
}
