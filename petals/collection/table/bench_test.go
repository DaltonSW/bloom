// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
)

// big returns n services, with a new region every 100.
func big(n int) []*svc {
	out := make([]*svc, n)
	for i := range out {
		out[i] = &svc{
			Name: "service-" + strconv.Itoa(i), Status: "running", Owner: "owner" + strconv.Itoa(i%7),
			Region: "region-" + strconv.Itoa(i/100), CPU: i % 100,
		}
	}
	return out
}

func benchTable(n int) *Model[*svc] {
	return New(columns()...).Key(func(s *svc) string { return s.Name }).SetRows(big(n)).Footer(true)
}

// BenchmarkLayout draws tables of increasing size. The cost should stay
// about the same, because only the rows in sight are laid out.
func BenchmarkLayout(b *testing.B) {
	for _, n := range []int{10, 10_000, 1_000_000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			m := benchTable(n)
			m.Collection().Step(n / 2)
			r := bloom.New()
			b.ReportAllocs()
			for b.Loop() {
				r.Render(100, 40, m)
			}
		})
	}
}

// BenchmarkSetRows sorts and groups the rows again, as setting them does.
func BenchmarkSetRows(b *testing.B) {
	rows := big(100_000)
	m := benchTable(0).SortBy(4, true).GroupBy(func(s *svc) string { return s.Region })
	b.ReportAllocs()
	for b.Loop() {
		m.SetRows(rows)
	}
}

func BenchmarkFilter(b *testing.B) {
	m := benchTable(100_000)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// Lengthen the query by a letter each time, as if typed, then start again.
		m.Filter("service-9"[:1+i%9])
		i++
	}
}
