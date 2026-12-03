// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"github.com/charmbracelet/x/ansi"
)

// noColor is a scope without colors, so what's drawn is the glyphs alone.
func noColor() style.Scope { return style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope }

// clockedBar returns a bar in st, on a clock that stands still until the
// returned func moves it on, from onEveryPace.
func clockedBar(st ProgressStyles) (p *Progress, tick func(time.Duration)) {
	at := onEveryPace
	p = NewProgress().Styles(st)
	p.now = func() time.Time { return at }
	return p, func(d time.Duration) { at = at.Add(d) }
}

// ticks reports whether p moves on beats, in its own styles.
func (p *Progress) ticks() bool {
	st := p.st()
	return p.ticking(&st)
}

// barOf draws just p's bar, w cells wide, without its styles.
func barOf(p *Progress, w int) string {
	return line(p.Readouts(0).Width(w), w)
}

// The edge of a bar moves in steps as fine as its partial glyphs: eighths
// of a cell for blocks, halves for a line, and whole cells without any.
func TestProgressEdge(t *testing.T) {
	t.Parallel()

	whole := BlockBar
	whole.Partial = nil
	for _, tc := range []struct {
		bar  Bar
		f    float64
		want string
	}{
		{BlockBar, 0, "░░░░"},
		{BlockBar, 1.0 / 32, "▏░░░"},
		{BlockBar, 0.5, "██░░"},
		{BlockBar, 0.5 + 3.0/32, "██▍░"},
		{BlockBar, 0.999, "███▉"},
		{BlockBar, 1, "████"},
		{LineBar, 0.25, "━───"},
		{LineBar, 0.375, "━╾──"},
		{LineBar, 0.49, "━╾──"},
		{whole, 0.74, "██░░"},
	} {
		st := DefaultProgressStyles(noColor())
		st.Bar = tc.bar
		p, _ := clockedBar(st)
		if got := barOf(p.Set(tc.f), 4); got != tc.want {
			t.Errorf("%v at %v = %q, want %q", tc.bar.Full, tc.f, got, tc.want)
		}
	}
}

// A segmented bar has a segment for each step of a whole total, and is no
// wider than they are, or as many as fit, for a total that isn't whole, or
// doesn't fit.
func TestProgressSegments(t *testing.T) {
	t.Parallel()

	st := ProgressStylesFor(noColor(), SegmentBar)
	p, _ := clockedBar(st)
	p.Total(5).Set(3).Readouts(Count)
	if got := line(p, 30); got != "■ ■ ■ □ □ 3/5" {
		t.Errorf("5 steps = %q", got)
	}
	p.Total(1).Set(0.5).Readouts(0)
	if got := line(p, 9); got != "■ ■ □ □ □" {
		t.Errorf("as many as fit = %q", got)
	}
	p.Total(100).Set(50)
	if got := line(p, 9); got != "■ ■ □ □ □" {
		t.Errorf("more steps than fit = %q", got)
	}
}

// The percent reads 100% only once all of it is done, and is padded, as
// the count is, so what follows holds still.
func TestProgressReadouts(t *testing.T) {
	t.Parallel()

	p, tick := clockedBar(DefaultProgressStyles(noColor()))
	p.Total(10).Readouts(Percent | Count)
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{0, "   0%  0/10"},
		{0.5, "   5% 0.5/10"},
		{9.9, "  99% 9.9/10"},
		{10, " 100% 10/10"},
	} {
		if got := line(p.Set(tc.v), 30); !strings.HasSuffix(got, tc.want) {
			t.Errorf("at %v = %q, want it to end %q", tc.v, got, tc.want)
		}
	}
	// Whole, even where the fraction, times 100, falls just short.
	for _, v := range []float64{29, 57, 58} {
		if got, want := p.Total(100).Set(v).percent(), fmt.Sprintf("%4s", fmt.Sprintf("%.f%%", v)); got != want {
			t.Errorf("%v of 100 = %q", v, got)
		}
	}
	// A smaller total holds no more than it.
	p.Set(80).Total(10)
	if p.Value() != 10 {
		t.Errorf("a total under the value leaves %v", p.Value())
	}
	p.Total(10)

	// The rate and the times, once it's started.
	p.Set(0).Total(100).Readouts(Rate | Elapsed | ETA).Width(4)
	p.Start()
	if got := line(p, 40); got != "░░░░ –/s 0s eta –" {
		t.Errorf("before a rate = %q", got)
	}
	for range 4 {
		tick(time.Second)
		p.Add(10)
	}
	p.fill.Set(p.Fraction()) // as it springs
	if got := line(p, 40); got != "█▌░░ 10/s 4s eta 6s" {
		t.Errorf("with a rate = %q", got)
	}
	tick(time.Second)
	p.To(100)
	p.fill.Set(1) // as it springs
	if got := line(p, 40); !strings.HasPrefix(got, "████ ") || !strings.HasSuffix(got, " 5s eta 0s") {
		t.Errorf("done = %q", got)
	}
	tick(time.Minute)
	if got := line(p, 40); !strings.HasSuffix(got, " 5s eta 0s") {
		t.Errorf("its time stops once it's done: %q", got)
	}
}

