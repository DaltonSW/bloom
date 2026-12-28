// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package wm

import (
	"image"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	tea "charm.land/bubbletea/v2"
)

// Window is a window on the desktop. Set its exported fields before giving it
// to [Manager.Open]. The manager sets the others.
type Window struct {
	// Key identifies the window for [Manager.Find]. The desktop uses the app
	// and the file it shows. It must be comparable.
	Key any

	Title   string  // the window's name, on its title bar and taskbar button
	Glyph   string  // the app's icon, beside the title
	Content Content // what the window shows inside its frame

	// Rect is where the window first opens, relative to the desktop, which is
	// the screen without the taskbar. Once the window is open, Rect is where
	// it goes back to when it is no longer maximized or snapped.
	Rect image.Rectangle
	Min  image.Point // the smallest size the window can be resized to
	// Cascade offsets the window down and to the right as it opens, by up to
	// three steps. The step changes with each window opened, so that windows
	// with the same Rect don't cover each other.
	Cascade bool
	// Scroll is the ID of a viewport in Content, to draw a scrollbar for on
	// the window's right edge. It is empty for no scrollbar.
	Scroll bloom.ID

	id    bloom.ID
	seq   int // the order the window opened in, from 0
	snap  snap
	shut  bool          // closed, and removed once it has faded out
	slide bool          // whether the window slides to and from the taskbar, as when minimized
	pres  anim.Presence // hidden while closing or minimized
}

// Content is what a window shows. It is a component that lays itself out and
// takes messages, for example a [theme.ChangeMsg] with new styles.
type Content interface {
	bloom.Child
	Update(msg tea.Msg) tea.Cmd
}

// ID returns the ID of the window's layer. The window keeps it while moving
// up and down the stack, so that Animate can follow the window. The nodes in
// the window are identified by their position inside it. A press on a button
// of a window at the back brings the window to the front, and the release
// still clicks the button.
func (w *Window) ID() bloom.ID { return w.id }

// Seq returns the window's place in the order the windows opened. A window
// opened later has a greater number.
func (w *Window) Seq() int { return w.seq }

// Shown reports whether the window is open, and not minimized or closing.
func (w *Window) Shown() bool { return w.pres.Shown() }

// Closing reports whether the window was closed, and is fading out.
func (w *Window) Closing() bool { return w.shut }

// fit returns r, grown to the window's smallest size if it is smaller. The
// top left corner stays where it is.
func (w *Window) fit(r image.Rectangle) image.Rectangle {
	r.Max = image.Pt(max(r.Max.X, r.Min.X+w.Min.X), max(r.Max.Y, r.Min.Y+w.Min.Y))
	return r
}

// snap says where a window is held while it is not at its own rectangle.
type snap int

const (
	snapNone  snap = iota
	snapMax        // the whole desktop
	snapLeft       // the left half of the desktop
	snapRight      // the right half of the desktop
)

func (s snap) String() string {
	switch s {
	case snapMax:
		return "the whole desktop"
	case snapLeft:
		return "the left half"
	case snapRight:
		return "the right half"
	case snapNone:
	}
	return "nothing"
}
