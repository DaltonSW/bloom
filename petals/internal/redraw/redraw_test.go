// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package redraw

import (
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestFrames(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		after, d time.Duration
		want     int
	}{
		"all of them":         {0, 100 * time.Millisecond, 6},
		"after some":          {50 * time.Millisecond, 100 * time.Millisecond, 3},
		"long overdue":        {-time.Hour, 100 * time.Millisecond, 6},
		"only the last":       {95 * time.Millisecond, 100 * time.Millisecond, 1},
		"all already asked":   {100 * time.Millisecond, 100 * time.Millisecond, 0},
		"shorter than others": {200 * time.Millisecond, 100 * time.Millisecond, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				start, n, last := time.Now(), 0, time.Duration(0)
				var run func(cmd tea.Cmd)
				run = func(cmd tea.Cmd) {
					if cmd == nil {
						return
					}
					switch msg := cmd().(type) {
					case tea.BatchMsg:
						for _, c := range msg {
							run(c)
						}
					case Msg:
						n++
						last = max(last, time.Since(start))
					}
				}
				run(Frames(tt.after, tt.d))
				if n != tt.want {
					t.Errorf("Frames(%v, %v) asked for %d frames, want %d", tt.after, tt.d, n, tt.want)
				}
				if n > 0 && last < tt.d {
					t.Errorf("the last frame is %v in, want one %v in", last, tt.d)
				}
			})
		})
	}
}
