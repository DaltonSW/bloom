// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"image/color"
	"strconv"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/blend"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// Light is light that moves over the letters of a [Display] while it's
// started. Set it with [Display.Light].
type Light uint8

const (
	// Steady leaves the letters as they're painted. It's the default.
	Steady Light = iota
	// Wave dims the letters, and passes a crest of light from the first to
	// the last. Use it for something that's going on now, such as a deploy.
	Wave
	// Shine passes a slanted band of light over the letters, then rests. Use
	// it for a title.
	Shine
	// Flicker makes a letter now and then, and once the whole text, fail for
	// a moment, as a worn neon sign does.
	Flicker
)

var lightNames = [...]string{"steady", "wave", "shine", "flicker"}

// String returns the light's name, such as "wave".
func (l Light) String() string {
	if int(l) < len(lightNames) {
		return lightNames[l]
	}
	return "light(" + strconv.Itoa(int(l)) + ")"
}

// lightSteps is how many different frames a loop of light has. A figure
// keeps what it renders for each of them, so a loop is only rendered once.
const lightSteps = 48

// lit is a paint with light moving over it. Its values can be compared, so
// that a figure can keep what it renders with one.
type lit struct {
	base     Paint
	light    Light
	step     int // from 0 to lightSteps-1
	hi, lo   ink
	blend    bool
	boldLine bool // draws the letters bold in a figure of one row
}

// ink is the parts of a style that light changes.
type ink struct {
	fg    color.Color
	attrs uint8
}

func inkOf(st lipgloss.Style) ink {
	var k ink
	if c := st.GetForeground(); style.HasColor(c) {
		k.fg = c
	}
	if st.GetBold() {
		k.attrs |= uv.AttrBold
	}
	if st.GetFaint() {
		k.attrs |= uv.AttrFaint
	}
	return k
}

// Shade implements [Paint].
func (p lit) Shade(f *Figure, c Cell) uv.Style {
	var st uv.Style
	if p.base != nil {
		st = p.base.Shade(f, c)
	}
	if !shows(c) {
		return st
	}
	if p.boldLine && f.h == 1 {
		st.Attrs |= uv.AttrBold
	}
	level := p.level(f, c)
	k := p.hi
	if level < 0 {
		k = p.lo
	}
	switch {
	case level == 0:
	case p.blend && st.Fg != nil:
		st.Fg = blend.Mix(st.Fg, k.fg, abs(level))
	case abs(level) > 0.5:
		st.Fg = k.fg
		st.Attrs = k.attrs
	}
	return st
}

// level returns how much light is on c. At 0 it's as painted, at 1 it's in
// the color of the light, and at -1 it's out.
func (p lit) level(f *Figure, c Cell) float64 {
	at := float64(p.step) / lightSteps
	switch p.light {
	case Wave:
		// The crest starts and ends off the text, so that the loop has
		// no seam.
		const width, dimmed = 2.5, -0.7
		n := float64(f.shown)
		crest := -width + at*(n-1+2*width)
		k := blend.Smoothstep(1 - abs(float64(f.visible[c.Glyph])-crest)/width)
		return dimmed + k*(0.6-dimmed)
	case Shine:
		const width, rest = 6.0, 0.55 // the share of the loop that the light rests for
		if at >= 1-rest {
			return 0
		}
		// A cell is twice as tall as it is wide, so this slants by 45 degrees.
		x := float64(c.X + 2*(f.h-1-c.Y))
		band := -width + at/(1-rest)*(float64(f.w+2*f.h)+2*width)
		return 0.85 * max(1-abs(x-band)/width, 0)
	case Flicker:
		return flicker(p.step, f.visible[c.Glyph], f.shown)
	case Steady:
	}
	return 0
}

// flickers holds when each failure of [Flicker] starts, in steps of
// the loop. The last is of the whole text, and the others are of one letter.
var flickers = [...]int{4, 17, 23, 38}

// flicks is how the light fails, in steps from the start of a failure.
var flicks = [...]float64{-0.9, -0.3, -0.9, -0.9, 0, -0.6}

// flicker returns the level of glyph i of n at a step of the loop.
func flicker(step, i, n int) float64 {
	for k, start := range flickers {
		at := step - start
		if at < 0 || at >= len(flicks) {
			continue
		}
		if k == len(flickers)-1 {
			if at < 3 {
				return flicks[at] / 2 // the whole text only dips
			}
			continue
		}
		if int(hash(uint64(k), 5)%uint64(max(n, 1))) == i { //nolint:gosec // both are small and never negative.
			return flicks[at]
		}
	}
	return 0
}
