// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"time"

	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/redraw"
	"bloomfx.dev/petals/internal/styled"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// PressMsg is the button pressed, as sent without [Button.OnPress].
type PressMsg struct {
	// ID is the button's.
	ID bloom.ID
}

// How long a hold waits to learn the key is still down, from the terminal
// repeating it, when the terminal doesn't report keys coming up: for the
// first repeat, which comes after the delay the system's set to, and for
// each one after.
const (
	holdFirstRepeat = 700 * time.Millisecond
	holdRepeat      = 150 * time.Millisecond
)

// The button's own timers, which its Update takes.
type (
	holdDoneMsg struct {
		b   *Button
		seq int
	}
	holdCheckMsg struct {
		b   *Button
		seq int
	}
)

// Button is a button. Make one with [NewButton].
type Button struct {
	id       bloom.ID
	label    string
	glyph    string
	tip      string
	tipOpts  []bloom.TipOption
	styles   styled.Styles[ButtonStyles]
	tone     style.Tone
	variant  style.Variant
	boxed    bool
	keys     key.Keys[ButtonKeyMap]
	shortcut key.Keys[key.Binding]
	mnemonic bool
	bindKey  bool // the button binds its key, rather than only showing it

	disabled bool
	status   feedback.Status
	why      string

	focus   *bloom.Focus
	focused bool

	onPress func() tea.Cmd
	when    func() bool

	now func() time.Time

	hovered bool
	down    bool // the mouse button is down on it
	flashTo time.Time

	pinTo time.Time // why it can't run shows until, after a press

	loading bool
	spin    anim.Ticker

	// A hold is where it's at, which began at heldAt.
	holdFor  time.Duration
	hold     holdPhase
	heldAt   time.Time
	holdSeq  int
	checkSeq int
	frames   anim.Ticker
	releases bool // the terminal reports keys coming up
}

// holdPhase is where a [Button.Hold] is.
type holdPhase int

const (
	holdNone     holdPhase = iota
	holdMouse              // the mouse holds it
	holdKey                // a key holds it, not repeated yet
	holdRepeated           // a key holds it, and the terminal has repeated it
	// holdDone is a key's hold held long enough, waiting to learn the key
	// is still down.
	holdDone
	// holdSpent is a key's hold that has pressed the button, while the key
	// is still down, so the terminal repeating it doesn't hold it again.
	holdSpent
)

// NewButton returns a button labeled label, with the default styles and
// keys.
func NewButton(label string) *Button {
	b := &Button{
		id: bloom.NewID("button"), label: label,
		tone: style.Neutral, variant: style.Solid,
		keys:   key.NewKeys(DefaultButtonKeyMap()),
		now:    time.Now,
		spin:   anim.NewTicker(),
		frames: anim.NewTicker(anim.FPS(30)),
	}
	b.styles = styled.New(func(sc style.Scope) ButtonStyles {
		if b.boxed {
			return BoxedButtonStylesFor(sc, b.tone, b.variant)
		}
		return ButtonStylesFor(sc, b.tone, b.variant)
	})
	return b
}

// ID returns the button's ID, the ID of its node in the frame, which takes
// focus.
func (b *Button) ID() bloom.ID { return b.id }

// SetID sets the button's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewButton] made.
func (b *Button) SetID(id bloom.ID) *Button { b.id = id; return b }

// Label sets the button's label.
func (b *Button) Label(s string) *Button { b.label = s; return b }

// Glyph sets what goes before the label, such as "▶" or an icon.
func (b *Button) Glyph(s string) *Button { b.glyph = s; return b }

// Tooltip sets the button's tooltip, such as what an icon means, placed by
// opts, such as [bloom.TipSide]. A [Button.Status] other than allowed
// shows its own in its place.
func (b *Button) Tooltip(s string, opts ...bloom.TipOption) *Button {
	b.tip, b.tipOpts = s, opts
	return b
}

// Tone sets the button's tone, such as [style.Primary] for the action a
// dialog is for, or [style.Danger] for one that can't be undone:
// [style.Neutral] unless it's set.
func (b *Button) Tone(t style.Tone) *Button { b.tone = t; return b.restyle() }

// Variant sets how much the button stands out: [style.Solid] unless it's
// set.
func (b *Button) Variant(v style.Variant) *Button { b.variant = v; return b.restyle() }

// Boxed sets whether the button is in a line, three rows tall, as
// [BoxedButtonStylesFor] draws it.
func (b *Button) Boxed(enabled bool) *Button { b.boxed = enabled; return b.restyle() }

func (b *Button) restyle() *Button { b.styles.Reset(); return b }

