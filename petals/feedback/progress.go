// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"math"
	"strconv"
	"strings"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// Readout is what a [Progress] bar shows after it, beside the bar: any of
// [Percent], [Count], [Rate], [Elapsed] and [ETA], or'd together, in that
// order.
type Readout uint8

// Readouts.
const (
	// Percent is how much is done, such as " 62%". It reads 100% only once
	// all of it is.
	Percent Readout = 1 << iota
	// Count is how much is done of the total, such as "7/10", or
	// "4.2 MB/12 MB" in [Bytes]; while the total isn't known, how much is
	// done alone.
	Count
	// Rate is how fast it's going, such as "18 MB/s".
	Rate
	// Elapsed is the time spent since it started, such as "12s".
	Elapsed
	// ETA is the time left at its rate, such as "eta 7s", or "eta –" until
	// there's a rate to go by.
	ETA
)

var readoutNames = [...]string{"percent", "count", "rate", "elapsed", "eta"}

// String returns the readouts' names joined by "|", such as "percent|eta",
// or "none".
func (r Readout) String() string {
	if r == 0 {
		return "none"
	}
	var names []string
	for i, n := range readoutNames {
		if bit := Readout(1) << i; r&bit != 0 {
			names = append(names, n)
			r &^= bit
		}
	}
	if r != 0 { // bits that are no readout
		names = append(names, "readout("+strconv.Itoa(int(r))+")")
	}
	return strings.Join(names, "|")
}

// rateWindow is how far back the rate looks: a rate from longer ago than
// it counts for less than a third, and one without an update for longer
// fades.
const rateWindow = 3 * time.Second

// Progress is how far along something is: a bar, filled as much as is
// done, with readouts after it, such as the percent, the rate and the time
// left. Make one with [NewProgress].
//
//	████████▋░░░░░  62% 18 MB/s eta 7s
//
// It has no label of its own: put one beside it, in a row, as suits the
// layout, such as in a column of its own to line bars up. In a row, give
// the bar a Fill slot, as it fills the room it's given:
//
//	bloom.Row(bloom.Fixed(12, bloom.Text("Downloading").Truncate()), bloom.Fill(p)).Gap(1)
//
// While its total isn't known, a band of light sweeps across it, to say
// it's working. It takes no keys or focus. Pass it every message, as it
// springs to each new value, sweeps and glints, on its own messages. Start
// it for what moves with time: the sweep, the glint, and the time spent
// and left.
type Progress struct {
	beats

	styles   styled.Styles[ProgressStyles]
	look     progressLook
	width    int
	readouts Readout
	unit     func(float64) string

	total, value float64
	fill         anim.Value // the fill drawn, from 0 to 1, as it springs
	spring       [2]float64 // the frequency and damping fill was made with

	now     func() time.Time
	started time.Time
	ended   time.Time // once all of it was done
	rate    rateMeter
}

// NewProgress returns a progress bar of 0 done of a total of 1, so values
// are fractions until a total is set, with the default styles and the
// percent after it.
func NewProgress() *Progress {
	p := &Progress{
		total:    1,
		readouts: Percent,
		unit:     Number,
		now:      time.Now,
	}
	p.fill = anim.NewValue(0)
	p.look.bar = BlockBar
	p.styles = styled.New(p.look.styles)
	return p
}

// glintEvery is how long [Progress.Glint]'s band takes to come around.
const glintEvery = 2400 * time.Millisecond

// progressLook is what a bar's options say of how it looks.
type progressLook struct {
	bar                   Bar
	tones                 []style.Tone
	across, inside, glint bool
	warn, danger          float64
}

// styles returns the look's styles, for drawing on sc.
func (l *progressLook) styles(sc style.Scope) ProgressStyles {
	st := ProgressStylesFor(sc, l.bar, l.tones...)
	switch {
	case l.danger > 0:
		st.Color, st.TintPercent = Thresholds(sc, l.warn, l.danger), true
	case l.across && len(l.tones) > 1:
		st.Color = GradientAcross(toneColors(sc, l.tones)...)
	}
	st.Inside = l.inside
	if l.glint {
		st.Glint = glintEvery
	}
	return st
}

