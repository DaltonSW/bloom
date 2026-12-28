// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// Tab is one of the tabs of [Tabs] of values of type T.
type Tab[T comparable] struct {
	// Value is what the tab stands for, such as the page it shows.
	Value T
	// Label names the tab. Empty is the value, as fmt.Sprint prints it,
	// so tabs of strings need only their values.
	Label string
	// Badge is after the label, such as a count of what's unread, in
	// Tone: a neutral badge is muted. Empty is none.
	Badge string
	Tone  style.Tone
	// Closable shows a close mark after the label, which a click on asks
	// to close the tab, as do a middle click on the tab, and
	// [TabsKeyMap.Close] while it's active. Closing is the owner's to do:
	// see [Tabs.OnClose].
	Closable bool
	// Modified marks a tab with changes, such as an unsaved file, in place
	// of the close mark, which shows under the pointer.
	Modified bool
	// Tip is the tab's tooltip, such as the full path of a file it shows.
	Tip string
	// Disabled shows the tab, but it can't be switched to: the keys pass
	// it over, and Why is its tooltip, such as "needs admin".
	Disabled bool
	Why      string
}

// name is the tab's label, or its value without one.
func (tab *Tab[T]) name() string {
	if tab.Label != "" {
		return tab.Label
	}
	return fmt.Sprint(tab.Value)
}

// TabMsg is another tab made active by the user, as sent without
// [Tabs.OnChange].
type TabMsg[T comparable] struct {
	// ID is the tabs'.
	ID bloom.ID
	// Index is the tab's, and Value its value.
	Index int
	Value T
}

// CloseMsg asks to close a tab, as sent without [Tabs.OnClose]: the user
// clicked its close mark, middle-clicked it, or pressed
// [TabsKeyMap.Close] while it was active. Remove it with [Tabs.Remove], or
// ask first, such as whether to save its changes.
type CloseMsg[T comparable] struct {
	// ID is the tabs'.
	ID bloom.ID
	// Index is the tab's, and Value its value.
	Index int
	Value T
}

// Tabs switch between views, the active one marked as its styles'
// [TabsLook] says: underlined, as a pill, a folder's tab, on a powerline,
// on a box's border, or down a sidebar. What each tab shows is up to the
// program, which asks [Tabs.Value] or [Tabs.Index]. Make them with
// [NewTabs].
type Tabs[T comparable] struct {
	id     bloom.ID
	tabs   []Tab[T]
	active int // -1 for none, with no tabs
	styles styled.Styles[TabsStyles]
	look   TabsLook
	tone   style.Tone
	keys   key.Keys[TabsKeyMap]

	focus   *bloom.Focus
	focused bool

	onChange func(TabMsg[T]) tea.Cmd
	onClose  func(CloseMsg[T]) tea.Cmd

	hovered, closeHovered int // -1 for none
}

// NewTabs returns tabs, with the first that isn't disabled active, and the
// default styles and keys.
func NewTabs[T comparable](tabs ...Tab[T]) *Tabs[T] {
	t := &Tabs[T]{
		id:           bloom.NewID("tabs"),
		tone:         style.Primary,
		keys:         key.NewKeys(DefaultTabsKeyMap()),
		active:       -1,
		hovered:      -1,
		closeHovered: -1,
	}
	t.styles = styled.New(func(sc style.Scope) TabsStyles { return TabsStylesFor(sc, t.look, t.tone) })
	t.SetTabs(tabs...)
	return t
}

// ID returns the tabs' ID, the ID of their node in the frame, which takes
// focus, and which their tabs' IDs are made from.
func (t *Tabs[T]) ID() bloom.ID { return t.id }

// SetID sets the tabs' ID, such as one of the program's for [bloom.Focus]
// to focus, in place of the one [NewTabs] made.
func (t *Tabs[T]) SetID(id bloom.ID) *Tabs[T] { t.id = id; return t }

