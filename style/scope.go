// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Scope is a theme's styles for drawing on one layer: text that reads on a
// dialog, a button that stands off a menu. Get one with [Theme.On]; a
// [Theme] is the scope for its background.
//
// Text styles set no background, so what's drawn keeps the fill under it, as
// in bloom, where a box's fill shows under its children.
type Scope struct {
	t *Theme
	l Layer
}

// Theme returns the scope's theme.
func (s Scope) Theme() *Theme { return s.t }

// Layer returns the layer the scope draws on.
func (s Scope) Layer() Layer { return s.l }

func (s Scope) g() *Ground { return s.t.p.On(s.l) }

// Fill is the layer itself: its fill, with its text. On the background, it's
// the terminal's own unless the palette paints it.
func (s Scope) Fill() lipgloss.Style {
	g := s.g()
	return g.Text.fg(g.Fill.bg(lipgloss.NewStyle()))
}

// Text is body text.
func (s Scope) Text() lipgloss.Style { return s.g().Text.fg(lipgloss.NewStyle()) }

// Muted is secondary text that still reads as body text.
func (s Scope) Muted() lipgloss.Style { return s.g().Muted.fg(lipgloss.NewStyle()) }

// Subtle is hints, placeholders and disabled text.
func (s Scope) Subtle() lipgloss.Style { return s.g().Subtle.fg(lipgloss.NewStyle()) }

// Heading is a title: body text, in bold.
func (s Scope) Heading() lipgloss.Style { return s.Text().Bold(true) }

// Line is an outline or divider, as text, for drawing a rule. For a box's
// border, see [Scope.Box].
func (s Scope) Line() lipgloss.Style { return s.g().Line.fg(lipgloss.NewStyle()) }

// LineStrong is an emphasized line, or a scrollbar's thumb.
func (s Scope) LineStrong() lipgloss.Style { return s.g().LineStrong.fg(lipgloss.NewStyle()) }

// ToneText is tone t as text and marks, such as an error's message or a
// success check. [Neutral] is muted text.
func (s Scope) ToneText(t Tone) lipgloss.Style {
	if t == Neutral {
		return s.Muted()
	}
	return s.g().Tone(t).Text.fg(lipgloss.NewStyle())
}

// Shaded reports whether the layer shows apart from the background by its
// shade alone. Where it doesn't, as with 16 colors, flat surfaces, or for the
// background itself, a widget that needs it set apart draws a line, as
// [Scope.Box] does.
func (s Scope) Shaded() bool {
	if s.l == Background {
		return false
	}
	return !same(s.g().Fill.Color, s.t.p.Background.Fill.Color)
}

// SoftShaded reports whether tone t's soft fill, in state st, shows apart
// from the layer by its shade alone, as [Scope.Shaded] does for a layer.
// Where it doesn't, as with 16 colors or none, something drawn on the soft
// fill that must still read as one, such as a keycap or a tag, is marked
// another way.
func (s Scope) SoftShaded(t Tone, st State) bool {
	bg := s.Tone(t, Soft, st).GetBackground()
	if !HasColor(bg) {
		return false
	}
	return !same(bg, s.g().Fill.Color)
}

// Box is the layer as a box, such as a panel or a dialog: its fill, and a
// border that shows only where the shade can't, hidden but taking the same
// room where it can, so a box is the same size at any depth. The border is
// in the primary tone while focused, in danger while invalid, and quiet
// otherwise. The widget adds its own padding.
func (s Scope) Box(st State) lipgloss.Style {
	if s.Shaded() {
		g := s.g()
		return s.Fill().Border(lipgloss.HiddenBorder()).BorderBackground(g.Fill.Color)
	}
	return s.Frame(Neutral, st)
}

// Frame is the layer as a box whose line always shows, at any depth, in tone
// t: a dialog that warns, a toast that confirms, a window whose title sits
// on its line. A [Neutral] line is the quiet one, in the primary tone while
// focused; invalid, it's in danger whatever t is. For a box that draws its
// line only where the shade can't set it apart, see [Scope.Box].
func (s Scope) Frame(t Tone, st State) lipgloss.Style {
	g := s.g()
	line := g.Tone(t).Text.Color
	switch {
	case st.Has(Invalid):
		line = g.Danger.Text.Color
	case t == Neutral && st.Has(Focus):
		line = g.Primary.Text.Color
	case t == Neutral:
		line = g.Line.Color
	}
	box := s.Fill().Border(s.t.set.border)
	if line != nil {
		box = box.BorderForeground(line)
	}
	if g.Fill.Color != nil {
		box = box.BorderBackground(g.Fill.Color)
	}
	return box
}

// Filled is text style st drawn on the layer's fill, such as muted text that
// must paint its own cells: text styles set no background, so what's drawn
// keeps the fill under it, which a string rendered on its own doesn't have.
// st's own colors and attributes win.
func (s Scope) Filled(st lipgloss.Style) lipgloss.Style { return Onto(st, s.Fill()) }

