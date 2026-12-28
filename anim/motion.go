// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package anim

import (
	"strconv"
	"sync/atomic"
)

// MotionLevel is how much a program animates. See [SetMotion].
type MotionLevel uint8

const (
	// Full allows all motion. It is the default.
	Full MotionLevel = iota
	// Reduced allows animation but not movement, for people who find movement
	// uncomfortable. Values still animate, so things still fade. Layout snaps
	// to its place rather than gliding, and a fade replaces effects that move
	// cells, such as [fx.Fly] and [fx.Slide].
	//
	// [fx.Fly]: https://pkg.go.dev/bloomfx.dev/bloom/fx#Fly
	// [fx.Slide]: https://pkg.go.dev/bloomfx.dev/bloom/fx#Slide
	Reduced
	// Off allows no motion. Animations jump to where they are going.
	Off
)

var motionLevelNames = [...]string{"full", "reduced", "off"}

// String returns the level's name, such as "reduced".
func (l MotionLevel) String() string {
	if int(l) < len(motionLevelNames) {
		return motionLevelNames[l]
	}
	return "motion(" + strconv.Itoa(int(l)) + ")"
}

var level atomic.Uint32 // a MotionLevel

// SetMotion sets how much the whole program animates. The default is [Full].
//
// At [Off], animations jump to where they are going. A [Sequence] that is
// played still waits out its [Hold] steps, because those are about time
// rather than motion. A looping sequence instead settles where its steps end,
// and stops.
//
// Animations already running follow a new level from their next frame. A loop
// stopped by turning motion off stays stopped until [Sequence.Loop] is
// called again.
func SetMotion(l MotionLevel) { level.Store(uint32(min(l, Off))) }

// Motion reports how much the program animates. See [SetMotion].
func Motion() MotionLevel { return MotionLevel(level.Load()) } //nolint:gosec // only SetMotion stores it.

// Animates reports whether animations run, which they do at any level
// but [Off].
func Animates() bool { return Motion() != Off }
