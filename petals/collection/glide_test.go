// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// glider draws a collection whose highlight glides, by a clock that only the
// test moves.
type glider struct {
	*Model

	root *bloom.Root
	w, h int
	t    time.Time
}

// The colors of a glider's rows.
var (
	rowBg    = color.RGBA{A: 0xff}
	cursorBg = color.RGBA{R: 200, G: 200, B: 200, A: 0xff}
)

// glideStyles mixes from black to a gray, over 100ms.
func glideStyles() Styles {
	return Styles{
		Item:   lipgloss.NewStyle().Background(rowBg),
		Cursor: lipgloss.NewStyle().Background(cursorBg),
		Glide:  style.Transition{Duration: 100 * time.Millisecond, Ease: anim.Linear, Move: true},
	}
}

func newGlider(src Source, h int, st Styles) *glider {
	g := &glider{Model: New(src).Styles(st), root: bloom.New(), w: 20, h: h, t: time.Unix(1000, 0)}
	g.now = func() time.Time { return g.t }
	g.draw()
	return g
}

func (g *glider) draw() string { return g.root.Render(g.w, g.h, g.Model) }

// after moves the clock by d and returns how much of the highlight each row
// of the screen has, in tenths.
func (g *glider) after(d time.Duration) string {
	g.t = g.t.Add(d)
	out := g.draw()
	buf := uv.NewScreenBuffer(g.w, g.h)
	uv.NewStyledString(out).Draw(buf, buf.Bounds())
	var b strings.Builder
	for y := range g.h {
		var share float64
		if bg := buf.CellAt(g.w/2, y).Style.Bg; bg != nil {
			r, _, _, _ := bg.RGBA()
			share = float64(r>>8) / float64(cursorBg.R)
		}
		if n := int(math.Round(share * 10)); n == 10 {
			b.WriteByte('#')
		} else if n > 0 {
			b.WriteByte(byte('0' + n))
		} else {
			b.WriteByte('.')
		}
	}
	return b.String()
}

// want checks the rows' shares of the highlight once the clock has moved by d.
func (g *glider) want(t *testing.T, d time.Duration, want string) {
	t.Helper()
	if got := g.after(d); got != want {
		t.Errorf("%v later, the rows have %s of the highlight, want %s", d, got, want)
	}
}

func TestGlide(t *testing.T) {
	t.Parallel()

	g := newGlider(words(), 8, glideStyles())
	g.want(t, 0, "#.......")
	if g.MoveTo(1, 1) == nil {
		t.Fatal("the glide asked for no frames")
	}
	if r, _ := g.Cursor(); r.Key != "bravo" {
		t.Errorf("the cursor is on %s, want bravo at once", r.Key)
	}
	g.want(t, 0, "#.......")
	g.want(t, 30*time.Millisecond, "73......")
	g.want(t, 40*time.Millisecond, "37......")
	g.want(t, 30*time.Millisecond, ".#......")

	// It passes the rows between, and goes up as well.
	g.MoveTo(4, 1)
	g.want(t, 50*time.Millisecond, "..55....")
	g.want(t, 50*time.Millisecond, "....#...")
	g.MoveTo(2, -1)
	g.want(t, 75*time.Millisecond, "..55....")
	g.want(t, 25*time.Millisecond, "..#.....")
}

// TestGlideFromWhereItIs checks that a move during a glide carries on from
// where the highlight is, whichever way it goes.
func TestGlideFromWhereItIs(t *testing.T) {
	t.Parallel()

	g := newGlider(words(), 8, glideStyles())
	g.MoveTo(1, 1)
	g.want(t, 50*time.Millisecond, "55......")
	g.MoveTo(2, 1)
	g.want(t, 0, "55......")
	g.MoveTo(1, -1)
	g.want(t, 0, "55......")
	g.MoveTo(0, -1)
	g.want(t, 0, "55......")
	g.want(t, 100*time.Millisecond, "#.......")
}

