// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package textfit

import "testing"

func TestStack(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"✕":                  "✕", // one glyph, returned unchanged
		"a\x1b[1mb\nc\x1b[m": "a\x1b[1m\nb\nc\x1b[m",
	} {
		if got := Stack(in); got != want {
			t.Fatalf("textfit.Stack(%q) = %q, want %q", in, got, want)
		}
	}
}
