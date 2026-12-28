// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import tea "charm.land/bubbletea/v2"

// Run gives msg to hs, the handlers of one node, in the order that bloom's
// Root.Key does. Bindings with [Binding.Priority] come first, unless the
// node captures the key (see [Captures]). The other handlers follow, in the
// order given.
//
// It returns the command of the handler that used msg, and whether one did.
// As in Root.Key, the commands of [Func] handlers that didn't use msg are
// returned as well.
//
// A program that gives its keys to Root.Update or Root.Key doesn't need Run,
// because the handlers on a node already get their keys there. Run is for a
// component's HandleKey method. A program that routes keys itself, without
// the Root, can then pass them to the component:
//
//	func (t *Tabs) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
//		return key.Run(k, t.handlers()...)
//	}
//
// Don't also handle key presses in the component's Update, if it has one. A
// program passes every message to that Update and to Root.Update, so the key
// would count twice.
//
// Run knows only the one node and the one key, so it does less
// than Root.Key:
//
//   - A sequence such as "g g" never matches, because earlier keys aren't
//     kept. A binding's single keys still match.
//   - No other node gets the key, before or after this one. [Captures]
//     therefore only decides the order of the node's own handlers.
//   - The bindings are used as given. A [Lookup] given to the Root doesn't
//     apply to them, so a component has to rebind its keys with its
//     own keymap.
func Run(msg tea.KeyPressMsg, hs ...Handler) (tea.Cmd, bool) {
	capture := CaptureNone
	for _, h := range hs {
		if c := h.Capture(); c != CaptureNone && h.Active() {
			capture = c
		}
	}
	// Priority bindings go first, as in Root.Key. If the node captures the
	// key, its handlers go in the order given instead.
	ordered := capture == CaptureAll || (capture == CaptureText && IsText(msg))

	// The commands of Func handlers that didn't use the key. They run
	// whether or not a later handler uses it.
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
			// Show only lists its binding. Captures only affects the order
			// of the handlers, which is settled above.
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
