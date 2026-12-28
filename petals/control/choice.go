// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"errors"
	"slices"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/redraw"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Option is one of the options of a [Choice] of values of type T.
type Option[T comparable] struct {
	// Value is what choosing the option chooses.
	Value T
	// Label names the option, and Detail says more about it, under the
	// label, for radios and cards: segments don't show it.
	Label, Detail string
	// Key chooses the option while the choice has focus, such as "b" or
	// "alt+b": where it's one letter of the label, with or without
	// modifiers, that letter is underlined.
	Key string
	// Disabled shows the option, but it can't be chosen: the keys pass it
	// over, and a click or its key shows Why, its tooltip, such as "needs
	// a paid plan".
	Disabled bool
	Why      string
}

// ErrRequired is the error of a [Choice.Required] choice with no option
// chosen.
var ErrRequired = errors.New("required")

// ChoiceMsg is another option chosen by the user, as sent without
// [Choice.OnChange].
type ChoiceMsg[T comparable] struct {
	// ID is the choice's.
	ID bloom.ID
	// Index is the option's, and Value its value.
	Index int
	Value T
}

// Choice is one of a few options, chosen as radio buttons, segments or
// cards, as its styles' [ChoiceLook] lays them out. It's one stop for tab,
// and its keys choose as they move, as radio buttons do. Make one with
// [NewChoice].
type Choice[T comparable] struct {
	id       bloom.ID
	opts     []Option[T]
	chosen   int  // -1 for none
	auto     bool // chosen as the choice started, not by anyone
	required bool
	shown    bool // the error shows, since [Choice.Check]
	across   bool
	styles   styled.Styles[ChoiceStyles]
	look     ChoiceLook
	tone     style.Tone
	keys     key.Keys[ChoiceKeyMap]
	disabled bool

	focus   *bloom.Focus
	focused bool

	onChange func(ChoiceMsg[T]) tea.Cmd

	now     func() time.Time
	hovered int // -1 for none

	// Why the option pinned can't be chosen shows until pinTo, after a
	// click or its key.
	pinned int
	pinTo  time.Time

	// The thumb of segments slides from cells [fromX, fromX+fromW) to the
	// option chosen, since slideAt.
	fromX, fromW float64
	slideAt      time.Time
	slideFor     style.Transition
	frames       anim.Ticker
}

// NewChoice returns a choice of opts, laid out down, with the first
// option that can be chosen chosen, unless it's made [Choice.Required],
// and the default styles and keys.
func NewChoice[T comparable](opts ...Option[T]) *Choice[T] {
	c := &Choice[T]{
		id:      bloom.NewID("choice"),
		tone:    style.Primary,
		keys:    key.NewKeys(DefaultChoiceKeyMap()),
		now:     time.Now,
		chosen:  -1,
		auto:    true,
		hovered: -1,
		pinned:  -1,
		frames:  anim.NewTicker(anim.FPS(60)),
	}
	c.styles = styled.New(func(sc style.Scope) ChoiceStyles { return ChoiceStylesFor(sc, c.look, c.tone) })
	c.SetOptions(opts...)
	return c
}

// ID returns the choice's ID, the ID of its node in the frame, which takes
// focus.
func (c *Choice[T]) ID() bloom.ID { return c.id }

// SetID sets the choice's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewChoice] made.
func (c *Choice[T]) SetID(id bloom.ID) *Choice[T] { c.id = id; return c }

// SetOptions replaces the options, keeping the value chosen where one of
// them has it, or none where none was chosen, and choosing the first that
// can be chosen otherwise, or none for a required choice.
func (c *Choice[T]) SetOptions(opts ...Option[T]) *Choice[T] {
	v, ok := c.Value()
	auto := c.auto
	c.opts = opts
	c.hovered, c.pinned = -1, -1
	c.Select(-1)
	if !auto && (!ok || c.SetValue(v)) {
		return c
	}
	c.chooseFirst()
	return c
}

// chooseFirst chooses the first option that can be chosen, as no one has
// chosen one, unless the choice is required, which starts with none.
func (c *Choice[T]) chooseFirst() {
	c.endSlide()
	c.chosen, c.auto = -1, true
	if !c.required {
		c.chosen = c.step(-1, 1)
	}
}

// Required has the choice start with no option chosen, rather than the
// first, so the user has to choose one, and makes it invalid until they
// do, with [ErrRequired], such as for a form that won't go on without an
// answer. An option already chosen, with [Choice.SetValue] or by the user,
// stays chosen.
func (c *Choice[T]) Required(required bool) *Choice[T] {
	c.required = required
	if c.auto {
		c.chooseFirst()
	}
	return c
}

// IsRequired reports whether the user has to choose an option.
func (c *Choice[T]) IsRequired() bool { return c.required }

