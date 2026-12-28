// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import "strconv"

// Look is a style of lettering that comes in several sizes, for text that's
// as large as its space allows. Set it with [Display.Look], or give its
// fonts to a [TextNode]:
//
//	fig.Text("bloom").Font(fig.Block.Fonts()...)
//
// The fonts of the looks are drawn by this package. They have capitals only,
// digits that are all as wide as each other, and the punctuation of
// ordinary text.
type Look uint8

const (
	// Block is solid letters five rows tall, made of full blocks: ██. As
	// space runs short, it steps down to narrower letters, to ones three
	// rows tall, to spaced capitals on one row, and to the plain text. It's
	// the default.
	Block Look = iota
	// Segment is digits made of bars, as on a clock radio, five or three
	// rows tall. Use it for a clock, a counter or a large metric. Only
	// digits, "-" and "_" are made of bars. Other characters are shown
	// plainly at the bottom right of what's before them, as suits a unit
	// such as "ms".
	Segment
	// Outline is letters drawn around with thin lines, six rows tall. It
	// steps down to narrower letters, then as Block does from one row.
	Outline
	// SmallCaps is one row of small capitals: ʙʟᴏᴏᴍ. They're spaced if
	// there's room. Use it where there's only one row.
	SmallCaps
)

var lookNames = [...]string{"block", "segment", "outline", "small-caps"}

// String returns the look's name, such as "small-caps".
func (l Look) String() string {
	if int(l) < len(lookNames) {
		return lookNames[l]
	}
	return "look(" + strconv.Itoa(int(l)) + ")"
}

// Looks returns every look, for example for a picker.
func Looks() []Look { return []Look{Block, Segment, Outline, SmallCaps} }

// Fonts returns the look's fonts, from the largest to the plain text on one
// row. It returns those of [Block] for a value that isn't a look.
func (l Look) Fonts() []*Font {
	switch l {
	case Segment:
		return []*Font{segmentTallFont, segmentFont, plainFont}
	case Outline:
		return []*Font{outlineWideFont, outlineFont, spacedFont, plainFont}
	case SmallCaps:
		return []*Font{wideCapsFont, narrowCapsFont}
	case Block:
	}
	return []*Font{blockWideFont, blockTallFont, blockHalfFont, blockQuarterFont, spacedFont, plainFont}
}
