// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"strconv"
	"strings"
)

// Options sets how a [Font] lays text out. The zero value lays text out as C
// figlet does with no options. Options is comparable, because a font
// remembers the [Figure] for each text and Options it has laid out.
type Options struct {
	// Horizontal is how glyphs are put side by side. The zero value is the
	// font's own layout.
	Horizontal Mode
	// Vertical is how lines of text are stacked. The zero value stacks them
	// at full height, as figlet does. If Strict is set, the zero value is
	// the font's own vertical layout instead.
	Vertical Mode
	// Rules replaces the font's smushing rules in smushed layouts, as
	// figlet's -m does. The horizontal and vertical rules are replaced
	// separately. If Rules has no horizontal rules, the font keeps its own,
	// and likewise for vertical rules.
	Rules Rules
	// Direction is which way text is printed. The zero value is the font's
	// own direction.
	Direction Direction
	// Width is the most columns a line of text may take. A longer line is
	// wrapped at spaces, as figlet does, and a word too long for a line is
	// broken anywhere. Zero never wraps.
	Width int
	// Paragraph joins each line of text to the one before it, as figlet's -p
	// does, so that Width alone decides where lines break. A line break is
	// kept next to a blank line, and before a line that starts with a space.
	Paragraph bool
	// Justify is where each line goes within Width. The zero value puts
	// lines at the left, or at the right for right-to-left text, as in
	// figlet. Justify does nothing without a Width.
	Justify Justify
	// Tracking adds columns between glyphs, after they are smushed. A
	// negative Tracking pushes glyphs further into each other than the
	// font's rules allow, so that their strokes overlap. Stacking then
	// decides which glyph is drawn on top.
	Tracking int
	// Stacking is which glyph is drawn on top where glyphs overlap.
	Stacking Stacking
	// Strict follows the FIGfont standard in two places where C figlet does
	// not. Glyphs narrower than two columns may smush, and the zero value of
	// Vertical is the font's own vertical layout.
	Strict bool
	// Control maps the characters of the text before it is laid out, as
	// figlet's -C option does. Nil leaves the text unchanged.
	Control *Control
}

// Mode is a layout mode, horizontal or vertical.
type Mode uint8

const (
	// Default is the font's own layout.
	Default Mode = iota
	// Full puts glyphs side by side, or lines one under another, at their
	// full width or height.
	Full
	// Fitted moves glyphs, or lines, together until they touch.
	Fitted
	// Smushed moves glyphs, or lines, one step further than Fitted where the
	// touching characters can be merged. They are merged by the font's
	// smushing rules, or by [Options.Rules]. If there are no rules, Smushed
	// is the same as Universal.
	Smushed
	// Universal moves glyphs, or lines, one step further than Fitted. The
	// later character replaces the earlier one where they meet.
	Universal
)

var modeNames = [...]string{"default", "full", "fitted", "smushed", "universal"}

// String returns the mode's name, such as "fitted".
func (m Mode) String() string {
	if int(m) < len(modeNames) {
		return modeNames[m]
	}
	return "mode(" + strconv.Itoa(int(m)) + ")"
}

// Direction is which way text is printed.
type Direction uint8

const (
	// FontDirection is the font's own direction.
	FontDirection Direction = iota
	// LeftToRight prints text left to right.
	LeftToRight
	// RightToLeft prints text right to left.
	RightToLeft
)

var directionNames = [...]string{"font", "left-to-right", "right-to-left"}

// String returns the direction's name, such as "left-to-right".
func (d Direction) String() string {
	if int(d) < len(directionNames) {
		return directionNames[d]
	}
	return "direction(" + strconv.Itoa(int(d)) + ")"
}

// Justify is where lines go within [Options.Width].
type Justify uint8

const (
	// Auto is the left for left-to-right text and the right for
	// right-to-left text.
	Auto Justify = iota
	// Left puts lines at the left.
	Left
	// Center puts lines in the middle.
	Center
	// Right puts lines at the right.
	Right
)

var justifyNames = [...]string{"auto", "left", "center", "right"}

// String returns the justification's name, such as "center".
func (j Justify) String() string {
	if int(j) < len(justifyNames) {
		return justifyNames[j]
	}
	return "justify(" + strconv.Itoa(int(j)) + ")"
}

// Stacking is which glyph is drawn on top where glyphs overlap.
type Stacking uint8

const (
	// LaterOnTop draws the glyph later in the text on top, as figlet does.
	LaterOnTop Stacking = iota
	// EarlierOnTop draws the glyph earlier in the text on top.
	EarlierOnTop
)

var stackingNames = [...]string{"later-on-top", "earlier-on-top"}

// String returns the stacking's name, such as "later-on-top".
func (s Stacking) String() string {
	if int(s) < len(stackingNames) {
		return stackingNames[s]
	}
	return "stacking(" + strconv.Itoa(int(s)) + ")"
}

