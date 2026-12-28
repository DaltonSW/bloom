// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"fmt"
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
)

// big returns n items, in groups of 100 under headings.
func big(n int) Items {
	out := make(Items, 0, n+n/100)
	for i := range n {
		if i%100 == 0 {
			out = append(out, Heading("group "+strconv.Itoa(i/100)))
		}
		out = append(out, Item{
			Key: strconv.Itoa(i), Title: fmt.Sprintf("service-%d", i),
			Detail: "ok · 3 replicas", Hint: "v1." + strconv.Itoa(i%10),
		})
	}
	return out
}

// BenchmarkLayout draws lists of increasing length. Each should cost the
// same, because only the rows in sight are laid out.
func BenchmarkLayout(b *testing.B) {
	for _, n := range []int{10, 10_000, 1_000_000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			m := New(big(n))
			m.Collection().Step(n / 2)
			r := bloom.New()
			b.ReportAllocs()
			for b.Loop() {
				r.Render(80, 40, m)
			}
		})
	}
}

func BenchmarkFilter(b *testing.B) {
	m := New(big(100_000))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// The query grows by a letter each time, as if typed, then starts
		// over.
		m.Filter("svc-9v1"[:1+i%7])
		i++
	}
}
