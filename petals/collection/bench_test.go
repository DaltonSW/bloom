// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"fmt"
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
)

// big returns n items with keys and texts like those of a listing of files.
func big(n int) Items {
	out := make(Items, n)
	for i := range out {
		out[i] = Item{Key: strconv.Itoa(i), Text: fmt.Sprintf("internal/pkg%d/file_%d_config.go", i%97, i)}
	}
	return out
}

func BenchmarkLayout(b *testing.B) {
	m := New(big(1_000_000))
	r := bloom.New()
	m.Step(500_000)
	b.ReportAllocs()
	for b.Loop() {
		r.Render(80, 40, m)
	}
}

func BenchmarkSetSource(b *testing.B) {
	src := big(1_000_000)
	m := New(src)
	b.ReportAllocs()
	for b.Loop() {
		m.SetSource(src)
	}
}

func BenchmarkFilter(b *testing.B) {
	m := New(big(100_000))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// The query grows by a letter each time, as if typed, then starts
		// over.
		q := "pkg9cfg"[:1+i%7]
		m.Filter(q)
		i++
	}
}

func BenchmarkStep(b *testing.B) {
	m := New(big(1_000_000))
	b.ReportAllocs()
	for b.Loop() {
		m.Step(1)
		m.Step(-1)
	}
}
