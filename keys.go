// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// FocusKeyMap is the keys that move the focus and press the focused node,
// for [Root.Key] and [Focus.HandleKey]. Rebind them by ID with [WithKeymap].
type FocusKeyMap struct {
	// Next moves the focus to the next node, as [Focus.Next] does.
	Next key.Binding
	// Prev moves the focus to the previous node, as [Focus.Prev] does.
	Prev key.Binding
	// Press runs the [on.Press] handlers of the focused node.
	Press key.Binding
}

// DefaultFocusKeyMap returns the focus keys: tab and shift+tab move the
// focus, and enter and space press the focused node. Short help leaves
// shift+tab out, as tab's other way (see [key.Binding.Secondary]).
func DefaultFocusKeyMap() FocusKeyMap {
	return FocusKeyMap{
		Next:  key.New("focus.next", "next", "tab"),
		Prev:  key.New("focus.prev", "previous", "shift+tab").WithSecondary(),
		Press: key.New("focus.press", "press", "enter", "space"),
	}
}

// defaultFocusKeys is [DefaultFocusKeyMap], for [Focus.HandleKey],
// registered so a [key.Map] knows its IDs.
var defaultFocusKeys = key.Register(DefaultFocusKeyMap())

// SequenceKeyMap is the keys that work while a sequence waits for its next
// key, for [Root.Key]: they take a key only when no binding goes on with
// it, so "space ?" still runs where it's bound. Rebind them by ID with
// [WithKeymap].
type SequenceKeyMap struct {
	// Cancel drops the keys pressed so far. It takes its key first, before
	// any binding that goes on with it.
	Cancel key.Binding
	// Back drops the last key pressed, as a which-key popup goes up a
	// level; dropping the only one ends the wait.
	Back key.Binding
	// Hint shows the hints of the keys that go on from those pressed so
	// far at once, rather than after the delay given to
	// [Root.SetKeyHints], while hints are on.
	Hint key.Binding
}

// DefaultSequenceKeyMap returns the sequence keys: esc cancels, backspace
// goes back a key, and ? shows the hints.
func DefaultSequenceKeyMap() SequenceKeyMap {
	return SequenceKeyMap{
		Cancel: key.New("keys.cancel", "cancel", "esc"),
		Back:   key.New("keys.back", "back", "backspace"),
		Hint:   key.New("keys.hint", "show keys", "?"),
	}
}

// Registered so a [key.Map] knows the sequence keys' IDs.
var _ = key.Register(DefaultSequenceKeyMap())

// WithSequenceKeys sets the keys that work while a sequence waits, in
// place of [DefaultSequenceKeyMap]. Turn one off with its Disabled field.
func WithSequenceKeys(km SequenceKeyMap) Option { return func(c *config) { c.seqKeys = &km } }

// WithKeymap resolves every binding [Root.Key] routes and [Root.Bindings]
// lists with lk, such as a [key.Map] of the user's keys, so a binding
// rebound by ID is rebound wherever it is used, the focus keys too. A Map
// changed later is followed.
func WithKeymap(lk key.Lookup) Option { return func(c *config) { c.keymap = lk } }

// WithKeyTimeout sets how long [Root.Key] waits for the next key of a
// sequence, such as the second "g" of "g g", defaulting to one second. When
// it runs out, a binding on the keys pressed so far runs, as when "g" is
// bound too, and otherwise the keys are dropped; with hints on (see
// [Root.SetKeyHints]), the sequence waits for its next key instead.
func WithKeyTimeout(d time.Duration) Option { return func(c *config) { c.keyTimeout = d } }

// WithFocusKeys sets the keys [Root.Key] moves the focus and presses the
// focused node with, in place of [DefaultFocusKeyMap]. Turn one off with
// its Disabled field.
func WithFocusKeys(km FocusKeyMap) Option { return func(c *config) { c.focusKeys = &km } }

// keyState is what a Root keeps between key presses.
type keyState struct {
	lookup  key.Lookup
	timeout time.Duration
	focus   FocusKeyMap
	seqKeys SequenceKeyMap

	// hintDelay is how long a sequence waits before its hints show, or
	// negative while hints are off, and hinting is whether they show.
	hintDelay time.Duration
	hinting   bool

	// pending are the keys of a sequence pressed so far, and seq tells the
	// wait's end apart from that of an earlier wait.
	pending []tea.KeyPressMsg
	seq     int

	// drawing is set while [Root.Render] draws, and read is what
	// [Root.Bindings] returned then, if readOK, of the frame before.
	drawing bool
	read    []KeyScope
	readOK  bool
}

