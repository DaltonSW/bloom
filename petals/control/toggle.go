// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"strconv"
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

// CheckState is the value of a [Toggle]: checked, unchecked, or mixed, for
// a select-all whose items are some checked and some not.
type CheckState uint8

// The values of a toggle.
const (
	Unchecked CheckState = iota
	Checked
	// Mixed is neither, as a select-all is while only some of its items
	// are checked. Flipped, it's checked.
	Mixed
)

// String returns the value's name, such as "mixed".
func (s CheckState) String() string {
	switch s {
	case Unchecked:
		return "unchecked"
	case Checked:
		return "checked"
	case Mixed:
		return "mixed"
	}
	return "check(" + strconv.Itoa(int(s)) + ")"
}

// ToggleMsg is a toggle changed by the user, as sent without
// [Toggle.OnChange].
type ToggleMsg struct {
	// ID is the toggle's.
	ID bloom.ID
	// State is its value now.
	State CheckState
}

// Toggle is a value that's on or off, or mixed, shown as a checkbox or a
// switch, as its styles' [ToggleLook] draws it. Make one with
// [NewCheckbox] or [NewSwitch].
type Toggle struct {
	id     bloom.ID
	label  string
	detail string
	state  CheckState
	styles styled.Styles[ToggleStyles]
	look   ToggleLook
	tone   style.Tone
	keys   key.Keys[ToggleKeyMap]

	disabled bool
	status   feedback.Status
	why      string

	focus   *bloom.Focus
	focused bool

	onChange func(ToggleMsg) tea.Cmd
	group    *Group

	now     func() time.Time
	hovered bool
	pinTo   time.Time // why it can't be changed shows until, after a press

	// The knob of a switch slides from fromAt, where 0 is off and 1 on, to
	// where its value puts it, since slideAt.
	fromAt   float64
	slideAt  time.Time
	slideFor style.Transition
	frames   anim.Ticker
}

// NewCheckbox returns a checkbox labeled label, unchecked, with the
// default styles and keys.
func NewCheckbox(label string) *Toggle {
	return newToggle(label, Brackets)
}

// NewSwitch returns a switch labeled label, off, with the default styles
// and keys: a toggle that looks like a switch, for a setting that takes
// effect at once.
func NewSwitch(label string) *Toggle {
	return newToggle(label, Rail)
}

func newToggle(label string, look ToggleLook) *Toggle {
	t := &Toggle{
		id:     bloom.NewID("toggle"),
		label:  label,
		look:   look,
		tone:   style.Primary,
		keys:   key.NewKeys(DefaultToggleKeyMap()),
		now:    time.Now,
		frames: anim.NewTicker(anim.FPS(60)),
	}
	t.styles = styled.New(func(sc style.Scope) ToggleStyles { return ToggleStylesFor(sc, t.look, t.tone) })
	return t
}

// ID returns the toggle's ID, the ID of its node in the frame, which takes
// focus.
func (t *Toggle) ID() bloom.ID { return t.id }

// SetID sets the toggle's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one it was made with.
func (t *Toggle) SetID(id bloom.ID) *Toggle { t.id = id; return t }

// Label sets the toggle's label, after its mark or its switch. Empty is
// none, such as for a switch in a table, which shows the focus on the
// switch itself.
func (t *Toggle) Label(s string) *Toggle { t.label = s; return t }

// Detail sets what's under the label, saying more about it, such as "when
// a deploy fails", in line with the label, and wrapped to the room there
// is. Empty is none.
func (t *Toggle) Detail(s string) *Toggle { t.detail = s; return t }

// Look sets how the toggle shows its value: [Brackets] for a checkbox, and
// [Rail] for a switch, unless it's set.
func (t *Toggle) Look(l ToggleLook) *Toggle { t.look = l; return t.restyle() }

// Tone sets the tone the toggle is in while it's on: [style.Primary] unless
// it's set.
func (t *Toggle) Tone(tone style.Tone) *Toggle { t.tone = tone; return t.restyle() }

func (t *Toggle) restyle() *Toggle { t.styles.Reset(); return t }

// Styles sets how the toggle looks, whatever the theme, in place of those of
// its [Toggle.Look] and [Toggle.Tone].
func (t *Toggle) Styles(s ToggleStyles) *Toggle { t.styles.Set(s); return t }

