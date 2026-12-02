// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"iter"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// Spin is how a [Spinner] moves: its frames, shown in turn, one every
// Every. Each frame is a row of cells, as wide as each other frame, so
// what follows the spinner holds still. Make one with [NewSpin], or take
// one of the package's, such as [Dots] or [Scanner].
type Spin struct {
	// Every is how long each frame shows.
	Every time.Duration
	// Frames are the frames, in the order they show.
	Frames [][]Cell
}

// Cell is one cell of a [Spin]'s frame.
type Cell struct {
	// Glyph is what the cell shows.
	Glyph string
	// Lit is how bright it is, from 0 to 1: 1 is the spinner's color, and
	// 0 has faded to [SpinnerStyles.Dim], such as the end of a trail.
	// Where colors can't be mixed, as with 16 colors, it's drawn in one of
	// three steps: bold, plain and dim.
	Lit float64
}

// NewSpin returns a spin of frames, each shown for every, its cells fully
// lit. Each frame is split into its graphemes, and those narrower than the
// widest frame are padded with spaces after them:
//
//	feedback.NewSpin(100*time.Millisecond, "◐", "◓", "◑", "◒")
func NewSpin(every time.Duration, frames ...string) Spin {
	sp := Spin{Every: every, Frames: make([][]Cell, len(frames))}
	widest := 0
	for _, f := range frames {
		widest = max(widest, ansi.StringWidth(f))
	}
	for i, f := range frames {
		var cells []Cell
		for g := range graphemes(f) {
			cells = append(cells, Cell{Glyph: g, Lit: 1})
		}
		for range widest - ansi.StringWidth(frames[i]) {
			cells = append(cells, Cell{Glyph: " ", Lit: 1})
		}
		sp.Frames[i] = cells
	}
	return sp
}

// graphemes yields s's graphemes, each with how many cells wide it is.
func graphemes(s string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for s != "" {
			g, w := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
			if g == "" || !yield(g, w) {
				return
			}
			s = s[len(g):]
		}
	}
}

// Len returns how many frames it has.
func (sp Spin) Len() int { return len(sp.Frames) }

// Width returns how many cells wide its frames are: the widest of them.
func (sp Spin) Width() int {
	w := 0
	for _, f := range sp.Frames {
		n := 0
		for _, c := range f {
			n += ansi.StringWidth(c.Glyph)
		}
		w = max(w, n)
	}
	return w
}

// Period returns how long it takes to show every frame once.
func (sp Spin) Period() time.Duration { return sp.Every * time.Duration(len(sp.Frames)) }

// Index returns which frame shows once it has spun for d, looping back to
// the first after the last.
func (sp Spin) Index(d time.Duration) int {
	if len(sp.Frames) == 0 || sp.Every <= 0 || d <= 0 {
		return 0
	}
	return int((d / sp.Every) % time.Duration(len(sp.Frames)))
}

// Frame returns frame i, looping back to the first after the last, or nil
// for a spin without frames.
func (sp Spin) Frame(i int) []Cell {
	if len(sp.Frames) == 0 {
		return nil
	}
	i %= len(sp.Frames)
	if i < 0 {
		i += len(sp.Frames)
	}
	return sp.Frames[i]
}

// Text returns frame i's glyphs, unstyled, for drawing in a style of one's
// own, such as on a button's fill.
func (sp Spin) Text(i int) string {
	var sb strings.Builder
	for _, c := range sp.Frame(i) {
		sb.WriteString(c.Glyph)
	}
	return sb.String()
}

// lit returns sp with frame i's cells lit levels[i].
func lit(sp Spin, levels ...float64) Spin {
	for i, f := range sp.Frames {
		for j := range f {
			f[j].Lit = levels[i%len(levels)]
		}
	}
	return sp
}

