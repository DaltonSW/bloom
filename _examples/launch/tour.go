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

// tourSteps holds the title and text the tour shows for each card.
var tourSteps = [...][2]string{
	{"Traffic", "Requests served each minute, live."},
	{"Latency", "How long the slowest 5% of requests take."},
	{"Errors", "Failed requests in the past hour."},
}

// tourKeys are the tour's bindings. They can't go on the tour's layer,
// because it isn't in the frame while the tour is off. The model puts them on
// the outermost node instead, through handlers.
type tourKeys struct {
	Next, End key.Binding
}

func defaultTourKeys() tourKeys {
	return tourKeys{
		Next: key.New("tour.next", "tour", "ctrl+t").WithWeight(1),
		End:  key.New("tour.end", "end tour", "esc"),
	}
}

var _ = key.Register(defaultTourKeys())

// tour spotlights each card in turn, with a note that decodes into place.
type tour struct {
	st   styles
	keys tourKeys

	step     int // 0 while the tour is off, 1 for the first card, and so on
	presence anim.Presence
	text     anim.Value
}

// next moves the tour on to the next card, or ends it after the last.
func (t *tour) next() tea.Cmd {
	t.step++
	if t.step > len(cards) {
		return t.end()
	}
	return tea.Batch(t.presence.Show(), t.text.Play(0, 1))
}

// end ends the tour, and fades its note out.
func (t *tour) end() tea.Cmd {
	t.step = 0
	return t.presence.Hide()
}

// handlers returns the tour's bindings, for a node that is there even while
// the tour is off.
func (t *tour) handlers() []key.Handler {
	return []key.Handler{
		key.Do(t.keys.Next, t.next),
		key.Do(t.keys.End, t.end).When(func() bool { return t.step > 0 }),
	}
}

// Layer returns the tour's layer: a note at the bottom, over a backdrop that
// dims everything but the card the note explains. It finds that card in
// frame.
func (t *tour) Layer(frame *bloom.Frame) bloom.LayerNode {
	// While the last note animates out, keep it on the last card.
	step := min(max(t.step, 1), len(cards))
	title, text := tourSteps[step-1][0], tourSteps[step-1][1]

	note := bloom.Column(
		bloom.Text(title).Style(t.st.heading),
		bloom.Text(text),
	)
	decode := fx.Decode{Seed: uint32(step)} //nolint:gosec // step is small.

	l := bloom.Layer(bloom.Box(t.st.tour, bloom.Transition(t.text.Float(), note, decode))).
		Anchor(bloom.Center, bloom.End).
		Margin(2).
		Presence(t.presence, fx.Fade{})
	if r, ok := frame.Rect(cardID.Sub(step - 1)); ok {
		l = l.Backdrop(fx.Spotlight{Rect: r.Inset(-1), Soft: 5})
	}
	return l
}
