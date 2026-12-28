// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"testing"
	"time"
)

var clockStart = time.Date(2026, 3, 4, 14, 2, 30, 250e6, time.UTC)

func TestClockText(t *testing.T) {
	t.Parallel()

	now := clockStart
	c := NewClock()
	c.now = func() time.Time { return now }
	for _, tt := range []struct {
		layout, want string
		next         time.Duration
	}{
		{"15:04", "14:02", 29750 * time.Millisecond},
		{"15:04:05", "14:02:30", 750 * time.Millisecond},
		{"3:04 PM", "2:02 PM", 29750 * time.Millisecond},
	} {
		c.Format(tt.layout)
		if got := c.Text(); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.layout, got, tt.want)
		}
		if got := c.next(); got != tt.next {
			t.Errorf("%s: changes in %v, want %v", tt.layout, got, tt.next)
		}
	}
	if c.Left() != 0 {
		t.Errorf("a clock of the time of day has %v left", c.Left())
	}
}

// TestCountdown checks each text, and that it changes when next says, and
// not a millisecond sooner.
func TestCountdown(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		left       time.Duration
		want, then string
	}{
		{80 * time.Hour, "3d", "2d"},
		{48 * time.Hour, "2d", "47h59m"},
		{65 * time.Minute, "1h05m", "1h04m"},
		{time.Hour, "1h00m", "59m"},
		{28 * time.Minute, "28m", "27m"},
		{28*time.Minute + 30*time.Second, "28m", "27m"},
		{time.Minute, "1m", "59s"},
		{42*time.Second - 300*time.Millisecond, "42s", "41s"},
		{time.Second, "1s", "0s"},
		{time.Millisecond, "1s", "0s"},
	} {
		now := clockStart
		c := NewCountdown(now.Add(tt.left))
		c.now = func() time.Time { return now }
		if got := c.Text(); got != tt.want {
			t.Errorf("%v: got %q, want %q", tt.left, got, tt.want)
		}
		wait := c.next()
		now = clockStart.Add(wait - time.Millisecond)
		if got := c.Text(); wait > time.Millisecond && got != tt.want {
			t.Errorf("%v: changed to %q before %v", tt.left, got, wait)
		}
		now = clockStart.Add(wait)
		if got := c.Text(); got != tt.then {
			t.Errorf("%v: got %q after %v, want %q", tt.left, got, wait, tt.then)
		}
	}
}

func TestClockUpdate(t *testing.T) {
	t.Parallel()

	now := clockStart
	c, other := NewCountdown(now.Add(time.Minute)), NewClock()
	c.now = func() time.Time { return now }
	if c.Start() == nil {
		t.Fatal("it doesn't tick")
	}
	first := clockMsg{c: c, run: c.run}
	if cmd, used := c.Update(first); cmd == nil || !used {
		t.Fatal("a tick didn't ask for the next one")
	}
	if _, used := other.Update(first); used {
		t.Fatal("a clock used another's tick")
	}

	// Starting it again drops the ticks from before, so that it doesn't
	// tick twice as often.
	c.Until(now.Add(time.Hour)).Start()
	if cmd, used := c.Update(first); cmd != nil || used {
		t.Fatal("it used a tick from before it was started again")
	}

	// It stops once no time is left.
	now = now.Add(2 * time.Hour)
	if cmd, used := c.Update(clockMsg{c: c, run: c.run}); cmd != nil || !used {
		t.Fatal("it still ticks with no time left")
	}
	if got := c.Text(); got != "0s" || c.Left() != 0 {
		t.Fatalf("it says %q with %v left, once over", got, c.Left())
	}
}
