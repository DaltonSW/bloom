// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// tourSteps holds what the tour says at each step, and the pane it
// spotlights.
var tourSteps = []struct {
	pane  bloom.ID
	title string
	text  string
}{
	{paneTints, "Tints", "Every color is from a bubbletint theme. Click one to switch."},
	{paneActivity, "Panes", "Drag a title to move a pane. Double click to zoom."},
	{paneServices, "Responsive", "Narrow the terminal and panes collapse, lowest priority first."},
}

// tourKeys are the tour's bindings.
type tourKeys struct {
	Next, End key.Binding
}

func defaultTourKeys() tourKeys {
	return tourKeys{
		Next: key.New("tour.next", "tour", "?"),
		End:  key.New("tour.end", "end tour", "esc"),
	}
}

var _ = key.Register(defaultTourKeys())

// tour spotlights each part of the screen in turn, with a note about it.
type tour struct {
	st    styles
	keys  tourKeys
	step  int // the tour step, from 1, kept while the tour fades out
	shown anim.Presence
	text  anim.Value
}

// Update advances the tour's animations, and takes the new styles from a
// themeMsg.
func (t *tour) Update(msg tea.Msg) tea.Cmd {
	if msg, ok := msg.(themeMsg); ok {
		t.st = *msg.st
	}
	return anim.Update(msg, &t.shown, &t.text)
}

// next moves the tour to its next step. It starts the tour if it is off, and
// ends it after the last step.
func (t *tour) next() tea.Cmd {
	if !t.shown.Shown() {
		t.step = 0
	}
	t.step++
	if t.step > len(tourSteps) {
		return t.shown.Hide()
	}
	return tea.Batch(t.shown.Show(), t.text.Play(0, 1))
}

// handlers returns bindings that step the tour, and that end it while it is
// shown. The model puts them on its outermost node. On the tour's own layer,
// "?" couldn't start the tour, because the layer isn't drawn while the tour
// is hidden, and takes no keys then.
func (t *tour) handlers() []key.Handler {
	return []key.Handler{
		key.Do(t.keys.Next, t.next),
		key.Do(t.keys.End, t.shown.Hide).When(t.shown.Shown),
	}
}

// Layer returns the tour's layer: a note at the bottom, over a backdrop that
// dims everything but the pane the note explains. It finds that pane in
// frame.
func (t *tour) Layer(frame *bloom.Frame) bloom.LayerNode {
	// Past the last step, keep the last note while it fades out.
	step := tourSteps[min(max(t.step, 1), len(tourSteps))-1]
	note := bloom.Column(
		bloom.Text(step.title).Style(t.st.highlight),
		bloom.Text(step.text).Style(t.st.text),
	)
	decode := fx.Decode{Seed: uint32(t.step)} //nolint:gosec // the step is small.

	l := bloom.Layer(bloom.Box(t.st.tour, bloom.Transition(t.text.Float(), bloom.Box(t.st.raised, note), decode))).
		Anchor(bloom.Center, bloom.End).
		Margin(2).
		Presence(t.shown, fx.Fade{})
	if r, ok := frame.Rect(step.pane); ok {
		l = l.Backdrop(fx.Spotlight{Rect: r, Soft: 4})
	}
	return l
}
