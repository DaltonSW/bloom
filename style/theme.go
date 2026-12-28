// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"sync"

	"bloomfx.dev/bloom/anim"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Theme is everything widgets draw with: a [Palette], fitted to the
// terminal, and the choices that go with it, such as which line to draw
// where shades can't show, and how much things move.
//
// A theme is an immutable value. An app holds the current one and makes a
// new one when the palette, a setting, or the terminal changes; widgets
// that follow it rebuild their styles from the new one, and nothing keeps a
// style from an old theme past the frame it drew. Use [Memo] to build a
// widget's styles once per theme.
//
// A theme is the [Scope] for its background, so its text styles are those of
// the page: t.Muted() is muted text on the page, and t.On(style.Raised).Muted()
// muted text on a dialog.
type Theme struct {
	Scope

	p   Palette
	set settings
}

// settings are a theme's choices besides its palette.
type settings struct {
	border lipgloss.Border
	motion anim.MotionLevel
}

// Option configures a [Theme], when it's made with [New].
type Option func(*settings)

// WithBorder sets the line drawn where shades can't show, such as around a
// dialog with 16 colors. It's [lipgloss.RoundedBorder] by default.
func WithBorder(b lipgloss.Border) Option { return func(s *settings) { s.border = b } }

// WithMotion sets how much the theme's transitions move: [anim.Reduced] only
// fades, and [anim.Off] turns them off. The program-wide level, from
// [anim.SetMotion], lowers it further. It's [anim.Full] by default.
func WithMotion(l anim.MotionLevel) Option { return func(s *settings) { s.motion = l } }

// New makes a theme of p.
//
// Something selected on the selected row, such as a chosen tab in it, would
// vanish into the row where p draws it as the row itself, as a palette
// scanned from bubbletint's roles does: there, it takes the row's pressed
// shade instead.
func New(p Palette, opts ...Option) *Theme {
	if sr := &p.SelectedRow; same(sr.Selected.Color, sr.Fill.Color) && sr.Selected.Attr == sr.Fill.Attr {
		sr.Selected = sr.Active
	}
	t := &Theme{p: p, set: settings{border: lipgloss.RoundedBorder()}}
	for _, o := range opts {
		o(&t.set)
	}
	t.Scope = Scope{t: t, l: Background}
	return t
}

var defaultTheme = sync.OnceValue(func() *Theme { return New(Derive(Colors{}, Depth16)) })

// Default is the theme widgets use until they're given one: the terminal's
// own 16 colors, which suit it whether it's dark or light, so widgets look
// native with no setup.
func Default() *Theme { return defaultTheme() }

// Terminal is the theme for a terminal that reported its colors: its
// background and text, from [tea.BackgroundColorMsg] and
// [tea.ForegroundColorMsg], and its color profile, from
// [tea.ColorProfileMsg]. Either color nil leaves it at the terminal's 16
// colors. The background is left as the terminal's own; only what's shaded
// off it is painted.
//
// [tea.BackgroundColorMsg]: https://pkg.go.dev/charm.land/bubbletea/v2#BackgroundColorMsg
// [tea.ForegroundColorMsg]: https://pkg.go.dev/charm.land/bubbletea/v2#ForegroundColorMsg
// [tea.ColorProfileMsg]: https://pkg.go.dev/charm.land/bubbletea/v2#ColorProfileMsg
func Terminal(c Colors, profile colorprofile.Profile, opts ...Option) *Theme {
	return New(Derive(c, DepthOf(profile)), opts...)
}

// DepthOf is the depth a color profile draws at. Unknown is taken as true
// color, as a terminal that doesn't say usually has it.
func DepthOf(p colorprofile.Profile) Depth {
	switch p {
	case colorprofile.ANSI256:
		return Depth256
	case colorprofile.ANSI:
		return Depth16
	case colorprofile.ASCII, colorprofile.NoTTY:
		return DepthNone
	case colorprofile.Unknown, colorprofile.TrueColor:
	}
	return DepthTrue
}

// Profile is the color profile that draws at d, for capping a renderer so
// colors mixed outside the theme, such as by effects, stay within it too.
func (d Depth) Profile() colorprofile.Profile {
	switch d {
	case Depth256:
		return colorprofile.ANSI256
	case Depth16:
		return colorprofile.ANSI
	case DepthNone:
		return colorprofile.ASCII
	case DepthTrue:
	}
	return colorprofile.TrueColor
}

// Palette returns a copy of the theme's palette, for drawing with a swatch
// directly.
func (t *Theme) Palette() Palette { return t.p }

// Depth returns the depth the palette is fitted to.
func (t *Theme) Depth() Depth { return t.p.Depth }

// Dark reports whether the background is dark.
func (t *Theme) Dark() bool { return t.p.Dark }

// Border returns the line drawn where shades can't show. See [Scope.Box].
func (t *Theme) Border() lipgloss.Border { return t.set.border }

// On returns the scope for drawing on layer l.
func (t *Theme) On(l Layer) Scope { return Scope{t: t, l: l} }

// Memo returns build, run once per theme: called with the theme it last
// ran with, it returns what it returned then. Build styles with it where
// they're made each time something is drawn, such as in a petal's StylesFunc,
// so following a theme costs nothing until it changes:
//
//	var listStyles = style.Memo(func(t *style.Theme) list.Styles {
//		st := list.DefaultStyles(t.Scope)
//		st.Rows.Gap = 1
//		return st
//	})
//
//	l := list.New(files).StylesFunc(func(sc style.Scope) list.Styles { return listStyles(sc.Theme()) })
//
// It's safe to call from more than one goroutine.
func Memo[T any](build func(*Theme) T) func(*Theme) T {
	var (
		mu   sync.Mutex
		last *Theme
		v    T
	)
	return func(t *Theme) T {
		mu.Lock()
		defer mu.Unlock()
		if t != last || last == nil {
			v, last = build(t), t
		}
		return v
	}
}