// Styles sets how the button looks, whatever the theme, in place of those of
// its [Button.Tone], [Button.Variant] and [Button.Boxed].
func (b *Button) Styles(s ButtonStyles) *Button { b.styles.Set(s); return b }

// StylesFunc sets fn to give the styles each time the button is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Button.Tone], [Button.Variant] and [Button.Boxed]. It runs
// each time, so styles that are slow to make are best kept until what they're
// made from changes.
func (b *Button) StylesFunc(fn func(sc style.Scope) ButtonStyles) *Button {
	b.styles.Func(fn)
	return b
}

func (b *Button) st() ButtonStyles { return b.styles.Get() }

// KeyMap sets the keys the button handles while it has focus.
func (b *Button) KeyMap(km ButtonKeyMap) *Button { b.keys.Set(km); return b }

// Rebind has the button take its keys from lk, such as the user's keymap,
// by their IDs: those of its [ButtonKeyMap], and its own key's.
func (b *Button) Rebind(lk key.Lookup) *Button {
	b.keys.Use(lk)
	b.shortcut.Use(lk)
	return b
}

// Key sets the key that presses the button from anywhere, not only while
// it has focus, such as ctrl+s for a save button, or "d" for one in a
// dialog: it takes keys as long as no node it's inside has focus, or one of
// them does. The key shows as a part of the button, after its label, or
// with [Button.Mnemonic], as a letter of its label. Its label is what help
// lists it as, with the nearest node around the button that has an ID (see
// [bloom.Root.Bindings]), as [key.Binding.Secondary]: the button shows it,
// so short help, such as a footer, leaves it out. For a key bound
// elsewhere, such as on the dialog the button is in, see [Button.ShowKey].
func (b *Button) Key(kb key.Binding) *Button {
	b.shortcut.Set(kb)
	b.bindKey = true
	return b
}

// ShowKey shows kb on the button, as [Button.Key] does, without binding
// it, for a key bound elsewhere, such as on the dialog the button is in,
// to [Button.Press]:
//
//	layer.Keys(key.Do(keys.Delete, del.Press))
func (b *Button) ShowKey(kb key.Binding) *Button {
	b.shortcut.Set(kb)
	b.bindKey = false
	return b
}

// Mnemonic shows the button's key as a letter of its label, underlined,
// rather than after it, where the key is a letter of the label, with or
// without modifiers: "s" or "alt+s" underlines the S of "Save".
func (b *Button) Mnemonic(on bool) *Button { b.mnemonic = on; return b }

// Disabled stops the button from being pressed or taking focus, and dims
// it. For a button that should say why it can't be used, use
// [Button.Status].
func (b *Button) Disabled(on bool) *Button {
	b.disabled = on
	if on {
		// Its node takes no mouse while it's disabled, so the mouse coming
		// up or leaving won't reach it.
		b.down, b.hovered = false, false
		b.Blur()
		b.endHold()
	}
	return b
}

// IsDisabled reports whether the button is disabled.
func (b *Button) IsDisabled() bool { return b.disabled }

// Status sets whether the button's action can run, and why not, marked as
// [feedback] marks it everywhere: a mark before the label, dimmed where it
// doesn't run, and why in its tooltip, why being the app's own account of
// it, such as "needs a green build", or "" for what the status means. A
// button whose status doesn't run (see [feedback.Status.Runs]) still takes
// focus, so the keyboard reaches its tooltip, and a press shows why, and
// sends nothing.
func (b *Button) Status(s feedback.Status, why string) *Button {
	b.status, b.why = s, why
	if !s.Runs() {
		b.endHold()
	}
	return b
}

// When sets fn to say whether the button can be pressed now, such as only
// while no dialog is opening or closing: while it reports false, the
// button's keys, clicks and [Button.Press] do nothing, and help lists its
// keys as inactive, but it looks and takes focus as ever. For a button
// that can't be pressed and should look it, see [Button.Disabled] and
// [Button.Status]. Nil, the default, is always.
func (b *Button) When(fn func() bool) *Button { b.when = fn; return b }

// active reports whether the button can be pressed now, as When says.
func (b *Button) active() bool { return b.when == nil || b.when() }

// OnPress sets fn to run when the button is pressed. Without it, the
// button sends a [PressMsg].
func (b *Button) OnPress(fn func() tea.Cmd) *Button { b.onPress = fn; return b }

// Hold makes the button one that's held for d to press, such as for an
// action that can't be undone: its fill grows across it while it's held,
// and letting go sooner presses nothing. Zero, the default, presses at
// once.
//
// The mouse holds it down. A key holds it while the terminal repeats the
// key, which it does after a moment, or until the key comes up, in a
// terminal that reports that (see [tea.KeyboardEnhancements]); pass the
// button the [tea.KeyboardEnhancementsMsg] and [tea.KeyReleaseMsg].
func (b *Button) Hold(d time.Duration) *Button { b.holdFor = d; return b }

