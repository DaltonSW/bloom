// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// menuWidth is the width of a menu and its items.
const menuWidth = 16

// action is an item of a menu. When run is nil, it is a rule between items.
type action struct {
	label  string
	danger bool
	run    func()
}

var rule = action{}

// menu is the right click menu. It is a float that opens where the right
// button was released, and flips to the left of that cell, or above it, near
// the edges of the screen.
type menu struct {
	st    styles
	float *overlay.Float
	items []action // the open menu's items
}

func newMenu(ui *bloom.Root, st styles, screen bloom.ID) menu {
	// The items are filled with the overlay's shade, which sets the menu
	// apart from the list, so the float draws no box of its own.
	fst := overlay.DefaultStyles(st.theme)
	fst.Box = lipgloss.NewStyle()
	return menu{st: st, float: overlay.New(ui, screen).Side(bloom.BottomRight, bloom.Start).Styles(fst)}
}

// open opens the menu with items. Its top-left corner is at the screen cell
// at, where the right button was released.
func (mn *menu) open(at image.Point, items ...action) tea.Cmd {
	mn.items = items
	mn.float.At(image.Rectangle{Min: at, Max: at})
	return mn.float.Open()
}

func (mn *menu) isOpen() bool { return mn.float.IsOpen() }

func (mn *menu) close() tea.Cmd { return mn.float.Close() }

// Layer returns the open menu's layer. Esc, or a click outside the menu,
// closes it.
func (mn *menu) Layer() bloom.LayerNode {
	items := make([]bloom.Child, len(mn.items))
	for i, a := range mn.items {
		if a.run == nil {
			items[i] = bloom.Text(strings.Repeat("─", menuWidth-2)).Style(mn.st.menuRule)
			continue
		}
		st, hover := mn.st.menuItem, mn.st.menuHover
		if a.danger {
			st, hover = mn.st.menuDanger, mn.st.menuDangerHover
		}
		items[i] = bloom.Text(a.label).Style(st).HoverStyle(hover).On(on.Click(func() tea.Cmd {
			a.run()
			return mn.close()
		}))
	}
	return mn.float.Layer(bloom.Column(items...)).Shadow(1, 1, fx.Dim{Amount: 0.6})
}