// Onto is text style st drawn on fill, the style of what it's drawn on, such
// as a field or a selected row: st's colors and attributes, and fill's
// background and whatever else st doesn't set, but for padding and margins,
// which [lipgloss.Style.Inherit] leaves out. A placeholder in a field is
// Onto(sc.Subtle(), sc.Field(st)), not the other way around, which keeps the
// field's own text color.
func Onto(st, fill lipgloss.Style) lipgloss.Style { return st.Inherit(fill) }

// HasColor reports whether c is a color, rather than none: nil, or
// [lipgloss.NoColor], as a style with no background, or a role at a depth
// that has no color for it, gives. A widget that draws a fill checks it to
// fall back to reverse video, so the fill shows at any depth.
func HasColor(c color.Color) bool {
	if c == nil {
		return false
	}
	_, none := c.(lipgloss.NoColor)
	return !none
}

// Row is the fill of a list's row in state st: the selection, a row under
// the pointer, or one pressed. With [Focus], the list has focus: a list
// without it marks its selection quietly, with the hover shade, and with the
// pressed shade under the pointer. A selected row under the pointer, in a
// list with focus, takes the selection's own hover shade. Text on a selected
// row is drawn from [SelectedRow]'s scope.
func (s Scope) Row(st State) lipgloss.Style {
	g := s.g()
	base := lipgloss.NewStyle()
	switch {
	case st.Has(Disabled):
		return base
	case st.Has(Selected) && st.Has(Focus) && st.Has(Hover):
		return legible(g.SelectedHover.or(g.Selected).bg(base))
	case st.Has(Selected) && st.Has(Focus):
		return legible(g.Selected.bg(base))
	case st.Has(Active), st.Has(Selected) && st.Has(Hover):
		return legible(g.Active.bg(base))
	case st.Has(Selected), st.Has(Hover):
		return legible(g.Hover.bg(base))
	}
	return base
}

// Field is a text input in state st: inset into the layer, its text on the
// inset. Where the inset doesn't show, its text is underlined instead, so the
// field still reads as one. Focused, its well takes the focus shade, or
// where shades can't show, its text is bold, so focus shows with no border.
// Disabled, it isn't inset, and its text is subtle; invalid, its text is in
// the danger tone. A focused or invalid field sets its border's color too,
// for a field that draws one. For a placeholder, see [Onto].
func (s Scope) Field(st State) lipgloss.Style {
	g := s.g()
	field := lipgloss.NewStyle()
	if st.Has(Disabled) {
		return g.Subtle.fg(field)
	}
	text, line, well := g.OnInset, g.Line, g.Inset
	if st.Has(Focus) {
		line, well = g.Primary.Text, g.InsetFocus.or(g.Inset)
	}
	if st.Has(Invalid) {
		text, line = g.OnInsetDanger, g.Danger.Text
	}
	field = text.fg(well.bg(field))
	if same(g.Inset.Color, g.Fill.Color) {
		field = field.Underline(true)
	}
	if line.Color != nil {
		field = field.BorderForeground(line.Color)
	}
	return legible(field)
}

// Tone is the core of the style contract: a part in tone t, drawn as
// variant v, in state st. A button, a badge, a tab or an alert asks for one,
// and any palette restyles them all at once.
//
//	save := t.Tone(style.Primary, style.Solid, style.Idle)
//	saveHover := t.Tone(style.Primary, style.Solid, style.Hover)
//	remove := t.On(style.Raised).Tone(style.Danger, style.Soft, style.Focus)
//
// The states show as:
//
//   - [Hover] and [Active]: a solid or soft fill steps toward the text, an
//     outline or ghost takes the layer's hover or pressed shade, and a link
//     turns bold.
//   - [Selected]: as pressed, or for an outline or ghost, the layer's
//     selected shade.
//   - [Focus]: underlined, or italic where it's underlined or reversed
//     already, or where it's italic too, underlined in place of its reverse
//     video, or the other way around, so it shows on top of any other state. An outline is bold too, and a neutral
//     one's line takes the primary tone.
//   - [Disabled]: subtle text, on the soft fill for solid and soft. It wins
//     over the other states.
//   - [Invalid]: the [Danger] tone, whatever t is.
//
// Below 256 colors, a solid fill is the terminal's own color in reverse
// video, which takes its other brightness under the pointer, and the
// palette's attributes stand in where a fill can't change: hover underlines,
// and pressed is bold too. A reversed style is never underlined, as Lip Gloss
// leaves the spaces of underlined text unreversed: it's italic instead. An
// outline sets its line's color; the widget decides whether to draw one,
// with [lipgloss.Style.Border].
func (s Scope) Tone(t Tone, v Variant, st State) lipgloss.Style {
	if st.Has(Invalid) {
		t = Danger
	}
	var out lipgloss.Style
	switch {
	case st.Has(Disabled):
		return legible(s.disabled(t, v))
	case v == Solid:
		out = s.solid(t, st)
	case v == Soft:
		out = s.soft(t, st)
	case v == Outline, v == Ghost:
		out = s.lined(t, v, st)
	case v == Link:
		out = s.link(t, st)
	}
	out = legible(out)
	if st.Has(Focus) {
		out = Focused(out)
	}
	return out
}