// SetTabs replaces the tabs, keeping the active one where one of them has
// its value, and making the first that isn't disabled active otherwise.
func (t *Tabs[T]) SetTabs(tabs ...Tab[T]) *Tabs[T] {
	v, ok := t.Value()
	t.tabs = tabs
	t.hovered, t.closeHovered = -1, -1
	if ok && t.SetValue(v) {
		return t
	}
	t.active = t.step(-1, 1)
	if t.active < 0 && len(tabs) > 0 {
		t.active = 0
	}
	return t
}

// Tabs returns the tabs. Change one in place, such as its badge, and it
// shows the next time the tabs are drawn.
func (t *Tabs[T]) Tabs() []Tab[T] { return t.tabs }

// Remove removes tab i, such as one asked to be closed. The active tab
// stays active; when it's the one removed, the tab after it becomes
// active, or the one before at the end, passing over those that are
// disabled. It doesn't run [Tabs.OnChange].
func (t *Tabs[T]) Remove(i int) *Tabs[T] {
	if i < 0 || i >= len(t.tabs) {
		return t
	}
	t.tabs = append(t.tabs[:i:i], t.tabs[i+1:]...)
	t.hovered, t.closeHovered = -1, -1
	switch {
	case i < t.active:
		t.active--
	case i == t.active:
		next := t.step(i-1, 1)
		if next < 0 {
			next = t.step(i, -1)
		}
		if next < 0 && len(t.tabs) > 0 {
			next = min(i, len(t.tabs)-1)
		}
		t.active = next
	}
	return t
}

// Look sets how the active tab is marked, and how the tabs are laid out:
// [Underline] unless it's set.
func (t *Tabs[T]) Look(l TabsLook) *Tabs[T] { t.look = l; return t.restyle() }

// Tone sets the tone of the active tab: [style.Primary] unless it's set.
func (t *Tabs[T]) Tone(tone style.Tone) *Tabs[T] { t.tone = tone; return t.restyle() }

func (t *Tabs[T]) restyle() *Tabs[T] { t.styles.Reset(); return t }

// Styles sets how the tabs look, whatever the theme, in place of those of
// their [Tabs.Look] and [Tabs.Tone].
func (t *Tabs[T]) Styles(s TabsStyles) *Tabs[T] { t.styles.Set(s); return t }

// StylesFunc sets fn to give the styles each time the tabs are drawn, for the
// theme and the layer they're drawn on (see [bloom.Context.Theme]), in place
// of those of their [Tabs.Look] and [Tabs.Tone]. It runs each time, so styles
// that are slow to make are best kept until what they're made from changes.
func (t *Tabs[T]) StylesFunc(fn func(sc style.Scope) TabsStyles) *Tabs[T] {
	t.styles.Func(fn)
	return t
}

func (t *Tabs[T]) st() TabsStyles { return t.styles.Get() }

// KeyMap sets the keys the tabs handle.
func (t *Tabs[T]) KeyMap(km TabsKeyMap) *Tabs[T] { t.keys.Set(km); return t }

// Rebind has the tabs take their keys from lk, such as the user's keymap,
// by the IDs of their [TabsKeyMap].
func (t *Tabs[T]) Rebind(lk key.Lookup) *Tabs[T] { t.keys.Use(lk); return t }

func (t *Tabs[T]) km() *TabsKeyMap { return t.keys.Get() }

// OnChange sets fn to run when the user makes another tab active. Without
// it, the tabs send a [TabMsg].
func (t *Tabs[T]) OnChange(fn func(TabMsg[T]) tea.Cmd) *Tabs[T] { t.onChange = fn; return t }

// OnClose sets fn to run when the user asks to close a tab. Without it,
// the tabs send a [CloseMsg]. The tab stays until it's removed, with
// [Tabs.Remove] or [Tabs.SetTabs].
func (t *Tabs[T]) OnClose(fn func(CloseMsg[T]) tea.Cmd) *Tabs[T] { t.onClose = fn; return t }