// Rules is a set of the FIGfont standard's smushing rules. Its bits are
// those of a font's Full_Layout.
type Rules uint16

// The horizontal smushing rules.
const (
	// RuleEqual merges two equal characters into one.
	RuleEqual Rules = 1 << iota
	// RuleUnderscore replaces "_" with any of "|/\[]{}()<>".
	RuleUnderscore
	// RuleHierarchy replaces a character with one of a later class. The
	// classes, in order, are "|", "/\", "[]", "{}", "()", and "<>".
	RuleHierarchy
	// RulePair merges an opening and a closing bracket of the same kind into
	// "|", in either order: "[]", "{}", and "()".
	RulePair
	// RuleBigX merges "/\" into "|", "\/" into "Y", and "><" into "X".
	RuleBigX
	// RuleHardblank merges two hardblanks into one.
	RuleHardblank
)

// The vertical smushing rules.
const (
	// RuleVEqual merges two equal characters, one over the other.
	RuleVEqual Rules = 256 << iota
	// RuleVUnderscore replaces "_" with any of "|/\[]{}()<>" over or under it.
	RuleVUnderscore
	// RuleVHierarchy replaces a character with one of a later class over or
	// under it. The classes are those of [RuleHierarchy].
	RuleVHierarchy
	// RuleVLine merges "-" and "_", one over the other, into "=".
	RuleVLine
	// RuleVSuper merges "|" over "|". Lines may keep overlapping further for
	// as long as every pair of characters that meets is "|" over "|".
	RuleVSuper
)

// nameHardblank is the name of a hardblank as a rule, as a merge, and as a
// kind of cell.
const nameHardblank = "hardblank"

// ruleNames holds the name of each rule, indexed by its bit.
var ruleNames = [...]string{
	0: "equal", 1: "underscore", 2: "hierarchy", 3: "pair", 4: "big-x", 5: nameHardblank,
	8: "v-equal", 9: "v-underscore", 10: "v-hierarchy", 11: "v-line", 12: "v-super",
}

// String returns the rules' names joined by "|", such as "equal|big-x". The
// names of vertical rules start with "v-". With no rules, it returns "none".
func (r Rules) String() string {
	if r == 0 {
		return "none"
	}
	var names []string
	for i, n := range ruleNames {
		if bit := Rules(1) << i; n != "" && r&bit != 0 {
			names = append(names, n)
			r &^= bit
		}
	}
	if r != 0 { // bits that do not belong to any rule
		names = append(names, "rules("+strconv.Itoa(int(r))+")")
	}
	return strings.Join(names, "|")
}

// The bits of a FIGfont Full_Layout.
const (
	smKern  = 64
	smSmush = 128
	hRules  = 63
	vRules  = 256 | 512 | 1024 | 2048 | 4096
	svFit   = 8192
	svSmush = 16384
)

// Merge is how a [Seam]'s characters were merged.
type Merge uint8

const (
	// MergeEqual is [RuleEqual] or [RuleVEqual].
	MergeEqual Merge = iota + 1
	// MergeUnderscore is [RuleUnderscore] or [RuleVUnderscore].
	MergeUnderscore
	// MergeHierarchy is [RuleHierarchy] or [RuleVHierarchy].
	MergeHierarchy
	// MergePair is [RulePair].
	MergePair
	// MergeBigX is [RuleBigX].
	MergeBigX
	// MergeHardblank is [RuleHardblank].
	MergeHardblank
	// MergeLine is [RuleVLine].
	MergeLine
	// MergeSuper is [RuleVSuper].
	MergeSuper
	// MergeUniversal is universal smushing.
	MergeUniversal
	// MergeOverlap is where a negative [Options.Tracking] pushed glyphs
	// together. [Options.Stacking] decides which character is shown.
	MergeOverlap
)

var mergeNames = [...]string{
	"", "equal", "underscore", "hierarchy", "pair", "big-x", nameHardblank, "line", "super",
	"universal", "overlap",
}

// String returns the merge's name, such as "big-x".
func (m Merge) String() string {
	if m > 0 && int(m) < len(mergeNames) {
		return mergeNames[m]
	}
	return "merge(" + strconv.Itoa(int(m)) + ")"
}

// Side says which glyph's character a [Seam] shows.
type Side uint8

const (
	// Earlier is the character of the glyph earlier in the text.
	Earlier Side = iota + 1
	// Later is the character of the glyph later in the text.
	Later
	// Both means that both glyphs had the character.
	Both
	// Neither is a new character made from the two, such as "|" from "[]".
	Neither
)

var sideNames = [...]string{"", "earlier", "later", "both", "neither"}

// String returns the side's name, such as "earlier".
func (s Side) String() string {
	if s > 0 && int(s) < len(sideNames) {
		return sideNames[s]
	}
	return "side(" + strconv.Itoa(int(s)) + ")"
}