// keyTimeoutMsg is the end of the wait for the next key of a sequence.
type keyTimeoutMsg struct {
	root *Root
	seq  int
}

// keyHintMsg is the end of the delay before a sequence's hints show.
type keyHintMsg struct {
	root *Root
	seq  int
}

// Key gives msg, if it is a key press, to the key handlers of the last
// frame drawn (see [TextNode.Keys]), and returns their command, reporting
// whether one used it. [Root.Update] calls it for a model that gives it every
// message. Call it yourself, in place of Update, to take some keys before the
// layout does, or to handle those it didn't use:
//
//	case tea.KeyPressMsg:
//		if msg.String() == "ctrl+z" {
//			return m, tea.Suspend // a key the model takes before anything else
//		}
//		cmd, used := m.ui.Key(msg)
//		if !used {
//			cmd = tea.Batch(cmd, m.key(msg)) // keys nothing in the layout used
//		}
//		return m, cmd // not to Update too, which would press it again
//
// Return its command either way: a key that ends a sequence it doesn't finish
// can go unused after the binding on the keys before it ran.
//
// Keys go to the focused node (see [WithFocus]), then to each node it is
// inside, outward, up to the modal layer it is in or the root, so the
// innermost binding of a key wins. A node that can't take focus, and isn't
// inside one that can, such as a table, a banner or a popup menu, takes keys
// wherever the focus is, as the nodes it's in do: it joins the path just
// before the nearest node it's inside that's on it. With nothing focused,
// keys go to those nodes alone, inside the topmost modal layer if one is
// open. Along that path:
//
//  1. a node that captures every key ([key.CaptureAll]), such as an open
//     dropdown, and the nodes inside it, take the key first;
//  2. then bindings with [key.Binding.Priority], on any node of the path,
//     even past a modal layer; a node that captures text
//     ([key.CaptureText]) takes text before these, but not chords;
//  3. then every node in turn, innermost first, each running its handlers
//     in the order they were given, with the focused node pressed by
//     [FocusKeyMap.Press] after its own;
//  4. and last the focus keys, which move the focus, as
//     [Focus.HandleKey] does.
//
// A handler made by [key.Do] that returns [on.Pass], or one made by
// [key.Func] that reports it didn't use the key, leaves it to the next.
//
// A key that starts a sequence, such as "g" of "g g", is taken, and the
// next keys finish it. While a sequence waits, [Root.Pending] reports the
// keys pressed so far; esc drops them, backspace drops the last, and a key
// that finishes nothing is handled anew, after a binding on the keys before
// it runs, if one still works (see [SequenceKeyMap]).
//
// [Root.Update] calls it with each key press, so a program that calls it
// itself, to know whether a key was used, keeps key presses from Update, and
// passes it every other message, which end a sequence's wait (see
// [WithKeyTimeout]), or show its hints (see [Root.SetKeyHints]).
func (r *Root) Key(msg tea.Msg) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil, false
	}
	cmd, used := r.pressKey(k)
	return tea.Batch(cmd, r.update(k)), used
}

// pressKey gives k to the key handlers, as Key says.
func (r *Root) pressKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if r.r.frame == nil {
		return nil, false
	}
	if r.r.focus != nil {
		r.r.focus.sawKey()
	}
	if len(r.keys.pending) == 0 {
		return r.press([]tea.KeyPressMsg{k})
	}
	pending := r.keys.pending
	sk := r.SequenceKeys()
	if sk.Cancel.Matches(k) {
		r.clearPending()
		return nil, true
	}
	// The hints stay with the sequence as it goes on, and go as it ends.
	r.keys.pending = nil
	if cmd, used := r.press(append(slices.Clip(pending), k)); used {
		if len(r.keys.pending) == 0 {
			r.clearPending()
		}
		return cmd, true
	}
	switch {
	case sk.Back.Matches(k) && len(pending) > 1:
		return r.wait(pending[:len(pending)-1]), true
	case sk.Back.Matches(k):
		r.clearPending()
		return nil, true
	case r.keys.hintDelay >= 0 && sk.Hint.Matches(k):
		r.keys.pending, r.keys.hinting = pending, true
		return nil, true
	}
	// Nothing goes on from the keys pressed: a binding on those before k
	// runs, and k is a key of its own.
	r.clearPending()
	cmd := r.finish(pending)
	next, used := r.press([]tea.KeyPressMsg{k})
	return tea.Batch(cmd, next), used
}