// Drawn inside, the percent sits over the bar's middle, and isn't drawn
// again after it.
func TestProgressInside(t *testing.T) {
	t.Parallel()

	st := DefaultProgressStyles(noColor())
	st.Inside = true
	p, _ := clockedBar(st)
	if got := line(p.Set(0.5), 20); got != "████████50%░░░░░░░░░" {
		t.Errorf("inside = %q", got)
	}
	// Too narrow for it, it's drawn after the bar.
	if got := line(p.Width(2), 20); got != "█░  50%" {
		t.Errorf("too narrow = %q", got)
	}
	// A total set after the value moves the fill to match, at once.
	if got := line(p.Width(4).Total(2), 20); got != "25%░" || p.shown() != 0.25 {
		t.Errorf("with a total = %q, shown %v", got, p.shown())
	}
}

// As room runs short, the bar gives way, then the rate and the times, and
// the bar keeps a few cells.
func TestProgressNarrow(t *testing.T) {
	t.Parallel()

	p, _ := clockedBar(DefaultProgressStyles(noColor()))
	p.Set(0.5).Readouts(Percent | Elapsed)
	p.Start()
	for _, tc := range []struct {
		w    int
		want string
	}{
		{20, "██████░░░░░░  50% 0s"},
		{12, "██░░  50% 0s"},
		{9, "██░░  50%"},
	} {
		if got := line(p, tc.w); got != tc.want {
			t.Errorf("at %d = %q, want %q", tc.w, got, tc.want)
		}
	}
}

// The fill springs to a new value with full motion, and jumps to it
// without.
func TestProgressSpring(t *testing.T) {
	st := DefaultProgressStyles(noColor())
	p, tick := clockedBar(st)
	if cmd := p.To(0.5); cmd == nil {
		t.Fatal("To asked for no frame")
	}
	if p.shown() != 0 || !p.fill.Animating() {
		t.Fatalf("it jumped: shown %v", p.shown())
	}
	tick(50 * time.Millisecond)
	p.fill.Advance(p.now())
	if s := p.shown(); s <= 0 || s >= 0.5 {
		t.Errorf("partway, shown %v", s)
	}
	tick(2 * time.Second)
	p.fill.Advance(p.now())
	if p.shown() != 0.5 || p.fill.Animating() {
		t.Errorf("settled at %v, animating %v", p.shown(), p.fill.Animating())
	}
	if p.Fraction() != 0.5 {
		t.Errorf("Fraction() = %v", p.Fraction())
	}

	for _, level := range []anim.MotionLevel{anim.Reduced, anim.Off} {
		st.Motion = level
		q, _ := clockedBar(st)
		if cmd := q.To(0.7); cmd != nil || q.shown() != 0.7 {
			t.Errorf("motion %d: shown %v, asked for a frame %v", level, q.shown(), cmd != nil)
		}
	}
	st.Motion, st.Frequency = anim.Full, 0
	q, _ := clockedBar(st)
	if cmd := q.To(0.7); cmd != nil || q.shown() != 0.7 {
		t.Errorf("without a spring: shown %v", q.shown())
	}
}

