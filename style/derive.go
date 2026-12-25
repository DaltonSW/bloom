// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"image/color"
	"strconv"

	"github.com/charmbracelet/x/ansi"
)

// Slot is one of the terminal's 16 colors, as ANSI numbers them.
type Slot uint8

// Slots.
const (
	Black Slot = iota
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White
	BrightBlack
	BrightRed
	BrightGreen
	BrightYellow
	BrightBlue
	BrightMagenta
	BrightCyan
	BrightWhite
)

var slotNames = [...]string{
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white", "bright-black",
	"bright-red", "bright-green", "bright-yellow", "bright-blue", "bright-magenta",
	"bright-cyan", "bright-white",
}

// String returns the slot's name, such as "bright-black".
func (s Slot) String() string {
	if int(s) < len(slotNames) {
		return slotNames[s]
	}
	return "slot(" + strconv.Itoa(int(s)) + ")"
}

func (s Slot) normal() Slot { return s & 7 }
func (s Slot) bright() Slot { return s | 8 }

// Colors is what [Derive] works a palette out from: a background, its text,
// and the terminal's 16 colors, any of which may be unknown. They're the
// terminal's own, as it reports them, or a tint's, or a brand's.
type Colors struct {
	// Bg and Fg are the background and its text. Either nil leaves the
	// palette at the terminal's 16 colors, as nothing can be shaded from an
	// unknown background.
	Bg, Fg color.Color
	// ANSI is the 16 colors. An unknown one (nil) is drawn as the terminal's
	// own slot, and estimated where it has to be mixed, such as into a soft
	// fill.
	ANSI [16]color.Color
	// Primary and Secondary are the slots the [Primary] and [Secondary]
	// tones take. Black, the zero value, is the default: blue and magenta.
	Primary, Secondary Slot
	// Paint is whether the background is painted with Bg. Without it, the
	// page is left as the terminal's own, and only what's shaded off it is
	// painted.
	Paint bool
	// Flat draws every surface as the background, so lines set them apart
	// instead of shades.
	Flat bool
}

// Derive works out a palette from c, fitted to depth d. With no colors at
// all it's the terminal's own 16, which suit it whether it's dark or light:
//
//	p := style.Derive(style.Colors{}, style.Depth16)
//
// Given the background and text, as the terminal reports them with
// [tea.BackgroundColorMsg] and [tea.ForegroundColorMsg], surfaces are
// shaded off the background, in true color or 256, each layer at least as
// far off the one under it on a light page as on a dark one:
//
//	p := style.Derive(style.Colors{Bg: bg, Fg: fg}, style.DepthTrue)
//
// Text, marks and lines are kept readable against what they're drawn on,
// moving a color's lightness but keeping its hue. With 256 colors,
// neighboring shades are kept from snapping to the same color.
//
// [tea.BackgroundColorMsg]: https://pkg.go.dev/charm.land/bubbletea/v2#BackgroundColorMsg
// [tea.ForegroundColorMsg]: https://pkg.go.dev/charm.land/bubbletea/v2#ForegroundColorMsg
func Derive(c Colors, d Depth) Palette {
	var p Palette
	switch {
	case d >= DepthNone:
		p = basic(c, true)
	case d == Depth16 || c.Bg == nil || c.Fg == nil:
		p = basic(c, false)
	default:
		p = newDeriver(c, d).palette()
	}
	// Something selected on the selected row, such as a chosen tab in it,
	// takes the row's pressed shade: a step off the row, as bubbletint's
	// roles have it, where a selected row can't be selected again.
	p.SelectedRow.Selected = p.SelectedRow.Active
	return p
}

// Contrast floors, as WCAG contrast ratios, as bubbletint's roles keep them.
const (
	minFg     = 4.8  // body text, a little over AA, so muted text fits below it
	minText   = 4.5  // muted text: WCAG 2.2 AA
	minColor  = 3.5  // tones as text and marks
	minSubtle = 2.6  // hints, placeholders and disabled text
	minLine   = 1.45 // outlines and dividers
	minInset  = 1.1  // a well, just visible as its own area
	minStep   = 0.02 // how far a state moves to show, in OKLab
)

