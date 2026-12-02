// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"strconv"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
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
	label    string
	styles   SpinnerStyles
	stylesFn func() SpinnerStyles

	delay     time.Duration
	after     time.Duration // shows the time spent once past it, from 0; or never, below
	slowAfter time.Duration

	now      func() time.Time
	started  time.Time
	ended    time.Time
	spinning bool
	outcome  Outcome

	beat *Metronome // the one it was given, its own, or that of the spinners it joined
}

// NewSpinner returns a spinner labeled label, or of its glyph alone for
// "", with the default styles. It doesn't spin until it's started.
func NewSpinner(label string) *Spinner {
	return &Spinner{
		label:  label,
		styles: DefaultSpinnerStyles(style.Default().Scope),
		now:    time.Now,
		after:  -1,
	}
}

// Label sets the label, such as what's being done now, or "" for none.
func (s *Spinner) Label(label string) *Spinner { s.label = label; return s }

// Text returns the label.
func (s *Spinner) Text() string { return s.label }

// Styles sets the spinner's styles.
func (s *Spinner) Styles(st SpinnerStyles) *Spinner { s.styles = st; return s }

// StylesFunc sets fn to give the styles each time the spinner is drawn, in
// place of those set with Styles, such as to follow a theme that changes.
func (s *Spinner) StylesFunc(fn func() SpinnerStyles) *Spinner { s.stylesFn = fn; return s }

func (s *Spinner) st() SpinnerStyles {
	if s.stylesFn != nil {
		return s.stylesFn()
	}
	return s.styles
}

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
func (s *Spinner) Metronome(m *Metronome) *Spinner {
	if s.beat != nil && s.beat.own {
		s.beat.leave()
	}
	s.beat = m
	return s
}

// metronome is the metronome the spinner moves on: the one it was given,
// or else its own, or that of the spinners it joined.
func (s *Spinner) metronome() *Metronome {
	if s.beat == nil {
		s.beat = ownMetronome()
	}
	return s.beat
}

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
	m := s.metronome()
	if b, ok := msg.(beatMsg); ok && m.joins(b.m) {
		// Another spinner's, in the same program, as it's passed here:
		// they share beats from now on.
		m = m.join(b.m)
		s.beat = m
	}
	if !m.note(msg) || !s.spinning {
		return nil, false
	}
	// The spinner asks for the next beat, which comes as what it draws
	// changes.
	return m.want(), true
}

// motion is how much the spinner moves now: the lower of its styles' and
// the program's.
func motion(st *SpinnerStyles) anim.MotionLevel { return max(st.Motion, anim.Motion()) }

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
