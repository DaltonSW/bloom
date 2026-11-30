// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"testing"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/x/ansi"
)

func TestStatus(t *testing.T) {
	t.Parallel()

	runs := map[Status]bool{Allowed: true, Unknown: true, Pending: true, Denied: false, Unavailable: false, ReadOnly: false}
	for _, st := range Statuses() {
		if got := st.Runs(); got != runs[st] {
			t.Errorf("%s.Runs() = %v, want %v", st, got, runs[st])
		}
		if (st.Reason() == "") != (st == Allowed) {
			t.Errorf("%s.Reason() = %q", st, st.Reason())
		}
	}
	if got := Status(99).String(); got != "status(99)" {
		t.Errorf("String() = %q", got)
	}
	if got := Status(99).Reason(); got != "" {
		t.Errorf("Reason() = %q", got)
	}
}

func TestTip(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		st   Status
		why  string
		want string
	}{
		{Allowed, "", ""},
		{Allowed, "ignored", ""},
		{Denied, "", Denied.Reason()},
		{Denied, "needs delete on secret/", "needs delete on secret/"},
		{Unknown, "", Unknown.Reason()},
	} {
		if got := Tip(tc.st, tc.why); got != tc.want {
			t.Errorf("Tip(%s, %q) = %q, want %q", tc.st, tc.why, got, tc.want)
		}
	}
}

func TestText(t *testing.T) {
	t.Parallel()

	st := DefaultStyles(style.Default().Scope)
	del := key.New("app.delete", "delete", "d")
	for _, tc := range []struct {
		st        Status
		key, mark string
		marked    string
		state     style.State
	}{
		{Allowed, "d", "", "Delete", style.Idle},
		{Unknown, "d?", "", "Delete", style.Idle},
		{Denied, "d", "⊘ ", "⊘ Delete", style.Disabled},
		{Unavailable, "d", "∅ ", "∅ Delete", style.Disabled},
		{ReadOnly, "d", "◇ ", "◇ Delete", style.Disabled},
		{Pending, "d", "⧗ ", "⧗ Delete", style.Idle},
	} {
		if got := ansi.Strip(st.Key(del, tc.st)); got != tc.key {
			t.Errorf("Key(%s) = %q, want %q", tc.st, got, tc.key)
		}
		if got := st.Mark(tc.st).Prefix; got != tc.mark {
			t.Errorf("Mark(%s).Prefix = %q, want %q", tc.st, got, tc.mark)
		}
		if got := ansi.Strip(st.Marked("Delete", tc.st)); got != tc.marked {
			t.Errorf("Marked(%s) = %q, want %q", tc.st, got, tc.marked)
		}
		if got := st.State(tc.st); got != tc.state {
			t.Errorf("State(%s) = %s, want %s", tc.st, got, tc.state)
		}
	}
	if got := st.Key(key.New("app.none", "none"), Denied); got != "" {
		t.Errorf("Key of a binding without keys = %q", got)
	}
	// Dimmed keys are drawn as disabled, apart from those that aren't.
	if st.Key(del, Denied) == st.Key(del, Allowed) {
		t.Error("a denied key is drawn as an allowed one")
	}
}
