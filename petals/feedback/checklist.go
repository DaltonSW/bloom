// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"strconv"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// StepState is where a step of a [Checklist] stands.
type StepState uint8

// Step states.
const (
	// StepPending hasn't started: ○.
	StepPending StepState = iota
	// StepRunning is under way: a spinner.
	StepRunning
	// StepDone finished as it should: ✓.
	StepDone
	// StepFailed didn't finish: ✗. The checklist stops there.
	StepFailed
	// StepSkipped didn't run, such as one after a step that failed: ⊘.
	StepSkipped
	// StepWarned finished, but with warnings, which don't stop the
	// checklist: !.
	StepWarned
)

var stepStateNames = [...]string{"pending", "running", "done", "failed", "skipped", "warned"}

// String returns the state's name, such as "running".
func (s StepState) String() string {
	if int(s) < len(stepStateNames) {
		return stepStateNames[s]
	}
	return "state(" + strconv.Itoa(int(s)) + ")"
}

// Finished reports whether a step in state s has ended: it's done, warned,
// failed or skipped.
func (s StepState) Finished() bool { return s >= StepDone && int(s) < len(stepStateNames) }

// Step is one step of a [Checklist], as given to [NewChecklist] and
// [Checklist.SetSteps].
type Step struct {
	// Key names the step for the calls that move it on, such as
	// [Checklist.Start], unique in the checklist. Empty is its label.
	Key string
	// Label is what the step does, such as "Run tests".
	Label string
	// Steps are its sub-steps, drawn under it. A step with sub-steps stands
	// as they do: running while any of them is, or while some are done and
	// others yet to run, failed once one fails, and done once they're all
	// finished, or warned, if one of them warned. Its time runs from when
	// the first starts to when the last ends.
	Steps []Step
}

// openState is whether a step's output, and its sub-steps, show under it.
type openState uint8

const (
	// openAuto shows them as suits its state: see [Checklist.Expanded].
	openAuto openState = iota
	openShown
	openHidden
)

// step is a step as the checklist keeps it, in the order it's drawn: each
// before its sub-steps.
type step struct {
	progress

	key, label string
	parent     int // its parent's index, or -1 at the top
	depth      int
	end        int // the index past its last sub-step, at any depth
	last       bool

	out *bloom.Buffer
}

// progress is where a step stands in a run, which [Checklist.SetSteps]
// keeps for a step it had, and [Checklist.Reset] starts over.
type progress struct {
	// state is a step without sub-steps' own. A step with them stands as
	// they do, but for StepFailed or StepWarned, once it failed or warned
	// itself, and is StepPending otherwise.
	state          StepState
	started, ended time.Time
	at             bloom.ViewportPos // where its output is scrolled to, expanded
	err            string            // why it failed
	warning        string            // what it warned of
	open           openState
}

// notRun is the progress of a step that hasn't run.
var notRun = progress{at: bloom.ViewportEnd}

// group reports whether the step has sub-steps.
func (s *step) group(i int) bool { return s.end > i+1 }

// Checklist is steps that run in the open: each shows where it stands,
// pending, running, done, warned, failed or skipped, how long it took, and what it
// printed. Steps can have sub-steps. The first step that fails stops it
// there: the steps yet to run are skipped, and what's done stays done. Make
// one with [NewChecklist].
//
//	✓ Checkout             0.6s
//	✓ Install dependencies 8.2s
//	⠹ Run tests             14s
//	  ✓ bloom/layer        3.1s
//	  ⠹ bloom/focus         11s
//	    │ RUN TestFocusRing/wraps
//	  ○ bloom/fx
//	○ Publish
//
// The program runs the steps, and says how each goes, with
// [Checklist.Start], [Checklist.Done], [Checklist.Warn], [Checklist.Fail]
// and [Checklist.Skip], and what each prints, with [Checklist.Print]. A step
// that's running shows the last line it printed, one that warned, what it
// warned of, and one that failed, its last lines and why it failed. A click
// on a step, or enter on it while the checklist has focus, shows what it
// printed, scrolled to its end, or hides it; on a step with sub-steps, it
// shows or hides them. [Checklist.Detail] shows something else in its
// place.
//
// Pass it every message, for its spinners and times, which move on beats
// shared with the program's other spinners (see [Metronome]).
type Checklist struct {
	beats

	id      bloom.ID
	title   string
	steps   []step
	index   map[string]int
	styles  styled.Styles[ChecklistStyles]
	look    ChecklistLook
	outRows int // 0 for the styles' own
	keys    key.Keys[ChecklistKeyMap]

	focus   *bloom.Focus
	focused bool
	cursor  int // the step under the cursor, or -1 for none
	hovered int // the step under the pointer, or -1

	detail func(k string, out *bloom.Buffer) bloom.Child
	frame  func() *bloom.Frame // the frame on screen, from the last layout

	now func() time.Time
}