// Holding reports how far the button has been held, from 0 to 1, or 0
// while it isn't.
func (b *Button) Holding() float64 {
	if !b.held() || b.holdFor <= 0 {
		return 0
	}
	return min(float64(b.now().Sub(b.heldAt))/float64(b.holdFor), 1)
}

// SetLoading shows a spinner on the button in place of its glyph, or of
// its label where it has none, keeping its width, while on is set. A
// loading button takes no presses. Return the command, which spins it.
func (b *Button) SetLoading(on bool) tea.Cmd {
	b.loading = on
	if !on {
		b.spin.Stop()
		return nil
	}
	b.endHold()
	every := b.st().Spinner.Every
	if every <= 0 {
		return nil
	}
	b.spin = anim.NewTicker(anim.FPS(max(int(time.Second/every), 1)))
	return b.spin.Start()
}

// IsLoading reports whether the button is loading.
func (b *Button) IsLoading() bool { return b.loading }

// FocusFrom has the button take focus from f, the model's focus: it's focused
// while f has its ID, and its node can be focused, so tab and a click focus
// it, with [bloom.WithFocus]. Without it, the button keeps its own, which
// only [Button.Focus] and [Button.Blur] move. Keeping its own, it's drawn
// focused only while the focus reaches it too: while the nearest node around
// it that can take the focus has it, if there's one (see
// [bloom.Context.Focus]).
func (b *Button) FocusFrom(f *bloom.Focus) *Button { b.focus = f; return b }

// Focus focuses the button, unless it's disabled.
func (b *Button) Focus() tea.Cmd {
	if b.disabled {
		return nil
	}
	if b.focus != nil {
		b.focus.Set(b.id)
	}
	b.focused = true
	return nil
}

// Blur takes the focus from the button.
func (b *Button) Blur() {
	if b.focus != nil && b.focus.Is(b.id) {
		b.focus.Clear()
	}
	b.focused = false
}

// Focused reports whether the button has focus.
func (b *Button) Focused() bool {
	if b.disabled {
		return false
	}
	if b.focus != nil {
		return b.focus.Is(b.id)
	}
	return b.focused
}

// runs reports whether a press does what the button does: it isn't
// loading, and its status runs.
func (b *Button) runs() bool { return !b.loading && b.status.Runs() }

// dimmed reports whether the button is drawn disabled.
func (b *Button) dimmed(st *ButtonStyles) bool {
	return b.disabled || st.Marks.Mark(b.status).Dim
}

// Press presses the button, as a click or its key does: it runs, unless
// it's disabled or loading, or its status keeps it from running, which
// shows why instead. A [Button.Hold] button runs at once.
func (b *Button) Press() tea.Cmd {
	if b.disabled || !b.active() {
		return nil
	}
	if !b.runs() {
		return b.blocked()
	}
	return b.run()
}

// run does what the button does, flashing it pressed.
func (b *Button) run() tea.Cmd {
	var cmd tea.Cmd
	if d := b.st().Flash; d > 0 {
		b.flashTo = b.now().Add(d)
		cmd = redraw.After(d)
	}
	if b.onPress != nil {
		return tea.Batch(cmd, b.onPress())
	}
	id := b.id
	return tea.Batch(cmd, func() tea.Msg { return PressMsg{ID: id} })
}

// pinned reports whether why the button can't run shows now, after a
// press.
func (b *Button) pinned() bool { return b.now().Before(b.pinTo) }

// blocked answers a press of a button that doesn't run, by showing why.
func (b *Button) blocked() tea.Cmd {
	if b.loading {
		return nil
	}
	b.pinTo = b.now().Add(redraw.TipFor)
	return redraw.After(redraw.TipFor)
}

// keyDown is the button's key pressed, or repeated as it's held down.
func (b *Button) keyDown() tea.Cmd {
	if b.holdFor <= 0 || !b.runs() {
		return b.Press()
	}
	switch b.hold {
	case holdNone:
		return b.startHold(holdKey)
	case holdMouse:
		return nil
	case holdDone:
		return b.confirm()
	case holdKey:
		b.hold = holdRepeated
	case holdRepeated, holdSpent:
		// The terminal repeating it: the key's still down.
	}
	return b.check(holdRepeat)
}

// held reports whether the button is being held, by the mouse or a key.
func (b *Button) held() bool { return b.hold != holdNone && b.hold != holdSpent }