// FocusFrom has the tabs take focus from f, the model's focus: they're
// focused while f has their ID, and their node can be focused, so tab and a
// click focus them, with [bloom.WithFocus], and the arrows switch tabs while
// they have it. Without it, the tabs keep their own, which only [Tabs.Focus]
// and [Tabs.Blur] move, and are switched by the keys that work wherever the
// focus is, and the mouse. Keeping their own, they're drawn focused only
// while the focus reaches them too: while the nearest node around them that
// can take the focus has it, if there's one (see [bloom.Context.Focus]).
func (t *Tabs[T]) FocusFrom(f *bloom.Focus) *Tabs[T] { t.focus = f; return t }

// Focus focuses the tabs.
func (t *Tabs[T]) Focus() tea.Cmd {
	if t.focus != nil {
		t.focus.Set(t.id)
	}
	t.focused = true
	return nil
}

// Blur takes the focus from the tabs.
func (t *Tabs[T]) Blur() {
	if t.focus != nil && t.focus.Is(t.id) {
		t.focus.Clear()
	}
	t.focused = false
}

// Focused reports whether the tabs have focus.
func (t *Tabs[T]) Focused() bool {
	if t.focus != nil {
		return t.focus.Is(t.id)
	}
	return t.focused
}

// Index returns the index of the active tab, or -1 with no tabs.
func (t *Tabs[T]) Index() int { return t.active }

// Value returns the value of the active tab, and whether there is one.
func (t *Tabs[T]) Value() (T, bool) {
	if t.active < 0 || t.active >= len(t.tabs) {
		var zero T
		return zero, false
	}
	return t.tabs[t.active].Value, true
}

// SetValue makes the first tab of value v active, whether or not it's
// disabled, reporting whether there is one. It doesn't run
// [Tabs.OnChange].
func (t *Tabs[T]) SetValue(v T) bool {
	for i, tab := range t.tabs {
		if tab.Value == v {
			t.active = i
			return true
		}
	}
	return false
}

// Select makes tab i active, as [Tabs.SetValue] does.
func (t *Tabs[T]) Select(i int) *Tabs[T] {
	if i >= 0 && i < len(t.tabs) {
		t.active = i
	}
	return t
}

// step returns the first tab after from, going by dir, that isn't
// disabled, or -1 for none.
func (t *Tabs[T]) step(from, dir int) int {
	for i := from + dir; i >= 0 && i < len(t.tabs); i += dir {
		if !t.tabs[i].Disabled {
			return i
		}
	}
	return -1
}

// endOf is where to step from by dir to reach the first tab from the end
// it starts at: before the first for 1, past the last for -1.
func (t *Tabs[T]) endOf(dir int) int {
	if dir < 0 {
		return len(t.tabs)
	}
	return -1
}

// Switch makes tab i active for the user, running [Tabs.OnChange], unless
// it's disabled or active already.
func (t *Tabs[T]) Switch(i int) tea.Cmd {
	if i < 0 || i >= len(t.tabs) || i == t.active || t.tabs[i].Disabled {
		return nil
	}
	t.active = i
	msg := TabMsg[T]{ID: t.id, Index: i, Value: t.tabs[i].Value}
	if t.onChange != nil {
		return t.onChange(msg)
	}
	return func() tea.Msg { return msg }
}

// Next switches to the next tab that isn't disabled, going round from the
// last to the first.
func (t *Tabs[T]) Next() tea.Cmd { return t.Switch(t.around(1)) }

// Prev switches to the tab before that isn't disabled, going round from
// the first to the last.
func (t *Tabs[T]) Prev() tea.Cmd { return t.Switch(t.around(-1)) }

// around returns the next tab by dir that isn't disabled, going round, or
// -1 for none.
func (t *Tabs[T]) around(dir int) int {
	if i := t.step(t.active, dir); i >= 0 {
		return i
	}
	return t.step(t.endOf(dir), dir)
}

// switchOrPass switches to tab i for a key, or leaves the key to the nodes
// around the tabs where there's no other tab to switch to, as when i is
// disabled, or the only one that isn't.
func (t *Tabs[T]) switchOrPass(i int) tea.Cmd {
	if i < 0 || i >= len(t.tabs) || t.tabs[i].Disabled || i == t.active {
		return on.Pass
	}
	return t.Switch(i)
}

