// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package apps has the desktop's apps, which are what the windows show, and
// the desktop's icons, which launch them. The apps don't open windows or
// change the theme themselves. They send a message for the desktop to handle,
// for example [OpenMsg] or [theme.ChangeMsg], so that none of them depends on
// the desktop.
package apps

import "image"

// App is an app a window can show.
type App int

const (
	Files App = iota
	Notes
	Calc
	Settings
)

// All lists the apps, in the order that the icons and the start menu show
// them.
var All = []App{Files, Notes, Calc, Settings}

// spec describes an app. name and glyph are its name and icon, shown on its
// title bar and the taskbar, and as its desktop icon. place is where its
// window first opens, and min is the smallest size the window can have.
type spec struct {
	name  string
	glyph string
	place image.Rectangle
	min   image.Point
}

var specs = [...]spec{
	Files:    {"Files", "▤", image.Rect(14, 2, 46, 13), image.Pt(24, 6)},
	Notes:    {"Notes", "✎", image.Rect(34, 5, 80, 21), image.Pt(24, 6)},
	Calc:     {"Calculator", "▦", image.Rect(66, 1, 97, 14), image.Pt(27, 13)},
	Settings: {"Settings", "⚙", image.Rect(24, 2, 56, 17), image.Pt(26, 8)},
}

// Name returns the app's name.
func (a App) Name() string { return specs[a].name }

// Glyph returns the app's icon.
func (a App) Glyph() string { return specs[a].glyph }

// Place returns where the app's window first opens.
func (a App) Place() image.Rectangle { return specs[a].place }

// Min returns the smallest size the app's window can be resized to.
func (a App) Min() image.Point { return specs[a].min }

// LaunchMsg asks the desktop to launch an app. The app's icon and the start
// menu send it.
type LaunchMsg struct{ App App }

// OpenMsg asks the desktop to open a file in its own notes window.
type OpenMsg struct{ File string }