// NewChecklist returns a checklist of steps, each pending, with the default
// styles and keys.
func NewChecklist(steps ...Step) *Checklist {
	c := &Checklist{
		id:      bloom.NewID("checklist"),
		keys:    key.NewKeys(DefaultChecklistKeyMap()),
		cursor:  -1,
		hovered: -1,
		now:     time.Now,
	}
	c.styles = styled.New(func(sc style.Scope) ChecklistStyles { return ChecklistStylesFor(sc, c.look) })
	return c.SetSteps(steps...)
}

// ID returns the checklist's ID, the ID of its node in the frame, which
// takes focus.
func (c *Checklist) ID() bloom.ID { return c.id }

// SetID sets the checklist's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewChecklist] made.
func (c *Checklist) SetID(id bloom.ID) *Checklist { c.id = id; return c }

// Title sets the checklist's title, such as the name of what it runs,
// drawn above its steps with where the whole of it stands, or on the
// border of a [ChecklistBoxed] one. Empty is none.
func (c *Checklist) Title(title string) *Checklist { c.title = title; return c }

// SetSteps replaces the steps. A step whose key the checklist had keeps
// where it stood, its times and its output, while it still has sub-steps,
// or still has none.
func (c *Checklist) SetSteps(steps ...Step) *Checklist {
	old, oldIndex := c.steps, c.index
	c.steps = make([]step, 0, len(steps))
	c.index = make(map[string]int, len(steps))
	c.add(steps, -1, 0)
	for i := range c.steps {
		s := &c.steps[i]
		j, ok := oldIndex[s.key]
		if !ok || c.index[s.key] != i || old[j].group(j) != s.group(i) {
			continue
		}
		s.progress, s.out = old[j].progress, old[j].out
	}
	c.cursor, c.hovered = min(c.cursor, len(c.steps)-1), -1
	return c
}

// add appends steps, the sub-steps of parent, at depth, before each its own
// sub-steps.
func (c *Checklist) add(steps []Step, parent, depth int) {
	for n, st := range steps {
		k := st.Key
		if k == "" {
			k = st.Label
		}
		i := len(c.steps)
		c.steps = append(c.steps, step{
			key: k, label: st.Label, parent: parent, depth: depth, last: n == len(steps)-1,
			out: &bloom.Buffer{}, progress: notRun,
		})
		if _, dup := c.index[k]; !dup {
			c.index[k] = i
		}
		c.add(st.Steps, i, depth+1)
		c.steps[i].end = len(c.steps)
	}
}

// Detail sets fn to make what shows under a step that's expanded, such as
// by a click on it, in place of what it printed, in a viewport: given the
// step's key, and what it printed, it returns what to show, such as a log
// viewer of the program's own, with a search, or nil for the viewport. It's
// drawn under the step's label, as tall as it is, with the lines that join
// sub-steps to their step beside it. Nil goes back to the viewport for
// every step.
func (c *Checklist) Detail(fn func(k string, out *bloom.Buffer) bloom.Child) *Checklist {
	c.detail = fn
	return c
}