// Bar sets what the bar is drawn of: [BlockBar] unless it's set, or
// [LineBar], [SegmentBar], or one of the program's.
func (p *Progress) Bar(b Bar) *Progress { p.look.bar = b; return p.restyle() }

// Tone sets the tone what's done is in, or with more than one, the tones of a
// gradient along it: [style.Primary] unless it's set.
func (p *Progress) Tone(tones ...style.Tone) *Progress { p.look.tones = tones; return p.restyle() }

// Across sets whether the gradient of [Progress.Tone]'s tones spans the whole
// bar, rather than what's done, so the last of them shows only once all of it
// is, as on a gauge that runs from cool to hot.
func (p *Progress) Across(enabled bool) *Progress { p.look.across = enabled; return p.restyle() }

// Thresholds colors the bar and its percent by how much is done, for
// something filling up, such as a disk: in the success tone, then the warning
// tone from warn, and the danger tone from danger, as fractions from 0 to 1.
func (p *Progress) Thresholds(warn, danger float64) *Progress {
	p.look.warn, p.look.danger = warn, danger
	return p.restyle()
}

// Inside sets whether the percent, or the count, goes inside the bar, over
// its middle, rather than after it.
func (p *Progress) Inside(enabled bool) *Progress { p.look.inside = enabled; return p.restyle() }

// Glint sets whether a band of light passes over what's done every few
// seconds, while there's more to do, to say it's still working.
func (p *Progress) Glint(enabled bool) *Progress { p.look.glint = enabled; return p.restyle() }

func (p *Progress) restyle() *Progress { p.styles.Reset(); return p }

// Styles sets how the bar looks, whatever the theme, in place of those its
// other options make, such as [Progress.Bar] and [Progress.Tone].
func (p *Progress) Styles(st ProgressStyles) *Progress { p.styles.Set(st); return p }

// StylesFunc sets fn to give the styles each time the bar is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those its other options make, such as [Progress.Bar] and [Progress.Tone]. It
// runs each time, so styles that are slow to make are best kept until what
// they're made from changes.
func (p *Progress) StylesFunc(fn func(sc style.Scope) ProgressStyles) *Progress {
	p.styles.Func(fn)
	return p
}

func (p *Progress) st() ProgressStyles { return p.styles.Get() }

// Width sets how many cells wide the bar is, without its readouts. Zero, as it is by default, fills the room it's given.
func (p *Progress) Width(cells int) *Progress { p.width = max(cells, 0); return p }

// Readouts sets what's shown after the bar, such as [Percent] | [ETA], or
// 0 for nothing.
func (p *Progress) Readouts(r Readout) *Progress { p.readouts = r; return p }

// Unit sets how amounts are written, in the count and the rate, such as
// [Bytes]. It's [Number] by default.
func (p *Progress) Unit(fn func(float64) string) *Progress {
	if fn == nil {
		fn = Number
	}
	p.unit = fn
	return p
}

// Metronome has the bar move on m's beats, which it shares with the
// spinners and bars given m, rather than with the rest of the program's.
// Nil goes back to sharing those. Set it before the bar starts.
func (p *Progress) Metronome(m *Metronome) *Progress { p.setMetronome(m); return p }

// Total sets how much there is to do, such as a file's size in bytes, the
// fill jumping to how much of it is done. Zero or less is a total that
// isn't known: a band of light sweeps across the bar until there is one.
func (p *Progress) Total(n float64) *Progress {
	p.total = max(n, 0)
	if p.total > 0 {
		p.value = min(p.value, p.total)
	}
	p.fill.Set(p.Fraction())
	p.noteDone()
	return p
}

// Known reports whether the total is known.
func (p *Progress) Known() bool { return p.total > 0 }

// Start starts the clock, from no time spent, for what moves with it: the
// sweep, while the total isn't known, the glint, and the time spent and
// left. Return the command, which moves them.
func (p *Progress) Start() tea.Cmd {
	p.started, p.ended = p.now(), time.Time{}
	p.rate = rateMeter{}
	p.rate.add(p.started, p.value)
	p.noteDone()
	return p.wake()
}