// The least each layer is shaded off the one under it, in OKLab, so a light
// theme's layers stand as far apart as a dark theme's do: a light page's
// shades are a smaller share of the way to its text.
const (
	minSurfaceStep = 0.022 // the surface off the background
	minRaisedStep  = 0.022 // raised off the surface
	minOverlayStep = 0.04  // the overlay off raised
)

// slotOf is the slot a tone takes, and false for [Neutral], which has none.
func (c Colors) slotOf(t Tone) (Slot, bool) {
	switch t {
	case Primary:
		if c.Primary != Black {
			return c.Primary, true
		}
		return Blue, true
	case Secondary:
		if c.Secondary != Black {
			return c.Secondary, true
		}
		return Magenta, true
	case Info:
		return Cyan, true
	case Success:
		return Green, true
	case Warning:
		return Yellow, true
	case Danger:
		return Red, true
	case Neutral:
	}
	return Black, false
}

// noColorAttr is what marks a tone where nothing is colored, so the louder
// tones still stand out.
var noColorAttr = [numTones]Attr{
	Neutral: Faint, Primary: Bold, Secondary: Italic, Warning: Bold, Danger: Bold | Italic,
}

// basic is the palette for the terminal's 16 colors, or, with mono, for
// none. Nothing is shaded: every layer is the terminal's background, so
// lines set surfaces apart, and attributes stand in for each state.
func basic(c Colors, mono bool) Palette {
	dark := c.Bg == nil || rgbOf(c.Bg).dark()
	p := Palette{Depth: Depth16, Dark: dark}
	if mono {
		p.Depth = DepthNone
	}
	// toneColor is a tone's slot, and the slot of its other brightness,
	// which its fill takes under the pointer; nil for none.
	toneColor := func(t Tone) (tc, other color.Color) {
		s, ok := c.slotOf(t)
		if !ok || mono {
			return nil, nil
		}
		// The normal slots are the ones a terminal's palette is made to read
		// on its background; the bright ones read better on a dark one we
		// know of.
		if c.Bg != nil && dark {
			s = s.bright()
		}
		return ansi.BasicColor(s), ansi.BasicColor(s ^ 8) //nolint:gosec // a slot is 0-15
	}
	var line color.Color = ansi.BrightBlack
	if mono {
		line = nil
	}
	g := Ground{
		Hover:         Swatch{Attr: Underline},
		Active:        Swatch{Attr: Underline | Bold},
		Selected:      Swatch{Attr: Reverse},
		SelectedHover: Swatch{Attr: Reverse | Bold},
		InsetFocus:    Swatch{Attr: pick(mono, Reverse, Bold)},
		Muted:         Swatch{Attr: Faint},
		Subtle:        Swatch{Color: line, Attr: pick(mono, Faint|Italic, 0)},
		Line:          Swatch{Color: line},
		OnControl:     Swatch{Attr: pick(mono, Underline, Reverse)},
	}
	// Pressed, a neutral control is the terminal's gray in reverse video,
	// as a toned one takes its other brightness.
	g.ControlHover, g.ControlActive = g.Hover, Swatch{}
	g.OnControlHover, g.OnControlActive = g.OnControl, Swatch{Color: line, Attr: Reverse}
	if mono {
		// With no color, it's underlined, so it differs from a toned one,
		// reversed; under the pointer it's reversed too, and pressed, bold.
		g.ControlHover, g.ControlActive = Swatch{Attr: Reverse}, Swatch{Attr: Reverse | Bold}
		g.OnControlActive = Swatch{}
	}
	for _, t := range Tones() {
		tc, other := toneColor(t)
		attr := Attr(0)
		if tc == nil {
			attr = noColorAttr[t]
		}
		onFill := Swatch{Color: tc, Attr: Reverse}
		if mono && t == Neutral {
			// Toned fills are reversed; a neutral one is underlined, so the
			// way out of a dialog still differs from the way on.
			onFill = Swatch{Attr: Underline | Bold}
		}
		ts := ToneSet{
			Text:         Swatch{Color: tc, Attr: attr},
			FillHover:    g.Hover,
			FillActive:   g.Active,
			OnFill:       onFill,
			OnFillHover:  onFill,
			OnFillActive: onFill,
			SoftHover:    g.Hover,
			SoftActive:   g.Active,
			OnSoft:       Swatch{Color: tc, Attr: Bold},
		}
		switch {
		case other != nil:
			// Under the pointer, the fill takes its color's other
			// brightness, which shows on any terminal's palette.
			ts.FillHover, ts.FillActive = Swatch{}, Swatch{}
			ts.OnFillHover, ts.OnFillActive = reversedStates(other)
		case mono && t != Neutral:
			// Pressed, a reversed fill turns back, underlined, as under the
			// pointer it's italic.
			ts.OnFillActive = Swatch{}
		}
		*g.Tone(t) = ts
	}
	g.OnInsetDanger = g.Danger.Text
	for _, l := range Layers() {
		*p.On(l) = g
	}
	// The selected row is reversed, and so is everything on it, so text
	// doesn't break the fill.
	sel := &p.SelectedRow
	for _, s := range sel.swatches() {
		s.Attr |= Reverse
	}
	// Pressed, a fill turns back, so it shows apart from under the pointer,
	// as it does on the page.
	sel.ControlActive, sel.OnControlActive = g.ControlActive, g.OnControlActive
	for _, t := range Tones() {
		sel.Tone(t).FillActive, sel.Tone(t).OnFillActive = g.Tone(t).FillActive, g.Tone(t).OnFillActive
	}
	if mono {
		// A neutral control reversed with the row is as it is under the
		// pointer on the page, so under the pointer here it turns back, and
		// pressed, it's only bold.
		sel.ControlHover, sel.OnControlHover = Swatch{}, Swatch{Attr: Underline}
		sel.ControlActive = Swatch{Attr: Bold}
	}
	return p
}