// Err returns the choice's error, [ErrRequired] while it's required with
// no option chosen, whether it shows yet or not.
func (c *Choice[T]) Err() error {
	if c.required && c.chosen < 0 {
		return ErrRequired
	}
	return nil
}

// Check returns the choice's error, if any, and shows it under the
// options from now on, while there is one, such as when a form is
// submitted.
func (c *Choice[T]) Check() error {
	c.shown = true
	return c.Err()
}

// ShowsErr reports whether the choice shows its error now.
func (c *Choice[T]) ShowsErr() bool { return c.shown && c.Err() != nil }

// Options returns the options.
func (c *Choice[T]) Options() []Option[T] { return c.opts }

// Across lays the options out across, side by side, rather than down, one
// under another. [Segments] are always across.
func (c *Choice[T]) Across(across bool) *Choice[T] { c.across = across; return c }

// Look sets how the options are laid out: [Radios] unless it's set.
func (c *Choice[T]) Look(l ChoiceLook) *Choice[T] { c.look = l; return c.restyle() }

// Tone sets the tone of the option chosen: [style.Primary] unless it's set.
func (c *Choice[T]) Tone(t style.Tone) *Choice[T] { c.tone = t; return c.restyle() }

func (c *Choice[T]) restyle() *Choice[T] { c.styles.Reset(); return c }

// Styles sets how the choice looks, whatever the theme, in place of those of
// its [Choice.Look] and [Choice.Tone].
func (c *Choice[T]) Styles(s ChoiceStyles) *Choice[T] { c.styles.Set(s); return c }

// StylesFunc sets fn to give the styles each time the choice is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Choice.Look] and [Choice.Tone]. It runs each time, so styles
// that are slow to make are best kept until what they're made from changes.
func (c *Choice[T]) StylesFunc(fn func(sc style.Scope) ChoiceStyles) *Choice[T] {
	c.styles.Func(fn)
	return c
}

func (c *Choice[T]) st() ChoiceStyles { return c.styles.Get() }

// KeyMap sets the keys the choice handles while it has focus.
func (c *Choice[T]) KeyMap(km ChoiceKeyMap) *Choice[T] { c.keys.Set(km); return c }

// Rebind has the choice take its keys from lk, such as the user's keymap,
// by the IDs of its [ChoiceKeyMap].
func (c *Choice[T]) Rebind(lk key.Lookup) *Choice[T] { c.keys.Use(lk); return c }

func (c *Choice[T]) km() *ChoiceKeyMap { return c.keys.Get() }

// Disabled stops the choice from being changed or taking focus, and dims
// it. For one option, see [Option.Disabled].
func (c *Choice[T]) Disabled(disabled bool) *Choice[T] {
	c.disabled = disabled
	if disabled {
		c.hovered = -1
		c.Blur()
	}
	return c
}

// IsDisabled reports whether the choice is disabled.
func (c *Choice[T]) IsDisabled() bool { return c.disabled }

// OnChange sets fn to run when the user chooses another option. Without
// it, the choice sends a [ChoiceMsg].
func (c *Choice[T]) OnChange(fn func(ChoiceMsg[T]) tea.Cmd) *Choice[T] {
	c.onChange = fn
	return c
}

// FocusFrom has the choice take focus from f, the model's focus: it's focused
// while f has its ID, and its node can be focused, so tab and a click focus
// it, with [bloom.WithFocus]. Without it, the choice keeps its own, which
// only [Choice.Focus] and [Choice.Blur] move. Keeping its own, it's drawn
// focused only while the focus reaches it too: while the nearest node around
// it that can take the focus has it, if there's one (see
// [bloom.Context.Focus]).
func (c *Choice[T]) FocusFrom(f *bloom.Focus) *Choice[T] { c.focus = f; return c }

// Focus focuses the choice, unless it's disabled.
func (c *Choice[T]) Focus() tea.Cmd {
	if c.disabled {
		return nil
	}
	if c.focus != nil {
		c.focus.Set(c.id)
	}
	c.focused = true
	return nil
}

// Blur takes the focus from the choice.
func (c *Choice[T]) Blur() {
	if c.focus != nil && c.focus.Is(c.id) {
		c.focus.Clear()
	}
	c.focused = false
}

// Focused reports whether the choice has focus.
func (c *Choice[T]) Focused() bool {
	if c.disabled {
		return false
	}
	if c.focus != nil {
		return c.focus.Is(c.id)
	}
	return c.focused
}

// Index returns the index of the option chosen, or -1 for none.
func (c *Choice[T]) Index() int { return c.chosen }