// wake asks for a beat, if what it draws moves with time and none is on
// its way: as it starts, or once moving on starts its glint, or takes it
// back from all done.
func (p *Progress) wake() tea.Cmd {
	if st := p.st(); !p.ticking(&st) {
		return nil
	}
	return p.metronome().want()
}

// Set jumps to n done, of the total, without easing, such as to start
// over. Once it's started, move it with [Progress.To] or [Progress.Add]
// instead, whose command keeps what moves with time moving.
func (p *Progress) Set(n float64) *Progress {
	p.move(n)
	p.fill.Set(p.Fraction())
	return p
}

// To moves to n done, of the total, the fill springing there from where it
// is. Return the command, which moves it.
func (p *Progress) To(n float64) tea.Cmd {
	p.move(n)
	st := p.st()
	if st.Frequency <= 0 || motion(st.Motion) != anim.Full {
		p.fill.Set(p.Fraction())
		return p.wake()
	}
	if spring := [2]float64{st.Frequency, st.Damping}; spring != p.spring && !p.fill.Animating() {
		p.spring = spring
		p.fill = anim.NewValue(p.fill.Float(), anim.Spring(spring[0], spring[1]),
			anim.Clock(func() time.Time { return p.now() }))
	}
	return tea.Batch(p.fill.To(p.Fraction()), p.wake())
}

// Add moves on by n, as [Progress.To] does.
func (p *Progress) Add(n float64) tea.Cmd { return p.To(p.value + n) }

// move sets the value to n, at least 0, and no more than a total that's
// known, noting it for the rate.
func (p *Progress) move(n float64) {
	n = max(n, 0)
	if p.total > 0 {
		n = min(n, p.total)
	}
	p.value = n
	p.rate.add(p.now(), n)
	p.noteDone()
}

// noteDone notes when all of it was done, or that it no longer is.
func (p *Progress) noteDone() {
	switch {
	case !p.Done():
		p.ended = time.Time{}
	case p.ended.IsZero():
		p.ended = p.now()
	}
}

// Value returns how much is done.
func (p *Progress) Value() float64 { return p.value }

// Fraction returns how much is done, from 0 to 1, or 0 while the total
// isn't known.
func (p *Progress) Fraction() float64 {
	if p.total <= 0 {
		return 0
	}
	return min(max(p.value/p.total, 0), 1)
}

// Done reports whether all of it is done, of a total that's known.
func (p *Progress) Done() bool { return p.total > 0 && p.value >= p.total }

// Elapsed returns the time spent: since it started, or until all of it was
// done.
func (p *Progress) Elapsed() time.Duration {
	switch {
	case p.started.IsZero():
		return 0
	case !p.ended.IsZero():
		return max(p.ended.Sub(p.started), 0)
	}
	return p.now().Sub(p.started)
}

// Rate returns how much is done a second, of late, as it's moved on, and
// whether it knows yet. Its updates from the last few seconds count most,
// and once there are none for a while, it fades, as what it's waiting on
// may have stalled. Once all of it is done, it's the rate over the whole
// of it, from when it started.
func (p *Progress) Rate() (float64, bool) {
	if el := p.Elapsed(); p.Done() && el > 0 {
		return p.value / el.Seconds(), true
	}
	return p.rate.at(p.now())
}

// ETA returns the time left at its rate, and whether it knows: once it has
// a total, and a rate above zero. It's 0 once all of it is done.
func (p *Progress) ETA() (time.Duration, bool) {
	switch {
	case p.Done():
		return 0, true
	case p.total <= 0:
		return 0, false
	}
	r, ok := p.Rate()
	if !ok || r <= 0 {
		return 0, false
	}
	secs := (p.total - p.value) / r
	if secs > float64(math.MaxInt64/int64(time.Second)) {
		return 0, false
	}
	return time.Duration(secs * float64(time.Second)), true
}

// ticking reports whether what it draws changes with time, so it moves on
// beats: once started, and not done, while it sweeps or glints, or shows
// a time or a rate.
func (p *Progress) ticking(st *ProgressStyles) bool {
	if p.started.IsZero() || p.Done() {
		return false
	}
	return p.total <= 0 || p.readouts&(Rate|Elapsed|ETA) != 0 || p.glints(st)
}