// Pending returns the keys of the sequence pressed so far, as a sequence
// is written, such as "space f", or "" while none waits. Show it as a
// pending-keys indicator, with [key.Format] or [key.Kbd], and list the bindings
// that go on from it with [key.HasPrefix].
func (r *Root) Pending() string {
	var sb strings.Builder
	for i, k := range r.keys.pending {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(k.String())
	}
	return sb.String()
}

// Hinting reports whether the sequence waiting shows its hints, such as a
// which-key popup of the keys that go on from [Root.Pending]: hints are on
// (see [Root.SetKeyHints]), and it waited their delay, or [SequenceKeyMap]
// Hint was pressed. With hints on, a sequence waits for its next key with
// no timeout, as its hints show, but where a binding is on the keys pressed
// so far, as "g" is beside "g g", which runs as the wait ends, as ever.
func (r *Root) Hinting() bool { return r.keys.hinting && len(r.keys.pending) > 0 }

// SetKeyHints turns on hints for sequences, which show once a sequence has
// waited delay for its next key, or at once with [SequenceKeyMap] Hint (see
// [Root.Hinting]). A negative delay turns them off, as they are by default,
// which leaves the Hint key to the bindings, and ends a sequence waiting.
// A which-key popup turns them on.
func (r *Root) SetKeyHints(delay time.Duration) {
	r.keys.hintDelay = delay
	if delay < 0 {
		r.clearPending()
	}
}

// SetPending sets the keys of the sequence pressed so far to seq, written
// as a sequence is, such as "space g", as though they were pressed, and
// returns the command that ends the wait for the next. "" ends the wait.
// It is for a which-key popup's clicks, to go into a group or back up out
// of it; a seq that isn't [key.Valid] does nothing. The hints keep showing,
// if they were.
func (r *Root) SetPending(seq string) tea.Cmd {
	if seq == "" {
		r.clearPending()
		return nil
	}
	strokes, err := key.Parse(seq)
	if err != nil {
		return nil
	}
	pressed := make([]tea.KeyPressMsg, len(strokes))
	for i, s := range strokes {
		pressed[i] = s.Msg()
	}
	return r.wait(pressed)
}

// SequenceKeys returns the keys that work while a sequence waits, as the
// keymap has them (see [WithSequenceKeys] and [WithKeymap]), such as for a
// which-key popup's hints.
func (r *Root) SequenceKeys() SequenceKeyMap {
	sk := r.keys.seqKeys
	return SequenceKeyMap{Cancel: r.resolve(sk.Cancel), Back: r.resolve(sk.Back), Hint: r.resolve(sk.Hint)}
}

// KeyScope is a node's bindings on the path that keys take, from
// [Root.Bindings].
type KeyScope struct {
	// ID is the node's ID, or "" for a node without one.
	ID ID
	// Modal is set for a modal layer, past which only priority bindings
	// reach.
	Modal bool
	// Bindings are the node's bindings, and those of the nodes without IDs
	// listed with it (see [Root.Bindings]), in layout order, each node's in
	// the order they were given, as the keymap has them. Past a modal
	// layer, only those with [key.Binding.Priority] are listed.
	Bindings []KeyBinding
}

// KeyBinding is a binding as [Root.Bindings] lists it.
type KeyBinding struct {
	key.Binding

	// Active reports whether the binding works now: its
	// [key.Handler.When], if any, reports true. Help shows only these.
	Active bool
	// Shadowed reports whether a binding before it, in the order keys go,
	// takes every one of its keys, or a focused node that captures text
	// types them, or a [key.Swallow] before it takes every key. Where only
	// some are taken, Keys holds the rest, those that reach it, without its
	// [key.Binding.Help], so help shows a key that works.
	Shadowed bool
}

