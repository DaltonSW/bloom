// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"slices"
	"strconv"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// DismissedMsg is sent as a toast goes, with why.
type DismissedMsg struct {
	// ID is the toast's [Toast.ID], or "" for one shown without one.
	ID     string
	Reason Reason
}

// Reason is why a toast went.
type Reason uint8

// Reasons a toast goes.
const (
	// Expired is its time running out.
	Expired Reason = iota
	// Dismissed is the user dismissing it, with its close key, or a click on
	// its ×, or the app with [Stack.Dismiss].
	Dismissed
	// Acted is one of its actions running.
	Acted
	// Replaced is a newer toast taking its place, past [Stack.Max].
	Replaced
)

var reasonNames = [...]string{"expired", "dismissed", "acted", "replaced"}

// String returns the reason's name, such as "expired".
func (r Reason) String() string {
	if int(r) < len(reasonNames) {
		return reasonNames[r]
	}
	return "reason(" + strconv.Itoa(int(r)) + ")"
}

// The stack's own messages, which its Update takes.
type (
	// tickMsg is a toast's time running out, or its countdown moving on.
	tickMsg struct {
		s   *Stack
		gen int
	}
	// settledMsg is the work of [Stack.Promise] done.
	settledMsg struct {
		s *Stack
		t Toast
	}
)

// frameEvery is how often a countdown is drawn, as it moves; with motion
// off, it's drawn in steps of stillEvery.
const (
	frameEvery = time.Second / 15
	stillEvery = time.Second / 2
)

// Stack is the toasts on screen: results and events, shown briefly in a
// corner without taking the focus, the newest nearest the edge. Make one
// with [New], put it over the app's layout with [Stack.Attach], and show
// toasts with [Stack.Show] and [Stack.Promise].
//
// It takes no focus of its own, but for [KeyMap] Focus, which moves the
// focus to the toasts to act on them, given the model's focus with
// [Stack.Focus]. Pass it every message: its toasts come and go, count
// down, and spin on their own messages.
type Stack struct {
	id      bloom.ID
	root    *bloom.Root
	styles  styled.Styles[Styles]
	variant Variant
	keys    key.Keys[KeyMap]
	focus   *bloom.Focus

	x, y      bloom.Align
	margin    int
	max       int
	durations Durations
	now       func() time.Time

	items []*item
	seq   int

	drawn *Styles // the styles last drawn with, which ticks read

	entered bool // the focus is in the stack, with KeyMap Focus
	hovered bool // the pointer is over it
	blurred bool // the terminal isn't focused
	gen     int  // the tick asked for last
}

// item is a toast on screen.
type item struct {
	seq      int
	t        Toast
	count    int
	presence anim.Presence

	// Its time: total in all, left as of since, which is when it last ran
	// from, or zero while it's paused or has no countdown.
	total, left time.Duration
	since       time.Time

	bar     *feedback.Progress
	spin    *feedback.Spinner
	buttons []*control.Button
	hovered bool
}

// New returns an empty stack in the bottom right corner, a cell from the
// screen's edges, showing at most 3 toasts, with the [DefaultStyles] of
// root's theme and the [DefaultKeyMap].
func New(root *bloom.Root) *Stack {
	s := &Stack{
		id:        bloom.NewID("toast"),
		root:      root,
		keys:      key.NewKeys(DefaultKeyMap()),
		x:         bloom.End,
		y:         bloom.End,
		margin:    1,
		max:       3,
		durations: DefaultDurations(),
		now:       time.Now,
	}
	s.styles = styled.New(func(sc style.Scope) Styles { return StylesFor(sc.Theme(), s.variant) })
	return s
}

// ID returns the stack's ID, its layer's.
func (s *Stack) ID() bloom.ID { return s.id }

// SetID sets the stack's ID, in place of the one New made.
func (s *Stack) SetID(id bloom.ID) *Stack { s.id = id; return s }

// Variant sets how each toast is drawn: as a [Card] unless it's set, beside a
// [Bar], or as a [Pill].
func (s *Stack) Variant(v Variant) *Stack { s.variant = v; s.styles.Reset(); return s }

// Styles sets how the toasts look, whatever the theme, in place of those of
// the stack's [Stack.Variant].
func (s *Stack) Styles(st Styles) *Stack { s.styles.Set(st); return s }