func pick[T any](cond bool, ifTrue, ifFalse T) T {
	if cond {
		return ifTrue
	}
	return ifFalse
}

// reference is an estimate of each slot, for mixing a slot the terminal
// hasn't reported into a shade: a soft fill only needs its hue roughly.
var reference = [16]rgb{
	{0.12, 0.12, 0.12},
	{0.80, 0.24, 0.26},
	{0.35, 0.68, 0.36},
	{0.84, 0.66, 0.26},
	{0.29, 0.50, 0.86},
	{0.69, 0.40, 0.80},
	{0.25, 0.66, 0.72},
	{0.80, 0.80, 0.80},
	{0.45, 0.45, 0.45},
	{0.94, 0.38, 0.40},
	{0.50, 0.82, 0.50},
	{0.95, 0.80, 0.42},
	{0.45, 0.64, 0.98},
	{0.82, 0.56, 0.94},
	{0.40, 0.82, 0.88},
	{0.98, 0.98, 0.98},
}

// toneSrc is a tone's color: c, to derive from, and, where the terminal
// didn't report it, slot, its own slot to draw it as.
type toneSrc struct {
	c    rgb
	slot color.Color // nil when c is the tone's real color
	// other is slot's other brightness, which its fill takes under the
	// pointer.
	other color.Color
	// fill and on are the tone's solid fill and its text, at rest, under the
	// pointer and pressed, which are the same on every ground.
	fill, on [3]Swatch
}

type deriver struct {
	c      Colors
	depth  Depth
	dark   bool
	bg, fg rgb // the page's background, and its text, kept readable on it
	span   float64
	tones  [numTones]toneSrc
}

func newDeriver(c Colors, d Depth) *deriver {
	bg := rgbOf(c.Bg)
	dr := &deriver{c: c, depth: d, dark: bg.dark(), bg: bg}
	dr.fg = rgbOf(c.Fg).guard(bg, minFg)
	dr.span = bg.distance(dr.fg)
	for _, t := range Tones() {
		src := dr.toneOf(t)
		if src.slot == nil {
			for i, c := range [3]rgb{src.c, dr.hover(src.c), dr.active(src.c)} {
				src.fill[i] = Swatch{Color: c.color()}
				src.on[i] = Swatch{Color: dr.textOn(c, minColor).color()}
			}
		}
		dr.tones[t] = src
	}
	return dr
}

// byDark is ifDark on a dark background, and ifLight on a light one.
func (d *deriver) byDark(ifDark, ifLight float64) float64 { return pick(d.dark, ifDark, ifLight) }