// Bindings returns the bindings that keys reach in the last frame drawn,
// by node, innermost first, in the order [Root.Key] gives them keys, with
// the focus keys at the end of the last node keys reach. A node without an
// ID that takes keys wherever the focus is, such as a button's own key, is
// listed with the nearest node around it that has an ID, or that the
// focused node is in, in layout order, rather than as a scope of its own.
// Help, which-key, a command palette and a footer are made from it; run
// one with [Root.Run]. Bindings made with [key.Show] are listed too. A
// binding that is turned off ([key.Binding.Disabled]), or has no keys,
// isn't: it takes no keys, as it isn't routed to either. One whose
// [key.Handler.When] is false is listed, as inactive.
//
// List them as the layout is laid out, in a [LayoutFunc] or a component's
// Layout, rather than as it is built: [Root.Render] then draws the frame
// again when the bindings changed with it, such as with a dialog opened or
// the focus moved, by a key, a click or a timer, so they are listed as the
// frame drawn has them. Listed while the layout is built, before it is
// drawn, they are the frame before's.
func (r *Root) Bindings() []KeyScope {
	out := r.bindings()
	if r.keys.drawing {
		r.keys.read, r.keys.readOK = out, true
	}
	return out
}

// bindings returns what [Root.Bindings] does: the bindings of the steps
// keys take, shadowed in that order, by node along the path, each in the
// order it was given.
func (r *Root) bindings() []KeyScope {
	f := r.r.frame
	if f == nil {
		return nil
	}
	kr := r.keyRoute(f)
	steps := r.keySteps(&kr, false)

	// A node that captures text types it before the nodes outside it see
	// it, so their bindings on text alone never run from the keyboard.
	var typed func(entry int) bool
	if kr.capture >= 0 && kr.level == key.CaptureText {
		at := kr.path[kr.capture]
		typed = func(entry int) bool { return entry < 0 || !f.within(entry, at) }
	}
	rows := keyRows(steps, typed)

	// The focus keys that move it go at the end of the home node's, or alone
	// when there is none.
	byEntry := map[int][]int{} // the steps of each entry, the focus keys' at -1
	for n, st := range steps {
		// A binding turned off, or without keys, isn't listed: it takes no
		// keys.
		if !st.h.IsFunc() && st.b.Enabled() {
			byEntry[st.entry] = append(byEntry[st.entry], n)
		}
	}
	// A node without an ID that keys reach wherever the focus is, such as
	// a button's own key, is listed with the nearest node around it that
	// has an ID, is a modal layer, or is on the focus path, rather than
	// apart, so help lists it where it belongs. A scope's nodes are listed
	// in layout order, each with its handlers in the order they were
	// given.
	named := func(i int) bool {
		e := &f.entries[i]
		chain := slices.Contains(kr.path, i) && !slices.Contains(kr.joined, i)
		return !e.id.IsZero() || e.modal || chain
	}
	owner := func(i int) int {
		for i >= 0 && !named(i) {
			i = f.entries[i].parent
		}
		return i // -1 for none: an unnamed scope of its own
	}
	// A scope goes where its own node is on the path, innermost first, or
	// where the first of its nodes is.
	var order []int
	members := map[int][]int{}
	at := map[int]int{}
	for n, i := range kr.path {
		o := owner(i)
		if _, ok := members[o]; !ok {
			order = append(order, o)
			at[o] = n
		}
		if o == i {
			at[o] = n
		}
		members[o] = append(members[o], i)
	}
	slices.SortStableFunc(order, func(a, b int) int { return at[a] - at[b] })

	var out []KeyScope
	homeListed := false
	for _, o := range order {
		var mine []int
		home := false
		for _, i := range members[o] {
			mine = append(mine, byEntry[i]...)
			home = home || i == kr.home
		}
		slices.SortStableFunc(mine, func(a, b int) int {
			if c := steps[a].entry - steps[b].entry; c != 0 {
				return c
			}
			return steps[a].index - steps[b].index
		})
		if home {
			mine = append(mine, byEntry[-1]...)
			homeListed = true
		}
		s := KeyScope{}
		if o >= 0 {
			s.ID, s.Modal = f.entries[o].id, f.entries[o].modal
		}
		for _, n := range mine {
			s.Bindings = append(s.Bindings, rows[n])
		}
		if len(s.Bindings) > 0 {
			out = append(out, s)
		}
	}
	if !homeListed && len(byEntry[-1]) > 0 {
		s := KeyScope{}
		for _, n := range byEntry[-1] {
			s.Bindings = append(s.Bindings, rows[n])
		}
		out = append(out, s)
	}
	return out
}

