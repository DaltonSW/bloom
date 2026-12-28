// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package match

import (
	"slices"
	"testing"
)

func TestMatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		query, text string
		ok          bool
		pos         []int
	}{
		{"", "anything", true, nil},
		{"abc", "abc", true, []int{0, 1, 2}},
		{"abc", "a_b_c", true, []int{0, 2, 4}},
		{"abc", "acb", false, nil},
		{"ABC", "abc", false, nil}, // smart case: a query with capitals matches case
		{"abc", "ABC", true, []int{0, 1, 2}},
		// The shortest match that ends where the first match ends.
		{"ab", "a a ab", true, []int{4, 5}},
		// Words match in any order.
		{"bar foo", "foobar", true, []int{0, 1, 2, 3, 4, 5}},
		{"foo baz", "foobar", false, nil},
		// Offsets are in bytes.
		{"éa", "xéa", true, []int{1, 3}},
	}
	for _, tt := range tests {
		_, pos, ok := Fuzzy(tt.query)(tt.text, nil)
		if ok != tt.ok || !slices.Equal(pos, tt.pos) {
			t.Errorf("%q in %q: got %v %v, want %v %v", tt.query, tt.text, pos, ok, tt.pos, tt.ok)
		}
	}
}

func TestMatchRanks(t *testing.T) {
	t.Parallel()

	// Each text should score higher than the one after it.
	tests := []struct {
		query string
		texts []string
	}{
		{"fb", []string{"foo bar", "foobar", "xfxxbx"}},
		{"main", []string{"main.go", "domain.go", "mxaxixn.go"}},
		{"gc", []string{"GetConfig", "getconfig"}},
		{"cfg", []string{"config/cfg.go", "config/fig.go"}},
	}
	for _, tt := range tests {
		p := Fuzzy(tt.query)
		last := 1 << 30
		for _, text := range tt.texts {
			s, _, ok := p(text, nil)
			if !ok {
				t.Fatalf("%q didn't match %q", tt.query, text)
			}
			if s >= last {
				t.Errorf("%q: %q scored %d, not below the text before it, %d", tt.query, text, s, last)
			}
			last = s
		}
	}
}

func TestMatchInvalidUTF8(t *testing.T) {
	t.Parallel()

	// An invalid byte decodes as the replacement rune, one byte long.
	if _, pos, ok := Fuzzy("\uFFFD")("\xff", nil); !ok || !slices.Equal(pos, []int{0}) {
		t.Fatalf("got %v %v", pos, ok)
	}
	if _, _, ok := Fuzzy("a\uFFFDb")("a\xffb", nil); !ok {
		t.Fatal("no match")
	}
}

func TestMatchAppends(t *testing.T) {
	t.Parallel()

	buf := []int{99}
	_, buf, ok := Fuzzy("b")("ab", buf)
	if !ok || !slices.Equal(buf, []int{99, 1}) {
		t.Fatalf("got %v %v", buf, ok)
	}
	_, buf, ok = Fuzzy("z")("ab", buf)
	if ok || !slices.Equal(buf, []int{99, 1}) {
		t.Fatalf("a miss changed the buffer: %v %v", buf, ok)
	}
}

func BenchmarkMatch(b *testing.B) {
	p := Fuzzy("cfgld")
	text := "internal/config/loader/default_config_loader.go"
	var pos []int
	b.ReportAllocs()
	for b.Loop() {
		_, pos, _ = p(text, pos[:0])
	}
}
