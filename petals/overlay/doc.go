// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package overlay holds what floats over the rest of the screen. [Float]
// is the one way to place anything that floats next to something else,
// such as a dropdown's list, a menu or submenu, a popover, or completions,
// and keep it on screen:
//
//	pop := overlay.New(m.ui, "deploy").Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true).Focus(&m.focus)
//
//	button := bloom.Text("deploy").ID("deploy").Focusable().On(on.Press(pop.Toggle))
//	layout := pop.Attach(button, card) // the button, and the card while open
//
// and, at the end of the model's Update, once the Root has had the message:
//
//	cmd, _ := pop.Update(msg, m.ui.Frame()) // closes it as the focus leaves, or its anchor does
//
// Placement is bloom's: a float is a layer anchored with
// [bloom.LayerNode.AnchorTo] that floats with [bloom.LayerNode.Float], so it
// flips, shifts and shrinks the way any anchored layer does, and follows its
// anchor from frame to frame. The float adds what every such popup does
// around it: its box and arrow, drawn from [bloomfx.dev/bloom/style] roles,
// closing on esc, on a click elsewhere, as the focus moves out of it, and
// when its anchor leaves the screen, and giving the focus back to what had
// it, but for a focus that moved out of it, which stays where it went.
// Closing as the focus moves, and giving it back, take the model's focus,
// given with [Float.Focus].
//
// # Keys
//
// The float's bindings, in [DefaultKeyMap], by ID:
//
//	overlay.close  esc  close the float
//
// # Variants
//
// A float is flush against its anchor by default. [Float.Gap] keeps cells
// between them, and [Float.Arrow] points at the anchor from the float's
// edge, through its [Styles.Framed] box. The arrow is [Styles.Arrow], tees
// that join the box's border by default; a triangle in the gap, outside the
// box, is:
//
//	st.Arrow = bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
//
// # Size
//
// A float is its content's natural size, and no bigger than the room beside
// its anchor, so a list too long for it scrolls. [Float.Max] limits it
// further, the way the owner of a slot limits it with [bloom.SlotNode.Max]:
// the float decides how big its content gets, not the content, so the same
// list can be ten rows in a dropdown and fill a side panel.
//
// # Closing
//
// [Float.OnDismiss] keeps a float open when the user asks to close it, with
// esc or a click elsewhere, such as a popover with unsaved input:
//
//	pop.OnDismiss(func(overlay.Reason) bool { return !m.dirty })
package overlay