// keyRows returns the bindings of steps as Bindings lists them, by step.
// typed, if it isn't nil, reports whether a node that captures text takes
// the text keys of the entry's bindings first.
func keyRows(steps []keyStep, typed func(entry int) bool) []KeyBinding {
	// What a key reaches first shadows what it reaches later, and so does a
	// node in an earlier turn taking the start of a sequence, which never
	// waits for the rest then. A binding only shown takes no keys, so it
	// shadows nothing.
	seen := map[string]int{} // the turn that takes each key
	swallowed := false       // whether a handler before takes every key
	rows := make([]KeyBinding, len(steps))
	for n, st := range steps {
		kb := KeyBinding{Binding: st.b, Active: st.b.Enabled() && st.h.Active()}
		switch {
		case st.h.Swallows():
			swallowed = swallowed || st.h.Active()
		case swallowed && kb.Active && !st.h.IsFunc():
			kb.Shadowed = len(kb.Keys) > 0
		case kb.Active && !st.h.IsFunc():
			text := typed != nil && typed(st.entry)
			var reach []string // the keys nothing before takes
			for _, k := range kb.Keys {
				strokes := strings.Fields(k)
				norm := strings.Join(strokes, " ")
				_, taken := seen[norm]
				for i := 1; i < len(strokes) && !taken; i++ {
					t, ok := seen[strings.Join(strokes[:i], " ")]
					taken = ok && t != st.turn
				}
				if !taken && (!text || !key.TypesText(k)) {
					reach = append(reach, k)
				}
				if _, ok := seen[norm]; !ok && !st.h.Shows() {
					seen[norm] = st.turn
				}
			}
			kb.Shadowed = len(reach) == 0 && len(kb.Keys) > 0
			if !kb.Shadowed && len(reach) < len(kb.Keys) {
				// Listed by the keys that reach it, as help shows them.
				kb.Keys, kb.Help = reach, ""
			}
		}
		rows[n] = kb
	}
	return rows
}

// Run runs the binding with id that keys reach in the last frame drawn,
// as though its key were pressed, such as from a command palette or a menu,
// and reports whether one ran and used it. The focus keys' IDs run them.
func (r *Root) Run(id string) (tea.Cmd, bool) {
	if r.r.frame == nil {
		return nil, false
	}
	kr := r.keyRoute(r.r.frame)
	for _, st := range r.keySteps(&kr, false) {
		if st.h.IsFunc() || st.h.Shows() || st.b.ID != id || !st.b.Enabled() || !st.h.Active() {
			continue
		}
		if cmd, used := st.h.Run(); used {
			return cmd, true
		}
	}
	return nil, false
}

// runNextMsg runs the binding with id as root's Update gets it.
type runNextMsg struct {
	root *Root
	id   string
}

// RunNext returns a command that runs the binding with id, as [Root.Run]
// does, once [Root.Update] gets its message, in the frame drawn by then
// rather than the one on screen: Bubble Tea draws the model again between
// the message that asked for it and that one. Run a binding with it from
// what closes as it does, such as a command palette or help over the
// screen, whose modal layer keeps keys from the binding until it has gone.
func (r *Root) RunNext(id string) tea.Cmd {
	msg := runNextMsg{root: r, id: id}
	return func() tea.Msg { return msg }
}

// runNext runs the binding a command of [Root.RunNext] asked for.
func (r *Root) runNext(msg tea.Msg) tea.Cmd {
	if m, ok := msg.(runNextMsg); ok && m.root == r {
		cmd, _ := r.Run(m.id)
		return cmd
	}
	return nil
}

// keyRoute is the path keys take in a frame.
type keyRoute struct {
	f *Frame
	// path are the entries keys go to, innermost first.
	path []int
	// stop is how many of path ordinary bindings reach: up to the first
	// modal layer, which they reach too.
	stop int
	// capture is the index in path of the node that captures keys, or -1,
	// and level how it does.
	capture int
	level   key.Capture
	// focus is the entry of the focused node, or -1 when it isn't on the
	// path.
	focus int
	// home is the entry the focus keys are listed with, or -1.
	home int
	// joined are the entries on path that can't take focus, and joined it
	// from off the focused node's chain of nodes it's in.
	joined []int
}