// The spins of one cell, drawn from fonts most terminals have. Each is
// shown in its color, or along a gradient as time goes, as
// [SpinnerStyles.Gradient] colors it.
var (
	// Dots is a dot that runs around a braille cell: ⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏.
	Dots = NewSpin(80*time.Millisecond, "⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏")
	// Braille is a gap that runs around a full braille cell: ⣾ ⣽ ⣻ ⢿ ⡿ ⣟ ⣯ ⣷.
	Braille = NewSpin(80*time.Millisecond, "⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷")
	// Line is a line that turns, in plain ASCII: | / - \.
	Line = NewSpin(110*time.Millisecond, "|", "/", "-", `\`)
	// Arc is a quarter of a circle that runs around it: ◜ ◠ ◝ ◞ ◡ ◟.
	Arc = NewSpin(100*time.Millisecond, "◜", "◠", "◝", "◞", "◡", "◟")
	// Bounce is a dot that falls down a braille cell and comes back up:
	// ⠁ ⠂ ⠄ ⡀ ⠄ ⠂.
	Bounce = NewSpin(120*time.Millisecond, "⠁", "⠂", "⠄", "⡀", "⠄", "⠂")
	// Pulse is a dot that swells and brightens, then shrinks and fades:
	// · • ● •.
	Pulse = lit(NewSpin(150*time.Millisecond, "·", "•", "●", "•"), 0.3, 0.65, 1, 0.65)
	// Clock is a quarter of a circle that goes around like a clock's hand:
	// ◴ ◷ ◶ ◵.
	Clock = NewSpin(130*time.Millisecond, "◴", "◷", "◶", "◵")
	// Grow is a bar that rises and falls, brighter the taller it is:
	// ▁ ▂ ▃ ▄ ▅ ▆ ▇ █ ▇ ▆ ▅ ▄ ▃ ▂.
	Grow = lit(NewSpin(70*time.Millisecond, "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█", "▇", "▆", "▅", "▄", "▃", "▂"),
		0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1, 0.9, 0.8, 0.7, 0.6, 0.5, 0.4)
)

// The spins of more than one cell, which move across them.
var (
	// Meter is a meter of three cells that fills and empties: ▱▱▱ ▰▱▱
	// ▰▰▱ ▰▰▰ ▰▰▱ ▰▱▱.
	Meter = NewSpin(140*time.Millisecond, "▱▱▱", "▰▱▱", "▰▰▱", "▰▰▰", "▰▰▱", "▰▱▱")
	// Points is a dot that steps along three, lit, as the others fade:
	// ●∙∙ ∙●∙ ∙∙●.
	Points = points()
	// Orbit is a comet that circles a ring of braille two cells wide, its
	// tail fading behind it.
	Orbit = orbit()
)

// points is [Points]: a dot lit among dim ones, stepping along them.
func points() Spin {
	sp := Spin{Every: 160 * time.Millisecond, Frames: make([][]Cell, 3)}
	for i := range sp.Frames {
		f := make([]Cell, 3)
		for j := range f {
			f[j] = Cell{Glyph: "∙", Lit: 0.25}
		}
		f[i] = Cell{Glyph: "●", Lit: 1}
		sp.Frames[i] = f
	}
	return sp
}

// orbitPath is the ring of braille dots [Orbit] circles, clockwise from
// the top left, as a column of four dots across two cells and a row of
// four down them.
var orbitPath = [...][2]int{
	{0, 0},
	{1, 0},
	{2, 0},
	{3, 0},
	{3, 1},
	{3, 2},
	{3, 3},
	{2, 3},
	{1, 3},
	{0, 3},
	{0, 2},
	{0, 1},
}

// brailleBit is the bit of a braille cell's dot at x, y, x from 0 to 1 and
// y from 0 to 3.
var brailleBit = [2][4]rune{{0x01, 0x02, 0x04, 0x40}, {0x08, 0x10, 0x20, 0x80}}

// orbit is [Orbit]: a head and a tail of three dots on [orbitPath], each
// cell as lit as the brightest of its dots.
func orbit() Spin {
	const tail = 3
	n := len(orbitPath)
	sp := Spin{Every: 80 * time.Millisecond, Frames: make([][]Cell, n)}
	for i := range n {
		var bits [2]rune
		var lits [2]float64
		for k := range tail + 1 {
			p := orbitPath[(i-k+n)%n]
			c := p[0] / 2
			bits[c] |= brailleBit[p[0]%2][p[1]]
			lits[c] = max(lits[c], 1-float64(k)/float64(tail+1))
		}
		f := make([]Cell, 2)
		for c := range f {
			f[c] = Cell{Glyph: string(0x2800 + bits[c]), Lit: lits[c]}
		}
		sp.Frames[i] = f
	}
	return sp
}

// Scanner returns a spin width cells wide, of a light that sweeps back and
// forth along a track of dots, a fading trail behind it: ··•●····. It's at
// least two cells wide.
func Scanner(width int) Spin {
	const trail = 3
	w := max(width, 2)
	n := 2 * (w - 1)
	sp := Spin{Every: 70 * time.Millisecond, Frames: make([][]Cell, n)}
	for i := range n {
		at, dir := i, 1
		if i >= w {
			at, dir = n-i, -1
		}
		f := make([]Cell, w)
		for x := range f {
			f[x] = Cell{Glyph: "·", Lit: 0}
		}
		for k := trail; k >= 1; k-- {
			if x := at - dir*k; x >= 0 && x < w {
				f[x] = Cell{Glyph: "•", Lit: 1 - float64(k)/float64(trail+1)}
			}
		}
		f[at] = Cell{Glyph: "●", Lit: 1}
		sp.Frames[i] = f
	}
	return sp
}

// waveBars are the bars of [Wave], from lowest to highest.
var waveBars = [...]string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

// Wave returns a spin width cells wide, of bars that rise and fall in a
// wave that travels along them, as a level meter does, each brighter the
// taller it is: ▂▄▆█▆▄▂▁. It's at least one cell wide.
func Wave(width int) Spin {
	const n, length = 16, 8.0 // frames, and cells in one wavelength
	w := max(width, 1)
	sp := Spin{Every: 70 * time.Millisecond, Frames: make([][]Cell, n)}
	for i := range n {
		f := make([]Cell, w)
		for x := range f {
			h := (math.Sin(2*math.Pi*(float64(i)/n-float64(x)/length)) + 1) / 2
			bar := int(math.Round(h * float64(len(waveBars)-1)))
			f[x] = Cell{Glyph: waveBars[bar], Lit: 0.3 + 0.7*h}
		}
		sp.Frames[i] = f
	}
	return sp
}

// Scramble returns a spin width cells wide, of braille that changes at
// random, each cell its own, and twinkles: a cell's light changes with it.
// Given a [SpinnerStyles.Gradient] that flows, it reads as static on a
// screen tuned between colors. It's at least one cell wide, and the same
// each time, so a test can draw it.
func Scramble(width int) Spin {
	var braille []string
	// Any braille but the blank one.
	for r := rune(0x2801); r <= 0x28ff; r++ {
		braille = append(braille, string(r))
	}
	return scramble(width, braille)
}

// ScrambleOf returns a spin like [Scramble], of glyphs in place of braille:
// such as hex digits, for something being worked out, "01" for bits, or
// "▖▗▘▝▚▞" for noise. Only its glyphs one cell wide are used; without any,
// it's [Scramble].
func ScrambleOf(width int, glyphs string) Spin {
	var gs []string
	for g, gw := range graphemes(glyphs) {
		if gw == 1 && g != " " {
			gs = append(gs, g)
		}
	}
	if len(gs) == 0 {
		return Scramble(width)
	}
	return scramble(width, gs)
}

// scramble is a spin width cells wide, each cell one of glyphs, picked at
// random, as is its light, in each frame.
func scramble(width int, glyphs []string) Spin {
	const n = 32
	w := max(width, 1)
	sp := Spin{Every: 60 * time.Millisecond, Frames: make([][]Cell, n)}
	seed := uint32(0x9e3779b9)
	next := func() uint32 {
		// xorshift32: random enough to look it, and the same every time.
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return seed
	}
	for i := range n {
		f := make([]Cell, w)
		for x := range f {
			f[x] = Cell{
				Glyph: glyphs[next()%uint32(len(glyphs))], //nolint:gosec // a few glyphs.
				Lit:   0.4 + 0.6*float64(next()%1000)/999,
			}
		}
		sp.Frames[i] = f
	}
	return sp
}
