// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"math"
	"strconv"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// Outcome is how what a [Spinner] waited on ended, or [Running] while it
// hasn't.
type Outcome uint8

// Outcomes.
const (
	// Running hasn't finished.
	Running Outcome = iota
	// Succeeded finished as it should: ✓.
	Succeeded
	// Failed didn't finish: ✗.
	Failed
	// Warned finished, with something to look at: !.
	Warned
	// Canceled was stopped before it finished: –.
	Canceled
)

var outcomeNames = [...]string{"running", "succeeded", "failed", "warned", "canceled"}

// String returns the outcome's name, such as "succeeded".
func (o Outcome) String() string {
	if int(o) < len(outcomeNames) {
		return outcomeNames[o]
	}
	return "outcome(" + strconv.Itoa(int(o)) + ")"
}

// breathe is how long a breath takes, with motion reduced.
const breathe = 1600 * time.Millisecond

// breathAt is how lit a breath is at el, from floor to 1 and back.
func breathAt(el time.Duration, floor float64) float64 {
	ph := float64(el%breathe) / float64(breathe)
	return floor + (1-floor)*(0.5-0.5*math.Cos(2*math.Pi*ph))
}

// Spinner says something is working: a small animated glyph, and
// optionally a label, which may shimmer, and the time spent. It finishes
// with a mark of how it went, such as ✓. Make one with [NewSpinner].
//
// It takes no keys or focus. Start it, return the command, and pass it
// every message. It's drawn again only as what it draws changes, such as
// with each frame of its spin, and not at all while it isn't laid out, such
// as in a tab that isn't shown. Spinners in a program share their beats, so
// a page of them is drawn as often as one: see [Metronome].
type Spinner struct {
	beats

	label  string
	styles styled.Styles[SpinnerStyles]
	look   spinnerLook

	delay     time.Duration
	after     time.Duration // shows the time spent once past it, from 0; or never, below
	slowAfter time.Duration

	now      func() time.Time
	started  time.Time
	ended    time.Time
	spinning bool
	outcome  Outcome
}

// NewSpinner returns a spinner labeled label, or of its glyph alone for
// "", with the default styles. It doesn't spin until it's started.
func NewSpinner(label string) *Spinner {
	s := &Spinner{label: label, now: time.Now, after: -1}
	s.look.spin = Dots
	s.styles = styled.New(s.look.styles)
	return s
}

// shimmerEvery is how long [Spinner.Shimmer]'s band takes to sweep across.
const shimmerEvery = 1600 * time.Millisecond

// spinnerLook is what a spinner's options say of how it looks.
type spinnerLook struct {
	spin                       Spin
	tones                      []style.Tone
	shimmer, ellipsis, reverse bool
	entrance                   time.Duration
}

// styles returns the look's styles, for drawing on sc.
func (l *spinnerLook) styles(sc style.Scope) SpinnerStyles {
	st := SpinnerStylesFor(sc, l.spin, l.tones...)
	if l.shimmer {
		st.Shimmer = shimmerEvery
	}
	st.Ellipsis, st.Reverse, st.Entrance = l.ellipsis, l.reverse, l.entrance
	return st
}

// Label sets the label, such as what's being done now, or "" for none.
func (s *Spinner) Label(label string) *Spinner { s.label = label; return s }

// Text returns the label.
func (s *Spinner) Text() string { return s.label }

// Spin sets the frames the spinner turns through, such as [Braille], or
// [Scanner](6): [Dots] unless it's set.
func (s *Spinner) Spin(sp Spin) *Spinner { s.look.spin = sp; return s.restyle() }

// Tone sets the tone the spin is in, or with more than one, the tones of a
// gradient that flows across it: [style.Primary] unless it's set.
func (s *Spinner) Tone(tones ...style.Tone) *Spinner { s.look.tones = tones; return s.restyle() }

// Shimmer sets whether a band of light sweeps across the label while it
// spins.
func (s *Spinner) Shimmer(enabled bool) *Spinner { s.look.shimmer = enabled; return s.restyle() }

// Ellipsis sets whether dots that count up follow the label while it spins.
func (s *Spinner) Ellipsis(enabled bool) *Spinner { s.look.ellipsis = enabled; return s.restyle() }

// Reverse sets whether it all runs backwards: the spin, the gradient's flow
// and the shimmer.
func (s *Spinner) Reverse(enabled bool) *Spinner { s.look.reverse = enabled; return s.restyle() }