func (r *Root) keyRoute(f *Frame) keyRoute {
	kr := keyRoute{f: f, capture: -1, focus: -1}
	modal := -1
	for i := len(f.entries) - 1; i >= 0; i-- {
		if e := &f.entries[i]; e.modal && !e.leaving {
			modal = i
			break
		}
	}
	start := -1
	if fo := r.r.focus; fo != nil {
		if i := f.index(fo.Current()); i >= 0 && (modal < 0 || f.within(i, modal)) {
			start, kr.focus = i, i
		} else if sc := f.index(fo.Scope()); sc >= 0 && (modal < 0 || f.within(sc, modal)) {
			start = sc
		}
	}
	if start < 0 {
		start = modal
	}
	var chain []int // the focused node and the nodes it's in
	for i := start; i >= 0; i = f.entries[i].parent {
		chain = append(chain, i)
	}
	stop := len(chain)
	for n, i := range chain {
		if f.entries[i].modal {
			stop = n + 1
			break
		}
	}
	inner, outer := chain[:stop], chain[stop:]

	joins := f.unfocusable(chain, stop, modal)
	for n, i := range inner {
		kr.path = append(kr.path, joins[n]...)
		kr.path = append(kr.path, i)
	}
	kr.path = append(kr.path, joins[len(inner)]...)
	for _, js := range joins {
		kr.joined = append(kr.joined, js...)
	}
	kr.stop = len(kr.path)
	kr.path = append(kr.path, outer...)

	// The focus keys are listed with the outermost node ordinary keys reach
	// on the focus path, or else the outermost such node.
	kr.home = -1
	if len(inner) > 0 {
		kr.home = inner[len(inner)-1]
	} else {
		for _, i := range kr.path[:kr.stop] {
			if f.entries[i].parent < 0 {
				kr.home = i
			}
		}
	}

	for n, i := range kr.path[:kr.stop] {
		for _, h := range f.keys[i] {
			if c := h.Capture(); c != key.CaptureNone && h.Active() {
				kr.capture, kr.level = n, c
			}
		}
		if kr.capture >= 0 {
			break
		}
	}
	return kr
}

// unfocusable returns the nodes with keys that can't take focus, and aren't
// in one off the path that can, such as a table, a banner or a popup menu,
// which take keys wherever the focus is, by where they join the path:
// before chain[n], the nearest node they're in on it, for n under stop, or
// at the end, for n == stop. chain is the focused node and the nodes it's
// in; stop is how many of them ordinary keys reach. Inside a modal layer,
// it's only those in it. They are innermost and topmost first.
func (f *Frame) unfocusable(chain []int, stop, modal int) [][]int {
	joins := make([][]int, stop+1)
	for _, i := range slices.Backward(f.keyed) {
		e := &f.entries[i]
		if e.focusable || e.leaving || slices.Contains(chain, i) || (modal >= 0 && !f.within(i, modal)) {
			continue
		}
		at := stop
		for p := e.parent; p >= 0; p = f.entries[p].parent {
			if n := slices.Index(chain[:stop], p); n >= 0 {
				at = n
				break
			}
			if f.entries[p].focusable {
				at = -1
				break
			}
		}
		if at >= 0 {
			joins[at] = append(joins[at], i)
		}
	}
	return joins
}

// keyStep is a handler in its turn to take a key.
type keyStep struct {
	h key.Handler
	b key.Binding // the handler's binding, as the keymap has it
	// turn is the node's turn: a sequence that starts on a node in its
	// turn makes a binding on fewer of its keys there wait.
	turn int
	// entry and index are where the handler is: its entry and its index
	// among the entry's handlers, or for the focus keys, entry -1.
	entry, index int
}

// keySteps returns the handlers of kr in the order a key goes to them, for
// a key, or a sequence, whose first key types text when text is set:
//
//  1. the node that captures every key and the nodes inside it;
//  2. the priority bindings of every node, unless the key is text and the
//     node that captures does so for text;
//  3. every node's handlers, innermost first, but the priority bindings
//     already given their turn, with the focused node's press after its
//     own;
//  4. the focus keys that move the focus.
func (r *Root) keySteps(kr *keyRoute, text bool) []keyStep {
	f, fo, fk := kr.f, r.r.focus, r.FocusKeys()
	var out []keyStep
	turn := 0
	add := func(n int, onlyPriority, skipPriority bool) {
		i := kr.path[n]
		hs := f.keys[i]
		for j, h := range hs {
			b, ok := h.Binding()
			switch {
			case h.IsFunc():
				if onlyPriority {
					continue
				}
			case !ok:
				continue
			default:
				b = r.resolve(b)
				if (onlyPriority && !b.Priority) || (skipPriority && b.Priority) {
					continue
				}
			}
			out = append(out, keyStep{h: h, b: b, turn: turn, entry: i, index: j})
		}
		if i == kr.focus && !onlyPriority && fo.pressable(f) {
			out = append(out, keyStep{h: pressHandler(f, fo, fk.Press), b: fk.Press, turn: turn, entry: i, index: len(hs)})
		}
		turn++
	}

	// A node that captures every key, and the nodes inside it, take their
	// turns first.
	early := make([]bool, len(kr.path))
	if kr.level == key.CaptureAll {
		at := kr.path[kr.capture]
		for n, i := range kr.path[:kr.stop] {
			if f.within(i, at) {
				early[n] = true
				add(n, false, false)
			}
		}
	}
	priority := !text || kr.level != key.CaptureText
	if priority {
		for n := range kr.path {
			if !early[n] {
				add(n, true, false)
			}
		}
	}
	for n := range kr.path[:kr.stop] {
		if !early[n] {
			add(n, false, priority)
		}
	}
	if fo != nil {
		next := key.Do(fk.Next, func() tea.Cmd { fo.Next(f); return nil })
		prev := key.Do(fk.Prev, func() tea.Cmd { fo.Prev(f); return nil })
		out = append(out,
			keyStep{h: next, b: fk.Next, turn: turn, entry: -1, index: 0},
			keyStep{h: prev, b: fk.Prev, turn: turn, entry: -1, index: 1},
		)
	}
	return out
}