// Look sets how the checklist is laid out: [ChecklistPlain] unless it's set, a
// tree, or in a box.
func (c *Checklist) Look(l ChecklistLook) *Checklist { c.look = l; c.styles.Reset(); return c }

// OutputRows sets how many rows tall what a step printed is, at most, once
// it's expanded, scrolling through the rest, in place of what its styles say:
// 12 unless it's set.
func (c *Checklist) OutputRows(n int) *Checklist { c.outRows = n; return c }

// Styles sets how the checklist looks, whatever the theme, in place of those
// of its [Checklist.Look].
func (c *Checklist) Styles(st ChecklistStyles) *Checklist { c.styles.Set(st); return c }

// StylesFunc sets fn to give the styles each time the checklist is drawn, for
// the theme and the layer it's drawn on (see [bloom.Context.Theme]), in place
// of those of its [Checklist.Look]. It runs each time, so styles that are slow
// to make are best kept until what they're made from changes.
func (c *Checklist) StylesFunc(fn func(sc style.Scope) ChecklistStyles) *Checklist {
	c.styles.Func(fn)
	return c
}

// KeyMap sets the keys the checklist handles while it has focus.
func (c *Checklist) KeyMap(km ChecklistKeyMap) *Checklist { c.keys.Set(km); return c }

// Rebind has the checklist take its keys from lk, such as the user's keymap,
// by the IDs of its [ChecklistKeyMap].
func (c *Checklist) Rebind(lk key.Lookup) *Checklist { c.keys.Use(lk); return c }

func (c *Checklist) km() *ChecklistKeyMap { return c.keys.Get() }

// Metronome has the checklist move on m's beats, which it shares with the
// spinners and bars given m, rather than with the rest of the program's.
// Nil goes back to sharing those.
func (c *Checklist) Metronome(m *Metronome) *Checklist { c.setMetronome(m); return c }

// FocusFrom has the checklist take focus from f, the model's focus: it's
// focused while f has its ID, and its node can be focused, so tab and a
// click focus it, with [bloom.WithFocus]. Without it, it keeps its own,
// which only [Checklist.Focus] and [Checklist.Blur] move.
func (c *Checklist) FocusFrom(f *bloom.Focus) *Checklist { c.focus = f; return c }

// Focus focuses the checklist, its cursor on the step running, or else the
// first, if it had none.
func (c *Checklist) Focus() tea.Cmd {
	if c.focus != nil {
		c.focus.Set(c.id)
	}
	c.focused = true
	return nil
}

// Blur takes the focus from the checklist.
func (c *Checklist) Blur() {
	if c.focus != nil && c.focus.Is(c.id) {
		c.focus.Clear()
	}
	c.focused = false
}

// Focused reports whether the checklist has focus.
func (c *Checklist) Focused() bool {
	if c.focus != nil {
		return c.focus.Is(c.id)
	}
	return c.focused
}

// lookup returns the index of the step keyed k.
func (c *Checklist) lookup(k string) (int, bool) {
	i, ok := c.index[k]
	return i, ok
}

// leaves calls fn with each step without sub-steps of the step at i, or
// the step itself, if it has none.
func (c *Checklist) leaves(i int, fn func(s *step)) {
	for j := i; j < c.steps[i].end; j++ {
		if !c.steps[j].group(j) {
			fn(&c.steps[j])
		}
	}
}

// Start starts step k, from no time spent, and without what it printed
// before, whether or not it ran before, such as to run it again: the steps
// it's under no longer fail or warn themselves. A step with sub-steps runs
// as they do, so starting it does nothing. Return the command, which moves
// its spinner and its time.
func (c *Checklist) Start(k string) tea.Cmd {
	i, ok := c.lookup(k)
	if !ok || c.steps[i].group(i) {
		return nil
	}
	s := &c.steps[i]
	open := s.open
	s.progress = notRun
	s.state, s.started, s.open = StepRunning, c.now(), open
	s.out.Clear()
	for p := s.parent; p >= 0; p = c.steps[p].parent {
		kept := c.steps[p].open
		c.steps[p].progress = notRun
		c.steps[p].open = kept
	}
	return c.metronome().want()
}