// Entrance has the spinner come in over d once it shows, a cell and a
// character at a time, at random, as if tuned in. Zero, the default, shows it
// all at once.
func (s *Spinner) Entrance(d time.Duration) *Spinner { s.look.entrance = d; return s.restyle() }

func (s *Spinner) restyle() *Spinner { s.styles.Reset(); return s }

// Styles sets how the spinner looks, whatever the theme, in place of those its
// other options make, such as [Spinner.Spin] and [Spinner.Tone].
func (s *Spinner) Styles(st SpinnerStyles) *Spinner { s.styles.Set(st); return s }

// StylesFunc sets fn to give the styles each time the spinner is drawn, for
// the theme and the layer it's drawn on (see [bloom.Context.Theme]), in place
// of those its other options make, such as [Spinner.Spin] and [Spinner.Tone].
// It runs each time, so styles that are slow to make are best kept until what
// they're made from changes.
func (s *Spinner) StylesFunc(fn func(sc style.Scope) SpinnerStyles) *Spinner {
	s.styles.Func(fn)
	return s
}

func (s *Spinner) st() SpinnerStyles { return s.styles.Get() }

// Delay keeps the spinner hidden for d after it starts, so work that's
// done sooner doesn't flash it. Once it's finished, it shows, whether or
// not d has passed.
func (s *Spinner) Delay(d time.Duration) *Spinner { s.delay = d; return s }

// ShowElapsed shows the time spent after the label, such as "12s" or
// "1m04s", once it's past after: 0 shows it from the start. Negative hides
// it, as it is by default. Once the spinner finishes, it stops counting.
func (s *Spinner) ShowElapsed(after time.Duration) *Spinner {
	s.after = after
	return s
}

// SlowAfter draws the time spent in [SpinnerStyles.Slow] once it's past d,
// such as in the warning tone, for work taking longer than it should. Zero
// never does.
func (s *Spinner) SlowAfter(d time.Duration) *Spinner { s.slowAfter = d; return s }

// Metronome has the spinner move on m's beats, which it shares with the
// other spinners given m, rather than with the rest of the program's. Nil
// goes back to sharing those. Set it before the spinner starts.
func (s *Spinner) Metronome(m *Metronome) *Spinner { s.setMetronome(m); return s }

// Start starts the spinner, from no time spent, as [Running], whether or
// not it was finished. Return the command, which spins it.
func (s *Spinner) Start() tea.Cmd {
	s.started, s.ended = s.now(), time.Time{}
	s.spinning, s.outcome = true, Running
	return s.metronome().want()
}

// Finish stops the spinner with outcome o, showing its mark in place of the
// spin, and keeping the time spent. [Running] stops it without a mark,
// showing [SpinnerStyles.Still]. A spinner that isn't spinning keeps the
// outcome it had.
func (s *Spinner) Finish(o Outcome) *Spinner {
	if !s.spinning {
		return s
	}
	s.spinning, s.outcome, s.ended = false, o, s.now()
	return s
}

// Spinning reports whether the spinner has started, and not finished.
func (s *Spinner) Spinning() bool { return s.spinning }

// Outcome returns how it finished, or [Running] while it hasn't.
func (s *Spinner) Outcome() Outcome { return s.outcome }

// Elapsed returns the time spent: since it started, or until it finished.
func (s *Spinner) Elapsed() time.Duration {
	switch {
	case s.started.IsZero():
		return 0
	case s.spinning:
		return s.now().Sub(s.started)
	}
	return s.ended.Sub(s.started)
}

// Update handles the spinner's own messages, its beats, reporting whether
// it used msg. Pass it every message. A spinner that isn't spinning
// doesn't use a beat, so it goes on to the next spinner sharing it, which
// may be.
func (s *Spinner) Update(msg tea.Msg) (tea.Cmd, bool) {
	if !s.beat(msg) || !s.spinning {
		return nil, false
	}
	// The spinner asks for the next beat, which comes as what it draws
	// changes.
	return s.metronome().want(), true
}

// motion is how much a spinner or a bar moves now: the lower of l, from
// its styles, and the program's.
func motion(l anim.MotionLevel) anim.MotionLevel { return max(l, anim.Motion()) }

// formatElapsed formats d as the time spent: "12s", "1m04s" or "1h02m".
func formatElapsed(d time.Duration) string {
	sec := int(max(d, 0) / time.Second)
	switch {
	case sec < 60:
		return strconv.Itoa(sec) + "s"
	case sec < 3600:
		return strconv.Itoa(sec/60) + "m" + pad2(sec%60) + "s"
	}
	return strconv.Itoa(sec/3600) + "h" + pad2(sec/60%60) + "m"
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
