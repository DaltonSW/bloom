// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"strconv"
	"testing"

	"bloomfx.dev/bloom"
)

// big returns n directories of 100 files each, all collapsed until the
// caller expands them.
func big(n int) Items {
	out := make(Items, 0, n)
	for i := range n {
		dir := "dir-" + strconv.Itoa(i)
		kids := make(Items, 100)
		for j := range kids {
			kids[j] = Item{Key: dir + "/" + strconv.Itoa(j), Text: "file-" + strconv.Itoa(j) + ".go", Hint: "1.2K"}
		}
		out = append(out, Item{Key: dir, Text: dir + "/", Children: kids})
	}
	return out
}

// BenchmarkLayout draws trees with increasing numbers of rows, all expanded.
// Each should cost about the same, because only the rows in sight are laid
// out.
func BenchmarkLayout(b *testing.B) {
	for _, n := range []int{1, 100, 1000} {
		b.Run(strconv.Itoa(n*101)+"-rows", func(b *testing.B) {
			m := New(big(n))
			for i := range n {
				m.SetExpanded("dir-"+strconv.Itoa(i), true)
			}
			m.Collection().Step(m.Len() / 2)
			r := bloom.New()
			b.ReportAllocs()
			for b.Loop() {
				r.Render(80, 40, m)
			}
		})
	}
}

func BenchmarkFilter(b *testing.B) {
	m := New(big(1000))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// The query grows by a letter each time, as if typed, then starts
		// over.
		m.Filter("fil-9.g"[:1+i%7])
		i++
	}
}

// BenchmarkMark marks a directory and takes the mark off again, in a tree of
// 101,000 items with some already marked. Each change settles the whole
// selection.
func BenchmarkMark(b *testing.B) {
	m := New(big(1000)).Selection(SelectMultiple)
	m.SetSelected("dir-1", "dir-500")
	m.SetCursor("dir-0")
	b.ReportAllocs()
	for b.Loop() {
		m.Collection().Toggle()
	}
}
