// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"strconv"
	"time"

	"bloomfx.dev/bloom/anim"
)

// Motion is part of the style. A widget never decides on its own how it
// moves: it asks the theme, by what's moving, the way it asks for a color,
// and takes the answer as part of its styles. That's how one setting
// reduces all of it to fades, or turns it off.

// Kind is what's moving, which decides how long it takes and whether it may
// move or only fade.
type Kind uint8

// Kinds.
const (
	// MotionDialog is a dialog opening over the page.
	MotionDialog Kind = iota
	// MotionMenu is something that hangs from what opened it, such as a
	// command palette or a submenu.
	MotionMenu
	// MotionPopup is a context menu, a dropdown's list or a tooltip: it
	// opens right where you are, so it only fades.
	MotionPopup
	// MotionToast is a toast arriving.
	MotionToast
	// MotionChange is a small change in place, such as the active tab's
	// underline or a switch flipping.
	MotionChange
	// MotionFeedback is a reply to something done, such as a shake for a
	// key that can't run.
	MotionFeedback
	// MotionClose is anything leaving: quick, and only ever a fade, as
	// what's gone needn't be followed.
	MotionClose
)

const numKinds = int(MotionClose) + 1

var kindNames = [numKinds]string{"dialog", "menu", "popup", "toast", "change", "feedback", "close"}

// String returns the kind's name, such as "dialog".
func (k Kind) String() string {
	if int(k) < numKinds {
		return kindNames[k]
	}
	return "kind(" + strconv.Itoa(int(k)) + ")"
}

// kindMotion is how long each kind takes, and whether it may move. What
// opens over the page or leaves it comes between keys, to be used rather
// than watched, so it's quicker than what's watched, such as a toast.
var kindMotion = [numKinds]struct {
	d    time.Duration
	move bool
	ease anim.Easing
}{
	MotionDialog:   {182 * time.Millisecond, true, anim.OutCubic},
	MotionMenu:     {126 * time.Millisecond, true, anim.OutCubic},
	MotionPopup:    {84 * time.Millisecond, false, anim.OutQuad},
	MotionToast:    {180 * time.Millisecond, true, anim.OutCubic},
	MotionChange:   {120 * time.Millisecond, true, anim.InOutQuad},
	MotionFeedback: {260 * time.Millisecond, true, anim.Linear},
	MotionClose:    {84 * time.Millisecond, false, anim.InQuad},
}

// Transition is how something moves: for how long, how it eases, and
// whether it may move cells or only fade. The zero value is no transition:
// it happens at once.
type Transition struct {
	Duration time.Duration
	Ease     anim.Easing
	// Move is whether it may move cells, such as flying or sliding in.
	// Without it, it only fades.
	Move bool
}

// Enabled reports whether it animates at all.
func (tr Transition) Enabled() bool { return tr.Duration > 0 }

// Options returns the animation options it plays with, for [anim.NewValue]
// and the like.
func (tr Transition) Options() []anim.Option {
	opts := []anim.Option{anim.Duration(tr.Duration)}
	if tr.Ease != nil {
		opts = append(opts, anim.Ease(tr.Ease))
	}
	return opts
}

// MotionLevel returns how much the theme's transitions move: the lower of
// its own, from [WithMotion], and the program's, from [anim.SetMotion].
func (t *Theme) MotionLevel() anim.MotionLevel { return max(t.set.motion, anim.Motion()) }

// Motion returns how something of kind k moves. With motion reduced, it only
// fades, a little quicker; with motion off, it's the zero [Transition], and
// happens at once.
func (t *Theme) Motion(k Kind) Transition {
	if int(k) >= numKinds {
		k = MotionChange
	}
	km := kindMotion[k]
	tr := Transition{Duration: km.d, Ease: km.ease, Move: km.move}
	switch t.MotionLevel() {
	case anim.Off:
		return Transition{}
	case anim.Reduced:
		tr.Duration, tr.Move = tr.Duration*7/10, false
	case anim.Full:
	}
	return tr
}
