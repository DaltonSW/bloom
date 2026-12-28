// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package clip writes text to the system clipboard. The examples that copy
// text selected with the mouse give [Write] to bloom.WithClipboard. After
// calling it, bloom also sends the text to the terminal's clipboard with OSC
// 52.
package clip

import (
	"errors"
	"os"
	"runtime"

	"github.com/atotto/clipboard"
)

// Native says whether text is written to the system clipboard at all. Tests
// turn it off, to leave alone the clipboard of whoever runs them.
var Native = true

// ErrWriteFailed is returned when a write to the system clipboard fails, or
// when the clipboard doesn't hold the text afterwards.
var ErrWriteFailed = errors.New("the clipboard did not take the text")

// Write writes text to the system clipboard. It then reads the text back, as
// crush does, because a write can fail without an error. That check can't
// catch a failed write of text that the clipboard already held.
//
// If there is no system clipboard to reach, Write returns nil, and leaves the
// copy to OSC 52. Examples are a session over SSH, and Linux without xclip,
// xsel, or wl-copy.
func Write(text string) error {
	if !Native || !available() {
		return nil
	}
	if err := clipboard.WriteAll(text); err != nil {
		return ErrWriteFailed
	}
	if text == "" {
		// Writing nothing empties the clipboard, so there is nothing to read
		// back.
		return nil
	}
	if got, err := clipboard.ReadAll(); err != nil || got != text {
		return ErrWriteFailed
	}
	return nil
}

// available reports whether there is a system clipboard to write to.
func available() bool {
	if clipboard.Unsupported {
		return false
	}
	switch runtime.GOOS {
	case "darwin", "windows":
		return true
	}
	// On other systems, the clipboard belongs to a display server, which a
	// session over SSH doesn't have.
	return os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("DISPLAY") != ""
}