// Value returns the value of the option chosen, and whether one is.
func (c *Choice[T]) Value() (T, bool) {
	if c.chosen < 0 {
		var zero T
		return zero, false
	}
	return c.opts[c.chosen].Value, true
}

// SetValue chooses the first option of value v, whether or not it can be
// chosen by the user, reporting whether there is one. It doesn't run
// [Choice.OnChange], or slide the thumb of segments.
func (c *Choice[T]) SetValue(v T) bool {
	for i, o := range c.opts {
		if o.Value == v {
			c.Select(i)
			return true
		}
	}
	return false
}

// Select chooses option i, as [Choice.SetValue] does, or none for -1.
func (c *Choice[T]) Select(i int) *Choice[T] {
	if i < -1 || i >= len(c.opts) {
		return c
	}
	c.chosen, c.auto = i, false
	c.endSlide()
	return c
}

// Clear chooses no option, such as for a question that must be answered,
// until the user chooses one.
func (c *Choice[T]) Clear() *Choice[T] { return c.Select(-1) }

// step returns the first option after from, going by dir, that can be
// chosen, or -1 for none.
func (c *Choice[T]) step(from, dir int) int {
	for i := from + dir; i >= 0 && i < len(c.opts); i += dir {
		if !c.opts[i].Disabled {
			return i
		}
	}
	return -1
}

// choose chooses option i for the user, sliding the thumb to it, and
// sending what changed, unless it can't be chosen, which shows why.
func (c *Choice[T]) choose(i int) tea.Cmd {
	if c.disabled || i < 0 || i >= len(c.opts) {
		return nil
	}
	if c.opts[i].Disabled {
		return c.pin(i)
	}
	// Why another can't be chosen is answered.
	c.pinned = -1
	if i == c.chosen {
		return nil
	}
	slide := c.startSlide(i)
	c.chosen, c.auto = i, false
	msg := ChoiceMsg[T]{ID: c.id, Index: i, Value: c.opts[i].Value}
	if c.onChange != nil {
		return tea.Batch(slide, c.onChange(msg))
	}
	return tea.Batch(slide, func() tea.Msg { return msg })
}

// move chooses the next option that can be chosen going by dir, or leaves
// the key to the nodes around the choice where there's none. [Cycle] goes
// round, from the last to the first.
func (c *Choice[T]) move(dir int) tea.Cmd {
	from := c.chosen
	if from < 0 {
		from = c.endOf(dir)
	}
	i := c.step(from, dir)
	if i < 0 && c.st().Look == Cycle {
		i = c.step(c.endOf(dir), dir)
	}
	if i < 0 {
		return on.Pass
	}
	return c.choose(i)
}

// endOf is where to step from by dir to reach the first option from the
// end it starts at: before the first for 1, past the last for -1.
func (c *Choice[T]) endOf(dir int) int {
	if dir < 0 {
		return len(c.opts)
	}
	return -1
}

// end chooses the first option that can be chosen, from the start for dir
// 1, or from the end for -1.
func (c *Choice[T]) end(dir int) tea.Cmd {
	return c.choose(c.step(c.endOf(dir), dir))
}

// pin shows why option i can't be chosen, for a while.
func (c *Choice[T]) pin(i int) tea.Cmd {
	c.pinned = -1
	if c.opts[i].Why == "" {
		return nil
	}
	c.pinned, c.pinTo = i, c.now().Add(redraw.TipFor)
	return redraw.After(redraw.TipFor)
}

// pinnedAt reports whether why option i can't be chosen shows now.
func (c *Choice[T]) pinnedAt(i int) bool { return c.pinned == i && c.now().Before(c.pinTo) }

// HandleKey handles the keys of the choice's [ChoiceKeyMap] and its options'
// while it has focus, as [key.Run] does, leaving the rest, such as an arrow
// past the last option, to the owner. It's for a program that routes keys
// itself rather than with [bloom.Root.Update].
func (c *Choice[T]) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !c.Focused() {
		return nil, false
	}
	st := c.st()
	return key.Run(k, c.handlers(&st)...)
}

// Update handles the choice's own messages, reporting whether it used msg:
// the frames of the thumb of segments as it slides. Pass it every message:
// it leaves key presses, which reach the choice's node with
// [bloom.Root.Update], or [Choice.HandleKey].
func (c *Choice[T]) Update(msg tea.Msg) (tea.Cmd, bool) {
	if !c.frames.Animating() {
		return nil, false
	}
	cmd := c.frames.Update(msg)
	if c.slid() >= 1 {
		c.endSlide()
		return nil, cmd != nil
	}
	return cmd, cmd != nil
}