// TestGlideHeldKey checks that the highlight stays within two rows of the
// cursor, however long a key repeats.
func TestGlideHeldKey(t *testing.T) {
	t.Parallel()

	st := glideStyles()
	st.Glide = style.Transition{Duration: 120 * time.Millisecond, Ease: anim.InOutQuad, Move: true}
	g := newGlider(Strings(make([]string, 60)...), 60, st)
	for range 50 {
		g.Step(1)
		g.t = g.t.Add(33 * time.Millisecond)
		if at, ok := g.glide.at(g.t); ok && float64(g.cur)-at >= 2 {
			t.Fatalf("the highlight is at %.2f with the cursor on %d", at, g.cur)
		}
	}
}

// TestGlideNot checks the moves that the highlight follows at once.
func TestGlideNot(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		do   func(g *glider)
		want string
	}{
		"without it set": {func(g *glider) {
			g.Styles(func() Styles { s := glideStyles(); s.Glide = style.Transition{}; return s }())
			g.draw()
			g.Step(1)
		}, ".#...."},
		"SetCursor":             {func(g *glider) { g.SetCursor("bravo") }, ".#...."},
		"more than half a page": {func(g *glider) { g.MoveTo(4, 1) }, "....#."},
		"scrolled to the row":   {func(g *glider) { g.MoveTo(7, -1) }, ".....#"},
		"a filter during it":    {func(g *glider) { g.Step(1); g.Filter("o") }, "#....."},
		"a filter before it":    {func(g *glider) { g.Filter("a"); g.MoveTo(1, 1) }, ".#...."},
		"new items during it":   {func(g *glider) { g.Step(1); g.SetSource(words()) }, ".#...."},
		"new items before it":   {func(g *glider) { g.SetSource(words()); g.Step(1) }, ".#...."},
		"scrolled during it":    {func(g *glider) { g.Step(1); g.sync(g.root.Frame()); g.scrollTo(1) }, "#....."},
		"SetCursor during it":   {func(g *glider) { g.Step(1); g.SetCursor("charlie"); g.draw(); g.SetCursor("bravo") }, ".#...."},
		"without a frame":       {func(g *glider) { g.root = bloom.New(); g.Step(1) }, ".#...."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newGlider(words(), 6, glideStyles())
			tt.do(g)
			g.want(t, 0, tt.want)
			g.want(t, 50*time.Millisecond, tt.want)
		})
	}
}

func TestGlideMotion(t *testing.T) { //nolint:paralleltest // it sets the program's motion.
	t.Cleanup(func() { anim.SetMotion(anim.Full) })
	for _, level := range []anim.MotionLevel{anim.Reduced, anim.Off} {
		anim.SetMotion(level)
		g := newGlider(words(), 6, glideStyles())
		if cmd := g.MoveTo(1, 1); len(msgs(cmd)) > 1 {
			t.Errorf("with motion %v, the move asked for frames", level)
		}
		g.want(t, 50*time.Millisecond, ".#....")
	}
}