// end ends s in state st, now, from now, if it never started.
func (c *Checklist) end(s *step, st StepState) {
	now := c.now()
	if s.started.IsZero() {
		s.started = now
	}
	s.state, s.ended = st, now
}

// Done finishes step k as it should. For a step with sub-steps, it
// finishes each of them that hasn't finished.
func (c *Checklist) Done(k string) *Checklist {
	if i, ok := c.lookup(k); ok {
		c.leaves(i, func(s *step) {
			if !s.state.Finished() {
				c.end(s, StepDone)
			}
		})
	}
	return c
}

// Warn finishes step k, but with a warning, which shows under it, such as
// "2 tests skipped". It doesn't stop the checklist. A step that's done
// already, such as one whose warnings are known only once it's finished,
// takes the warning too; one that failed or was skipped doesn't. For a step
// with sub-steps, the step warns itself, and finishes each of its sub-steps
// that hasn't finished as done.
func (c *Checklist) Warn(k, warning string) *Checklist {
	i, ok := c.lookup(k)
	if !ok {
		return c
	}
	s := &c.steps[i]
	if s.group(i) {
		if st := c.stateOf(i); st == StepFailed || st == StepSkipped {
			return c
		}
		s.state, s.warning = StepWarned, warning
		return c.Done(k)
	}
	switch s.state {
	case StepPending, StepRunning:
		c.end(s, StepWarned)
	case StepDone:
		s.state = StepWarned
	case StepWarned:
	case StepFailed, StepSkipped:
		return c
	}
	s.warning = warning
	return c
}

// Fail fails step k, for err, which shows under it, or for no reason given,
// for nil, and stops the checklist there: every step yet to start is
// skipped, and what's done stays done. A step that's running keeps running,
// for the program to finish, such as one run beside it. For a step with
// sub-steps, the step fails itself, with those of its sub-steps that are
// running.
func (c *Checklist) Fail(k string, err error) *Checklist {
	i, ok := c.lookup(k)
	if !ok {
		return c
	}
	s := &c.steps[i]
	if err != nil {
		s.err = err.Error()
	}
	if s.group(i) {
		s.state = StepFailed
		c.leaves(i, func(l *step) {
			if l.state == StepRunning {
				c.end(l, StepFailed)
			}
		})
	} else {
		c.end(s, StepFailed)
	}
	for j := range c.steps {
		if l := &c.steps[j]; !l.group(j) && l.state == StepPending {
			l.state = StepSkipped
		}
	}
	return c
}

// Skip skips step k, which doesn't run, or stops running. For a step with
// sub-steps, it skips each of them that hasn't finished.
func (c *Checklist) Skip(k string) *Checklist {
	if i, ok := c.lookup(k); ok {
		c.leaves(i, func(s *step) {
			switch s.state {
			case StepPending:
				s.state = StepSkipped
			case StepRunning:
				c.end(s, StepSkipped)
			case StepDone, StepWarned, StepFailed, StepSkipped:
			}
		})
	}
	return c
}

// Reset puts every step back as it was before it ran, pending, without its
// times and output, and showing what's under it by default, as
// [Checklist.Expanded] tells, so the checklist can run again.
func (c *Checklist) Reset() *Checklist {
	for i := range c.steps {
		c.steps[i].progress = notRun
		c.steps[i].out.Clear()
	}
	return c
}

// Print adds text to what step k printed, a line for each line of it, such
// as a line of a command's output, as [bloom.Buffer.Write] writes it, and
// ends its last line. A carriage return starts its line over, as a progress
// meter's does in a terminal. Its colors are kept, for where it's expanded,
// and dropped from the lines shown under a step that's running or failed.
// To write a line in parts, write to [Checklist.Output] instead.
func (c *Checklist) Print(k, text string) *Checklist {
	if i, ok := c.lookup(k); ok {
		_, _ = c.steps[i].out.WriteString(strings.TrimSuffix(text, "\n") + "\n")
	}
	return c
}

