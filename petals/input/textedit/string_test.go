// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package textedit

import (
	"fmt"
	"testing"
)

// TestStrings checks the names of the first and last value of each type, and
// what one past the last is written as.
func TestStrings(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		v    fmt.Stringer
		want string
	}{
		{Left, "left"},
		{DocEnd, "doc-end"},
		{DocEnd + 1, "motion(12)"},
	} {
		if got := tt.v.String(); got != tt.want {
			t.Errorf("%T: got %q, want %q", tt.v, got, tt.want)
		}
	}
}