// Its value stays within its total, and a total that isn't known sweeps.
func TestProgressValue(t *testing.T) {
	t.Parallel()

	p, _ := clockedBar(DefaultProgressStyles(noColor()))
	p.Total(10).Set(12)
	if p.Value() != 10 || !p.Done() || p.Fraction() != 1 {
		t.Errorf("past the total: %v done %v", p.Value(), p.Done())
	}
	p.Set(-3)
	if p.Value() != 0 || p.Done() {
		t.Errorf("below 0: %v", p.Value())
	}
	p.Total(0).Set(42)
	if p.Known() || p.Fraction() != 0 || p.Done() || p.Value() != 42 {
		t.Errorf("unknown total: known %v fraction %v", p.Known(), p.Fraction())
	}
	if _, ok := p.ETA(); ok {
		t.Error("an ETA without a total")
	}
	if got := line(p.Readouts(Count|Percent|ETA), 20); !strings.HasSuffix(got, " 42") {
		t.Errorf("unknown total = %q, want only the count", got)
	}
}

func TestRateMeter(t *testing.T) {
	t.Parallel()

	var m rateMeter
	at := onEveryPace
	if _, ok := m.at(at); ok {
		t.Fatal("a rate of nothing")
	}
	m.add(at, 0)
	// Steady, a second at a time, then a tenth of a second: the same.
	for i := range 5 {
		at = at.Add(time.Second)
		m.add(at, float64(10*(i+1)))
	}
	for i := range 10 {
		at = at.Add(time.Second / 10)
		m.add(at, 50+float64(i+1))
	}
	if r, ok := m.at(at); !ok || math.Abs(r-10) > 1e-6 {
		t.Errorf("steady rate = %v, want 10", r)
	}
	// Updates too close together are taken together.
	m.add(at.Add(time.Millisecond), 1000)
	if r, _ := m.at(at); math.Abs(r-10) > 1e-6 {
		t.Errorf("rate = %v, after an update too soon", r)
	}
	// It fades, once there are no updates for longer than its window.
	if r, _ := m.at(at.Add(rateWindow)); math.Abs(r-10) > 1e-6 {
		t.Errorf("faded too soon: %v", r)
	}
	if r, _ := m.at(at.Add(4 * rateWindow)); r > 1 {
		t.Errorf("didn't fade: %v", r)
	}
	// Going back starts it over.
	m.add(at.Add(time.Second), 0)
	if _, ok := m.at(at); ok {
		t.Error("a rate after starting over")
	}
}

