// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package style

import (
	"strconv"
	"strings"
)

// Tone is what something is about, which picks its hue: a danger button, a
// success badge, the primary action. Widgets ask for a tone, never a color.
type Tone uint8

// Tones.
const (
	// Neutral says nothing about status: a plain button, a gray label.
	Neutral Tone = iota
	// Primary is the theme's own color: focus, the current thing, the main
	// action.
	Primary
	// Secondary is a second color, for variety without meaning.
	Secondary
	// Info, Success, Warning and Danger are status.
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

// Variant is how a tone is drawn. Every widget that shows a tone takes one,
// so a button, a badge and an alert in the same tone and variant look like
// they belong together.
type Variant uint8

// Variants, loudest first.
const (
	// Solid is filled with the tone, with the text that reads on it.
	Solid Variant = iota
	// Soft is filled with the tone faded into what it's drawn on, with the
	// tone as text.
	Soft
	// Outline is the tone as text, inside a line in the tone. The style
	// sets the line's color; the widget chooses whether to draw one.
	Outline
	// Ghost is the tone as text, with no fill until it's hovered or
	// pressed.
	Ghost
	// Link is the tone as underlined text.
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

// State is what's happening to a part of a widget. States combine, such as
// a selected row under the pointer ([Selected]|[Hover]); [Idle] is none.
type State uint8

// States.
const (
	// Idle is a part at rest.
	Idle State = 0
	// Hover is a part under the pointer.
	Hover State = 1 << (iota - 1)
	// Focus is a part that has the keyboard's focus. For a row, it's
	// whether the list it's in has focus: an unfocused list marks its
	// selection quietly.
	Focus
	// Active is a part being pressed.
	Active
	// Selected is the chosen part, such as a list's current row or the
	// active tab.
	Selected
	// Disabled is a part that can't be used. It wins over hover, active
	// and focus, which don't show on it.
	Disabled
	// Invalid is a part whose value isn't accepted: it takes the [Danger]
	// tone.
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

// String returns the states' names joined by "|", such as "selected|hover",
// or "idle".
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

// Layer is what a part is drawn on. The surfaces stack by shade, from the
// background up: a bar, then a dialog, then a menu that floats over it; an
// input is inset into whatever it's on. Where the terminal can't show the
// shades apart, lines come back: see [Scope.Shaded].
type Layer uint8

// Layers.
const (
	// Background is the page itself.
	Background Layer = iota
	// Surface is a bar or side panel: a step off the background.
	Surface
	// Raised is a dialog or toast.
	Raised
	// Overlay is a menu, dropdown or tooltip, which can float over a dialog.
	Overlay
	// Inset is a well, such as an input or a code block.
	Inset
	// SelectedRow is the page's selected row, for drawing what sits on it.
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

// Depth is how many colors the terminal draws, which decides how a palette
// is fitted and what stands in for the colors it can't draw.
type Depth uint8

// Depths, most colors first.
const (
	// DepthTrue draws colors as they are.
	DepthTrue Depth = iota
	// Depth256 snaps colors to the 256-color palette, keeping neighboring
	// shades apart.
	Depth256
	// Depth16 uses the terminal's own 16 colors, so its palette shows
	// through. Shades can't be drawn, so lines and attributes stand in.
	Depth16
	// DepthNone uses no color: bold, faint, underline and reverse carry
	// state.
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
// The bits match bubbletint's roles.Attr, so a palette mapped from it keeps
// them as they are.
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
