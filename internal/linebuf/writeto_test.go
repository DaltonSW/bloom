// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package linebuf

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// limitWriter accepts left bytes in total. After that its writes are short,
// and return err, which may be nil.
type limitWriter struct {
	strings.Builder

	left int
	err  error
}

func (w *limitWriter) Write(p []byte) (int, error) {
	if len(p) <= w.left {
		w.left -= len(p)
		return w.Builder.Write(p)
	}
	n, _ := w.Builder.Write(p[:w.left])
	w.left = 0
	return n, w.err
}

func TestWriteTo(t *testing.T) {
	t.Parallel()
	for name, lines := range map[string][]string{
		"none":       nil,
		"empty line": {""},
		"blank":      {"", "", ""},
		"few":        {"a", "", "\x1b[1mb", "c"},
		"many":       strings.Split(strings.Repeat("some text\n", 3*writeSize/10), "\n"),
		"long":       {"a", strings.Repeat("x", 2*writeSize), "b", strings.Repeat("y", writeSize), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var b Store
			b.AppendLines(lines...)
			want := b.String()

			var got strings.Builder
			n, err := b.Snapshot().WriteTo(&got)
			if err != nil || n != int64(len(want)) || got.String() != want {
				t.Fatalf("wrote %d of %d bytes, same text %v, error %v", n, len(want), got.String() == want, err)
			}
			if want == "" {
				return
			}

			failed := errors.New("disk full")
			for _, tt := range []struct{ err, want error }{{failed, failed}, {nil, io.ErrShortWrite}} {
				w := &limitWriter{left: len(want) - 1, err: tt.err}
				n, err = b.Snapshot().WriteTo(w)
				if !errors.Is(err, tt.want) || n != int64(len(want)-1) || w.String() != want[:n] {
					t.Fatalf("on a writer that fails: wrote %d of %d bytes, error %v, want %v", n, len(want), err, tt.want)
				}
			}
		})
	}
}
