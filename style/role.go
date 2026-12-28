// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"strconv"
	"strings"
)

// Tone is what something is about, such as danger, success, or the primary
// action. The tone picks the hue. Widgets ask for a tone, never for a color.
type Tone uint8

// Tones.
const (
	// Neutral says nothing about status. It suits a plain button or a
	// gray label.
	Neutral Tone = iota
	// Primary is the theme's own color. It marks focus, the current item,
	// and the main action.
	Primary
	// Secondary is a second color, for variety without meaning.
	Secondary
	// Info, Success, Warning and Danger show status.
	Info
	Success
	Warning
	Danger
)

const numTones = int(Danger) + 1

var toneNames = [numTones]string{"neutral", "primary", "secondary", "info", "success", "warning", "danger"}

// Tones returns every tone, from [Neutral] to [Danger].
func Tones() []Tone {
	out := make([]Tone, numTones)
	for i := range out {
		out[i] = Tone(i) //nolint:gosec // bounded by numTones
	}
	return out
}

// String returns the tone's name, such as "danger".
func (t Tone) String() string {
	if int(t) < numTones {
		return toneNames[t]
	}
	return "tone(" + strconv.Itoa(int(t)) + ")"
}

// Variant is how a tone is drawn. Every widget that shows a tone accepts a
// variant. A button, a badge and an alert in the same tone and variant
// therefore look like they belong together.
type Variant uint8

// Variants, loudest first.
const (
	// Solid is filled with the tone. Its text is a color readable on
	// that fill.
	Solid Variant = iota
	// Soft is filled with the tone faded into the layer it is drawn on. Its
	// text is in the tone.
	Soft
	// Outline is text in the tone, with a border in the tone. The style only
	// sets the border's color. The widget decides whether to draw a border.
	Outline
	// Ghost is text in the tone, with no fill until it is hovered
	// or pressed.
	Ghost
	// Link is underlined text in the tone.
	Link
)

const numVariants = int(Link) + 1

var variantNames = [numVariants]string{"solid", "soft", "outline", "ghost", "link"}

// Variants returns every variant, from [Solid] to [Link].
func Variants() []Variant {
	out := make([]Variant, numVariants)
	for i := range out {
		out[i] = Variant(i) //nolint:gosec // bounded by numVariants
	}
	return out
}

// String returns the variant's name, such as "soft".
func (v Variant) String() string {
	if int(v) < numVariants {
		return variantNames[v]
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

// State is what is happening to a part of a widget. States combine. For
// example, a selected row under the pointer is [Selected]|[Hover]. [Idle]
// means that no state applies.
type State uint8

// States.
const (
	// Idle is a part at rest.
	Idle State = 0
	// Hover is a part under the pointer.
	Hover State = 1 << (iota - 1)
	// Focus is a part that has the keyboard's focus. For a row, it means
	// that the row's list has focus. A list without focus marks its
	// selection less strongly.
	Focus
	// Active is a part being pressed.
	Active
	// Selected is the chosen part, such as a list's current row or the
	// active tab.
	Selected
	// Disabled is a part that can't be used. It wins over hover, active and
	// focus, which are then not shown.
	Disabled
	// Invalid is a part whose value isn't accepted. It is drawn in the
	// [Danger] tone.
	Invalid

	numStates = iota - 1
)

var stateNames = [numStates]string{"hover", "focus", "active", "selected", "disabled", "invalid"}

// States returns every state but [Idle], one bit each.
func States() []State {
	out := make([]State, numStates)
	for i := range out {
		out[i] = 1 << i
	}
	return out
}

// Has reports whether s includes every state in o.
func (s State) Has(o State) bool { return s&o == o }

// String returns the states' names joined by "|", such as "hover|selected".
// For no states, it returns "idle".
func (s State) String() string {
	if s == Idle {
		return "idle"
	}
	var b strings.Builder
	for i, n := range stateNames {
		if s&(1<<i) != 0 {
			if b.Len() > 0 {
				b.WriteByte('|')
			}
			b.WriteString(n)
		}
	}
	return b.String()
}

// Layer is what a part is drawn on. Surfaces stack by shade, from the
// background up: a bar, then a dialog, then a menu that floats over the
// dialog. An input is inset into whatever layer it is on. Where the terminal
// can't show the shades, lines set the layers apart instead
// (see [Scope.Shaded]).
type Layer uint8

// Layers.
const (
	// Background is the page itself.
	Background Layer = iota
	// Surface is a bar or side panel, one step off the background.
	Surface
	// Raised is a dialog or toast.
	Raised
	// Overlay is a menu, dropdown or tooltip, which can float over a dialog.
	Overlay
	// Inset is a sunken area, such as an input or a code block.
	Inset
	// SelectedRow is the page's selected row. Use it to draw what is on
	// that row.
	SelectedRow
)

const numLayers = int(SelectedRow) + 1

var layerNames = [numLayers]string{"background", "surface", "raised", "overlay", "inset", "selected-row"}

// Layers returns every layer, from [Background] to [SelectedRow].
func Layers() []Layer {
	out := make([]Layer, numLayers)
	for i := range out {
		out[i] = Layer(i) //nolint:gosec // bounded by numLayers
	}
	return out
}

// String returns the layer's name, such as "raised".
func (l Layer) String() string {
	if int(l) < numLayers {
		return layerNames[l]
	}
	return "layer(" + strconv.Itoa(int(l)) + ")"
}

// Depth is how many colors the terminal can draw. It decides how a palette
// is fitted, and what replaces the colors that can't be drawn.
type Depth uint8

// Depths, most colors first.
const (
	// DepthTrue draws colors exactly.
	DepthTrue Depth = iota
	// Depth256 snaps colors to the 256-color palette. Neighboring shades are
	// kept from becoming the same color.
	Depth256
	// Depth16 uses the terminal's own 16 colors. Shades can't be drawn, so
	// lines and attributes replace them.
	Depth16
	// DepthNone uses no color. Attributes such as bold, faint, underline and
	// reverse show state instead.
	DepthNone
)

var depthNames = [...]string{"truecolor", "256", "16", "none"}

// String returns the depth's name, such as "256".
func (d Depth) String() string {
	if int(d) < len(depthNames) {
		return depthNames[d]
	}
	return "depth(" + strconv.Itoa(int(d)) + ")"
}

// Attr is a set of text attributes. Where a color can't be drawn, an
// attribute stands in for it, so color is never the only signal.
//
// The bits match those of roles.Attr in bubbletint, so a palette mapped from
// there can use its values unchanged.
type Attr uint8

// Attributes.
const (
	Bold Attr = 1 << iota
	Faint
	Italic
	Underline
	Reverse
	Strikethrough
)

var attrNames = [...]string{"bold", "faint", "italic", "underline", "reverse", "strikethrough"}

// String returns the attributes' names joined by "|", or "none".
func (a Attr) String() string {
	if a == 0 {
		return "none"
	}
	var b strings.Builder
	for i, n := range attrNames {
		if a&(1<<i) != 0 {
			if b.Len() > 0 {
				b.WriteByte('|')
			}
			b.WriteString(n)
		}
	}
	return b.String()
}
