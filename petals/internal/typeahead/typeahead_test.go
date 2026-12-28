// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package typeahead

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestBuffer(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var b Buffer
		steps := []struct {
			s      string
			after  time.Duration
			prefix string
			next   bool
		}{
			{"b", 0, "b", true},                        // the first letter moves on
			{"l", 100 * time.Millisecond, "bl", false}, // more letters narrow from here
			{"x", 2 * time.Second, "x", true},          // a pause starts over
			{"x", 100 * time.Millisecond, "x", true},   // a repeated letter moves on
			{"x", 100 * time.Millisecond, "x", true},
			{"y", 100 * time.Millisecond, "xxxy", false},
		}
		for i, st := range steps {
			time.Sleep(st.after)
			prefix, next := b.Type(time.Now(), st.s)
			if prefix != st.prefix || next != st.next {
				t.Errorf("step %d, %q: got %q %v, want %q %v", i, st.s, prefix, next, st.prefix, st.next)
			}
		}
	})
}

func TestFind(t *testing.T) {
	t.Parallel()

	items := []string{"apple", "Banana", "blueberry", "cherry"}
	text := func(i int) (string, bool) { return items[i], items[i] != "blueberry" }
	tests := []struct {
		start  int
		prefix string
		want   int
	}{
		{0, "b", 1},
		{2, "b", 1},  // wraps around, skipping blueberry
		{-1, "a", 0}, // with no current item
		{0, "BAN", 1},
		{0, "z", -1},
	}
	for _, tt := range tests {
		if got := Find(len(items), tt.start, tt.prefix, text); got != tt.want {
			t.Errorf("Find(%d, %q) = %d, want %d", tt.start, tt.prefix, got, tt.want)
		}
	}
	if got := Find(0, 0, "a", text); got != -1 {
		t.Errorf("Find in none = %d", got)
	}
}
