// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "testing"

// BenchmarkStep times a step of the world of a 200×120 cell screen, which is
// 200×240 pixels. It covers two cases:
//
//   - In rain, it has rained long enough to pile up, so most pixels have
//     settled.
//   - In falling, every pixel is falling. Each step pours a row of sand
//     across the top, and removes what reaches the floor.
func BenchmarkStep(b *testing.B) {
	b.Run("rain", func(b *testing.B) {
		wd := newWorld(1)
		wd.resize(200, 240)
		wd.scene()
		run(b, wd, 600, func(i int) { wd.rain(i) })
	})
	b.Run("falling", func(b *testing.B) {
		wd := newWorld(1)
		wd.resize(200, 240)
		run(b, wd, 600, func(i int) {
			for x := range wd.w {
				wd.set(x, 0, sand, i)
				wd.set(x, wd.h-1, empty, 0)
			}
		})
	})
}

// run takes warm steps of wd to set it up, then steps it for the benchmark.
// It calls each before every step. It reports the time per pixel that isn't
// empty, and the average number of those pixels.
func run(b *testing.B, wd *world, warm int, each func(i int)) {
	b.Helper()
	for i := range warm {
		each(i)
		wd.update()
	}
	var grains int
	for i := 0; b.Loop(); i++ {
		each(i)
		wd.update()
		grains += wd.grains
	}
	b.ReportMetric(float64(b.Elapsed())/float64(grains), "ns/grain")
	b.ReportMetric(float64(grains)/float64(b.N), "grains")
}

// TestGrains checks that the world's count of pixels that aren't empty
// matches its pixels. It checks after liquids have flowed, steam has risen
// and vanished, and pixels have been painted and erased.
func TestGrains(t *testing.T) {
	t.Parallel()
	wd := newWorld(1)
	wd.resize(80, 60)
	wd.scene()
	for i := range 400 {
		wd.rain(i)
		if i%50 == 0 {
			wd.paint(40, 30, 6, empty, 0)
			wd.paint(20, 10, 4, water, 0)
		}
		wd.update()
	}
	want := 0
	for _, p := range wd.px {
		if p.mat != empty {
			want++
		}
	}
	if wd.grains != want {
		t.Fatalf("grains = %d, want %d", wd.grains, want)
	}
}