// StylesFunc sets fn to give the styles each time the toasts are drawn, for
// the theme they're drawn with, in place of those of the stack's
// [Stack.Variant]. It runs each time, so styles that are slow to make are best
// kept until what they're made from changes.
func (s *Stack) StylesFunc(fn func(sc style.Scope) Styles) *Stack {
	s.styles.Func(fn)
	return s
}

func (s *Stack) st() Styles { return s.styles.On(s.root.Theme().Scope) }

// KeyMap sets the stack's keys.
func (s *Stack) KeyMap(km KeyMap) *Stack { s.keys.Set(km); return s }

// Rebind has the stack take its keys from lk, such as the user's keymap,
// by their IDs.
func (s *Stack) Rebind(lk key.Lookup) *Stack { s.keys.Use(lk); return s }

func (s *Stack) km() *KeyMap { return s.keys.Get() }

// Focus gives the stack the model's focus, for [KeyMap] Focus to move it to
// the toasts, and back. Without it, the toasts never take the focus: their
// actions' keys and clicks still work.
func (s *Stack) Focus(f *bloom.Focus) *Stack { s.focus = f; return s }

// Position sets the corner, or edge, the toasts stack in: [bloom.End] on
// both, as it is by default, is the bottom right. The newest toast is
// nearest the edge: at the bottom of a stack at the bottom, and at the top
// of one at the top. Toasts slide in from the side they sit on, or from
// the top or bottom, for a stack in the middle.
func (s *Stack) Position(x, y bloom.Align) *Stack { s.x, s.y = x, y; return s }

// Margin sets how many cells the toasts keep from the screen's edges.
func (s *Stack) Margin(cells int) *Stack { s.margin = max(cells, 0); return s }

// Max sets the most toasts shown at once, 3 by default: past it, the
// oldest go, as newer ones come. Zero or less is no limit.
func (s *Stack) Max(n int) *Stack { s.max = n; return s }

// Durations sets how long toasts show, by what they say, when they don't
// set it themselves with [Toast.Duration].
func (s *Stack) Durations(d Durations) *Stack { s.durations = d; return s }

// Len returns how many toasts are shown, not counting those on their way
// out.
func (s *Stack) Len() int {
	n := 0
	for _, it := range s.items {
		if it.presence.Shown() {
			n++
		}
	}
	return n
}

// Show shows t: as a new toast, newest of the stack, or in place of the
// toast with its [Toast.ID], if one shows, or by counting up a toast that
// says the same, such as "Connection lost ×3", if one shows, restarting its
// time. Return the command, which brings it in.
func (s *Stack) Show(t Toast) tea.Cmd {
	st := s.st()
	s.drawn = &st // the newest, for its ticks until it's drawn
	it := s.find(&t)
	switch {
	case it == nil:
		s.seq++
		it = &item{seq: s.seq}
		s.items = append(s.items, it)
	case !it.presence.Shown():
		// On its way out, it comes back as the newest.
		s.items = slices.DeleteFunc(s.items, func(o *item) bool { return o == it })
		s.items = append(s.items, it)
	}
	if it.presence.Shown() && it.t.same(&t) {
		it.count++
	} else {
		it.count = 1
	}
	cmds := []tea.Cmd{s.set(it, t, &st)}
	if !it.presence.Shown() {
		cmds = append(cmds, it.enter(st.Enter), s.trim())
	}
	return tea.Batch(append(cmds, s.schedule())...)
}

// trim starts the oldest toasts on their way out, past the most shown.
func (s *Stack) trim() tea.Cmd {
	if s.max <= 0 {
		return nil
	}
	var cmds []tea.Cmd
	shown := 0
	for _, o := range slices.Backward(s.items) {
		if !o.presence.Shown() {
			continue
		}
		shown++
		if shown > s.max {
			cmds = append(cmds, s.hide(o, Replaced))
		}
	}
	return tea.Batch(cmds...)
}

// find returns the toast shown that t takes the place of, or counts up, or
// nil: the one with t's ID, even if it's on its way out, or one shown that
// says the same.
func (s *Stack) find(t *Toast) *item {
	for _, it := range slices.Backward(s.items) {
		switch {
		case t.id != "":
			if it.t.id == t.id {
				return it
			}
		case it.t.id == "" && it.presence.Shown() && it.t.same(t):
			return it
		}
	}
	return nil
}