// toneOf works out a tone's color: its bright slot, unless that's gray, as
// some palettes' brights are, then its normal slot.
func (d *deriver) toneOf(t Tone) toneSrc {
	s, ok := d.c.slotOf(t)
	if !ok {
		return toneSrc{c: d.fg.mix(d.bg, 0.45).guard(d.bg, minColor)}
	}
	n, b := d.c.ANSI[s.normal()], d.c.ANSI[s.bright()]
	switch {
	case b != nil && (n == nil || rgbOf(b).chroma() >= 0.06):
		return toneSrc{c: rgbOf(b).guard(d.bg, minColor)}
	case n != nil:
		return toneSrc{c: rgbOf(n).guard(d.bg, minColor)}
	}
	return toneSrc{c: reference[s.normal()], slot: ansi.BasicColor(s.normal()), other: ansi.BasicColor(s.bright())} //nolint:gosec // a slot is 0-15
}

// apart keeps c from drawing as the same color as from, moving it further
// toward toward until it doesn't, as far as it can: with 256 colors, apart
// in the palette, and in true color, apart once rounded to 8 bits a channel,
// as a shade just off black can be.
func (d *deriver) apart(c, from, toward rgb) rgb {
	key := func(c rgb) color.Color { return c.color() }
	if d.depth == Depth256 {
		key = func(c rgb) color.Color { return index256(c) }
	}
	taken := key(from)
	if key(c) != taken {
		return c
	}
	for i := 1; i <= 50; i++ {
		if out := c.mix(toward, float64(i)/50); key(out) != taken {
			return out
		}
	}
	return c
}

// atLeast is t, a share of the way from c to the page's text, or more, to
// move c at least least in OKLab: a mix in OKLab moves c that share of the
// distance.
func (d *deriver) atLeast(c rgb, t, least float64) float64 {
	if dist := c.distance(d.fg); dist > 0 {
		return min(1, max(t, least/dist))
	}
	return t
}

// shade is base mixed t of the way toward toward, kept apart from base.
func (d *deriver) shade(base, toward rgb, t float64) rgb {
	return d.apart(base.mix(toward, t), base, toward)
}

// step moves c toward the page's text by amt of the way from the background
// to its text, so a step is as large on a tone as on the page. Where c is too
// near the text for a step past it, it steps toward the background instead.
func (d *deriver) step(c rgb, amt float64) (out, toward rgb) {
	toward = d.fg
	room := d.byDark(0.18, 0.14) * d.span
	if dist := c.distance(d.fg); dist < room && c.distance(d.bg) > dist {
		toward = d.bg
	}
	t := 0.0
	if dist := c.distance(toward); dist > 0 {
		t = min(1, amt*d.span/dist)
	}
	out = c.mix(toward, t)
	if out.distance(c) < minStep && toward != d.bg {
		out = c.mix(d.bg, t)
		toward = d.bg
	}
	return d.apart(out, c, toward), toward
}

// hover is c under the pointer: a step toward the text.
func (d *deriver) hover(c rgb) rgb {
	out, _ := d.step(c, d.byDark(0.1, 0.08))
	return out
}

// active is c pressed: a step past hover, the same way, kept apart from it.
func (d *deriver) active(c rgb) rgb {
	out, toward := d.step(c, d.byDark(0.18, 0.14))
	return d.apart(out, d.hover(c), toward)
}

// textOn is the text that reads on fill, kept to floor.
func (d *deriver) textOn(fill rgb, floor float64) rgb { return d.bestText(fill).guard(fill, floor) }

// bestText is whichever of the page's text and background reads better on
// fill.
func (d *deriver) bestText(fill rgb) rgb {
	if d.bg.contrast(fill) > d.fg.contrast(fill) {
		return d.bg
	}
	return d.fg
}

// selected is g tinted toward the primary tone, as far as text still reads
// on it, for a selected row.
func (d *deriver) selected(g rgb) rgb {
	accent, text := d.tones[Primary].c, d.bestText(g)
	floor := min(minText, text.contrast(g))
	amt := d.byDark(0.27, 0.2)
	sel := g.mix(accent, amt)
	for ; amt > 0 && text.contrast(sel) < floor; amt -= 0.02 {
		sel = g.mix(accent, max(amt, 0))
	}
	if sel.distance(g) < minStep {
		return d.active(g)
	}
	return d.apart(sel, g, accent)
}