// glints reports whether a glint passes over its fill: with full motion,
// once started, while there's a fill, and more to do.
func (p *Progress) glints(st *ProgressStyles) bool {
	return st.Glint > 0 && motion(st.Motion) == anim.Full && !p.started.IsZero() && p.Known() && !p.Done() &&
		p.value > 0
}

// Update handles the bar's own messages, reporting whether it used msg:
// the frames of its fill as it springs, and its beats. Pass it every
// message.
func (p *Progress) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg.(type) {
	case anim.FrameMsg:
		before, was := p.fill.Float(), p.fill.Animating()
		cmd := p.fill.Update(msg)
		return cmd, cmd != nil || was != p.fill.Animating() || before != p.fill.Float()
	case tea.FocusMsg, tea.BlurMsg:
		p.fill.Update(msg)
	}
	if st := p.st(); !p.beat(msg) || !p.ticking(&st) {
		return nil, false
	}
	return p.metronome().want(), true
}

// shown is the fraction the fill is drawn at, as it springs, from 0 to 1.
func (p *Progress) shown() float64 {
	return min(max(p.fill.Float(), 0), 1)
}

// rateMeter works out a rate from the values it's given over time, as a
// moving average weighted by time, so it reads the same however often
// it's given them.
type rateMeter struct {
	last  time.Time // the last value it took
	v     float64
	r     float64
	known bool
}

// add notes value v at now. One less than the last starts it over.
// Values closer together than a tenth of a second are taken together.
func (m *rateMeter) add(now time.Time, v float64) {
	if m.last.IsZero() || v < m.v {
		*m = rateMeter{last: now, v: v}
		return
	}
	dt := now.Sub(m.last)
	if dt < time.Second/10 {
		return
	}
	r := (v - m.v) / dt.Seconds()
	if m.known {
		a := 1 - math.Exp(-dt.Seconds()/rateWindow.Seconds())
		r = m.r + a*(r-m.r)
	}
	m.last, m.v, m.r, m.known = now, v, r, true
}

// at is the rate at now, which fades once it has had no value for longer
// than its window.
func (m *rateMeter) at(now time.Time) (float64, bool) {
	if !m.known {
		return 0, false
	}
	if quiet := now.Sub(m.last) - rateWindow; quiet > 0 {
		return m.r * math.Exp(-quiet.Seconds()/rateWindow.Seconds()), true
	}
	return m.r, true
}

// Number writes n as a count: whole, or to a tenth, such as "7" or
// "2.5", and in thousands, millions and so on from 10,000, such as "12k"
// or "1.4M".
func Number(n float64) string {
	if math.Abs(n) < 10_000 {
		return trimFloat(n)
	}
	return scaled(n, 1000, "", []string{"k", "M", "G", "T", "P", "E"})
}

// Bytes writes n bytes in decimal units, as downloads count them, such as
// "512 B", "18 MB" or "4.2 GB".
func Bytes(n float64) string {
	if math.Abs(n) < 1000 {
		return strconv.Itoa(int(math.Round(n))) + " B"
	}
	return scaled(n, 1000, " ", []string{"kB", "MB", "GB", "TB", "PB", "EB"})
}

// scaled writes n in the largest of units, each base times the last, it's
// at least one of, to a tenth below 10, and whole above, with sep between
// the number and the unit.
func scaled(n, base float64, sep string, units []string) string {
	u := -1
	for math.Abs(n) >= base && u < len(units)-1 {
		n /= base
		u++
	}
	if u < 0 {
		return trimFloat(n)
	}
	if math.Abs(n) >= 10 {
		return strconv.Itoa(int(math.Round(n))) + sep + units[u]
	}
	return trimFloat(n) + sep + units[u]
}

// trimFloat writes n to a tenth, without a trailing ".0".
func trimFloat(n float64) string {
	n = math.Round(n*10) / 10
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// formatETA writes the time left, d, as the time spent is written: "7s",
// "1m04s" or "1h02m", rounded up to the second, so it reads 0s only once
// it's done.
func formatETA(d time.Duration) string {
	return formatElapsed((d + time.Second - 1).Truncate(time.Second))
}
