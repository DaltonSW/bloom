// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"strconv"
	"time"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback"
	"charm.land/lipgloss/v2"
)

// Variant is how a toast is drawn: as a [Card], beside a [Bar], or as a
// [Pill].
type Variant uint8

// Variants.
const (
	// Card is a box in a line of its tone: the glyph and title, the detail
	// under them, then the actions and the countdown, a thin line that
	// empties as its time runs out.
	Card Variant = iota
	// Bar is a card without a line, set apart by a bar down its left edge
	// in its tone, on the raised layer's fill.
	Bar
	// Pill is one line, filled with its tone: the glyph, the title, the
	// detail and the actions' keys. Its fill is its countdown, draining
	// from its end as its time runs out, where the fill shows apart from
	// its tone's soft fill.
	Pill
)

var variantNames = [...]string{"card", "bar", "pill"}

// String returns the variant's name, such as "card".
func (v Variant) String() string {
	if int(v) < len(variantNames) {
		return variantNames[v]
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

// Look is how a toast of one tone is drawn.
type Look struct {
	// Box is the toast itself, around what's in it: its fill, its line and
	// its padding. Focused is the toast while it has the focus, which must
	// show apart from Box without color, such as by its line's weight. Each
	// should take the same room, so nothing moves as the focus does.
	Box, Focused lipgloss.Style
	// Glyph goes before the title, such as "✓", in Mark. A toast's own
	// [Toast.Glyph] is drawn in Mark too.
	Glyph string
	Mark  lipgloss.Style
	// Title is the toast's first line, and Detail its second.
	Title, Detail lipgloss.Style
	// Count is the number of times a toast was shown, such as "×3".
	Count lipgloss.Style
	// Close is the × that dismisses the toast, shown while it's under the
	// pointer or has the focus.
	Close lipgloss.Style
	// Countdown is the bar of a [Card] or [Bar] toast's time, which empties
	// as it runs out.
	Countdown feedback.ProgressStyles
	// Drained is the fill of the part of a [Pill] whose time has run out,
	// with its text. The pill drains only where its Box's fill shows apart
	// from it.
	Drained lipgloss.Style
	// Action is a toast's buttons.
	Action control.ButtonStyles
}

// Styles is how a [Stack]'s toasts are drawn, and how they come and go.
// Build them with [DefaultStyles] or [StylesFor].
type Styles struct {
	// Variant is how each toast is laid out.
	Variant Variant
	// Tones is the look of a toast in each tone. A tone without one takes
	// the [style.Neutral] look.
	Tones map[style.Tone]Look
	// Close is the glyph that dismisses a toast, such as "×". Empty is none:
	// [KeyMap] Dismiss still does.
	Close string
	// Spinner is how a [Loading] toast's glyph moves.
	Spinner feedback.SpinnerStyles
	// Countdown shows a toast's time running out: a [Card] or [Bar] toast's
	// bar, and a [Pill]'s draining fill.
	Countdown bool
	// Gap is the rows between toasts.
	Gap int
	// MinWidth and MaxWidth bound the stack's width: as wide as its widest
	// toast's title and detail, within them, and the screen.
	MinWidth, MaxWidth int
	// Enter is how a toast comes in, sliding from the edge it sits on, or
	// only fading where it may not move, and Leave how it goes, fading. The
	// zero value of either is at once. The toasts around it glide out of its
	// way, or into its place, over Enter.
	Enter, Leave style.Transition
}

// DefaultStyles returns t's styles for [Card] toasts.
func DefaultStyles(t *style.Theme) Styles { return StylesFor(t, Card) }

// StylesFor returns t's styles for toasts drawn as v, on the
// [style.Raised] layer, each tone marked with a glyph, so a toast reads
// without color:
//
//	neutral  •    primary   ◆    secondary  ◇
//	info     i    success   ✓    warning    !    danger  ✗
//
// A focused [Card] has a heavy line in the primary tone; a focused [Bar] a
// full bar in it; a focused [Pill] is underlined, as [style.Focused] marks
// focus. Toasts come in as the theme's [style.MotionToast], and go as its
// [style.MotionClose].
func StylesFor(t *style.Theme, v Variant) Styles {
	sc := t.On(style.Raised)
	s := Styles{
		Variant:   v,
		Tones:     make(map[style.Tone]Look, len(style.Tones())),
		Close:     "×",
		Spinner:   feedback.SpinnerStylesFor(sc, feedback.Dots, style.Primary),
		Countdown: true,
		Gap:       1,
		MinWidth:  28,
		MaxWidth:  56,
		Enter:     t.Motion(style.MotionToast),
		Leave:     t.Motion(style.MotionClose),
	}
	if v == Pill {
		s.Gap, s.MinWidth = 0, 0
	}
	for _, tone := range style.Tones() {
		s.Tones[tone] = lookFor(t, sc, v, tone)
	}
	return s
}

// glyphs are the tones' marks, by tone.
var glyphs = map[style.Tone]string{
	style.Neutral:   "•",
	style.Primary:   "◆",
	style.Secondary: "◇",
	style.Info:      "i",
	style.Success:   "✓",
	style.Warning:   "!",
	style.Danger:    "✗",
}

// lookFor returns the look of a toast in tone on sc, drawn as v.
func lookFor(t *style.Theme, sc style.Scope, v Variant, tone style.Tone) Look {
	l := Look{
		Glyph:     glyphs[tone],
		Mark:      sc.ToneText(tone).Bold(true),
		Title:     sc.Text().Bold(true),
		Detail:    sc.Muted(),
		Count:     sc.Subtle(),
		Close:     sc.Subtle(),
		Countdown: feedback.ProgressStylesFor(sc, feedback.LineBar, tone),
		Action:    control.ButtonStylesFor(sc, strong(tone), style.Soft),
	}
	if tone == style.Neutral {
		l.Mark = sc.Muted().Bold(true)
		l.Countdown = feedback.ProgressStylesFor(sc, feedback.LineBar, style.Primary)
	}
	// The countdown's bar never springs: it's set as its time runs out.
	l.Countdown.Frequency = 0
	switch v {
	case Card:
		l.Box = sc.Frame(tone, style.Idle).Padding(0, 1)
		l.Focused = sc.Frame(style.Neutral, style.Focus).Border(heavier(t.Border())).Padding(0, 1)
	case Bar:
		rail := lipgloss.Border{Left: "▎"}
		l.Box = sc.Fill().Border(rail, false, false, false, true).
			BorderForeground(sc.ToneText(tone).GetForeground()).
			BorderBackground(sc.Fill().GetBackground()).Padding(0, 1)
		l.Focused = l.Box.Border(lipgloss.Border{Left: "█"}, false, false, false, true).
			BorderForeground(sc.ToneText(style.Primary).GetForeground())
	case Pill:
		fill := sc.Tone(strong(tone), style.Solid, style.Idle)
		l.Box = fill.Padding(0, 1)
		l.Focused = style.Focused(fill).Padding(0, 1)
		// On the solid fill, the parts take its colors, and its reverse
		// video, where it's drawn with it, but for their weight.
		ink := style.Onto(lipgloss.NewStyle(), fill.UnsetBold())
		l.Mark, l.Title = ink.Bold(true), ink.Bold(true)
		l.Detail, l.Count, l.Close = ink, ink, ink
		l.Drained = sc.Tone(strong(tone), style.Soft, style.Idle)
		l.Action = control.ButtonStylesFor(sc, strong(tone), style.Soft)
	}
	return l
}

// strong is a toast's tone where it's drawn strongly, in its buttons and a
// [Pill]'s fill: its own, or the primary tone for a neutral toast, which
// would read as disabled.
func strong(t style.Tone) style.Tone {
	if t == style.Neutral {
		return style.Primary
	}
	return t
}

// heavier returns the heavy line of a box drawn with b, so focus shows by
// its weight without color: a thick line for a light or rounded one, and a
// double line for one that's thick already.
func heavier(b lipgloss.Border) lipgloss.Border {
	switch b.Top {
	case "━", "═":
		return lipgloss.DoubleBorder()
	}
	return lipgloss.ThickBorder()
}

// look returns the look of tone, or of [style.Neutral] for a tone without
// one.
func (s *Styles) look(t style.Tone) *Look {
	if l, ok := s.Tones[t]; ok {
		return &l
	}
	l := s.Tones[style.Neutral]
	return &l
}

// Durations is how long toasts show before they go on their own, by what
// they say: see [Stack.Durations]. Error and Action, left zero, are
// Default.
type Durations struct {
	// Default is a toast's, and Error one in the danger tone's.
	Default, Error time.Duration
	// Action is a toast with actions, so there's time to use them.
	Action time.Duration
}

// DefaultDurations returns 4 seconds, 8 for an error, and 10 for a toast
// with actions.
func DefaultDurations() Durations {
	return Durations{Default: 4 * time.Second, Error: 8 * time.Second, Action: 10 * time.Second}
}

// of returns how long t shows, by default.
func (d Durations) of(t *Toast) time.Duration {
	switch {
	case t.duration != 0:
		return t.duration
	case len(t.actions) > 0 && d.Action != 0:
		return d.Action
	case t.tone == style.Danger && d.Error != 0:
		return d.Error
	}
	return d.Default
}
