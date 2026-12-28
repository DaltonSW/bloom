// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay

import (
	"image"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// Reason is why a [Float] closed.
type Reason uint8

// Reasons a float closes.
const (
	// Closed is the owner closing it, with [Float.Close], such as once an
	// option is picked.
	Closed Reason = iota
	// Escape is its close key, esc by default.
	Escape
	// ClickOutside is a click anywhere but on it, or on what it's attached
	// to.
	ClickOutside
	// AnchorGone is what it hangs from leaving the screen, such as when it
	// is scrolled out of sight.
	AnchorGone
	// FocusLeft is the focus moving out of it, and off what had the focus
	// when it opened, such as with tab, or onto a field clicked elsewhere.
	FocusLeft
)

// String returns the reason's name, such as "escape".
func (r Reason) String() string {
	switch r {
	case Closed:
		return "closed"
	case Escape:
		return "escape"
	case ClickOutside:
		return "click outside"
	case AnchorGone:
		return "anchor gone"
	case FocusLeft:
		return "focus left"
	}
	return "unknown"
}

// ClosedMsg is sent when a [Float] closes, with why.
type ClosedMsg struct {
	// ID is the float's, from [Float.ID].
	ID     bloom.ID
	Reason Reason
}

// Float is something that floats next to something else, such as a
// dropdown's list, a menu or a submenu, a popover, or completions: one way
// to place them all, keeping them on screen.
//
// It is placed against a side of a node, its anchor, or of a cell of it,
// such as where text is typed or where a menu was right clicked, and lined
// up along that side. Where it doesn't fit, it flips to the other side, and
// shifts along the side to stay on screen. Where it fits on neither side, it
// goes on the one with more room, and is no bigger than that room, so a long
// list in it scrolls rather than spilling. It follows its anchor as the
// anchor moves or scrolls, and it can point at it with an arrow on its edge.
//
// While open, it closes on esc, on a click anywhere else, and, given each
// message with [Float.Update], once its anchor leaves the screen, and it
// gives the focus back to what had it when it opened. Given the model's
// focus with [Float.Focus] too, it also closes once the focus moves out of
// it, and off what had the focus when it opened, however the focus moved,
// leaving the focus where it went. Each close sends a [ClosedMsg].
//
// A float is not itself a child of a layout. Its owner, such as a select or
// a menu, puts its layer in its own layout: [Float.Attach] returns what
// opens it together with its layer, and [Float.Layer] the layer alone, for
// an overlay of the owner's. Either way, the layer floats over the whole
// screen, so it hangs past the edges of a dialog it is in.
type Float struct {
	id     bloom.ID
	root   *bloom.Root // for its theme, or nil
	anchor bloom.ID
	cell   image.Rectangle
	inCell bool
	side   bloom.Direction
	align  bloom.Align
	gap    int
	shift  int
	arrow  bool
	maxW   int
	maxH   int

	focus   *bloom.Focus
	trigger bloom.ID           // what had the focus when it opened
	held    bloom.FocusSession // the focus, as it was last found on trigger or in the float

	open   bool
	seen   bool         // its layer was in a frame drawn since it opened
	opened *bloom.Frame // the frame on screen as it opened, which shows an earlier opening, if any

	// screen returns the frame on screen, from the Context its layer was
	// last laid out with, for Close to tell where the focus is; nil until
	// then.
	screen    func() *bloom.Frame
	decorate  func(bloom.LayerNode) bloom.LayerNode
	onDismiss func(Reason) bool

	styles styled.Styles[Styles]
	keys   key.Keys[KeyMap]
}

// New returns a closed float that hangs below the node with ID anchor,
// lined up with its start, flush against it, with the [DefaultStyles] of
// root's theme, or of [style.Default] if it's nil, and the [DefaultKeyMap].
func New(root *bloom.Root, anchor bloom.ID) *Float {
	return &Float{
		id:     bloom.NewID("overlay.float"),
		root:   root,
		anchor: anchor,
		side:   bloom.Bottom,
		align:  bloom.Start,
		styles: styled.New(func(sc style.Scope) Styles { return DefaultStyles(sc.Theme()) }),
		keys:   key.NewKeys(DefaultKeyMap()),
	}
}

// scope returns the ID of the focus scope the float's content is in.
func (f *Float) scope() bloom.ID { return f.id + "/content" }

// ID returns the float's ID, which its layer has, and which a [ClosedMsg]
// it sends carries.
func (f *Float) ID() bloom.ID { return f.id }

// SetID sets the float's ID, for one an app looks up in its frames, in
// place of the one New made.
func (f *Float) SetID(id bloom.ID) *Float { f.id = id; return f }

// Anchor sets the node the float hangs from, and anchors it to all of it.
func (f *Float) Anchor(id bloom.ID) *Float {
	f.anchor, f.inCell = id, false
	return f
}

// At anchors the float to r inside its anchor, relative to the anchor's
// top-left cell, rather than to all of it, as [bloom.LayerNode.AnchorIn]
// does: a cell, such as where text is typed, or an empty r for the point
// at the top-left corner of the cell at r.Min, such as where a menu was
// right clicked, which a menu at BottomRight has its own top-left corner
// on.
func (f *Float) At(r image.Rectangle) *Float {
	f.cell, f.inCell = r, true
	return f
}

// Side sets the side of its anchor the float goes on, and where it lines up
// along it: Bottom and Start is below the anchor, from its left edge;
// Right and Start is beside it, from its top. A corner, such as
// BottomRight, places it beyond that corner, and ignores align. Stretch
// makes it at least as long as the side, such as a select's list as wide as
// its field. See [bloom.LayerNode.AnchorTo] and [bloom.LayerNode.AnchorAlign].
func (f *Float) Side(side bloom.Direction, align bloom.Align) *Float {
	f.side, f.align = side, align
	return f
}

// Gap sets how many cells the float keeps from its anchor, zero by default,
// for a float flush against it. It is kept on whichever side the float
// goes.
func (f *Float) Gap(cells int) *Float { f.gap = cells; return f }

// Shift moves the float along the side of its anchor by cells, such as -1
// for a submenu whose first item lines up with the item that opened it,
// across the submenu's border.
func (f *Float) Shift(cells int) *Float { f.shift = cells; return f }

// Arrow sets whether the float points at its anchor with an arrow on its
// edge, drawn in its [Styles.Framed] box, whose line always shows. With a
// [Float.Gap], the arrow's stem crosses it, joining the float to its anchor.
// It is drawn only on a float against a side of its anchor, not a corner,
// and points best from the middle: Side(bloom.Bottom, bloom.Center).
func (f *Float) Arrow(show bool) *Float { f.arrow = show; return f }

// Max sets the largest the float gets, its box included, as
// [bloom.LayerNode.Max] does: content of its natural size up to w×h, which
// text wraps to and a list scrolls in, such as Max(40, 0) for a popover
// whose help wraps at 40 cells, or Max(0, 12) for at most 10 rows of a
// list in a bordered box. Zero for either is no limit on that axis but the
// room beside its anchor.
func (f *Float) Max(w, h int) *Float {
	f.maxW, f.maxH = w, h
	return f
}

// OnDismiss sets fn to decide whether the float closes when the user asks
// it to, with its close key ([Escape]), a click outside it
// ([ClickOutside]), or by moving the focus out of it ([FocusLeft]): fn
// returns false to keep it open, such as a popover with unsaved input,
// which can ask first, and then call [Float.Close]. A close key it keeps
// the float open on is still used, so it doesn't go on to what is around
// the float, such as a dialog, and the focus stays where it is; a click
// outside still reaches what it was on, and the focus stays where the
// click moved it, without fn being asked again about that move. [Float.Close], and its anchor
// leaving the screen ([AnchorGone]), always close it.
func (f *Float) OnDismiss(fn func(Reason) bool) *Float {
	f.onDismiss = fn
	return f
}

// Decorate sets fn to finish the float's layer each time it is built, for
// what Float doesn't set on it, such as a shadow:
//
//	f.Decorate(func(l bloom.LayerNode) bloom.LayerNode { return l.Shadow(1, 1, fx.Dim{Amount: 0.6}) })
func (f *Float) Decorate(fn func(bloom.LayerNode) bloom.LayerNode) *Float {
	f.decorate = fn
	return f
}

// Focus sets the model's focus, which the float gives back to what had it
// when it opened, as it closes, and which closes the float as it moves out
// of it, with [FocusLeft], found by [Float.Update], leaving the focus
// where it moved. Without it, the float leaves the focus be.
func (f *Float) Focus(fc *bloom.Focus) *Float { f.focus = fc; return f }

// Styles sets how the float looks, whatever the theme, in place of
// [DefaultStyles].
func (f *Float) Styles(st Styles) *Float { f.styles.Set(st); return f }

// StylesFunc sets fn to give the styles each time the float is drawn, for the
// theme it's drawn with, in place of [DefaultStyles]. It runs each time, so
// styles that are slow to make are best kept until what they're made from
// changes.
func (f *Float) StylesFunc(fn func(sc style.Scope) Styles) *Float {
	f.styles.Func(fn)
	return f
}

// KeyMap sets the float's bindings.
func (f *Float) KeyMap(km KeyMap) *Float { f.keys.Set(km); return f }

// Rebind has the float take its keys from lk, such as an app's [key.Map],
// replacing them by ID.
func (f *Float) Rebind(lk key.Lookup) *Float { f.keys.Use(lk); return f }

// st returns the float's styles, for its root's theme, or without a root, the
// [style.Default] one.
func (f *Float) st() Styles {
	if f.root == nil {
		return f.styles.Get()
	}
	return f.styles.On(f.root.Theme().Scope)
}

// km returns the float's bindings, as its app has them.
func (f *Float) km() *KeyMap {
	f.keys.Sync()
	return f.keys.Get()
}

// IsOpen reports whether the float is open.
func (f *Float) IsOpen() bool { return f.open }

// focusLeft reports whether the focus has moved out of the float, as frame
// shows it, since it was last found on what had it when the float opened,
// or inside the float, noting where it is now when it hasn't. Until a frame
// drawn since it opened shows it, a focus on a node frame doesn't have, such
// as its own first item, is left for that frame to tell; after, such a
// node, as in a dialog just opened, is outside it.
func (f *Float) focusLeft(frame *bloom.Frame) bool {
	if f.focus == nil || f.focus.Holds(f.held) {
		return false
	}
	cur := f.focus.Current()
	if f.focus.Is(f.trigger) || f.focus.Within(frame, f.scope()) {
		f.held = f.focus.Session()
		return false
	}
	if _, known := frame.Rect(cur); !known && !cur.IsZero() && !f.seen {
		return false
	}
	return true
}

// Open opens the float, noting what has the focus, to give it back to as it
// closes. It does nothing to a float already open.
func (f *Float) Open() tea.Cmd {
	if f.open {
		return nil
	}
	f.open, f.seen, f.opened = true, false, nil
	if f.screen != nil {
		f.opened = f.screen()
	}
	f.trigger = ""
	if f.focus != nil {
		f.trigger, f.held = f.focus.Current(), f.focus.Session()
	}
	return nil
}

// Toggle opens the float, or closes it with [Closed] if it is open.
func (f *Float) Toggle() tea.Cmd {
	if f.open {
		return f.Close()
	}
	return f.Open()
}

// Close closes the float, giving the focus back to what had it when it
// opened, unless something outside the float has it now, and returns a
// command sending a [ClosedMsg] for [Closed]. It does nothing to a float
// already closed.
func (f *Float) Close() tea.Cmd {
	var frame *bloom.Frame
	if f.screen != nil {
		frame = f.screen()
	}
	return f.dismiss(Closed, frame)
}

// dismiss closes the float for reason, unless the user asked and the
// float's OnDismiss keeps it open. The focus goes back to what had it
// when the float opened while it is still there to have gone back from:
// nothing has it, what is inside the float in frame does, or what has it is
// not in frame at all, such as an item of a float hidden with its anchor.
// Something else having it, such as a field a click outside focused, keeps
// it.
func (f *Float) dismiss(reason Reason, frame *bloom.Frame) tea.Cmd {
	if !f.open {
		return nil
	}
	if reason != Closed && reason != AnchorGone && f.onDismiss != nil && !f.onDismiss(reason) {
		// Kept open, the focus a click outside moved isn't asked about
		// again as the focus leaving, nor the focus that left again.
		if f.focus != nil {
			f.held = f.focus.Session()
		}
		return nil
	}
	f.open = false
	// The focus that left it stays where it went.
	if fc := f.focus; fc != nil && reason != FocusLeft {
		cur := fc.Current()
		back := cur.IsZero()
		if frame != nil && !back {
			_, shown := frame.Rect(cur)
			back = !shown || fc.Within(frame, f.scope())
		}
		if back && cur != f.trigger {
			fc.Set(f.trigger)
		}
	}
	id := f.id
	return func() tea.Msg { return ClosedMsg{ID: id, Reason: reason} }
}

// HandleKey closes the float if k is its close key, given frame, the frame
// on screen, reporting whether it is. It's for a program that routes keys
// itself: with [bloom.Root.Update], the float's layer has the key.
func (f *Float) HandleKey(k tea.KeyPressMsg, frame *bloom.Frame) (tea.Cmd, bool) {
	if !f.open || !f.km().Close.Matches(k) {
		return nil, false
	}
	return f.dismiss(Escape, frame), true
}

// Update closes the float once its anchor has left frame, the frame on
// screen, and, given the model's focus, once the focus has moved out of it.
// Pass it every message, after [bloom.Root.Update] and the rest of the
// app's Update have handled it, so it closes as the focus moves before the
// next frame is drawn. It uses none of them, so it always reports false. A
// float whose Update isn't called is only hidden while its anchor is off
// screen, and shows again with it, and doesn't close as the focus leaves.
//
// Once a frame drawn since the float opened shows it, a focus on a node no
// frame has shown yet is outside it, such as a field of a dialog just opened, so a float
// whose content changes while it is open, with the focus moved onto a node
// of the new content in the same Update, closes.
func (f *Float) Update(_ tea.Msg, frame *bloom.Frame) (tea.Cmd, bool) {
	if !f.open || frame == nil {
		return nil, false
	}
	// A frame from before it opened, with an earlier opening's layer in it,
	// doesn't show this one.
	if _, ok := frame.Rect(f.id); ok && frame != f.opened {
		f.seen = true
	} else if f.seen {
		// Drawn since it opened, and not now: bloom hides a layer whose
		// anchor isn't on screen.
		return f.dismiss(AnchorGone, frame), false
	}
	if f.focusLeft(frame) {
		return f.dismiss(FocusLeft, frame), false
	}
	return nil, false
}

// Layer returns the float's layer, showing content in its box, to put in an
// overlay while the float is open, such as a context menu in an app's own
// overlay. A click anywhere but on it closes it. It floats against the whole
// screen, as [bloom.LayerNode.Float] does, and is a [bloom.LayerNode], so
// more can be set on it, such as a shadow.
//
// For a float that opens from a node that toggles it, such as a button,
// use [Float.Attach], which keeps a click on that node from closing the
// float before the node toggles it.
func (f *Float) Layer(content bloom.Child) bloom.LayerNode {
	return f.layer(content, true)
}

// Attach returns trigger, what opens the float, with the float's layer,
// showing content, over it while the float is open, in an overlay of their
// own, for the layout of a component such as a select or a menu button. A
// click on neither closes the float, so a click on trigger can toggle it.
func (f *Float) Attach(trigger, content bloom.Child) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		var layers []bloom.LayerNode
		if f.open {
			layers = append(layers, f.layer(content, false))
		}
		return bloom.Overlay(trigger, layers...).On(on.ClickOutside(func() tea.Cmd {
			return f.dismiss(ClickOutside, ctx.Frame())
		}))
	})
}

