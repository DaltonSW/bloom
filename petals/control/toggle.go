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

// CheckState is the value of a [Toggle]: unchecked, checked or mixed. Mixed
// is for a select-all with some items checked and some not.
type CheckState uint8

// The values of a toggle.
const (
	Unchecked CheckState = iota
	Checked
	// Mixed is neither checked nor unchecked. A select-all is mixed while
	// only some of its items are checked. Flipping a mixed toggle checks it.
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

// ToggleMsg is sent when the user changes a toggle that has no
// [Toggle.OnChange].
type ToggleMsg struct {
	// ID is the ID of the toggle.
	ID bloom.ID
	// State is the toggle's new value.
	State CheckState
}

// Toggle is a value that is on, off or mixed, shown as a checkbox or a
// switch, as the [ToggleLook] of its styles draws it. Make one with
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

	trailing bool
	disabled bool
	status   feedback.Status
	why      string

	focus   *bloom.Focus
	focused bool

	onChange func(ToggleMsg) tea.Cmd
	group    *Group

	now     func() time.Time
	hovered bool
	pinTo   time.Time // the reason it can't change shows until then, after a press

	// A switch's knob slides from fromAt to where the toggle's value puts
	// it, starting at slideAt. In fromAt, 0 is off and 1 is on.
	fromAt   float64
	slideAt  time.Time
	slideFor style.Transition
	frames   anim.Ticker
}

// NewCheckbox returns an unchecked checkbox with the given label, and the
// default styles and keys.
func NewCheckbox(label string) *Toggle {
	return newToggle(label, Brackets)
}

// NewSwitch returns a switch with the given label, turned off, and the
// default styles and keys. A switch is a toggle with another look. Use it
// for a setting that takes effect at once.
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

// ID returns the toggle's ID. It's the ID of the toggle's node in the frame,
// which takes focus.
func (t *Toggle) ID() bloom.ID { return t.id }

// SetID sets the toggle's ID, in place of the one it was made with. Use
// it to give the toggle an ID the program knows, for example to focus it
// with [bloom.Focus].
func (t *Toggle) SetID(id bloom.ID) *Toggle { t.id = id; return t }

// Label sets the toggle's label, which goes after its mark or its switch, or
// before it with [Toggle.Trailing].
// Empty shows no label, for example for a switch in a table. The focus then
// shows on the mark or the switch itself.
func (t *Toggle) Label(s string) *Toggle { t.label = s; return t }

// Detail sets text under the label that says more about it, for example
// "when a deploy fails". It's aligned with the label, and wrapped to the
// room there is. Empty shows none.
func (t *Toggle) Detail(s string) *Toggle { t.detail = s; return t }

// Trailing puts the mark or the switch after the label, at the right edge,
// as in a list of settings. The toggle then fills the width it's given, and
// a click anywhere across it flips it. The detail starts under the label.
func (t *Toggle) Trailing(trailing bool) *Toggle { t.trailing = trailing; return t }

// Look sets how the toggle shows its value. The default is [Brackets] for a
// checkbox and [Rail] for a switch.
func (t *Toggle) Look(l ToggleLook) *Toggle { t.look = l; return t.restyle() }

// Tone sets the tone the toggle is drawn in while it's on. The default
// is [style.Primary].
func (t *Toggle) Tone(tone style.Tone) *Toggle { t.tone = tone; return t.restyle() }

func (t *Toggle) restyle() *Toggle { t.styles.Reset(); return t }

// Styles sets how the toggle looks, whatever the theme. It replaces the
// styles of its [Toggle.Look] and [Toggle.Tone].
func (t *Toggle) Styles(s ToggleStyles) *Toggle { t.styles.Set(s); return t }

// StylesFunc sets fn to return the toggle's styles, in place of those of its
// [Toggle.Look] and [Toggle.Tone]. The scope passed to fn is for the theme
// and the layer the toggle is drawn on (see [bloom.Context.Theme]).
//
// fn runs each time the toggle is drawn. If the styles are slow to make,
// keep them until what they're made from changes.
func (t *Toggle) StylesFunc(fn func(sc style.Scope) ToggleStyles) *Toggle {
	t.styles.Func(fn)
	return t
}

func (t *Toggle) st() ToggleStyles { return t.styles.Get() }

// KeyMap sets the keys the toggle handles while it has focus.
func (t *Toggle) KeyMap(km ToggleKeyMap) *Toggle { t.keys.Set(km); return t }

// Rebind makes the toggle look up the keys of its [ToggleKeyMap] by ID in
// lk, for example in the user's keymap.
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

// Status sets whether the toggle can be changed, and why not. It's marked as
// [feedback] marks actions everywhere: with a mark before the label and the
// reason in the toggle's tooltip. If the toggle can't be changed, it's also
// dimmed and its label is struck through.
//
// why is the app's own reason, for example "admins only". If it's "", the
// tooltip says what the status means.
//
// A toggle whose status doesn't run (see [feedback.Status.Runs]) still takes
// focus, so that keyboard users can reach its tooltip. A key press or a
// click shows the reason and changes nothing.
func (t *Toggle) Status(s feedback.Status, why string) *Toggle {
	t.status, t.why = s, why
	return t
}

