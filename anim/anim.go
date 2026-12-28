// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package anim animates numbers in a Bubble Tea model. A [Value] eases or
// springs toward a target. A [Presence] is a value from 0 to 1 for showing
// and hiding something, such as a dialog. A [Sequence] runs through a list of
// steps, and a [Ticker] is a clock for animations that never end.
//
// Animations are model state, advanced by the messages their commands
// schedule. Return the command from [Value.To] or [Presence.Show], and pass
// every message to Update, which schedules the next frame until the animation
// is done. Progress follows the clock, not the number of frames, so a slow
// frame does not slow an animation down.
//
// While the terminal is not focused, animations ask for fewer frames (see
// [UnfocusedFPS]). Terminals report focus only to programs that enable it
// with the ReportFocus field of [tea.View].
//
// [SetMotion] reduces animation or turns it off for the whole program. Use it
// for terminals that struggle with animation, or for people who would rather
// not see it.
//
// See the [documentation] for guides and examples. It is also available for
// LLMs and agents as [llms.txt].
//
// [documentation]: https://bloomfx.dev/
// [llms.txt]: https://bloomfx.dev/llms.txt
package anim

import (
	"math"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
)

// FrameMsg advances an animation by a frame. Each animation ignores the
// frames of others.
type FrameMsg struct {
	id, gen uint64
}

// Easing maps linear progress, from 0 to 1, to eased progress.
type Easing func(t float64) float64

// Easings, for [Ease].
var (
	Linear     Easing = func(t float64) float64 { return t }
	InQuad     Easing = func(t float64) float64 { return t * t }
	OutQuad    Easing = func(t float64) float64 { return 1 - (1-t)*(1-t) }
	InOutQuad  Easing = func(t float64) float64 { return inOut(t, 2) }
	OutCubic   Easing = func(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }
	InOutCubic Easing = func(t float64) float64 { return inOut(t, 3) }
	// OutBack overshoots the target a little before settling on it.
	OutBack Easing = func(t float64) float64 {
		const c1, c3 = 1.70158, 2.70158
		u := t - 1
		return 1 + c3*u*u*u + c1*u*u
	}
)

func inOut(t, p float64) float64 {
	if t < 0.5 {
		return math.Pow(2, p-1) * math.Pow(t, p)
	}
	return 1 - math.Pow(-2*t+2, p)/2
}

// Option configures a [Value], [Presence], or [Sequence].
type Option func(*config)

// config is how a value moves, and how often it asks for frames.
type config struct {
	curve

	interval  time.Duration
	unfocused time.Duration // the interval while the terminal is blurred
	now       func() time.Time
}

// curve is how a value moves to its target. A step of a [Sequence] can have
// its own.
type curve struct {
	duration  time.Duration
	ease      Easing
	spring    bool
	frequency float64
	damping   float64
}

// defaults returns the default options, with opts applied.
func defaults(opts []Option) config {
	c := config{
		duration: 250 * time.Millisecond, ease: OutCubic,
		interval: time.Second / 60, unfocused: time.Second / 20, now: time.Now,
	}
	return c.with(opts)
}

