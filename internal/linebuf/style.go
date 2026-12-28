// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package linebuf

import (
	"image/color"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// These flags name the fields of a [pen] that a [penChange] sets, other than
// the attribute bits.
const (
	setFg uint8 = 1 << iota
	setBg
	setUnderlineColor
	setUnderline
	setLink

	setStyle = setFg | setBg | setUnderlineColor | setUnderline
	setAll   = setStyle | setLink
)

// penChange is what a line, or a run of lines, does to the style that text
// is drawn in. It sets some fields of a pen to the values in pen, and leaves
// the others as they were. A nil *penChange changes nothing, and stands for
// a line without escape sequences.
//
// Changes compose: for each field, the later change that sets it wins. The
// style that a line starts in is therefore the changes of all the lines
// before it, composed and applied to the zero pen.
//
// A penChange is never changed once made, so nodes may share one.
type penChange struct {
	set   uint8 // the fields that are set, as setFg and the flags after it
	attrs uint8 // the attribute bits that are set
	pen   pen   // the values they are set to; fields that are not set are zero
}

// styleReset is the change of a line that ends with its style reset, as most
// colored log lines do. All such lines share it. A reset leaves the
// hyperlink as it was.
var styleReset = &penChange{set: setStyle, attrs: 0xff}

// unsetColor is a color that no escape sequence sets. Reading a line from a
// pen with this color tells whether the line sets the color or leaves it.
type unsetColor struct{}

func (unsetColor) RGBA() (r, g, b, a uint32) { return 0, 0, 0, 0 }

func isUnset(c color.Color) bool {
	_, ok := c.(unsetColor)
	return ok
}

// unsetUnderline and unsetLink are an underline style and a hyperlink that
// no escape sequence sets. They are used like unsetColor.
const unsetUnderline ansi.Underline = 0xff

var unsetLink = uv.Link{URL: "\x00", Params: "\x00"}

// unsetPen is a pen with every field at a value that no escape sequence
// sets, and with every attribute bit on.
var unsetPen = pen{
	style: uv.Style{Fg: unsetColor{}, Bg: unsetColor{}, UnderlineColor: unsetColor{}, Underline: unsetUnderline, Attrs: 0xff},
	link:  unsetLink,
}

// lineChange returns what line s does to the style that text is drawn in, or
// nil when it does nothing. It reads the line twice, starting from the zero
// pen and from [unsetPen]. A field that the line sets is the same after
// both. A field that the line leaves is still as each pen started.
func lineChange(s string) *penChange {
	if strings.IndexByte(s, ansi.ESC) < 0 {
		return nil
	}
	zero, unset := penAfter(s, pen{}), penAfter(s, unsetPen)
	var c penChange
	if !isUnset(unset.style.Fg) {
		c.set |= setFg
		c.pen.style.Fg = zero.style.Fg
	}
	if !isUnset(unset.style.Bg) {
		c.set |= setBg
		c.pen.style.Bg = zero.style.Bg
	}
	if !isUnset(unset.style.UnderlineColor) {
		c.set |= setUnderlineColor
		c.pen.style.UnderlineColor = zero.style.UnderlineColor
	}
	if unset.style.Underline != unsetUnderline {
		c.set |= setUnderline
		c.pen.style.Underline = zero.style.Underline
	}
	if unset.link != unsetLink {
		c.set |= setLink
		c.pen.link = zero.link
	}
	// A bit that is on after starting from the zero pen, or off after
	// starting from the unset one, was set by the line.
	c.attrs = ^(zero.style.Attrs ^ unset.style.Attrs)
	c.pen.style.Attrs = zero.style.Attrs & c.attrs
	switch {
	case c.set == 0 && c.attrs == 0:
		return nil
	case c.set == styleReset.set && c.attrs == styleReset.attrs && c.pen.zero():
		return styleReset
	}
	made := c
	return &made
}

// covers reports whether c sets every field in set and every attribute bit
// in attrs.
func (c *penChange) covers(set, attrs uint8) bool {
	return c.set&set == set && c.attrs&attrs == attrs
}

// apply makes the change c to p.
func (c *penChange) apply(p *pen) {
	if c == nil {
		return
	}
	if c == styleReset {
		p.style = uv.Style{}
		return
	}
	if c.set&setFg != 0 {
		p.style.Fg = c.pen.style.Fg
	}
	if c.set&setBg != 0 {
		p.style.Bg = c.pen.style.Bg
	}
	if c.set&setUnderlineColor != 0 {
		p.style.UnderlineColor = c.pen.style.UnderlineColor
	}
	if c.set&setUnderline != 0 {
		p.style.Underline = c.pen.style.Underline
	}
	if c.set&setLink != 0 {
		p.link = c.pen.link
	}
	p.style.Attrs = p.style.Attrs&^c.attrs | c.pen.style.Attrs
}

// fill makes c the combined change of earlier and then c. It takes from
// earlier only the fields that c does not set, because c is the later
// change. It reports whether it took any.
func (c *penChange) fill(earlier *penChange) bool {
	if earlier == nil {
		return false
	}
	missing := earlier.set &^ c.set
	bits := earlier.attrs &^ c.attrs
	if missing == 0 && bits == 0 {
		return false
	}
	if missing&setFg != 0 {
		c.pen.style.Fg = earlier.pen.style.Fg
	}
	if missing&setBg != 0 {
		c.pen.style.Bg = earlier.pen.style.Bg
	}
	if missing&setUnderlineColor != 0 {
		c.pen.style.UnderlineColor = earlier.pen.style.UnderlineColor
	}
	if missing&setUnderline != 0 {
		c.pen.style.Underline = earlier.pen.style.Underline
	}
	if missing&setLink != 0 {
		c.pen.link = earlier.pen.link
	}
	c.pen.style.Attrs |= earlier.pen.style.Attrs & bits
	c.set |= missing
	c.attrs |= bits
	return true
}

// compose returns the combined change of a and then b.
func compose(a, b *penChange) *penChange {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case b.covers(a.set, a.attrs):
		return b
	}
	c := new(penChange)
	*c = *b
	c.fill(a)
	return c
}

// composeAll returns the combined change of cs, in order. When the last
// change sets everything that the others set, as a reset does, composeAll
// returns that change itself. Most runs of lines therefore share a change
// rather than make a new one.
func composeAll(cs []*penChange) *penChange {
	i := len(cs) - 1
	for i >= 0 && cs[i] == nil {
		i--
	}
	if i < 0 {
		return nil
	}
	last := cs[i]
	acc, grew := *last, false
	for i--; i >= 0 && !acc.covers(setAll, 0xff); i-- {
		if acc.fill(cs[i]) {
			grew = true
		}
	}
	if !grew {
		return last
	}
	made := acc
	return &made
}