// layer returns the float's layer, showing content, closing on a click
// outside it if outside is set.
func (f *Float) layer(content bloom.Child, outside bool) bloom.LayerNode {
	st := f.st()
	box := st.Box
	if f.arrow {
		box = st.Framed
	}
	dx, dy := f.side.Vector()
	off := image.Pt(-dx*f.gap, -dy*f.gap)
	if dx == 0 {
		off.X = f.shift
	} else if dy == 0 {
		off.Y = f.shift
	}

	// The handlers are on the box, made in its layout, for the frame on
	// screen as they run.
	body := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		f.screen = ctx.Frame
		handlers := make([]on.Handler, 0, 1)
		if outside {
			handlers = append(handlers, on.ClickOutside(func() tea.Cmd {
				return f.dismiss(ClickOutside, ctx.Frame())
			}))
		}
		// A scope, for telling whether the focus is inside it.
		return bloom.Auto(bloom.Box(box, content).On(handlers...).Keys(
			key.Do(f.km().Close, func() tea.Cmd { return f.dismiss(Escape, ctx.Frame()) }),
		)).ID(f.scope()).Scope()
	})

	l := bloom.Layer(body).ID(f.id).
		AnchorTo(f.anchor, f.side).AnchorAlign(f.align).
		Offset(off.X, off.Y).
		Max(f.maxW, f.maxH).
		Float()
	if f.inCell {
		l = l.AnchorIn(f.cell)
	}
	if f.arrow {
		l = l.Arrow(st.Arrow)
	}
	if st.Open.Enabled() {
		l = l.Enter(st.Open.Options(), fx.Fade{})
	}
	if st.Close.Enabled() {
		l = l.Exit(st.Close.Options(), fx.Fade{})
	}
	if f.decorate != nil {
		l = f.decorate(l)
	}
	return l
}