// set sets what it shows to t, from the start of its time, making its
// spinner, its bar and its buttons.
func (s *Stack) set(it *item, t Toast, st *Styles) tea.Cmd {
	it.t = t
	var cmd tea.Cmd
	switch {
	case t.loading && it.spin == nil:
		it.spin = feedback.NewSpinner("").Styles(st.Spinner)
		cmd = it.spin.Start()
	case !t.loading && it.spin != nil:
		it.spin.Finish(feedback.Running)
		it.spin = nil
	}
	it.total, it.left, it.since = 0, 0, time.Time{}
	if d := s.durations.of(&t); !t.loading && d > 0 {
		it.total, it.left = d, d
		if !s.paused() {
			it.since = s.now()
		}
	}
	if it.total > 0 && it.bar == nil {
		it.bar = feedback.NewProgress().Readouts(0)
	}
	it.buttons = it.buttons[:0]
	for _, a := range t.actions {
		b := control.NewButton(a.Label).SetID(s.id.Sub(strconv.Itoa(it.seq) + "/action/" + strconv.Itoa(len(it.buttons)))).
			OnPress(func() tea.Cmd { return s.act(it, a) })
		if a.Key.Enabled() {
			b = b.ShowKey(a.Key)
		}
		it.buttons = append(it.buttons, b)
	}
	return cmd
}

// Promise shows loading, a [Loading] toast, while work runs, then the toast
// work returns in its place, such as a [Success] or an [Error], whose time
// starts then. work runs on a goroutine of its own, as a command does.
// Return the command, which brings the toast in and runs work.
//
//	return m.toasts.Promise(toast.Loading("Publishing release"), func() toast.Toast {
//		if err := publish(); err != nil {
//			return toast.Error("Couldn't publish").Detail(err.Error())
//		}
//		return toast.Success("Published v2.14.0")
//	})
func (s *Stack) Promise(loading Toast, work func() Toast) tea.Cmd {
	if loading.id == "" {
		s.seq++
		loading.id = string(s.id.Sub("promise/" + strconv.Itoa(s.seq)))
	}
	id := loading.id
	return tea.Batch(s.Show(loading), func() tea.Msg {
		return settledMsg{s: s, t: work().ID(id)}
	})
}

// Dismiss dismisses the toast with ID id, if it shows. Return the command,
// which takes it away.
func (s *Stack) Dismiss(id string) tea.Cmd {
	for _, it := range s.items {
		if it.t.id == id && it.presence.Shown() {
			return s.hide(it, Dismissed)
		}
	}
	return nil
}

// Clear dismisses every toast. Return the command, which takes them away.
func (s *Stack) Clear() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(s.items))
	for _, it := range s.items {
		if it.presence.Shown() {
			cmds = append(cmds, s.hide(it, Dismissed))
		}
	}
	return tea.Batch(cmds...)
}

// hide starts it on its way out, as it goes for reason r, moving the focus
// off it, if it has it, and sending a [DismissedMsg].
func (s *Stack) hide(it *item, r Reason) tea.Cmd {
	if !it.presence.Shown() {
		return nil
	}
	var cmds []tea.Cmd
	if s.entered && s.focus != nil && s.focus.Is(s.cardID(it)) {
		cmds = append(cmds, s.refocus(it))
	}
	if it.spin != nil {
		it.spin.Finish(feedback.Running)
	}
	it.left, it.since = it.remaining(s.now()), time.Time{}
	cmds = append(cmds, it.leave(s.st().Leave))
	id := it.t.id
	cmds = append(cmds, func() tea.Msg { return DismissedMsg{ID: id, Reason: r} })
	return tea.Batch(cmds...)
}

// enter brings it in, as tr says, or at once, for a transition that
// isn't enabled; one on its way out turns back from where it is. Return
// the command, which moves it.
func (it *item) enter(tr style.Transition) tea.Cmd {
	if tr.Enabled() && it.presence.Visible() {
		return it.presence.Show()
	}
	it.presence = anim.NewPresence(tr.Options()...)
	if !tr.Enabled() {
		now := time.Now()
		it.presence.ShowAt(now.Add(-time.Second))
		it.presence.Advance(now)
		return nil
	}
	return it.presence.Show()
}

// leave takes it away, as tr says, from all the way in, or at once, for a
// transition that isn't enabled: a toast goes as Leave says, which the
// presence it came in with, as Enter says, can't. One still coming in
// turns back from where it is. Return the command, which moves it.
func (it *item) leave(tr style.Transition) tea.Cmd {
	if tr.Enabled() && it.presence.Animating() {
		return it.presence.Hide()
	}
	now := time.Now()
	it.presence = anim.NewPresence(tr.Options()...)
	it.presence.ShowAt(now.Add(-time.Hour))
	it.presence.Advance(now)
	if !tr.Enabled() {
		it.presence.HideAt(now.Add(-time.Second))
		it.presence.Advance(now)
		return nil
	}
	return it.presence.Hide()
}