// pressHandler is the handler of b, which presses the node focused in f,
// as [FocusKeyMap.Press] does, while it still has the focus: a handler
// before it may have moved it.
func pressHandler(f *Frame, fo *Focus, b key.Binding) key.Handler {
	id := fo.Current()
	return key.Do(b, func() tea.Cmd {
		if fo.Is(id) {
			if cmd, used := fo.press(f); used {
				return cmd
			}
		}
		return on.Pass
	})
}

// press gives the keys pressed, a key or the keys of a sequence, to the
// handlers of the last frame drawn, in turn, reporting whether one used them
// or they start a sequence that waits for its next key. The first key
// decides the route: whether it types text.
func (r *Root) press(pressed []tea.KeyPressMsg) (tea.Cmd, bool) {
	kr := r.keyRoute(r.r.frame)
	steps := r.keySteps(&kr, key.IsText(pressed[0]))
	// The commands of raw handlers that didn't use the key, such as a text
	// input's cursor blinking again, which run whoever uses it.
	var kept []tea.Cmd
	done := func(cmd tea.Cmd, used bool) (tea.Cmd, bool) {
		if len(kept) == 0 {
			return cmd, used
		}
		return tea.Batch(append(kept, cmd)...), used
	}
	for _, st := range steps {
		if !st.h.Active() || st.h.Shows() {
			continue
		}
		if st.h.IsFunc() {
			// Raw handlers take single keys, not the rest of a sequence.
			if len(pressed) == 1 {
				cmd, used := st.h.Handle(pressed[0])
				if used {
					return done(cmd, true)
				}
				if cmd != nil {
					kept = append(kept, cmd)
				}
			}
			continue
		}
		switch st.b.Match(pressed...) {
		case key.Partial:
			return done(r.wait(pressed), true)
		case key.Full:
			if startsSequence(steps, st.turn, pressed) {
				return done(r.wait(pressed), true)
			}
			if cmd, used := st.h.Run(); used {
				return done(cmd, true)
			}
		case key.NoMatch:
		}
	}
	return done(nil, false)
}

// startsSequence reports whether pressed starts a sequence of a binding
// that works now in turn, which a binding on pressed alone waits for.
func startsSequence(steps []keyStep, turn int, pressed []tea.KeyPressMsg) bool {
	for _, st := range steps {
		if st.turn == turn && st.h.Active() && !st.h.Shows() && !st.h.IsFunc() && st.b.Match(pressed...) == key.Partial {
			return true
		}
	}
	return false
}

// ending returns the handlers of the bindings that work now on the keys
// pressed, which [Root.finish] tries in turn.
func (r *Root) ending(pressed []tea.KeyPressMsg) []key.Handler {
	kr := r.keyRoute(r.r.frame)
	var out []key.Handler
	for _, st := range r.keySteps(&kr, key.IsText(pressed[0])) {
		if !st.h.IsFunc() && !st.h.Shows() && st.h.Active() && st.b.Match(pressed...) == key.Full {
			out = append(out, st.h)
		}
	}
	return out
}

// finish runs the first binding that works now on the keys pressed, ending
// a sequence that no more keys come for, and returns its command.
func (r *Root) finish(pressed []tea.KeyPressMsg) tea.Cmd {
	for _, h := range r.ending(pressed) {
		if cmd, used := h.Run(); used {
			return cmd
		}
	}
	return nil
}