// changeable reports whether the user can change the toggle.
func (t *Toggle) changeable() bool { return !t.disabled && t.status.Runs() }

// OnChange sets fn to run when the user changes the toggle, directly or
// through its [Group]'s select-all. Without it, the toggle sends a
// [ToggleMsg].
func (t *Toggle) OnChange(fn func(ToggleMsg) tea.Cmd) *Toggle { t.onChange = fn; return t }

// FocusFrom makes the toggle take its focus from f, the model's focus. The
// toggle is then focused while f has its ID, and with [bloom.WithFocus], tab
// and a click can focus it.
//
// Without FocusFrom, the toggle keeps its own focus, which only
// [Toggle.Focus] and [Toggle.Blur] change. If a node around the toggle can
// take the model's focus, the toggle is then drawn focused only while the
// nearest such node has that focus (see [bloom.Context.Focus]).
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

// Checked reports whether the toggle is checked, or on. It's false for a
// mixed toggle.
func (t *Toggle) Checked() bool { return t.state == Checked }

// SetState sets the toggle's value, without running [Toggle.OnChange] or
// sliding a switch's knob.
//
// In a [Group], setting an item updates the select-all. Setting the
// select-all to checked or unchecked sets every item, even those the user
// can't change.
func (t *Toggle) SetState(s CheckState) *Toggle {
	t.state = s
	t.endSlide()
	if t.group != nil {
		t.group.set(t)
	}
	return t
}

// SetChecked checks or unchecks the toggle, as [Toggle.SetState] does.
func (t *Toggle) SetChecked(checked bool) *Toggle {
	if checked {
		return t.SetState(Checked)
	}
	return t.SetState(Unchecked)
}

// Flip changes the toggle as the user does. It unchecks a checked toggle,
// and checks an unchecked or mixed one. It slides a switch's knob, and
// runs [Toggle.OnChange].
//
// A disabled toggle doesn't change. Neither does one whose status keeps it
// from being changed, which shows why instead. Flipping a select-all checks
// every item that can be changed, or unchecks them if all of those are
// already checked.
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

// change sets the toggle to s for the user. It slides a switch's knob and
// sends the change. It does nothing if the value is already s.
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

// blocked handles the user trying to change a toggle whose status keeps it
// from being changed. It shows why for a while.
func (t *Toggle) blocked() tea.Cmd {
	if feedback.Tip(t.status, t.why) == "" {
		return nil
	}
	t.pinTo = t.now().Add(redraw.TipFor)
	return redraw.After(redraw.TipFor)
}

// pinned reports whether the reason the toggle can't be changed shows now,
// after a press.
func (t *Toggle) pinned() bool { return t.now().Before(t.pinTo) }

// HandleKey handles the keys of the toggle's [ToggleKeyMap] while it has
// focus, as [key.Run] does. It reports whether it used k, so that the owner
// can handle the keys it didn't use. It's for a program that routes keys
// itself rather than with [bloom.Root.Update].
func (t *Toggle) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !t.Focused() {
		return nil, false
	}
	return key.Run(k, t.handlers()...)
}

// Update handles the frames of a switch's knob as it slides, and reports
// whether it used msg. Pass it every message.
//
// Update ignores key presses. They reach the toggle's node with
// [bloom.Root.Update], or through [Toggle.HandleKey].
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

// handlers returns the toggle's key handlers, for while it has focus.
func (t *Toggle) handlers() []key.Handler {
	return []key.Handler{key.Do(t.keys.Get().Flip, t.Flip)}
}

// knob returns where a switch's knob rests for value s: 0 for off, 1 for on,
// and halfway for mixed.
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

// startSlide starts a switch's knob sliding from where it is now. Call it
// before changing the toggle's value, which sets where the knob goes. If the
// styles say the knob moves at once, it doesn't slide. It returns the
// command for the slide's frames.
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
		// Motion was turned off after the styles were made, so no frames
		// will come.
		t.endSlide()
	}
	return cmd
}

// endSlide puts the knob at the end of its slide.
func (t *Toggle) endSlide() {
	t.slideFor = style.Transition{}
	t.frames.Stop()
}

// slid returns how far the knob has slid, eased, from 0 to 1. It's 1 while
// the knob is at rest.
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

// knobAt returns where a switch's knob is now, from 0 for off to 1 for on.
// While the knob slides, that is between where it started and where its
// value puts it.
func (t *Toggle) knobAt() float64 {
	to := t.state.knob()
	if p := t.slid(); p < 1 {
		return t.fromAt + (to-t.fromAt)*p
	}
	return to
}