// act runs a, an action of it, dismissing it.
func (s *Stack) act(it *item, a Action) tea.Cmd {
	if !it.presence.Shown() {
		return nil
	}
	cmd := s.hide(it, Acted)
	if a.Run != nil {
		cmd = tea.Batch(cmd, a.Run())
	}
	return cmd
}

// paused reports whether the toasts' time stands still: while the pointer
// is over them, the focus is in them, or the terminal isn't focused.
func (s *Stack) paused() bool { return s.hovered || s.entered || s.blurred }

// remaining is how much of its time it has left at now.
func (it *item) remaining(now time.Time) time.Duration {
	if it.since.IsZero() {
		return it.left
	}
	return it.left - now.Sub(it.since)
}

// pause stops the toasts' time, or starts it again, as paused says, as
// it changes. Return the command, which counts them down again.
func (s *Stack) pause() tea.Cmd {
	now := s.now()
	run := !s.paused()
	for _, it := range s.items {
		if it.total <= 0 || !it.presence.Shown() {
			continue
		}
		switch {
		case run && it.since.IsZero():
			it.since = now
		case !run && !it.since.IsZero():
			it.left, it.since = it.remaining(now), time.Time{}
		}
	}
	return s.schedule()
}

// schedule asks for the next tick, as a toast's time runs out, or its
// countdown is drawn again, while any is counting down, in place of the
// one asked for last.
func (s *Stack) schedule() tea.Cmd {
	s.gen++
	if s.paused() {
		return nil
	}
	now := s.now()
	next := time.Duration(-1)
	every := frameEvery
	if anim.Motion() == anim.Off {
		every = stillEvery
	}
	// A StylesFunc needn't build them again on every tick.
	st := s.drawn
	if st == nil {
		fresh := s.st()
		st = &fresh
	}
	for _, it := range s.items {
		if it.since.IsZero() || !it.presence.Shown() {
			continue
		}
		d := max(it.remaining(now), 0)
		if st.Countdown {
			d = min(d, every)
		}
		if next < 0 || d < next {
			next = d
		}
	}
	if next < 0 {
		return nil
	}
	msg := tickMsg{s: s, gen: s.gen}
	return tea.Tick(next, func(time.Time) tea.Msg { return msg })
}

// expire starts the toasts whose time is up on their way out.
func (s *Stack) expire() tea.Cmd {
	now := s.now()
	var cmds []tea.Cmd
	for _, it := range s.items {
		if !it.since.IsZero() && it.presence.Shown() && it.remaining(now) <= 0 {
			cmds = append(cmds, s.hide(it, Expired))
		}
	}
	return tea.Batch(cmds...)
}

// Update handles the stack's own messages, and those it needs of the
// program's, reporting whether it used msg: its toasts coming and going,
// their time, their spinners, the work of a [Stack.Promise], and the
// terminal's focus, as its toasts' time stands still while it's away. Pass
// it every message.
//
// Its keys reach it through its layout, with [bloom.Root.Update]: see
// [Stack.Attach].
func (s *Stack) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmds []tea.Cmd
	used := false
	switch msg := msg.(type) {
	case tickMsg:
		if msg.s != s {
			break
		}
		used = true
		if msg.gen == s.gen {
			cmds = append(cmds, s.expire(), s.schedule())
		}
	case settledMsg:
		if msg.s != s {
			break
		}
		used = true
		cmds = append(cmds, s.Show(msg.t))
	case tea.BlurMsg:
		s.blurred = true
		cmds = append(cmds, s.pause())
	case tea.FocusMsg:
		s.blurred = false
		cmds = append(cmds, s.pause())
	}
	for _, it := range s.items {
		if cmd := it.presence.Update(msg); cmd != nil {
			cmds, used = append(cmds, cmd), true
		}
		if it.spin != nil {
			if cmd, ok := it.spin.Update(msg); ok {
				cmds, used = append(cmds, cmd), true
			}
		}
	}
	// Those that have gone are forgotten.
	s.items = slices.DeleteFunc(s.items, func(it *item) bool {
		if it.presence.Visible() {
			return false
		}
		if it.spin != nil {
			it.spin.Finish(feedback.Running)
		}
		return true
	})
	cmds = append(cmds, s.checkFocus())
	return tea.Batch(cmds...), used
}