// tail returns the last n lines of what s printed, without their styles,
// their tabs spaced out.
func (s *step) tail(n int) []string {
	from := max(s.out.Len()-n, 0)
	out := make([]string, 0, s.out.Len()-from)
	for j := from; j < s.out.Len(); j++ {
		out = append(out, strings.ReplaceAll(s.out.Text(j), "\t", "    "))
	}
	return out
}

// Output returns what step k printed, which the program can write to, as an
// [io.Writer], or show elsewhere, such as in a viewport of its own, or nil
// for a key the checklist doesn't have. Starting the step, or resetting the
// checklist, clears it. Write to it in Update, as with the rest of the
// checklist.
func (c *Checklist) Output(k string) *bloom.Buffer {
	if i, ok := c.lookup(k); ok {
		return c.steps[i].out
	}
	return nil
}

// Err returns why step k failed, as given to [Checklist.Fail], or "".
func (c *Checklist) Err(k string) string {
	if i, ok := c.lookup(k); ok {
		return c.steps[i].err
	}
	return ""
}

// Warning returns what step k warned of, as given to [Checklist.Warn], or "".
func (c *Checklist) Warning(k string) string {
	if i, ok := c.lookup(k); ok {
		return c.steps[i].warning
	}
	return ""
}

// State returns where step k stands. A step with sub-steps stands as they
// do (see [Step.Steps]). A key the checklist doesn't have is
// [StepPending].
func (c *Checklist) State(k string) StepState {
	if i, ok := c.lookup(k); ok {
		return c.stateOf(i)
	}
	return StepPending
}

// stateOf returns where the step at i stands.
func (c *Checklist) stateOf(i int) StepState {
	s := &c.steps[i]
	if !s.group(i) {
		return s.state
	}
	if s.state == StepFailed {
		return StepFailed
	}
	st := c.combine(i+1, s.end)
	if st == StepDone && s.state == StepWarned {
		return StepWarned
	}
	return st
}

// combine is where the steps from i to end, at the same depth with their
// sub-steps, stand together: failed once one has, running while one is, or
// while some are done and others are yet to start, pending until one is
// done or starts, skipped while they all are, and once they've all finished,
// warned if one warned, and done otherwise.
func (c *Checklist) combine(from, to int) StepState {
	var pending, done, warned, skipped, n int
	for j := from; j < to; j = c.steps[j].end {
		n++
		switch c.stateOf(j) {
		case StepFailed:
			return StepFailed
		case StepRunning:
			return StepRunning
		case StepPending:
			pending++
		case StepSkipped:
			skipped++
		case StepDone:
			done++
		case StepWarned:
			done++
			warned++
		}
	}
	switch {
	case pending > 0 && done > 0:
		return StepRunning
	case n == 0 || pending > 0:
		return StepPending
	case skipped == n:
		return StepSkipped
	case warned > 0:
		return StepWarned
	}
	return StepDone
}

// Status returns where the whole checklist stands, as a step whose
// sub-steps are its steps does (see [Step.Steps]).
func (c *Checklist) Status() StepState { return c.combine(0, len(c.steps)) }

// running reports whether any step is running.
func (c *Checklist) running() bool {
	for i := range c.steps {
		if c.steps[i].state == StepRunning {
			return true
		}
	}
	return false
}

// Stopped reports whether a step failed, which stopped the checklist, until
// it's [Checklist.Reset], or the step runs again.
func (c *Checklist) Stopped() bool {
	for i := range c.steps {
		if c.steps[i].state == StepFailed {
			return true
		}
	}
	return false
}

