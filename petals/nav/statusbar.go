// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
)

// Segment is one part of a [StatusBar], such as the mode, the file or the
// time. A segment with neither Text nor a Child isn't shown.
type Segment struct {
	// ID is the ID of the segment's node. Set it to anchor a layer to the
	// segment, such as a menu that OnClick opens.
	ID bloom.ID
	// Text is what the segment says, on one line. It can have ANSI styles,
	// for example to mark a file as modified.
	Text string
	// Short replaces Text when the bar is too narrow, such as "N" for
	// "NORMAL". The tooltip then shows Text, unless Tip is set.
	Short string
	// Child is drawn before the text, such as a [feedback.Spinner] before a
	// count of tasks. Without Text, it is the whole segment, such as a
	// [help.Bar] of key hints, and is drawn on the bar itself in every look.
	//
	// [feedback.Spinner]: https://pkg.go.dev/bloomfx.dev/petals/feedback#Spinner
	// [help.Bar]: https://pkg.go.dev/bloomfx.dev/petals/help#Bar
	Child bloom.Child

	// Tone is the segment's color. Badge draws the segment in bold on the
	// tone's solid fill, whatever the look, such as for the mode.
	Tone  style.Tone
	Badge bool

	// Weight is how long the segment stays as the bar gets narrower. Those
	// with the lowest weight are shortened first, and left out first.
	Weight int
	// MinWidth lets the segment be cut before any other is shortened or left
	// out. It is the fewest cells its content is cut to, without the padding.
	// Use it for text of any length, such as a path or a message, and for
	// key hints. Zero never cuts the segment.
	MinWidth int

	// Tip is the segment's tooltip.
	Tip string
	// OnClick runs when the segment is clicked. The segment is then
	// highlighted under the pointer. Give what it does a key as well, because
	// the bar takes no focus.
	OnClick func() tea.Cmd
	// Hidden leaves the segment out, for example while no task is running.
	Hidden bool
}

// section is the part of the bar a segment is in.
type section uint8

const (
	left section = iota
	center
	right
)

// StatusBar is a line that shows a program's state at a glance, such as its
// mode, its file, its key hints and what runs in the background. Its
// [Segment]s are at the left, in the center, and at the right. Make one with
// [NewStatusBar], keep it in the model, and place it in the layout as a
// [bloom.Child]. It is one row, and fills the width it's given.
//
// Set the segments in the model's View, from what the program knows then:
//
//	m.status.Left(
//		nav.Segment{Text: "NORMAL", Short: "N", Tone: style.Primary, Badge: true, Weight: 2},
//		nav.Segment{Text: m.path, MinWidth: 12, Weight: 1},
//	).Right(
//		nav.Segment{Text: position, OnClick: m.goToLine},
//	)
//
// If they don't all fit, the segments give way in this order:
//
//  1. Segments with a [Segment.MinWidth] are cut, down to that width.
//  2. Segments with a [Segment.Short] switch to it.
//  3. Segments are left out. The last one left is cut to fit instead.
//
// In each step, the lowest [Segment.Weight] goes first. Among equal weights,
// the center goes first, then the right, then the left. The right loses its
// first segment first, and the center and the left their last.
type StatusBar struct {
	id       bloom.ID
	segments [right + 1][]Segment
	styles   styled.Styles[StatusBarStyles]
	look     StatusBarLook

	over bloom.ID // the clickable segment under the pointer, if any
}

// NewStatusBar returns an empty status bar with the default styles.
func NewStatusBar() *StatusBar {
	b := &StatusBar{id: bloom.NewID("status")}
	b.styles = styled.New(func(sc style.Scope) StatusBarStyles { return StatusBarStylesFor(sc, b.look) })
	return b
}

// ID returns the ID of the bar's node.
func (b *StatusBar) ID() bloom.ID { return b.id }

// SetID replaces the ID that [NewStatusBar] made for the bar's node.
func (b *StatusBar) SetID(id bloom.ID) *StatusBar { b.id = id; return b }

// Left replaces the segments at the left of the bar.
func (b *StatusBar) Left(segments ...Segment) *StatusBar { b.segments[left] = segments; return b }

// Center replaces the segments in the center. They are centered on the bar,
// and move aside if the left or the right needs the room.
func (b *StatusBar) Center(segments ...Segment) *StatusBar { b.segments[center] = segments; return b }

// Right replaces the segments at the right of the bar. The last one is at the
// bar's end.
func (b *StatusBar) Right(segments ...Segment) *StatusBar { b.segments[right] = segments; return b }

// Look sets how the segments are set apart. The default is [StatusFlat].
func (b *StatusBar) Look(l StatusBarLook) *StatusBar { b.look = l; b.styles.Reset(); return b }

// Styles sets how the bar looks, whatever the theme. It replaces the styles
// that [StatusBar.Look] gives.
func (b *StatusBar) Styles(s StatusBarStyles) *StatusBar { b.styles.Set(s); return b }

// StylesFunc sets fn to return the styles for the theme and layer the bar is
// drawn on (see [bloom.Context.Theme]). It replaces the styles that
// [StatusBar.Look] gives. fn runs each time the bar is drawn, so cache styles
// that are slow to make until what they're made from changes.
func (b *StatusBar) StylesFunc(fn func(sc style.Scope) StatusBarStyles) *StatusBar {
	b.styles.Func(fn)
	return b
}