// startHold starts holding the button, by the mouse or a key, as p says.
func (b *Button) startHold(p holdPhase) tea.Cmd {
	b.hold, b.heldAt = p, b.now()
	b.holdSeq++
	done := holdDoneMsg{b: b, seq: b.holdSeq}
	cmds := []tea.Cmd{
		tea.Tick(b.holdFor, func(time.Time) tea.Msg { return done }),
		b.frames.Start(),
	}
	if p == holdKey {
		cmds = append(cmds, b.check(holdFirstRepeat))
	}
	return tea.Batch(cmds...)
}

// check waits d to learn a key holding the button is still down, unless
// the terminal reports it coming up.
func (b *Button) check(d time.Duration) tea.Cmd {
	if b.releases {
		return nil
	}
	b.checkSeq++
	msg := holdCheckMsg{b: b, seq: b.checkSeq}
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// confirm ends a hold held long enough, pressing the button, unless When
// has turned false since it began.
func (b *Button) confirm() tea.Cmd {
	byKey := b.hold != holdMouse
	b.endHold()
	if !b.active() {
		return nil
	}
	if !byKey {
		return b.run()
	}
	b.hold = holdSpent
	return tea.Batch(b.run(), b.check(holdRepeat))
}

// endHold lets go of the button, if it's held, pressing nothing. A spent
// hold stays spent, until the key comes up.
func (b *Button) endHold() {
	if !b.held() {
		return
	}
	b.hold = holdNone
	b.holdSeq++
	b.checkSeq++
	b.frames.Stop()
}

// pressing reports whether the button shows pressed now: held down by the
// mouse, or just pressed.
func (b *Button) pressing() bool {
	return (b.down && !b.held()) || b.now().Before(b.flashTo)
}

// HandleKey handles the keys of the button's [ButtonKeyMap] while it has
// focus, and its own key always, as [key.Run] does, leaving the rest to the
// owner. It's for a program that routes keys itself rather than with
// [bloom.Root.Update].
func (b *Button) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if b.disabled {
		return nil, false
	}
	return key.Run(k, b.handlers(b.Focused())...)
}

// Update handles the button's own messages, and a program's that it
// needs, reporting whether it used msg: the timers and frames of a
// [Button.Hold] and of the spinner, and keys coming up. Pass it every
// message. A button that neither holds nor loads needs none of them: its
// flash, and why a press can't run, end on their own. It leaves key
// presses, which reach the button's node with [bloom.Root.Update], or
// [Button.HandleKey].
func (b *Button) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyboardEnhancementsMsg:
		b.releases = msg.SupportsEventTypes()
		return nil, false
	case tea.KeyReleaseMsg:
		k := tea.KeyPressMsg(msg)
		if b.hold == holdNone || b.hold == holdMouse ||
			!b.km().Press.Matches(k) && !b.shortcut.Get().Matches(k) {
			return nil, false
		}
		b.releases = true
		b.keyUp()
		return nil, true
	case holdDoneMsg:
		if msg.b != b || msg.seq != b.holdSeq || !b.held() {
			return nil, msg.b == b
		}
		// Held by a key, it's held still once the terminal repeats the
		// key, or hasn't reported it coming up.
		if b.hold == holdMouse || b.hold == holdRepeated || b.releases {
			return b.confirm(), true
		}
		b.hold = holdDone
		b.frames.Stop()
		return nil, true
	case holdCheckMsg:
		// The key came up, as no repeat of it came in time.
		if msg.b != b || msg.seq != b.checkSeq {
			return nil, msg.b == b
		}
		if b.hold != holdMouse {
			b.keyUp()
		}
		return nil, true
	}
	cmd := tea.Batch(b.spin.Update(msg), b.frames.Update(msg))
	return cmd, cmd != nil
}

// keyUp is a key holding the button come up: it lets go of a hold, and of
// a spent one.
func (b *Button) keyUp() {
	b.endHold()
	b.hold = holdNone
}

func (b *Button) km() *ButtonKeyMap { return b.keys.Get() }

// pressKey is the binding that presses the button while it has focus, and
// ownKey its own key's, which work only while When says so.
func (b *Button) pressKey() key.Handler {
	return key.Do(b.km().Press, b.keyDown).When(b.active)
}

func (b *Button) ownKey(sk key.Binding) key.Handler {
	// It shows on the button, so short help doesn't repeat it.
	sk.Secondary = true
	return key.Do(sk, b.keyDown).When(b.active)
}

// handlers are the button's bindings: its KeyMap's, for while it has
// focus, if focused is set, and its own key's.
func (b *Button) handlers(focused bool) []key.Handler {
	var hs []key.Handler
	if focused {
		hs = append(hs, b.pressKey())
	}
	if sk := b.shortcut.Get(); b.bindKey && sk.Enabled() {
		hs = append(hs, b.ownKey(*sk))
	}
	return hs
}