// cardID is the ID of it's node.
func (s *Stack) cardID(it *item) bloom.ID { return s.id.Sub(it.seq) }

// scope is the ID of the stack's focus scope.
func (s *Stack) scope() bloom.ID { return s.id.Sub("scope") }

// shown returns the toasts shown, not on their way out, oldest first.
func (s *Stack) shown() []*item {
	out := make([]*item, 0, len(s.items))
	for _, it := range s.items {
		if it.presence.Shown() {
			out = append(out, it)
		}
	}
	return out
}

// Focused reports whether the focus is in the stack, on a toast.
func (s *Stack) Focused() bool { return s.entered }

// Enter moves the focus to the newest toast, as [KeyMap] Focus does, if a
// toast shows and the stack has the model's focus (see [Stack.Focus]).
func (s *Stack) Enter() tea.Cmd {
	items := s.shown()
	if s.entered || s.focus == nil || len(items) == 0 {
		return nil
	}
	s.focus.Push(s.scope())
	s.focus.Set(s.cardID(items[len(items)-1]))
	s.entered = true
	return s.pause()
}

// Leave gives the focus back to where it was before [Stack.Enter].
func (s *Stack) Leave() tea.Cmd {
	if !s.entered {
		return nil
	}
	s.entered = false
	if s.focus != nil && s.focus.Scope() == s.scope() {
		s.focus.Pop()
	}
	return s.pause()
}

// toggle enters the stack, or leaves it.
func (s *Stack) toggle() tea.Cmd {
	if s.entered {
		return s.Leave()
	}
	return s.Enter()
}

// focused returns the toast with the focus, and where it is among those
// shown, or nil.
func (s *Stack) focused() (it *item, at int) {
	if !s.entered || s.focus == nil {
		return nil, -1
	}
	for i, it := range s.shown() {
		if s.focus.Is(s.cardID(it)) {
			return it, i
		}
	}
	return nil, -1
}

// refocus moves the focus off it, which is going, to the toast nearest it,
// or out of the stack, if it was the last.
func (s *Stack) refocus(it *item) tea.Cmd {
	items := slices.DeleteFunc(s.shown(), func(o *item) bool { return o == it })
	if len(items) == 0 {
		return s.Leave()
	}
	at := 0
	for i, o := range items {
		if o.seq < it.seq {
			at = i
		}
	}
	s.focus.Set(s.cardID(items[at]))
	return nil
}

// checkFocus notes the focus leaving the stack some other way, such as the
// app popping its scope.
func (s *Stack) checkFocus() tea.Cmd {
	if !s.entered || s.focus == nil {
		return nil
	}
	if s.focus.Scope() != s.scope() {
		s.entered = false
		return s.pause()
	}
	if it, _ := s.focused(); it == nil {
		if items := s.shown(); len(items) > 0 {
			s.focus.Set(s.cardID(items[len(items)-1]))
			return nil
		}
		return s.Leave()
	}
	return nil
}

// move moves the focus by d toasts down the screen, staying at the ends:
// the newest is at the bottom, or at the top of a stack at the top.
func (s *Stack) move(d int) tea.Cmd {
	_, at := s.focused()
	items := s.shown()
	if at < 0 || len(items) == 0 {
		return nil
	}
	if s.y == bloom.Start {
		d = -d // the newest is at the top
	}
	s.focus.Set(s.cardID(items[min(max(at+d, 0), len(items)-1)]))
	return nil
}

// dismissFocused dismisses the toast with the focus.
func (s *Stack) dismissFocused() tea.Cmd {
	if it, _ := s.focused(); it != nil {
		return s.hide(it, Dismissed)
	}
	return nil
}

// actFocused runs the first action of the toast with the focus, or
// dismisses one without actions.
func (s *Stack) actFocused() tea.Cmd {
	it, _ := s.focused()
	switch {
	case it == nil:
		return nil
	case len(it.t.actions) == 0:
		return s.hide(it, Dismissed)
	}
	return s.act(it, it.t.actions[0])
}

// setHover notes the pointer over the stack, or leaving it, pausing its
// time while it's there.
func (s *Stack) setHover(over bool) tea.Cmd {
	if s.hovered == over {
		return nil
	}
	s.hovered = over
	return s.pause()
}