// move switches to the next tab by dir that isn't disabled, or leaves the
// key to the nodes around the tabs at an end.
func (t *Tabs[T]) move(dir int) tea.Cmd {
	i := t.step(t.active, dir)
	if i < 0 {
		return on.Pass
	}
	return t.Switch(i)
}

// end switches to the first tab that isn't disabled, from the start for
// dir 1, or from the end for -1.
func (t *Tabs[T]) end(dir int) tea.Cmd { return t.Switch(t.step(t.endOf(dir), dir)) }

// Close asks to close tab i, as a click on its close mark does, running
// [Tabs.OnClose], unless it isn't closable, or is disabled.
func (t *Tabs[T]) Close(i int) tea.Cmd {
	if !t.closable(i) {
		return nil
	}
	msg := CloseMsg[T]{ID: t.id, Index: i, Value: t.tabs[i].Value}
	if t.onClose != nil {
		return t.onClose(msg)
	}
	return func() tea.Msg { return msg }
}

// closable reports whether tab i can be closed.
func (t *Tabs[T]) closable(i int) bool {
	return i >= 0 && i < len(t.tabs) && t.tabs[i].Closable && !t.tabs[i].Disabled
}

// HandleKey handles the tabs' keys, reporting whether it used k: those that
// work wherever the focus is, and the rest while the tabs have focus, as
// [key.Run] does. It's for a program that routes keys itself: with
// [bloom.Root.Update], the tabs' nodes have their keys.
func (t *Tabs[T]) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if t.Focused() {
		if cmd, used := key.Run(k, t.focusedKeys(t.st().Look == Vertical)...); used {
			return cmd, true
		}
	}
	return key.Run(k, t.anywhereKeys()...)
}

// anywhereKeys are the tabs' bindings that work wherever the focus is.
func (t *Tabs[T]) anywhereKeys() []key.Handler {
	km := t.km()
	hs := make([]key.Handler, 0, 3+len(km.Jump))
	hs = append(hs,
		key.Do(km.Prev, func() tea.Cmd { return t.switchOrPass(t.around(-1)) }),
		key.Do(km.Next, func() tea.Cmd { return t.switchOrPass(t.around(1)) }),
		key.Do(km.Close, func() tea.Cmd { return t.Close(t.active) }).When(func() bool { return t.closable(t.active) }),
	)
	// Help lists the jumps as one, by the first, as "1…9".
	first, last := -1, -1
	for i := range km.Jump {
		if km.Jump[i].Enabled() {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	// Help lists only as far as there are tabs, such as "1…3".
	last = min(last, len(t.tabs)-1)
	for i := range km.Jump {
		b := km.Jump[i]
		switch {
		case i != first:
			b.Hidden = true
		case last > first && len(b.Keys) == 1 && len(km.Jump[last].Keys) == 1:
			b = b.WithHelp(key.Format(b.Keys[0]) + "…" + key.Format(km.Jump[last].Keys[0]))
			b.Label = "go to tab"
		}
		hs = append(hs, key.Do(b, func() tea.Cmd {
			if i == t.active {
				return nil
			}
			return t.switchOrPass(i)
		}).When(func() bool { return i < len(t.tabs) }))
	}
	return hs
}

// focusedKeys are the tabs' bindings for while they have focus, laid out
// down for vertical, and across otherwise.
func (t *Tabs[T]) focusedKeys(vertical bool) []key.Handler {
	km := t.km()
	// The arrows across the tabs' way, such as up and down for tabs laid
	// out across, are left to the nodes around them.
	prev, next := km.Left, km.Right
	if vertical {
		prev, next = km.Up, km.Down
	}
	return []key.Handler{
		key.Do(prev, func() tea.Cmd { return t.move(-1) }),
		key.Do(next, func() tea.Cmd { return t.move(1) }),
		key.Do(km.First, func() tea.Cmd { return t.end(1) }),
		key.Do(km.Last, func() tea.Cmd { return t.end(-1) }),
	}
}