// Next returns the key of the first step yet to start, without sub-steps,
// for running them one after another, and whether there's one: there's none
// once all have started, or once the checklist has stopped.
func (c *Checklist) Next() (string, bool) {
	if c.Stopped() {
		return "", false
	}
	for i := range c.steps {
		if s := &c.steps[i]; !s.group(i) && s.state == StepPending {
			return s.key, true
		}
	}
	return "", false
}

// Elapsed returns the time step k took, or has taken so far, while it's
// running. A step with sub-steps took from when the first started to when
// the last ended.
func (c *Checklist) Elapsed(k string) time.Duration {
	if i, ok := c.lookup(k); ok {
		d, _ := c.elapsed(i)
		return d
	}
	return 0
}

// elapsed returns the time the step at i took, and whether it started.
func (c *Checklist) elapsed(i int) (time.Duration, bool) {
	var from, to time.Time
	running := false
	c.leaves(i, func(s *step) {
		if s.started.IsZero() {
			return
		}
		if from.IsZero() || s.started.Before(from) {
			from = s.started
		}
		if s.state == StepRunning {
			running = true
		} else if s.ended.After(to) {
			to = s.ended
		}
	})
	if from.IsZero() {
		return 0, false
	}
	if running || c.stateOf(i) == StepRunning {
		to = c.now()
	}
	return max(to.Sub(from), 0), true
}

// Expand shows or hides what step k printed, and its sub-steps, as a click
// on it does, in place of what shows by default (see [Checklist.Expanded]).
func (c *Checklist) Expand(k string, open bool) *Checklist {
	if i, ok := c.lookup(k); ok {
		c.steps[i].open = pick(open, openShown, openHidden)
	}
	return c
}

// Expanded reports whether what step k printed, and its sub-steps, show
// under it. They show as [Checklist.Expand] says, or else by where it
// stands: a running step's last line, what a step that warned warned of,
// and a failed step's last lines and why it failed, but not what one that's
// done printed, and the sub-steps of a step, but for one that's done, which
// folds them away; one that warned keeps them, to show which warned.
func (c *Checklist) Expanded(k string) bool {
	if i, ok := c.lookup(k); ok {
		return c.opened(i)
	}
	return false
}

// opened reports whether what's under the step at i shows.
func (c *Checklist) opened(i int) bool {
	s := &c.steps[i]
	switch s.open {
	case openShown:
		return true
	case openHidden:
		return false
	case openAuto:
	}
	st := c.stateOf(i)
	if s.group(i) {
		return st != StepDone
	}
	return st == StepRunning || st == StepFailed || st == StepWarned && s.warning != ""
}

// expandable reports whether the step at i has anything under it to show or
// hide: sub-steps, output, or why it failed or warned.
func (c *Checklist) expandable(i int) bool {
	if i < 0 || i >= len(c.steps) {
		return false
	}
	s := &c.steps[i]
	return s.group(i) || s.out.Len() > 0 || s.err != "" || s.warning != ""
}

// Toggle shows what's under step k, its output and its sub-steps, if it's
// hidden, or hides it, as a click on it does.
func (c *Checklist) Toggle(k string) *Checklist {
	if i, ok := c.lookup(k); ok {
		c.toggle(i)
	}
	return c
}

func (c *Checklist) toggle(i int) {
	if c.expandable(i) {
		c.steps[i].open = pick(c.opened(i), openHidden, openShown)
	}
}

// Update handles the checklist's beats, reporting whether it used msg. Pass
// it every message: it leaves key presses, which reach the checklist's node
// with [bloom.Root.Update], or [Checklist.HandleKey].
func (c *Checklist) Update(msg tea.Msg) (tea.Cmd, bool) {
	if !c.beat(msg) || !c.running() {
		return nil, false
	}
	return c.metronome().want(), true
}

// HandleKey handles the checklist's keys while it has focus, as [key.Run]
// does, for a program that routes keys itself rather than with
// [bloom.Root.Update].
func (c *Checklist) HandleKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !c.Focused() {
		return nil, false
	}
	return key.Run(k, c.handlers()...)
}