// TestGlideWholeRows checks that a highlight whose colors can't be mixed goes
// from row to row.
func TestGlideWholeRows(t *testing.T) {
	t.Parallel()

	st := glideStyles()
	st.Cursor = lipgloss.NewStyle().Reverse(true)
	g := newGlider(words(), 8, st)
	reversed := func(d time.Duration) string {
		g.t = g.t.Add(d)
		buf := uv.NewScreenBuffer(g.w, g.h)
		uv.NewStyledString(g.draw()).Draw(buf, buf.Bounds())
		var b strings.Builder
		for y := range g.h {
			if buf.CellAt(10, y).Style.Attrs&uv.AttrReverse != 0 {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		return b.String()
	}
	g.MoveTo(1, 1)
	if got := reversed(0); got != ".#......" {
		t.Errorf("one row down, the highlight is on %s", got)
	}
	g.MoveTo(4, 1)
	for i, want := range []string{"..#.....", "...#....", "....#...", "....#..."} {
		if got := reversed(time.Duration(min(i, 1)) * 34 * time.Millisecond); got != want {
			t.Errorf("after %d steps, the highlight is on %s, want %s", i, got, want)
		}
	}
}

// TestGlideText checks that text both rows show stays, while what only the
// cursor's row shows fades in.
func TestGlideText(t *testing.T) {
	t.Parallel()

	st := glideStyles()
	st.Lead, st.LeadStyle = "▎", lipgloss.NewStyle().Foreground(color.RGBA{G: 0xff, A: 0xff})
	g := newGlider(Strings("alpha", "日本", "charlie"), 3, st)
	g.MoveTo(1, 1)
	g.t = g.t.Add(20 * time.Millisecond)
	buf := uv.NewScreenBuffer(g.w, g.h)
	uv.NewStyledString(g.draw()).Draw(buf, buf.Bounds())
	for y, want := range []string{"▎alpha", "▎日本", " charlie"} {
		var line strings.Builder
		for x := range g.w {
			if c := buf.CellAt(x, y); c != nil {
				line.WriteString(c.Content)
			}
		}
		if got := strings.TrimRight(line.String(), " "); got != want {
			t.Errorf("row %d is %q, want %q", y, got, want)
		}
	}
	from, to := buf.CellAt(0, 0).Style.Fg, buf.CellAt(0, 1).Style.Fg
	_, was, _, _ := from.RGBA()
	_, is, _, _ := to.RGBA()
	if was <= is {
		t.Errorf("a fifth of the way, the lead left is %v and the one gone to is %v", from, to)
	}
}

// TestGlideUnder checks that what's under the cursor's row keeps the look it
// has there during a glide.
func TestGlideUnder(t *testing.T) {
	t.Parallel()

	g := newGlider(words(), 6, glideStyles())
	g.RenderUnder(func(r Row) bloom.Child {
		if r.Cursor && r.Fill.GetBackground() != cursorBg {
			t.Errorf("the cursor's row %s has the fill %v", r.Key, r.Fill.GetBackground())
		}
		return nil
	})
	g.MoveTo(1, 1)
	g.after(20 * time.Millisecond)
	g.after(60 * time.Millisecond)
}

// TestGlideInput checks that the rows take clicks during a glide.
func TestGlideInput(t *testing.T) {
	t.Parallel()

	var got string
	g := newGlider(words(), 6, glideStyles())
	g.OnActivate(func(e Event) tea.Cmd { got = e.Key; return nil })
	g.MoveTo(1, 1)
	g.want(t, 50*time.Millisecond, "55....")
	g.root.Update(tea.MouseClickMsg{X: 3, Y: 0, Button: tea.MouseLeft})
	g.root.Update(tea.MouseReleaseMsg{X: 3, Y: 0, Button: tea.MouseLeft})
	if got != "alpha" {
		t.Errorf("a click on a row the highlight is leaving activated %q, want alpha", got)
	}
}

// TestGlidePassesInert checks that the highlight passes over a heading.
func TestGlidePassesInert(t *testing.T) {
	t.Parallel()

	g := newGlider(Items{{Text: "one"}, {Text: "group", Inert: true}, {Text: "two"}, {Text: "three"}}, 4, glideStyles())
	g.Step(1)
	g.want(t, 50*time.Millisecond, ".#..")
	g.want(t, 25*time.Millisecond, ".55.")
	g.want(t, 25*time.Millisecond, "..#.")
}

// TestGlideFrames checks that moves in quick succession don't ask for the
// same frames again.
func TestGlideFrames(t *testing.T) {
	t.Parallel()

	g := newGlider(words(), 8, glideStyles())
	count := func(cmd tea.Cmd) int {
		b, _ := cmd().(tea.BatchMsg)
		return len(b)
	}
	first := count(g.startGlideTo(1))
	g.t = g.t.Add(30 * time.Millisecond)
	second := count(g.startGlideTo(2))
	if first < 5 || second >= first || second == 0 {
		t.Errorf("the first move asked for %d frames, and one 30ms later for %d", first, second)
	}
}

// startGlideTo moves the cursor to row j and returns only the command for the
// glide's frames.
func (g *glider) startGlideTo(j int) tea.Cmd {
	from := g.cur
	g.place(j, 1)
	return g.startGlide(from)
}
