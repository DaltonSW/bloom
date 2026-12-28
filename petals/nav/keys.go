// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"strconv"

	"bloomfx.dev/bloom/key"
)

// TabsKeyMap is the keys of [Tabs]. Prev, Next, Jump and Close are bound on
// the node around the tabs, so they work wherever the focus is, unless
// something else takes the key first, such as a text input typing a digit.
// The other keys work only while the tabs have focus. For the tabs to take
// the model's focus, use [Tabs.FocusFrom].
type TabsKeyMap struct {
	// Prev and Next switch to the tab before or after the active one. They
	// skip disabled tabs, and wrap around at either end.
	Prev, Next key.Binding
	// Jump switches to one of the first nine tabs, with a binding for each,
	// such as 1 for the first. Help lists them as a single entry, in place
	// of the first binding.
	Jump [9]key.Binding
	// Close asks to close the active tab, while it's closable (see
	// [Tab.Closable]).
	Close key.Binding

	// Left and Right switch to the tab before or after while the tabs have
	// focus and are laid out across. Up and Down do the same for tabs laid
	// out down, as [Vertical] tabs are. At the first or last tab, they leave
	// the key to the nodes around the tabs.
	Left, Right, Up, Down key.Binding
	// First and Last switch to the first or last tab that isn't disabled,
	// while the tabs have focus.
	First, Last key.Binding
}

// DefaultTabsKeyMap returns the default keys of [Tabs]. Wherever the focus
// is, [ and ] switch to the tab before or after, 1 to 9 switch to one of the
// first nine, and ctrl+w closes the active one. While the tabs have focus,
// the arrows, h, j, k, l, home and end switch tabs too.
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

// FocusedOnly returns km with Prev, Next, Jump and Close turned off, which
// are the keys that work wherever the focus is. Use it for tabs that should
// leave those keys to others, such as the tabs within a page. The tabs are
// then switched with the mouse, and with the arrows while they have focus.
//
// To turn a key back on, clear its Disabled field. For example, this binds
// Next to another key, to cycle through the tabs:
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

// Registered so that a [key.Map] knows the tabs' IDs.
var _ = key.Register(DefaultTabsKeyMap())
