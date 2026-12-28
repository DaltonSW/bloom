// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"slices"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/blend"
	"charm.land/lipgloss/v2"
)

// Styles is how a [Display] looks and moves. Get one from [DefaultStyles] or
// [StylesFor].
type Styles struct {
	// Fonts are the fonts the text may be shown in, in order of preference.
	// The first that fits is used, as with [TextNode.Font].
	Fonts []*Font
	// Paint colors the letters.
	Paint Paint
	// Plain draws the text when it can be shown in none of Fonts. If it's
	// bold, letters in a font of one row are bold too, because they'd
	// otherwise look like the text around them.
	Plain lipgloss.Style

	// Light is the light that moves over the letters while the display is
	// started, and Loop is how long it takes to go around once.
	//
	// Bright is what it turns a letter toward where there's more light, and
	// Dim where there's less. If Blend is set, it mixes their colors with the
	// letter's. Otherwise, a letter is drawn in Bright or Dim once it's
	// closer to that than to its own color. Only their color, bold and faint
	// are used.
	Light       Light
	Loop        time.Duration
	Bright, Dim lipgloss.Style
	Blend       bool

	// Reveal is the effects that [Display.Reveal] brings the letters in
	// with, over RevealTime. Spread and Order set how they're staggered, as
	// with [TextNode.Spread]. They don't apply to changes, which always run
	// from the last character to the first.
	Reveal     []fx.Effect
	RevealTime time.Duration
	Spread     float64
	Order      Order

	// Enter and Leave are the effects that characters come in and go out
	// with over ChangeTime, when [Display.To] changes the text. With a
	// ChangeTime of zero, the text just changes.
	Enter, Leave []fx.Effect
	ChangeTime   time.Duration

	// Motion is how much the display moves. With [anim.Reduced], letters
	// only fade in and out, and the light is still. With [anim.Off], nothing
	// moves.
	//
	// If the program's level, set with [anim.SetMotion], allows less motion,
	// that level applies instead.
	Motion anim.MotionLevel
}

// DefaultStyles returns the styles of the [Block] look in the
// [style.Primary] tone, for drawing on sc.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, Block) }

// StylesFor returns the styles of look in tones, for drawing on sc. With one
// tone, the letters are that color. With more, such as [style.Primary] and
// [style.Info], they're colored with a gradient of them (see [Tones]). With
// none, they're in [style.Primary].
//
// Letters drop in one after another when they're revealed. Characters that
// change roll over from the top, as on a clock. The light is [Steady]: see
// [Display.Light]. Where colors can't be mixed, for example with 16 colors,
// the light is drawn in steps, and without any color it's drawn with bold
// and faint text. A [Shine] then doesn't show on letters of one row, which are
// bold already.
func StylesFor(sc style.Scope, look Look, tones ...style.Tone) Styles {
	if len(tones) == 0 {
		tones = []style.Tone{style.Primary}
	}
	t := sc.Theme()
	s := Styles{
		Fonts:      look.Fonts(),
		Paint:      Tones(sc, tones...),
		Plain:      sc.ToneText(tones[0]).Bold(true),
		Loop:       2400 * time.Millisecond,
		Bright:     sc.Text().Bold(true),
		Dim:        sc.Subtle(),
		Reveal:     []fx.Effect{fx.Ease{Effect: fx.Slide{From: fx.Top}, Easing: anim.OutCubic}, fx.Fade{}},
		RevealTime: 900 * time.Millisecond,
		Spread:     0.6,
		Enter:      []fx.Effect{fx.Slide{From: fx.Top}, fx.Fade{}},
		Leave:      []fx.Effect{fx.Slide{From: fx.Bottom}, fx.Fade{}},
		ChangeTime: 400 * time.Millisecond,
		Motion:     t.MotionLevel(),
	}
	if !style.HasColor(s.Dim.GetForeground()) {
		s.Dim = s.Dim.Faint(true)
	}
	colors := append(blend.Tones(sc, tones), s.Bright.GetForeground(), s.Dim.GetForeground())
	s.Blend = t.Depth() <= style.Depth256 && blend.Mixable(colors...)
	return s
}

// level returns how much the display moves now.
func (s *Styles) level() anim.MotionLevel { return max(s.Motion, anim.Motion()) }

// allowed returns effects, or only a fade if any of them moves cells and level
// doesn't allow that.
func allowed(level anim.MotionLevel, effects []fx.Effect) []fx.Effect {
	if level == anim.Full {
		return effects
	}
	if slices.ContainsFunc(effects, fx.Moves) {
		return []fx.Effect{fx.Fade{}}
	}
	return effects
}