// StylesFunc sets fn to give the styles each time the toggle is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Toggle.Look] and [Toggle.Tone]. It runs each time, so styles
// that are slow to make are best kept until what they're made from changes.
func (t *Toggle) StylesFunc(fn func(sc style.Scope) ToggleStyles) *Toggle {
	t.styles.Func(fn)
	return t
}

func (t *Toggle) st() ToggleStyles { return t.styles.Get() }

// KeyMap sets the keys the toggle handles while it has focus.
func (t *Toggle) KeyMap(km ToggleKeyMap) *Toggle { t.keys.Set(km); return t }

// Rebind has the toggle take its keys from lk, such as the user's keymap,
// by the IDs of its [ToggleKeyMap].
func (t *Toggle) Rebind(lk key.Lookup) *Toggle { t.keys.Use(lk); return t }

// Disabled stops the toggle from being changed or taking focus, and dims
// it. For a toggle that should say why it can't be changed, use
// [Toggle.Status].
func (t *Toggle) Disabled(disabled bool) *Toggle {
	t.disabled = disabled
	if disabled {
		t.hovered = false
		t.Blur()
	}
	return t
}

// IsDisabled reports whether the toggle is disabled.
func (t *Toggle) IsDisabled() bool { return t.disabled }

// Status sets whether the toggle can be changed, and why not, marked as
// [feedback] marks it everywhere: a mark before the label, dimmed, its
// label struck through, where it can't be, and why in its tooltip, why
// being the app's own account of it, such as "admins only", or "" for what
// the status means. A toggle whose status doesn't run (see
// [feedback.Status.Runs]) still takes focus, so the keyboard reaches its
// tooltip, and a press or a click shows why, and changes nothing.
func (t *Toggle) Status(s feedback.Status, why string) *Toggle {
	t.status, t.why = s, why
	return t
}

// changeable reports whether the user can change the toggle.
func (t *Toggle) changeable() bool { return !t.disabled && t.status.Runs() }

// OnChange sets fn to run when the user changes the toggle, or changes it
// through its [Group]'s select-all. Without it, the toggle sends a
// [ToggleMsg].
func (t *Toggle) OnChange(fn func(ToggleMsg) tea.Cmd) *Toggle { t.onChange = fn; return t }

// FocusFrom has the toggle take focus from f, the model's focus: it's focused
// while f has its ID, and its node can be focused, so tab and a click focus
// it, with [bloom.WithFocus]. Without it, the toggle keeps its own, which
// only [Toggle.Focus] and [Toggle.Blur] move. Keeping its own, it's drawn
// focused only while the focus reaches it too: while the nearest node around
// it that can take the focus has it, if there's one (see
// [bloom.Context.Focus]).
func (t *Toggle) FocusFrom(f *bloom.Focus) *Toggle { t.focus = f; return t }

// Focus focuses the toggle, unless it's disabled.
func (t *Toggle) Focus() tea.Cmd {
	if t.disabled {
		return nil
	}
	if t.focus != nil {
		t.focus.Set(t.id)
	}
	t.focused = true
	return nil
}

// Blur takes the focus from the toggle.
func (t *Toggle) Blur() {
	if t.focus != nil && t.focus.Is(t.id) {
		t.focus.Clear()
	}
	t.focused = false
}

// Focused reports whether the toggle has focus.
func (t *Toggle) Focused() bool {
	if t.disabled {
		return false
	}
	if t.focus != nil {
		return t.focus.Is(t.id)
	}
	return t.focused
}

// State returns the toggle's value.
func (t *Toggle) State() CheckState { return t.state }

// Checked reports whether the toggle is checked, or on: not unchecked,
// nor mixed.
func (t *Toggle) Checked() bool { return t.state == Checked }

// SetState sets the toggle's value, without running [Toggle.OnChange], or
// sliding a switch's knob. In a [Group], the select-all follows an item
// set, and set itself, checked or unchecked, it sets every item, whether
// the user could change them or not.
func (t *Toggle) SetState(s CheckState) *Toggle {
	t.state = s
	t.endSlide()
	if t.group != nil {
		t.group.set(t)
	}
	return t
}

// SetChecked checks the toggle, or unchecks it, as [Toggle.SetState] does.
func (t *Toggle) SetChecked(checked bool) *Toggle {
	if checked {
		return t.SetState(Checked)
	}
	return t.SetState(Unchecked)
}

