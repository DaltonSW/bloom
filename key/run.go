// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import tea "charm.land/bubbletea/v2"

// Run gives msg to hs, the handlers of one node, in the order bloom's
// Root.Key gives a key to that node: bindings with [Binding.Priority]
// first, unless the node captures the key ([Captures]), then every handler
// in the order given. It returns the command of the handler that used msg,
// and whether one did, along with the commands of [Func] handlers that
// didn't use it, as Root.Key does.
//
// A program that gives its keys to Root.Update or Root.Key doesn't need Run:
// the handlers on a node already take their keys there, with everything
// Root.Key does. Run is for a component's HandleKey, so that a program that
// routes keys itself, without the Root, can hand them to the component:
//
//	func (t *Tabs) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
//		return key.Run(k, t.handlers()...)
//	}
//
// Leave key presses out of the component's Update, if it has one: a program
// passes every message to it and to Root.Update, so a key handled in both
// would count twice.
//
// It knows only the one node and the one key, so it does less than
// Root.Key does:
//
//   - A sequence such as "g g" doesn't match: the keys before the last
//     aren't kept. A binding's single keys still do.
//   - Nothing around the node takes a key it doesn't use, and nothing takes
//     one before it, so [Captures] decides only the order of the node's own
//     handlers.
//   - The bindings are used as given, not as a [Lookup] given to the Root
//     has them; a component rebinds its keys with its own keymap.
func Run(msg tea.KeyPressMsg, hs ...Handler) (tea.Cmd, bool) {
	capture := CaptureNone
	for _, h := range hs {
		if c := h.Capture(); c != CaptureNone && h.Active() {
			capture = c
		}
	}
	// Priority bindings take their turn first, as on the path of a
	// Root.Key, except while the node captures the key, when its handlers
	// go in order.
	ordered := capture == CaptureAll || (capture == CaptureText && IsText(msg))

	// The commands of raw handlers that didn't use the key, which run
	// whoever uses it.
	var kept []tea.Cmd
	done := func(cmd tea.Cmd, used bool) (tea.Cmd, bool) {
		if len(kept) == 0 {
			return cmd, used
		}
		return tea.Batch(append(kept, cmd)...), used
	}
	try := func(h Handler) (tea.Cmd, bool) {
		if !h.Active() {
			return nil, false
		}
		switch h.kind {
		case kindFunc:
			cmd, used := h.Handle(msg)
			if !used && cmd != nil {
				kept = append(kept, cmd)
			}
			return cmd, used
		case kindDo:
			if h.b.Match(msg) == Full {
				return h.Run()
			}
		case kindShow, kindCapture:
			// Show only lists its binding, and Captures only orders the
			// handlers, above.
		}
		return nil, false
	}

	if !ordered {
		for _, h := range hs {
			if h.kind == kindDo && h.b.Priority {
				if cmd, used := try(h); used {
					return done(cmd, true)
				}
			}
		}
	}
	for _, h := range hs {
		if !ordered && h.kind == kindDo && h.b.Priority {
			continue
		}
		if cmd, used := try(h); used {
			return done(cmd, true)
		}
	}
	return done(nil, false)
}
