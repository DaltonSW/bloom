// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"strconv"

	"bloomfx.dev/bloom/key"
)

// TabsKeyMap is the keys of [Tabs]. Prev, Next, Jump and Close work
// wherever the focus is, from the node around the tabs, unless something
// takes the key first, such as a text input typing a digit. The rest work
// only while the tabs have focus, for tabs given the model's focus with
// [Tabs.FocusFrom].
type TabsKeyMap struct {
	// Prev and Next switch to the tab before or after the active one,
	// passing over those that are disabled, and going round from the last
	// to the first.
	Prev, Next key.Binding
	// Jump switches to the first nine tabs, one binding each, such as 1 for
	// the first. Help shows them as one, by the first.
	Jump [9]key.Binding
	// Close asks to close the active tab, while it's closable (see
	// [Tab.Closable]).
	Close key.Binding

	// Left and Right switch to the tab before or after, while the tabs
	// have focus, laid out across; Up and Down do, laid out down, as
	// [Vertical] tabs are. At the first or last tab, they leave the key to
	// the nodes around the tabs.
	Left, Right, Up, Down key.Binding
	// First and Last switch to the first or last tab that isn't disabled,
	// while the tabs have focus.
	First, Last key.Binding
}

// DefaultTabsKeyMap returns [ and ] to switch to the tab before or after,
// 1 to 9 to switch to one of the first nine, and ctrl+w to close the active
// one, wherever the focus is; and with focus, the arrows, h, j, k and l,
// and home and end.
func DefaultTabsKeyMap() TabsKeyMap {
	km := TabsKeyMap{
		Prev:  key.New("tabs.prev", "previous tab", "[").WithGroup("switch tab"),
		Next:  key.New("tabs.next", "next tab", "]").WithGroup("switch tab"),
		Close: key.New("tabs.close", "close tab", "ctrl+w").WithSecondary(),

		Left:  key.New("tabs.left", "previous tab", "left", "h").WithHelp("←/h").WithGroup("switch tab").WithOrder(-1),
		Right: key.New("tabs.right", "next tab", "right", "l").WithHelp("→/l").WithGroup("switch tab").WithOrder(-1),
		Up:    key.New("tabs.up", "previous tab", "up", "k").WithHelp("↑/k").WithGroup("switch tab").WithOrder(-1),
		Down:  key.New("tabs.down", "next tab", "down", "j").WithHelp("↓/j").WithGroup("switch tab").WithOrder(-1),
		First: key.New("tabs.first", "first tab", "home").WithSecondary(),
		Last:  key.New("tabs.last", "last tab", "end").WithSecondary(),
	}
	for i := range km.Jump {
		n := strconv.Itoa(i + 1)
		km.Jump[i] = key.New("tabs.jump-"+n, "go to tab "+n, n).WithSecondary()
	}
	return km
}

// FocusedOnly returns km with the keys that work wherever the focus is
// turned off: Prev, Next, Jump and Close. It's for tabs that leave those
// keys to others, such as a page's own tabs, and are switched by the arrows
// while they have focus, and the mouse. Turn one back on with its Disabled
// field, such as Next on another key, to go round them:
//
//	km := nav.DefaultTabsKeyMap().FocusedOnly()
//	km.Next = km.Next.WithKeys("tab").WithDisabled(false)
func (km TabsKeyMap) FocusedOnly() TabsKeyMap {
	km.Prev.Disabled, km.Next.Disabled, km.Close.Disabled = true, true, true
	for i := range km.Jump {
		km.Jump[i].Disabled = true
	}
	return km
}

// Registered, so a [key.Map] knows the tabs' IDs.
var _ = key.Register(DefaultTabsKeyMap())