// Flip changes the toggle as the user does: checked to unchecked, and
// unchecked or mixed to checked, sliding a switch's knob, and running
// [Toggle.OnChange]. A toggle that can't be changed, as it's disabled or
// its status doesn't run, isn't; one with a status shows why. A select-all
// checks its items, or unchecks them once every one that can be changed is.
func (t *Toggle) Flip() tea.Cmd {
	switch {
	case t.disabled:
		return nil
	case !t.status.Runs():
		return t.blocked()
	case t.group != nil && t == t.group.all:
		return t.group.flipAll()
	}
	next := Checked
	if t.state == Checked {
		next = Unchecked
	}
	cmd := t.change(next)
	if t.group != nil {
		cmd = tea.Batch(cmd, t.group.follow())
	}
	return cmd
}

// change sets the toggle to s for the user, sliding a switch's knob, and
// sending what changed, unless it's s already.
func (t *Toggle) change(s CheckState) tea.Cmd {
	if s == t.state {
		return nil
	}
	slide := t.startSlide()
	t.state = s
	msg := ToggleMsg{ID: t.id, State: s}
	if t.onChange != nil {
		return tea.Batch(slide, t.onChange(msg))
	}
	return tea.Batch(slide, func() tea.Msg { return msg })
}

// blocked answers the user changing a toggle whose status keeps it from
// being changed, by showing why, for a while.
func (t *Toggle) blocked() tea.Cmd {
	if feedback.Tip(t.status, t.why) == "" {
		return nil
	}
	t.pinTo = t.now().Add(redraw.TipFor)
	return redraw.After(redraw.TipFor)
}

// pinned reports whether why the toggle can't be changed shows now, after a
// press.
func (t *Toggle) pinned() bool { return t.now().Before(t.pinTo) }

// HandleKey handles the keys of the toggle's [ToggleKeyMap] while it has
// focus, as [key.Run] does, leaving the rest to the owner. It's for a
// program that routes keys itself rather than with [bloom.Root.Update].
func (t *Toggle) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !t.Focused() {
		return nil, false
	}
	return key.Run(k, t.handlers()...)
}

// Update handles the toggle's own messages, reporting whether it used msg:
// the frames of a switch's knob as it slides. Pass it every message: it
// leaves key presses, which reach the toggle's node with
// [bloom.Root.Update], or [Toggle.HandleKey].
func (t *Toggle) Update(msg tea.Msg) (tea.Cmd, bool) {
	if !t.frames.Animating() {
		return nil, false
	}
	cmd := t.frames.Update(msg)
	if t.slid() >= 1 {
		t.endSlide()
		return nil, cmd != nil
	}
	return cmd, cmd != nil
}

// handlers are the toggle's bindings, for while it has focus.
func (t *Toggle) handlers() []key.Handler {
	return []key.Handler{key.Do(t.keys.Get().Flip, t.Flip)}
}

// knob is where a switch's knob rests for value s, from 0, off, to 1, on:
// mixed is halfway.
func (s CheckState) knob() float64 {
	switch s {
	case Checked:
		return 1
	case Mixed:
		return 0.5
	case Unchecked:
	}
	return 0
}

// startSlide starts a switch's knob sliding from where it is now, to where
// the value it's about to take puts it, unless the styles say it moves at
// once. It returns the command for its frames.
func (t *Toggle) startSlide() tea.Cmd {
	st := t.st()
	if !st.Look.Switch() || !st.Slide.Enabled() {
		t.endSlide()
		return nil
	}
	t.fromAt = t.knobAt()
	t.slideAt, t.slideFor = t.now(), st.Slide
	cmd := t.frames.Start()
	if !t.frames.Animating() {
		// Motion went off since the styles were made: no frames come.
		t.endSlide()
	}
	return cmd
}

// endSlide puts the knob where it's going.
func (t *Toggle) endSlide() {
	t.slideFor = style.Transition{}
	t.frames.Stop()
}

// slid is how far the knob has slid, eased, from 0 to 1, where it's at
// rest.
func (t *Toggle) slid() float64 {
	d := t.slideFor.Duration
	if d <= 0 {
		return 1
	}
	p := float64(t.now().Sub(t.slideAt)) / float64(d)
	if p >= 1 {
		return 1
	}
	p = max(p, 0)
	if t.slideFor.Ease != nil {
		return t.slideFor.Ease(p)
	}
	return p
}

// knobAt is where a switch's knob is now, from 0, off, to 1, on, on its way
// to where its value puts it.
func (t *Toggle) knobAt() float64 {
	to := t.state.knob()
	if p := t.slid(); p < 1 {
		return t.fromAt + (to-t.fromAt)*p
	}
	return to
}