// Focused is st with the keyboard's focus, as [Scope.Tone] shows it:
// underlined, or italic where it's underlined or reversed already, or where
// it's italic too, underlined in place of its reverse video, or the other
// way around. Swapping, rather than only turning reverse off, keeps a state
// carried by reverse, such as a selection with no color, from looking idle.
// It never leaves st both reversed and underlined. A widget that builds a
// focused part from its own styles, such as a label on a fill, marks it
// with Focused, so focus looks the same in every widget.
func Focused(st lipgloss.Style) lipgloss.Style {
	st = legible(st)
	switch {
	case !st.GetUnderline() && !st.GetReverse():
		return st.Underline(true)
	case !st.GetItalic():
		return st.Italic(true)
	}
	rev := st.GetReverse()
	return st.Reverse(!rev).Underline(rev)
}

// legible is st, italic rather than underlined where it's in reverse video:
// Lip Gloss draws the spaces of underlined text without reverse video, which
// leaves holes in a reversed fill, as a button's padding.
//
// TODO: delete legible, and let [Focused] underline reversed styles, once a
// Lip Gloss release includes https://github.com/charmbracelet/lipgloss/pull/795,
// which keeps reverse video on underlined spaces.
func legible(st lipgloss.Style) lipgloss.Style {
	if st.GetReverse() && st.GetUnderline() {
		return st.Underline(false).Italic(true)
	}
	return st
}

// pressed reports whether st shows as pressed: active, or selected.
func pressed(st State) bool { return st.Has(Active) || st.Has(Selected) }

// disabled is tone t in variant v that can't be used: subtle text, on the
// soft fill for a fill, and in a quiet line for an outline.
func (s Scope) disabled(t Tone, v Variant) lipgloss.Style {
	g := s.g()
	base := lipgloss.NewStyle()
	switch v {
	case Solid, Soft:
		return g.Subtle.fg(g.Tone(t).Soft.bg(base))
	case Outline:
		out := g.Subtle.fg(base)
		if g.Line.Color != nil {
			out = out.BorderForeground(g.Line.Color)
		}
		return out
	case Ghost, Link:
	}
	return g.Subtle.fg(base)
}

// solid is tone t filled, or for [Neutral], a control.
func (s Scope) solid(t Tone, st State) lipgloss.Style {
	g, ts := s.g(), s.g().Tone(t)
	fill, on := [3]Swatch{ts.Fill, ts.FillHover, ts.FillActive}, [3]Swatch{ts.OnFill, ts.OnFillHover, ts.OnFillActive}
	if t == Neutral {
		fill = [3]Swatch{g.Control, g.ControlHover, g.ControlActive}
		on = [3]Swatch{g.OnControl, g.OnControlHover, g.OnControlActive}
	}
	i := 0
	switch {
	case pressed(st):
		i = 2
	case st.Has(Hover):
		i = 1
	}
	return on[i].fg(fill[i].bg(lipgloss.NewStyle())).Bold(true)
}

// soft is tone t on its soft fill.
func (s Scope) soft(t Tone, st State) lipgloss.Style {
	ts := s.g().Tone(t)
	fill := ts.Soft
	switch {
	case pressed(st):
		fill = ts.SoftActive
	case st.Has(Hover):
		fill = ts.SoftHover
	}
	return ts.OnSoft.fg(fill.bg(lipgloss.NewStyle())).Bold(true)
}

// lined is tone t as text, in an outline's line or a ghost's none, on the
// layer's shade for the state.
func (s Scope) lined(t Tone, v Variant, st State) lipgloss.Style {
	g, ts := s.g(), s.g().Tone(t)
	text, line := ts.Text, ts.Text
	if t == Neutral {
		text, line = g.Text, g.Line
		if st.Has(Hover) || pressed(st) {
			line = g.LineStrong
		}
	}
	out := text.fg(s.stateFill(lipgloss.NewStyle(), st))
	if v != Outline {
		return out
	}
	if st.Has(Focus) {
		line = pick(t == Neutral, g.Primary.Text, line)
		out = out.Bold(true)
	}
	if line.Color != nil {
		out = out.BorderForeground(line.Color)
	}
	return out
}

// link is tone t as underlined text: bold under the pointer or pressed.
func (s Scope) link(t Tone, st State) lipgloss.Style {
	text := s.g().Tone(t).Text
	if t == Neutral {
		text = s.g().Text
	}
	// The underline marks a link, so the attributes that stand in for its
	// color with none are left off, and hover's bold shows.
	out := Swatch{Color: text.Color}.fg(lipgloss.NewStyle()).Underline(true)
	if st.Has(Hover) || pressed(st) {
		out = out.Bold(true)
	}
	return out
}

// stateFill is st filled with the layer's shade for st: selected, pressed,
// or under the pointer, or nothing at rest.
func (s Scope) stateFill(st lipgloss.Style, state State) lipgloss.Style {
	g := s.g()
	switch {
	case state.Has(Selected):
		return g.Selected.bg(st)
	case state.Has(Active):
		return g.Active.bg(st)
	case state.Has(Hover):
		return g.Hover.bg(st)
	}
	return st
}