// sunken is a well sunk into g: toward black on a dark ground, and toward
// the darker of the background and its text on a light one. A dark ground
// already near black rises toward the text instead, past a row's hover.
func (d *deriver) sunken(g rgb) rgb {
	if d.c.Flat {
		return g
	}
	if !g.dark() {
		darker := d.fg
		if d.bg.luminance() < darker.luminance() {
			darker = d.bg
		}
		in := g.mix(darker, 0.07)
		for amt := 0.08; amt < 0.3 && in.contrast(g) < minInset; amt += 0.01 {
			in = g.mix(darker, amt)
		}
		return d.apart(in, g, darker)
	}
	if in := g.mix(black, 0.32); in.contrast(g) >= minInset {
		return d.apart(in, g, black)
	}
	hover := d.hover(g)
	in := hover
	for amt := 0.1; amt < 0.4 && in.contrast(hover) < minInset; amt += 0.01 {
		in = g.mix(d.fg, amt)
	}
	return d.apart(in, g, d.fg)
}

// control is a neutral button on g: well clear of g, while its text reads.
func (d *deriver) control(g rgb) rgb {
	c, least := g.readable(d.fg, d.fg, d.byDark(0.22, 0.17), minText), g.mix(d.fg, 0.08)
	if c.contrast(g) < least.contrast(g) {
		c = least
	}
	return d.apart(c, g, d.fg)
}

func (d *deriver) palette() Palette {
	bg, fg := d.bg, d.fg
	surface, raised, overlay := bg, bg, bg
	if !d.c.Flat {
		surface = d.shade(bg, fg, d.atLeast(bg, d.byDark(0.05, 0.04), minSurfaceStep))
		// Raised is kept apart from the surface too, as a dialog can sit on
		// a panel.
		up := bg.distance(surface) + minRaisedStep
		raised = d.apart(d.shade(bg, fg, d.atLeast(bg, d.byDark(0.095, 0.065), up)), surface, fg)
		over := d.atLeast(raised, d.byDark(0.095, 0.065), minOverlayStep)
		overlay = d.apart(raised.readable(fg, fg, over, minColor), raised, fg)
	}
	p := Palette{
		Depth:       d.depth,
		Dark:        d.dark,
		Background:  d.ground(bg),
		Surface:     d.ground(surface),
		Raised:      d.ground(raised),
		Overlay:     d.ground(overlay),
		Inset:       d.ground(d.sunken(bg)),
		SelectedRow: d.ground(d.selected(bg)),
	}
	if !d.c.Paint {
		// The page is the terminal's own background, with its own text.
		p.Background.Fill, p.Background.Text = Swatch{}, Swatch{}
		// A layer drawn as the background, as with flat surfaces, is the
		// terminal's own too, so it reads as unshaded.
		// Its inset too, where the layer is: elsewhere, nil would take the
		// layer's own fill.
		for _, l := range Layers() {
			g := p.On(l)
			if g.Fill.Color != nil && !same(g.Fill.Color, bg.color()) {
				continue
			}
			g.Fill = Swatch{}
			if same(g.Inset.Color, bg.color()) {
				g.Inset = Swatch{}
			}
		}
	}
	if d.depth == Depth256 {
		p.each(func(s *Swatch) {
			if c, ok := s.Color.(color.RGBA); ok {
				s.Color = index256(rgbOf(c))
			}
		})
	}
	return p
}

// ground works out everything drawn on g.
func (d *deriver) ground(g rgb) Ground {
	text := d.bestText(g).guard(g, minFg)
	ctl := d.control(g)
	ctlHover, ctlActive := d.hover(ctl), d.active(ctl)
	inset := d.sunken(g)
	out := Ground{
		Fill:            Swatch{Color: g.color()},
		Hover:           Swatch{Color: d.hover(g).color()},
		Active:          Swatch{Color: d.active(g).color()},
		Selected:        Swatch{Color: d.selected(g).color()},
		SelectedHover:   Swatch{Color: d.hover(d.selected(g)).color()},
		Text:            Swatch{Color: text.color()},
		Muted:           Swatch{Color: text.mix(g, 0.36).guard(g, minText).color()},
		Subtle:          Swatch{Color: text.mix(g, 0.6).guard(g, minSubtle).color()},
		Line:            Swatch{Color: text.mix(g, 0.78).guard(g, minLine).color()},
		LineStrong:      Swatch{Color: text.mix(g, 0.5).color()},
		Control:         Swatch{Color: ctl.color()},
		ControlHover:    Swatch{Color: ctlHover.color()},
		ControlActive:   Swatch{Color: ctlActive.color()},
		OnControl:       Swatch{Color: d.textOn(ctl, minFg).color()},
		OnControlHover:  Swatch{Color: d.textOn(ctlHover, minFg).color()},
		OnControlActive: Swatch{Color: d.textOn(ctlActive, minFg).color()},
		Inset:           Swatch{Color: inset.color()},
		InsetFocus:      d.insetFocus(inset),
		OnInset:         Swatch{Color: d.textOn(inset, minFg).color()},
		OnInsetDanger:   Swatch{Color: d.tones[Danger].c.guard(inset, minColor).color()},
	}
	if src := d.tones[Danger]; src.slot != nil {
		out.OnInsetDanger = Swatch{Color: src.slot}
	}
	for _, t := range Tones() {
		*out.Tone(t) = d.toneSet(t, g)
	}
	return out
}