// with returns c with opts applied.
func (c config) with(opts []Option) config {
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

// Duration makes the value ease to each target over d. The default is 250ms.
func Duration(d time.Duration) Option {
	return func(c *config) { c.duration, c.spring = max(d, 0), false }
}

// Ease sets the easing of a value that moves over a [Duration]. The default
// is [OutCubic]. It has no effect on a [Spring].
func Ease(e Easing) Option {
	return func(c *config) { c.ease = e }
}

// Spring makes the value move like a damped spring. frequency is the angular
// frequency, where higher is faster. damping is the damping ratio, where 1
// settles without overshooting and less than 1 bounces. Unlike easing, a
// spring keeps its speed when its target changes partway.
func Spring(frequency, damping float64) Option {
	return func(c *config) { c.spring, c.frequency, c.damping = true, frequency, damping }
}

// FPS sets how many frames per second the value asks for while animating. The
// default is 60. It need not be more than Bubble Tea renders, which is also
// 60 by default.
func FPS(n int) Option {
	return func(c *config) { c.interval = time.Second / time.Duration(max(n, 1)) }
}

// UnfocusedFPS sets how many frames per second the value asks for while the
// terminal is not focused. The default is 20, because an animation nobody is
// looking at need not be smooth. The value never asks for more than [FPS].
//
// The value learns of focus from the [tea.FocusMsg] and [tea.BlurMsg] passed
// to its Update. Bubble Tea sends those only while the ReportFocus field of
// [tea.View] is set. Until one arrives, the value counts the terminal
// as focused.
func UnfocusedFPS(n int) Option {
	return func(c *config) { c.unfocused = time.Second / time.Duration(max(n, 1)) }
}

// Clock sets the value's source of time, for tests.
func Clock(now func() time.Time) Option {
	return func(c *config) { c.now = now }
}

var ids atomic.Uint64

// Value is a number that animates toward a target. Make one with [NewValue],
// because the zero Value does not animate.
type Value struct {
	frames

	current, target float64
	from, velocity  float64
	start, last     time.Time
	running         bool
}

// NewValue returns a value at v. By default, it eases to each target
// over 250ms.
func NewValue(v float64, opts ...Option) Value {
	return Value{frames: newFrames(opts), current: v, target: v}
}

// Float returns the current value.
func (v *Value) Float() float64 { return v.current }

// Int returns the current value, rounded.
func (v *Value) Int() int { return int(math.Round(v.current)) }

// Target returns the value being animated toward.
func (v *Value) Target() float64 { return v.target }

// Animating reports whether the value is moving.
func (v *Value) Animating() bool { return v.running }

// Play jumps to from and starts animating to to. Use it for something that
// runs from the start each time it happens, such as a shake or a burst. It
// returns the command for the first frame.
func (v *Value) Play(from, to float64) tea.Cmd {
	v.Set(from)
	return v.To(to)
}

// Set jumps to x without animating.
func (v *Value) Set(x float64) {
	v.current, v.target, v.velocity, v.running = x, x, 0, false
	v.gen++
}

// To starts animating toward target, from wherever the value is now. It
// returns the command for the first frame, or nil if none is needed. That is
// the case when an animation is already running, which then carries on toward
// the new target.
func (v *Value) To(target float64) tea.Cmd {
	if v.now == nil || target == v.target {
		return nil
	}
	if !Animates() {
		v.Set(target)
		return nil
	}
	now := v.now()
	v.from, v.target, v.start, v.last = v.current, target, now, now
	if v.running {
		return nil
	}
	v.running = true
	v.gen++
	return v.frame()
}

// SetTarget starts moving toward target at now, without scheduling a command.
// A spring that is already moving keeps its velocity. To drive the value from
// an external frame loop, call [Value.Advance] with the same clock.
func (v *Value) SetTarget(target float64, now time.Time) {
	if v.now == nil || target == v.target {
		return
	}
	v.from, v.target, v.start, v.last = v.current, target, now, now
	v.running = true
	v.gen++
}

// Advance moves the value to where it should be at now, without scheduling a
// command. It reports whether the value is still animating.
func (v *Value) Advance(now time.Time) bool {
	if v.running && v.advance(now) {
		v.current, v.velocity, v.running = v.target, 0, false
	}
	return v.running
}

// Update advances the value for its own [FrameMsg]. It returns the command
// for the next frame while the value is animating. It also tracks focus for
// [UnfocusedFPS], from [tea.FocusMsg] and [tea.BlurMsg].
func (v *Value) Update(msg tea.Msg) tea.Cmd {
	v.noteFocus(msg)
	if !v.own(msg) || !v.running {
		return nil
	}
	if !v.Advance(v.now()) {
		return nil
	}
	return v.frame()
}

// frames asks for the frames of a value. id tells the value's own frames
// apart from those of others. gen tells them apart from frames asked for
// before the value last started or stopped. blurred tracks focus
// for [UnfocusedFPS].
type frames struct {
	config

	id, gen uint64
	blurred bool
}

func newFrames(opts []Option) frames { return frames{config: defaults(opts), id: ids.Add(1)} }

// noteFocus records whether the terminal is focused. A frame already
// scheduled keeps its time, so the full rate only comes back from the
// next frame.
func (f *frames) noteFocus(msg tea.Msg) {
	switch msg.(type) {
	case tea.FocusMsg:
		f.blurred = false
	case tea.BlurMsg:
		f.blurred = true
	}
}

// own reports whether msg is the frame this value asked for last.
func (f *frames) own(msg tea.Msg) bool {
	m, ok := msg.(FrameMsg)
	return ok && m.id == f.id && m.gen == f.gen
}

// delay is how long until the next frame.
func (f *frames) delay() time.Duration {
	if f.blurred {
		return max(f.interval, f.unfocused)
	}
	return f.interval
}

func (f *frames) frame() tea.Cmd {
	msg := FrameMsg{id: f.id, gen: f.gen}
	return tea.Tick(f.delay(), func(time.Time) tea.Msg { return msg })
}

// advance moves the value to where it should be at now, and reports whether
// it is done. The caller must then put a value that is done on its target.
func (v *Value) advance(now time.Time) bool {
	if !Animates() {
		return true
	}
	if !v.spring {
		p := 1.0
		if v.duration > 0 {
			p = min(float64(now.Sub(v.start))/float64(v.duration), 1)
		}
		v.current = v.from + (v.target-v.from)*v.ease(p)
		return p >= 1
	}

	// The spring is solved exactly, so it keeps to the clock however far
	// apart frames are, for example while the terminal is not focused.
	dt := now.Sub(v.last)
	v.last = now
	if dt <= 0 {
		return false
	}
	v.current, v.velocity = springStep(v.current, v.velocity, v.target, dt.Seconds(), v.frequency, v.damping)
	return math.Abs(v.current-v.target) < 1e-3 && math.Abs(v.velocity) < 1e-2
}

// Presence animates something being shown and hidden, as a value from 0,
// hidden, to 1, shown. Make one with [NewPresence].
//
// Pass [Presence.Progress] to a transition. Keep drawing what is shown for as
// long as [Presence.Visible] reports true, so that it is still there to
// animate out after [Presence.Hide].
type Presence struct {
	v    Value
	hide uint64 // the generation of the timer that hides it after ShowFor
}

// hideMsg hides a [Presence] shown with [Presence.ShowFor].
type hideMsg struct{ id, gen uint64 }

// NewPresence returns a hidden presence. It takes the same options
// as [NewValue].
func NewPresence(opts ...Option) Presence {
	return Presence{v: NewValue(0, opts...)}
}

// Show starts animating in.
func (p *Presence) Show() tea.Cmd {
	p.hide++
	return p.v.To(1)
}

// ShowFor starts animating in, and starts animating out once d has passed.
// Use it, for example, for a notification. Showing or hiding the presence in
// the meantime cancels the timer, and calling ShowFor again restarts it.
func (p *Presence) ShowFor(d time.Duration) tea.Cmd {
	show := p.Show()
	msg := hideMsg{id: p.v.id, gen: p.hide}
	return tea.Batch(show, tea.Tick(d, func(time.Time) tea.Msg { return msg }))
}

// Hide starts animating out.
func (p *Presence) Hide() tea.Cmd {
	p.hide++
	return p.v.To(0)
}

// ShowAt starts animating in at now, without scheduling a command, as
// [Value.SetTarget] does. It cancels the timer of an earlier
// [Presence.ShowFor]. To drive the presence, call [Presence.Advance] with the
// same clock, for example in a test that has its own [Clock].
func (p *Presence) ShowAt(now time.Time) {
	p.hide++
	p.v.SetTarget(1, now)
}

// HideAt starts animating out at now, without scheduling a command. It is the
// counterpart of [Presence.ShowAt].
func (p *Presence) HideAt(now time.Time) {
	p.hide++
	p.v.SetTarget(0, now)
}

// Advance moves the presence to where it should be at now, without scheduling
// a command, as [Value.Advance] does. It reports whether the presence is
// still animating.
func (p *Presence) Advance(now time.Time) bool { return p.v.Advance(now) }

// Toggle starts animating out if the presence is shown or animating in, and
// starts animating in otherwise.
func (p *Presence) Toggle() tea.Cmd {
	if p.Shown() {
		return p.Hide()
	}
	return p.Show()
}

// Update advances the animation, as [Value.Update] does. It also starts
// animating out when the time given to [Presence.ShowFor] is up.
func (p *Presence) Update(msg tea.Msg) tea.Cmd {
	if h, ok := msg.(hideMsg); ok {
		if h.id != p.v.id || h.gen != p.hide {
			return nil
		}
		return p.Hide()
	}
	return p.v.Update(msg)
}

// Shown reports whether the presence is shown or animating in.
func (p *Presence) Shown() bool { return p.v.Target() == 1 }

// Visible reports whether any of the presence is showing. That is the case
// while it is shown, and until it is done animating out. A spring that
// overshoots past hidden is still animating, so it counts as visible.
func (p *Presence) Visible() bool { return p.Shown() || p.v.Animating() || p.v.Float() > 0 }

// Animating reports whether the presence is animating in or out.
func (p *Presence) Animating() bool { return p.v.Animating() }

// Progress returns how far in the presence is, from 0 to 1.
func (p *Presence) Progress() float64 { return min(max(p.v.Float(), 0), 1) }

// Float returns how far in the presence is, without keeping it between 0 and
// 1. A spring that overshoots goes past those limits, so use Float, for
// example, to bounce something past its place.
func (p *Presence) Float() float64 { return p.v.Float() }

// Animation is anything animated by the messages passed to its Update, such
// as a [Value], [Presence], [Sequence], or [Ticker].
type Animation interface {
	Update(msg tea.Msg) tea.Cmd
}

// Update passes msg to each of anims, and returns their commands as one:
//
//	return m, tea.Batch(cmd, anim.Update(msg, &m.dialog, &m.toast, &m.sidebar))
func Update(msg tea.Msg, anims ...Animation) tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(anims))
	for _, a := range anims {
		if cmd := a.Update(msg); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}