func TestUnits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		fn   func(float64) string
		n    float64
		want string
	}{
		{Number, 7, "7"},
		{Number, 2.54, "2.5"},
		{Number, 9999, "9999"},
		{Number, 12_345, "12k"},
		{Number, 1_400_000, "1.4M"},
		{Bytes, 512, "512 B"},
		{Bytes, 1500, "1.5 kB"},
		{Bytes, 18_200_000, "18 MB"},
		{Bytes, 4.2e9, "4.2 GB"},
		{Bytes, 3e21, "3000 EB"},
	} {
		if got := tc.fn(tc.n); got != tc.want {
			t.Errorf("(%v) = %q, want %q", tc.n, got, tc.want)
		}
	}
	for _, tc := range []struct {
		d    time.Duration
		want string
	}{{0, "0s"}, {time.Millisecond, "1s"}, {7 * time.Second, "7s"}, {64*time.Second + 1, "1m05s"}} {
		if got := formatETA(tc.d); got != tc.want {
			t.Errorf("formatETA(%s) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestColorFuncs(t *testing.T) {
	t.Parallel()

	sc := truecolor()
	th := Thresholds(sc, 0.7, 0.9)
	for _, tc := range []struct {
		f    float64
		tone style.Tone
	}{{0, style.Success}, {0.69, style.Success}, {0.7, style.Warning}, {0.95, style.Danger}, {1, style.Danger}} {
		if got := th(tc.f, 0.1); !sameColor(got, sc.ToneText(tc.tone).GetForeground()) {
			t.Errorf("thresholds at %v, not in %s", tc.f, tc.tone)
		}
	}

	a, b := sc.ToneText(style.Primary).GetForeground(), sc.ToneText(style.Secondary).GetForeground()
	// Across what's done, the last color is at its edge, however much is.
	g := Gradient(a, b)
	if !sameColor(g(0.4, 0), a) || !sameColor(g(0.4, 0.4), b) || !sameColor(g(0, 0), a) {
		t.Error("a gradient across what's done doesn't end at its edge")
	}
	// Across the bar, each place keeps its color.
	across := GradientAcross(a, b)
	if !sameColor(across(0.4, 0.4), across(0.9, 0.4)) || sameColor(across(0.4, 0.4), b) || !sameColor(across(1, 1), b) {
		t.Error("a gradient across the bar moves with how much is done")
	}
	// Where colors can't be mixed, each place takes the nearest.
	sc16 := style.New(style.Derive(style.Colors{}, style.Depth16)).Scope
	a16, b16 := sc16.ToneText(style.Primary).GetForeground(), sc16.ToneText(style.Secondary).GetForeground()
	if g16 := Gradient(a16, b16); !sameColor(g16(1, 0.3), a16) || !sameColor(g16(1, 0.7), b16) {
		t.Error("16 colors are mixed")
	}
}

// Where colors can be mixed, a fill whose color changes along the bar is
// drawn in halves, two colors a cell, and one of one color in full blocks.
// A block bar's track is a fill, which the partial cell at the edge is
// drawn on.
func TestProgressHalves(t *testing.T) {
	t.Parallel()

	sc := truecolor()
	p, _ := clockedBar(ProgressStylesFor(sc, BlockBar, style.Primary, style.Secondary))
	if got := barOf(p.Set(0.5+1.0/32), 8); got != "▌▌▌▌▎" {
		t.Errorf("a gradient = %q", got)
	}
	st := DefaultProgressStyles(sc)
	if !st.TrackFill {
		t.Fatal("a block bar's track isn't a fill")
	}
	q, _ := clockedBar(st)
	out := bloom.Render(8, 1, q.Set(0.5+1.0/32).Readouts(0))
	if got := strings.TrimRight(ansi.Strip(out), " "); got != "████▎" {
		t.Errorf("one color = %q", got)
	}
	if !strings.Contains(out, "48;2") {
		t.Errorf("the track isn't filled: %q", out)
	}
	// Without it, the track is drawn of its glyph.
	st.TrackFill = false
	r, _ := clockedBar(st)
	if got := barOf(r.Set(0.5), 8); got != "████░░░░" {
		t.Errorf("without a track fill = %q", got)
	}
}

// TintPercent draws the percent in the fill's color at its edge.
func TestProgressTintPercent(t *testing.T) {
	t.Parallel()

	sc := truecolor()
	st := DefaultProgressStyles(sc)
	st.Color = Thresholds(sc, 0.7, 0.9)
	p, _ := clockedBar(st)
	plain := bloom.Render(20, 1, p.Set(0.95))
	st.TintPercent = true
	tinted := bloom.Render(20, 1, p.Styles(st))
	if plain == tinted {
		t.Error("the percent isn't tinted")
	}
	r, g, b, _ := sc.ToneText(style.Danger).GetForeground().RGBA()
	if want := fmt.Sprintf("38;2;%d;%d;%d;1m 95%%", r>>8, g>>8, b>>8); !strings.Contains(tinted, want) {
		t.Errorf("the percent isn't in the danger tone: %q", tinted)
	}
}

// A glint passes over the fill, from the left, while there's more to do,
// and with full motion only.
func TestProgressGlint(t *testing.T) {
	t.Parallel()

	st := DefaultProgressStyles(truecolor())
	st.Glint = 2 * time.Second
	p, tick := clockedBar(st)
	p.Set(0.8).Readouts(0)
	if p.ticks() {
		t.Error("it glints before it starts")
	}
	p.Start()
	if !p.ticks() {
		t.Fatal("a bar that glints asks for no beats")
	}
	var frames []string
	for range 4 {
		frames = append(frames, bloom.Render(20, 1, p))
		tick(st.Glint / 6)
	}
	if frames[0] == frames[1] || frames[1] == frames[2] {
		t.Error("the glint doesn't move")
	}
	if ansi.Strip(frames[1]) != ansi.Strip(frames[0]) {
		t.Error("the glint changes the glyphs, not their colors")
	}
	p.Set(1)
	if p.ticks() {
		t.Error("a bar that's done glints")
	}
	// Started with nothing done, it glints once it moves on.
	r, _ := clockedBar(st)
	if r.Readouts(0).Start() != nil {
		t.Error("it asks for beats with nothing to glint over")
	}
	r.To(0.3)
	if !r.metronome().armed() {
		t.Error("moving on doesn't start the glint")
	}
	st.Motion = anim.Reduced
	q, qtick := clockedBar(st)
	q.Set(0.8).Readouts(0).Start()
	a := bloom.Render(20, 1, q)
	qtick(st.Glint / 3)
	if q.ticks() || bloom.Render(20, 1, q) != a {
		t.Error("it glints with motion reduced")
	}
}

// While the total isn't known, a band sweeps across the bar from the left,
// once it's started; before, or with motion that isn't full, it stands in
// the middle.
func TestProgressSweep(t *testing.T) {
	t.Parallel()

	st := DefaultProgressStyles(noColor())
	p, tick := clockedBar(st)
	p.Total(0)
	still := barOf(p, 20)
	if still != "░░░░░░░██████░░░░░░░" {
		t.Errorf("before it starts = %q", still)
	}
	p.Start()
	at := []string{barOf(p, 20)}
	for range 3 {
		tick(st.Sweep / 4)
		at = append(at, barOf(p, 20))
	}
	if at[0] != strings.Repeat("░", 20) {
		t.Errorf("it starts from the left: %q", at[0])
	}
	for i := 1; i < len(at); i++ {
		if strings.Index(at[i], "█") <= strings.Index(at[i-1], "█") && i > 1 {
			t.Errorf("it doesn't move right: %q then %q", at[i-1], at[i])
		}
	}

	st.Motion = anim.Reduced
	q, qtick := clockedBar(st)
	q.Total(0).Start()
	a := barOf(q, 20)
	qtick(st.Sweep / 3)
	if b := barOf(q, 20); a != b || a != still {
		t.Errorf("with motion reduced, it moves: %q then %q", a, b)
	}
}

// It asks for beats only while what it draws moves with time.
func TestProgressBeats(t *testing.T) {
	t.Parallel()

	p, _ := clockedBar(DefaultProgressStyles(noColor()))
	if cmd := p.Start(); cmd != nil {
		t.Error("a bar showing only its percent asked for a beat")
	}
	p.Total(0)
	if cmd := p.Start(); cmd == nil {
		t.Fatal("a bar that sweeps asked for no beat")
	}
	m := p.metronome()
	cmd, used := p.Update(beatMsg{m: m, gen: m.gen})
	if !used || cmd == nil {
		t.Errorf("its beat: used %v, asked for another %v", used, cmd != nil)
	}
	p.Total(1).Set(1)
	if _, used = p.Update(beatMsg{m: m, gen: m.gen}); used {
		t.Error("a bar that's done used its beat")
	}

	// A frame of its fill, as it springs.
	q, _ := clockedBar(DefaultProgressStyles(noColor()))
	if _, used = q.Update(anim.FrameMsg{}); used {
		t.Error("used a frame that isn't its own")
	}
}

// Laid out, it draws one line, as wide as it's given.
func TestProgressRender(t *testing.T) {
	t.Parallel()

	p, _ := clockedBar(DefaultProgressStyles(noColor()))
	p.Set(0.25)
	out := bloom.Render(12, 1, p)
	if got := ansi.StringWidth(out); got != 12 {
		t.Errorf("width %d: %q", got, ansi.Strip(out))
	}
}