// insetFocus is the well of a field with focus, inset into a layer: the
// selected shade of the well, held back toward the well until the shade, as
// the terminal draws it, stands apart from the well, and keeps the field's
// text and an invalid value's danger text as readable as on the well, up to
// their floors; or the well, in bold, where no shade between them does.
func (d *deriver) insetFocus(inset rgb) Swatch {
	// final is c as it's drawn: in the 256-color palette, or rounded to 8
	// bits a channel.
	final := func(c rgb) rgb {
		if d.depth == Depth256 {
			return rgbOf(index256(c))
		}
		return rgbOf(c.color())
	}
	well := final(inset)
	type ink struct {
		c     rgb
		floor float64
	}
	text := final(d.textOn(inset, minFg))
	inks := []ink{{text, min(minFg, text.contrast(well))}}
	if src := d.tones[Danger]; src.slot == nil {
		danger := final(src.c.guard(inset, minColor))
		inks = append(inks, ink{danger, min(minColor, danger.contrast(well))})
	}
	sel := d.selected(inset)
	for k := 10; k > 0; k-- {
		focus := inset.mix(sel, float64(k)/10)
		drawn := final(focus)
		if same(drawn.color(), well.color()) {
			continue
		}
		reads := true
		for _, in := range inks {
			reads = reads && in.c.contrast(drawn) >= in.floor-1e-9
		}
		if reads {
			return Swatch{Color: focus.color()}
		}
	}
	return Swatch{Color: inset.color(), Attr: Bold}
}

// toneSet works out tone t drawn on g.
func (d *deriver) toneSet(t Tone, g rgb) ToneSet {
	src := d.tones[t]
	amt := d.byDark(0.17, 0.14)
	if t == Neutral || t == Primary || t == Secondary {
		amt = d.byDark(0.2, 0.16)
	}
	soft := d.shade(g, src.c, amt)
	ts := ToneSet{
		Soft:       Swatch{Color: soft.color()},
		SoftHover:  Swatch{Color: d.hover(soft).color()},
		SoftActive: Swatch{Color: d.active(soft).color()},
	}
	if src.slot != nil {
		// The terminal's own color, which can't be shaded or checked: the
		// fill is the slot reversed, so its text is the terminal's
		// background, and the fill's states are marked as with 16 colors.
		ts.Text = Swatch{Color: src.slot}
		// Under the pointer, it takes the slot's other brightness.
		ts.OnFill = Swatch{Color: src.slot, Attr: Reverse}
		ts.OnFillHover, ts.OnFillActive = reversedStates(src.other)
		ts.OnSoft = Swatch{Color: src.slot, Attr: Bold}
		return ts
	}
	ts.Text = Swatch{Color: src.c.guard(g, minColor).color()}
	ts.Fill, ts.FillHover, ts.FillActive = src.fill[0], src.fill[1], src.fill[2]
	ts.OnFill, ts.OnFillHover, ts.OnFillActive = src.on[0], src.on[1], src.on[2]
	ts.OnSoft = Swatch{Color: src.c.guard(soft, minColor).color()}
	return ts
}

// reversedStates is the text of a fill drawn in reverse video, under the
// pointer and pressed: the fill's color's other brightness, and pressed,
// underlined too. Underlined, reverse video is italic instead: see [Scope.Tone].
func reversedStates(other color.Color) (hover, active Swatch) {
	return Swatch{Color: other, Attr: Reverse}, Swatch{Color: other, Attr: Reverse | Underline}
}