// handlers are the choice's bindings, for while it has focus: its
// KeyMap's, and its options' keys.
func (c *Choice[T]) handlers(st *ChoiceStyles) []key.Handler {
	km := c.km()
	// An option's key, such as "l" for "Logs", chooses it, as the letter
	// underlined in its label says, so the keys that move give it up.
	// Keys are compared as key.Conflicts does, with single spaces.
	norm := func(k string) string { return strings.Join(strings.Fields(k), " ") }
	taken := make(map[string]bool, len(c.opts))
	for _, o := range c.opts {
		if o.Key != "" {
			taken[norm(o.Key)] = true
		}
	}
	free := func(b key.Binding) key.Binding {
		b.Keys = slices.DeleteFunc(slices.Clone(b.Keys), func(k string) bool { return taken[norm(k)] })
		return b
	}
	up, down, left, right := free(km.Up), free(km.Down), free(km.Left), free(km.Right)
	// Help shows the arrows the choice is laid out by. The others work as
	// well, but for [Cycle], which leaves them to the nodes around it.
	if c.isAcross(st) {
		up.Hidden, down.Hidden = true, true
	} else {
		left.Hidden, right.Hidden = true, true
	}
	prev := func() tea.Cmd { return c.move(-1) }
	next := func() tea.Cmd { return c.move(1) }
	hs := make([]key.Handler, 0, 6+len(c.opts))
	if st.Look != Cycle {
		hs = append(hs, key.Do(up, prev), key.Do(down, next))
	}
	hs = append(hs,
		key.Do(left, prev),
		key.Do(right, next),
		key.Do(free(km.First), func() tea.Cmd { return c.end(1) }),
		key.Do(free(km.Last), func() tea.Cmd { return c.end(-1) }),
	)
	for i, o := range c.opts {
		if o.Key == "" {
			continue
		}
		// It shows on the option, so short help doesn't repeat it. Its ID is
		// the option's, for help to run it by.
		b := key.New(string(c.id.Sub(i)), o.Label, o.Key).WithSecondary()
		hs = append(hs, key.Do(b, func() tea.Cmd { return c.choose(i) }))
	}
	return hs
}

// isAcross reports whether the options are laid out across.
func (c *Choice[T]) isAcross(st *ChoiceStyles) bool {
	return c.across || st.Look == Segments || st.Look == Cycle
}

// startSlide starts the thumb of segments sliding to option to, from where
// it is now, unless the styles say it moves at once. It returns the
// command for its frames.
func (c *Choice[T]) startSlide(to int) tea.Cmd {
	st := c.st()
	if st.Look != Segments || !st.Slide.Enabled() || c.chosen < 0 || to == c.chosen {
		c.endSlide()
		return nil
	}
	c.fromX, c.fromW, _ = c.thumb(&st)
	c.slideAt, c.slideFor = c.now(), st.Slide
	cmd := c.frames.Start()
	if !c.frames.Animating() {
		// Motion went off since the styles were made: no frames come.
		c.endSlide()
	}
	return cmd
}

// endSlide puts the thumb where it's going.
func (c *Choice[T]) endSlide() {
	c.slideFor = style.Transition{}
	c.frames.Stop()
}

// slid is how far the thumb has slid, eased, from 0 to 1, where it's at
// rest.
func (c *Choice[T]) slid() float64 {
	d := c.slideFor.Duration
	if d <= 0 {
		return 1
	}
	t := float64(c.now().Sub(c.slideAt)) / float64(d)
	if t >= 1 {
		return 1
	}
	if t < 0 {
		t = 0
	}
	if c.slideFor.Ease != nil {
		return c.slideFor.Ease(t)
	}
	return t
}

// segments returns where each segment's cells start, after the bar's open
// end, and how wide each is.
func (c *Choice[T]) segments(st *ChoiceStyles) (xs, ws []int) {
	xs, ws = make([]int, len(c.opts)), make([]int, len(c.opts))
	x := ansi.StringWidth(st.Open)
	pad := st.Idle.Box.GetPaddingLeft() + st.Idle.Box.GetPaddingRight()
	for i, o := range c.opts {
		if i > 0 {
			x += st.Gap
		}
		xs[i], ws[i] = x, pad+ansi.StringWidth(o.Label)
		x += ws[i]
	}
	return xs, ws
}

// thumb returns where the thumb of segments is now, in cells from the
// bar's start, and how wide it is, and whether it shows: on the option
// chosen, or on its way there.
func (c *Choice[T]) thumb(st *ChoiceStyles) (x, w float64, ok bool) {
	if c.chosen < 0 {
		return 0, 0, false
	}
	xs, ws := c.segments(st)
	x, w = float64(xs[c.chosen]), float64(ws[c.chosen])
	if p := c.slid(); p < 1 {
		x = c.fromX + (x-c.fromX)*p
		w = c.fromW + (w-c.fromW)*p
	}
	return x, w, true
}
