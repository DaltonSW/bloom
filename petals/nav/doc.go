// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package nav holds the petals for moving around a program. [Tabs] switch
// between views. Their look marks the active tab with an underline, a
// pill, a folder's tab, a powerline, brackets on a box's border, or a bar
// down a sidebar:
//
//	pages := nav.NewTabs(
//		nav.Tab[page]{Value: pageServices, Label: "Services"},
//		nav.Tab[page]{Value: pageDeploys, Label: "Deploys", Badge: "3", Tone: style.Warning},
//		nav.Tab[page]{Value: pageLogs, Label: "Logs"},
//	)
//
// The program decides what each tab shows, by reading [Tabs.Value]:
//
//	switch p, _ := m.pages.Value(); p {
//	case pageServices:
//		body = m.services
//	// ...
//	}
//
// # Tab looks
//
// [Tabs.Look] picks one of seven [TabsLook]s, by default [Underline], and
// [Tabs.Tone] sets the [style.Tone] of the active tab:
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
// [CompactPill] sets the tabs a cell apart, and pads only the active one, to
// widen its fill. The tabs after the active one move over to make room. The
// row is equally wide whichever tab is active, so it never takes more room
// when the tabs switch. The other looks never move a tab. On a border, for
// example, every tab keeps room for the brackets.
//
// The underline of [Underline] and the bar of [Vertical] glide to the tab
// that becomes active, with the motion of [style.MotionChange]. With
// motion reduced or off, they move at once. They glide on a layer that
// the [bloom.Root] moves, so pass the Root every message, as for any
// layout animation.
//
// Put [OnBorder] tabs on a box's border with [bloom.BoxNode.Edge]:
//
//	bloom.Box(panel, list).Edge(bloom.Top, bloom.Start, m.views)
//
// # Tabs
//
// [Tab.Badge] is short text after the label, such as a count of what's
// unread or failing. It is drawn in [Tab.Tone].
//
// [Tab.Closable] shows a close mark after the label. A click on the mark
// asks to close the tab, as do a middle click on the tab and
// [TabsKeyMap.Close]. [Tab.Modified] marks a tab with changes, such as an
// unsaved file. The modified mark takes the place of the close mark, which
// shows again while the pointer is over the tab, as in editors.
//
// The tabs never close a tab themselves. They run [Tabs.OnClose], or send a
// [CloseMsg] without it. The owner then removes the tab with [Tabs.Remove],
// or asks first, for example whether to save its changes.
//
// [Tab.Disabled] shows a tab that can't be switched to. It is drawn subtle,
// with [Tab.Why] as its tooltip. [Tab.Tip] is the tooltip of any other tab,
// such as the whole path of a file.
//
// [Tabs.Tabs] returns the tabs themselves. Change one in place, such as its
// badge, and the change shows the next time the tabs are drawn.
//
// # Switching tabs
//
// A click on a tab switches to it, and the wheel over the tabs switches to
// the tab before or after.
//
// If the tabs don't all fit, as many as fit are shown around the active
// one, with a marker such as "‹" on each side that has more. A click on a
// marker switches to the nearest hidden tab, and its tooltip lists the
// hidden tabs. The markers of [Vertical] tabs also say how many are hidden,
// such as "↓ 3".
//
// When the user switches tabs, the tabs run [Tabs.OnChange], or send a
// [TabMsg] without it. A program switches them with [Tabs.SetValue] and
// [Tabs.Select], which send nothing.
//
// Some keys work wherever the focus is, because they are bound on a node
// around the tabs. Something else can take them first, such as a text input
// typing a digit. With [Tabs.FocusFrom], the tab key also stops at the tabs,
// and the arrows switch tabs while the tabs have focus, as in a browser's
// tab list. These are the bindings of [DefaultTabsKeyMap], by ID:
//
//	tabs.prev            [          switch to the tab before, going round
//	tabs.next            ]          switch to the tab after, going round
//	tabs.jump-1 … -9     1 … 9      switch to one of the first nine tabs
//	tabs.close           ctrl+w     ask to close the active tab
//	tabs.left, .right    ←/h, →/l   with focus, the tab before or after
//	tabs.up, .down       ↑/k, ↓/j   with focus, the same, for vertical tabs
//	tabs.first, .last    home, end  with focus, the first or last tab
//
// At the first and last tab, the arrows leave the key to the nodes around
// the tabs. So do arrows in the other direction, such as up and down for
// tabs laid out across.
//
// [TabsKeyMap.FocusedOnly] turns off the keys that work wherever the focus
// is. Use it for tabs that should leave those keys to others, such as the
// tabs within a page:
//
//	views.KeyMap(nav.DefaultTabsKeyMap().FocusedOnly())
//
// The keys are bound on the tabs' nodes, and [bloom.Root.Update] routes key
// presses to them, so the program's Update needs nothing for them. A program
// that routes keys itself gives them to [Tabs.HandleKey].
//
// # Tab styles
//
// [TabsStyles] is for looks that [Tabs.Look] and [Tabs.Tone] don't give. It
// holds how each tab looks in each state, and the styles of the tabs' marks,
// rule, indicator, folder frame, bar and overflow markers. Make one from a
// [style.Scope], a look and a tone with [TabsStylesFor], and set it with
// [Tabs.Styles] or [Tabs.StylesFunc].
//
// Where colors can't show, the active tab is still set apart by the
// indicator, the brackets, a folder's frame, or a fill in reverse video. The
// focus is shown by an underline.
//
// [style.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Tone
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.MotionChange]: https://pkg.go.dev/bloomfx.dev/bloom/style#MotionChange
// [bloom.Root]: https://pkg.go.dev/bloomfx.dev/bloom#Root
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [bloom.BoxNode.Edge]: https://pkg.go.dev/bloomfx.dev/bloom#BoxNode.Edge
package nav
