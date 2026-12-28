// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package motion tracks the layout animations of boxes with IDs from one
// frame to the next. A box either glides to where layout puts it, or moves
// there with effects.
package motion

import (
	"image"
	"time"

	"bloomfx.dev/bloom/anim"
)

// state is the animation of a box with an ID. A gliding box animates its x,
// y, width, and height in values. A box that moves with effects keeps where
// it moves from in from, and how far it has moved in progress.
//
// In both cases, at is where the box was last laid out, relative to the
// origin it moves with. A box that switches from one kind of animation to
// the other carries on from there.
type state struct {
	values   [4]anim.Value
	seen     bool
	moving   bool // moves with effects rather than values.
	at, from image.Rectangle
	progress anim.Value
}

// gliding reports whether a box's place is still gliding.
func (s *state) gliding() bool {
	for i := range s.values {
		if s.values[i].Animating() {
			return true
		}
	}
	return false
}

// Tracker keeps the layout animations of boxes by ID across frames. Call
// [Tracker.Begin] before laying out a frame and [Tracker.End] after it.
type Tracker struct {
	now           func() time.Time
	states        map[string]*state
	at            time.Time
	size          image.Point
	snap, running bool
}

// New returns a Tracker that reads the time from now.
func New(now func() time.Time) *Tracker {
	return &Tracker{now: now, states: make(map[string]*state)}
}

// Begin starts a w×h frame. When the size differs from the last frame's,
// boxes snap to where they go rather than animate there. Under reduced
// motion, boxes that would glide always snap.
func (m *Tracker) Begin(w, h int) {
	size := image.Pt(w, h)
	m.snap, m.size, m.running = size != m.size, size, false
	m.at = time.Time{}
	for _, s := range m.states {
		s.seen = false
	}
}

// End forgets the boxes that were not laid out since [Tracker.Begin].
func (m *Tracker) End() {
	for id, s := range m.states {
		if !s.seen {
			delete(m.states, id)
		}
	}
}

// Running reports whether any animation laid out this frame is still going.
func (m *Tracker) Running() bool { return m.running }

// Len returns how many boxes have animation state.
func (m *Tracker) Len() int { return len(m.states) }

// Values returns the current x, y, width, and height of the box with ID id
// as it glides, before they are rounded to cells. It is for tests that check
// progress finer than a cell.
func (m *Tracker) Values(id string) (v [4]float64) {
	if s := m.states[id]; s != nil {
		for i := range s.values {
			v[i] = s.values[i].Float()
		}
	}
	return v
}

// Has reports whether the box with ID id has animation state kept from the
// last frame.
func (m *Tracker) Has(id string) bool { return m.states[id] != nil }

// Start sets where the box with ID id animates from, for a box that has no
// animation state. at is where the box was last laid out without an
// animation. As in [Tracker.Rect] and [Tracker.Move], its position is kept
// relative to origin.
//
// The box is left in the state of one that has finished moving to at with
// effects. The next Rect or Move therefore animates it from at, rather than
// placing it at its target at once. opts configure its progress, as for
// Move.
func (m *Tracker) Start(id string, opts []anim.Option, at image.Rectangle, origin image.Point) {
	if m.states[id] == nil {
		m.states[id] = &state{moving: true, at: at.Sub(origin), progress: anim.NewValue(1, opts...)}
	}
}

// Rect returns where the box with ID id is drawn this frame, on its way to
// target. opts configure its values when it starts gliding.
//
// The box's position animates relative to origin, which is where its nearest
// animated ancestor is on screen. The box therefore moves with that ancestor
// rather than trailing behind it.
func (m *Tracker) Rect(id string, opts []anim.Option, target image.Rectangle, origin image.Point) image.Rectangle {
	m.clock()
	rel := target.Min.Sub(origin)
	coords := [4]int{rel.X, rel.Y, max(target.Dx(), 0), max(target.Dy(), 0)}
	s := m.states[id]
	if s == nil || s.moving {
		// A box that was moving with effects glides from where it was last
		// laid out, because effects do not change where it is laid out.
		from := coords
		if s != nil {
			from = [4]int{s.at.Min.X, s.at.Min.Y, s.at.Dx(), s.at.Dy()}
		}
		s = &state{}
		for i, c := range from {
			s.values[i] = anim.NewValue(float64(c), opts...)
		}
		m.states[id] = s
	}
	s.seen = true
	s.at = image.Rectangle{Min: rel, Max: rel.Add(target.Size())}
	for i, c := range coords {
		v := &s.values[i]
		if m.snap || anim.Motion() == anim.Reduced {
			v.Set(float64(c))
		} else {
			// Moving parents can change a child's target every frame. Sample its
			// existing motion before retargeting so it keeps making progress.
			if v.Target() != float64(c) {
				v.Advance(m.at)
			}
			v.SetTarget(float64(c), m.at)
		}
		if v.Advance(m.at) {
			m.running = true
		}
		coords[i] = v.Int()
	}
	at := image.Pt(coords[0], coords[1]).Add(origin)
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(max(coords[2], 0), max(coords[3], 0)))}
}

// Move tracks a box that moves with effects. Such a box is laid out at
// target at once, and effects draw it on its way there. Move returns where
// the box with ID id was, and how far it has moved from there to target,
// from 0 to 1. It reports false when the box is not moving. opts configure
// its progress when it starts moving with effects.
//
// Like [Tracker.Rect], Move works relative to origin, so a box that only
// moves along with a gliding ancestor has not moved. A box that Rect is
// still gliding is not moving with effects, and the caller must finish the
// glide with Rect first.
func (m *Tracker) Move(id string, opts []anim.Option, target image.Rectangle, origin image.Point) (from image.Rectangle, t float64, ok bool) {
	m.clock()
	rel := target.Sub(origin)
	s := m.states[id]
	if s == nil || !s.moving {
		// A box that was gliding moves from where it was last laid out.
		at := rel
		if s != nil {
			at = s.at
		}
		s = &state{moving: true, at: at, progress: anim.NewValue(1, opts...)}
		m.states[id] = s
	}
	s.seen = true
	if rel != s.at && !m.snap {
		s.from = s.at
		s.progress.Set(0)
		s.progress.SetTarget(1, m.at)
	}
	s.at = rel
	if m.snap {
		s.progress.Set(1)
	}
	if s.progress.Advance(m.at) {
		m.running = true
	}
	if !s.progress.Animating() {
		return image.Rectangle{}, 1, false
	}
	// A spring may overshoot, but an effect's progress must stay in 0 to 1.
	return s.from.Add(origin), min(max(s.progress.Float(), 0), 1), true
}

// clock reads the frame's time once, when its first animated box is laid
// out. A frame without animated boxes never reads the time.
func (m *Tracker) clock() {
	if m.at.IsZero() {
		m.at = m.now()
	}
}

// Gliding reports whether the box with ID id is still gliding under
// [Tracker.Rect].
func (m *Tracker) Gliding(id string) bool {
	s := m.states[id]
	return s != nil && !s.moving && s.gliding()
}
