// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package nav holds the petals that move around a program. [Tabs] switch
// between views, the active one marked by an underline, a pill, a folder's
// tab, a powerline, a spot on a box's border, or a bar down a sidebar:
//
//	pages := nav.NewTabs(
//		nav.Tab[page]{Value: pageServices, Label: "Services"},
//		nav.Tab[page]{Value: pageDeploys, Label: "Deploys", Badge: "3", Tone: style.Warning},
//		nav.Tab[page]{Value: pageLogs, Label: "Logs"},
//	)
//
// What each tab shows is up to the program, which asks [Tabs.Value]:
//
//	switch p, _ := m.pages.Value(); p {
//	case pageServices:
//		body = m.services
//	// ...
//	}
//
// # Tab looks
//
// [Tabs.Look] draws tabs as one of seven [TabsLook]s, [Underline] unless
// it's set, and [Tabs.Tone] sets their [style.Tone]:
//
//	underline      Services  Deploys 3  Logs  Settings
//	               ──────────━━━━━━━━━━━──────────────────
//
//	pill           Services [Deploys 3] Logs   Settings      (on a fill)
//	compact pill   Services [Deploys 3] Logs Settings        (on a fill)
//
//	folder                   ╭───────────╮
//	                Services │ Deploys 3 │  Logs    Settings
//	               ──────────╯           ╰──────────────────
//
//	powerline      Services [Deploys 3] Logs   Settings     (on a bar)
//
//	on-border      ╭─ Services [Deploys 3] Logs  Settings ───╮
//	               │                                         │
//
//	vertical         Services
//	               ▌ Deploys      3                          (on a fill)
//	                 Logs
//
// A [CompactPill] sets the tabs a cell apart, and pads only the active
// one, for its fill: the tabs after it move over to make room, and the row
// is as wide whichever tab is active, so it never takes more room as the
// tabs switch. The other looks never move a tab: on a border, every tab
// keeps the brackets' room.
//
// The underline of [Underline], and the bar of [Vertical], glide to the tab
// that becomes active, as [style.MotionChange] moves: with motion reduced
// or off, they move at once. They glide on a layer the [bloom.Root] moves,
// so pass it every message, as for any layout animation.
//
// Put [OnBorder] tabs on a box's border with [bloom.BoxNode.Edge]:
//
//	bloom.Box(panel, list).Edge(bloom.Top, bloom.Start, m.views)
//
// # Tabs
//
// [Tab.Badge] is after the label, such as a count of what's unread or
// failing, in [Tab.Tone]. [Tab.Closable] shows a close mark after it,
// which a click on asks to close the tab, as do a middle click on the tab
// and [TabsKeyMap.Close]; [Tab.Modified] marks a tab with changes, such as
// an unsaved file, in place of the close mark, which shows over it under
// the pointer, as editors do. Closing is the owner's: the tabs run
// [Tabs.OnClose], or send a [CloseMsg], and the owner removes the tab with
// [Tabs.Remove], or asks first, such as whether to save its changes.
//
// [Tab.Disabled] shows a tab that can't be switched to, subtle, with
// [Tab.Why] in its tooltip. [Tab.Tip] is any other tab's tooltip, such as
// the whole path of a file.
//
// [Tabs.Tabs] returns the tabs themselves, to change one in place, such as
// its badge, which shows the next time the tabs are drawn.
//
// # Switching tabs
//
// A click on a tab switches to it, and the wheel over the tabs switches to
// the one before or after. Tabs that don't all fit show as many as fit
// around the active one, with a marker on each side that has more, such as
// "‹", which a click on switches to the nearest of them, and whose tooltip
// lists them; [Vertical] tabs show how many, such as "↓ 3".
//
// Switched by the user, the tabs run [Tabs.OnChange], or send a [TabMsg].
// [Tabs.SetValue] and [Tabs.Select] switch them for a program, sending
// nothing.
//
// Some keys work wherever the focus is, from a node around the tabs,
// unless something takes them first, such as a text input typing a digit;
// with [Tabs.FocusFrom], the tabs are a stop for tab too, and the arrows
// switch tabs while they have focus, as a browser's tab list does. Their
// bindings, in [DefaultTabsKeyMap], by ID:
//
//	tabs.prev            [          switch to the tab before, going round
//	tabs.next            ]          switch to the tab after, going round
//	tabs.jump-1 … -9     1 … 9      switch to one of the first nine tabs
//	tabs.close           ctrl+w     ask to close the active tab
//	tabs.left, .right    ←/h, →/l   with focus, the tab before or after
//	tabs.up, .down       ↑/k, ↓/j   with focus, the same, for vertical tabs
//	tabs.first, .last    home, end  with focus, the first or last tab
//
// The arrows with focus stop at the first and last tab, leaving the key to
// the nodes around the tabs, as do those across the tabs' way, such as up
// and down for tabs laid out across. [TabsKeyMap.FocusedOnly] turns off
// the keys that work wherever the focus is, for tabs that leave them to
// others, such as a page's tabs of their own:
//
//	views.KeyMap(nav.DefaultTabsKeyMap().FocusedOnly())
//
// The tabs' nodes have their keys, for [bloom.Root.Update] to route to them,
// so they need nothing in the program's Update. A program that routes keys
// itself gives them to [Tabs.HandleKey].
//
// # Tab styles
//
// [TabsStyles] is how each tab looks in each state, the marks of a tab, the
// rule, the indicator, a folder's frame, the bar, and the markers of tabs
// that don't fit, for looks [Tabs.Look] and [Tabs.Tone] don't give. Make them
// from a [style.Scope] with [TabsStylesFor] a look and a tone, and set them
// with [Tabs.Styles] or [Tabs.StylesFunc]. Where colors
// can't show, the active tab is still set apart: by the indicator, the
// brackets, a folder's frame, or its fill in reverse video, and the focus
// by an underline.
//
// [style.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Tone
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.MotionChange]: https://pkg.go.dev/bloomfx.dev/bloom/style#MotionChange
// [bloom.Root]: https://pkg.go.dev/bloomfx.dev/bloom#Root
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [bloom.BoxNode.Edge]: https://pkg.go.dev/bloomfx.dev/bloom#BoxNode.Edge
package nav