// wait keeps the keys pressed, which it takes, as a sequence that more keys
// may finish, and returns the command that ends the wait.
func (r *Root) wait(pressed []tea.KeyPressMsg) tea.Cmd {
	s := &r.keys
	s.pending = pressed
	s.seq++
	seq := s.seq
	timeout := r.after(s.timeout, func(time.Time) tea.Msg { return keyTimeoutMsg{root: r, seq: seq} })
	switch {
	case s.hintDelay < 0 || s.hinting:
		return timeout
	case s.hintDelay == 0:
		s.hinting = true
		return timeout
	}
	return tea.Batch(timeout, r.after(s.hintDelay, func(time.Time) tea.Msg { return keyHintMsg{root: r, seq: seq} }))
}

func (r *Root) clearPending() {
	r.keys.pending, r.keys.hinting = nil, false
}

// keyHint shows the hints of the sequence waiting once msg, the end of
// their delay, comes.
func (r *Root) keyHint(msg tea.Msg) {
	if h, ok := msg.(keyHintMsg); ok && h.root == r && h.seq == r.keys.seq && len(r.keys.pending) > 0 && r.keys.hintDelay >= 0 {
		r.keys.hinting = true
	}
}

// keyTimeout ends the wait for the next key of a sequence once msg, the end
// of it, comes, running the binding on the keys pressed so far that works
// now, if any.
func (r *Root) keyTimeout(msg tea.Msg) tea.Cmd {
	t, ok := msg.(keyTimeoutMsg)
	if !ok || t.root != r || t.seq != r.keys.seq || len(r.keys.pending) == 0 || r.r.frame == nil {
		return nil
	}
	if r.keys.hintDelay >= 0 && len(r.ending(r.keys.pending)) == 0 {
		return nil // its hints show, or will: it waits for the next key
	}
	pending := r.keys.pending
	r.clearPending()
	return r.finish(pending)
}

// resolve returns b as the keymap has it.
func (r *Root) resolve(b key.Binding) key.Binding {
	if r.keys.lookup != nil {
		return r.keys.lookup.Resolve(b)
	}
	return b
}

// FocusKeys returns the keys that move the focus and press the focused
// node, as the keymap has them (see [WithFocusKeys] and [WithKeymap]), such
// as for a hint, or for a widget that does something of its own as the
// focus leaves it.
func (r *Root) FocusKeys() FocusKeyMap {
	fk := r.keys.focus
	return FocusKeyMap{Next: r.resolve(fk.Next), Prev: r.resolve(fk.Prev), Press: r.resolve(fk.Press)}
}

// FocusPath returns the IDs of the nodes keys go to while the node with ID
// id has focus, innermost first: the node and the nodes with IDs it is
// inside, up to the modal layer it is in, or the root. It is nil when the
// node is not in the frame. It is for routing keys in Update rather than
// with [Root.Key], along the same path.
func (f *Frame) FocusPath(id ID) []ID {
	var out []ID
	for i := f.index(id); i >= 0; i = f.entries[i].parent {
		e := &f.entries[i]
		if !e.id.IsZero() {
			out = append(out, e.id)
		}
		if e.modal {
			break
		}
	}
	return out
}

// within reports whether entry i is entry anc or inside it.
func (f *Frame) within(i, anc int) bool {
	for ; i >= 0; i = f.entries[i].parent {
		if i == anc {
			return true
		}
	}
	return false
}

// checkKeys panics when a node of a frame takes a key with more than one of
// its own bindings (see [key.HandlerConflicts]). It is only called in test
// binaries, as [checkIDs] is: one of the two would never run.
func checkKeys(entries []entry, keys [][]key.Handler) {
	for i, hs := range keys {
		if len(hs) < 2 {
			continue
		}
		for _, c := range key.HandlerConflicts(hs...) {
			ids := make([]string, len(c.Bindings))
			for j, b := range c.Bindings {
				ids[j] = b.ID
			}
			panic("bloom: the node " + debugID(entries[i].id) + " binds " + strconv.Quote(c.Key) + " with more than one of its bindings: " +
				strings.Join(ids, ", ") + "; give one a When, or bind it on another node")
		}
	}
}

// keyedOf returns the entries with key handlers, of keys by entry.
func keyedOf(keys [][]key.Handler) []int {
	var out []int
	for i, k := range keys {
		if len(k) > 0 {
			out = append(out, i)
		}
	}
	return out
}
