// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package textfit fits text to the cells it is drawn in: cutting and padding
// it to a width measured with a given [ansi.Method], stacking it a grapheme
// to a row, and laying it out and rendering it with a Lip Gloss style,
// measured as Lip Gloss measures it.
package textfit

import (
	"strings"

	"bloomfx.dev/bloom/internal/linebuf"
	"bloomfx.dev/bloom/internal/same"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// lineBreaks replaces line breaks with spaces, for text shown on one line.
var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

// OneLine returns s with its line breaks as spaces, for text shown on one
// line.
func OneLine(s string) string { return lineBreaks.Replace(s) }

// Stack returns s with a line for each of its graphemes, keeping its escape
// sequences, for text running down a side. Its own line breaks are dropped.
func Stack(s string) string {
	if seq, _, n, _ := ansi.DecodeSequence(s, 0, nil); n == len(s) && seq != "\n" && seq != "\r" {
		return s // one glyph, as a button usually is
	}
	var b strings.Builder
	b.Grow(2 * len(s))
	var state byte
	for glyphs := 0; s != ""; {
		seq, width, n, next := ansi.DecodeSequence(s, state, nil)
		switch {
		case width > 0:
			if glyphs > 0 {
				b.WriteByte('\n')
			}
			glyphs++
			b.WriteString(seq)
		case seq != "\n" && seq != "\r":
			b.WriteString(seq)
		}
		s, state = s[n:], next
	}
	return b.String()
}

// Pad pads s with spaces to w cells measured with method, as truncating
// may leave it short when a wide glyph does not fit.
func Pad(s string, w int, method ansi.Method) string {
	if d := w - method.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// Truncate cuts s to width cells measured with method, with "…",
// keeping whole graphemes, and pads it back to width when a wide glyph that
// did not fit leaves it short.
func Truncate(s string, width int, method ansi.Method) string {
	if width <= 0 {
		return ""
	}
	return Pad(method.Truncate(s, width, "…"), width, method)
}

// Render renders s with style st, as [lipgloss.Style.Render] does, with
// the lines wrapped first, by [linebuf.Wrap] to the width the style wraps
// them to, so that Lip Gloss has none to wrap: its wrapping leaves a row
// wider than that when a run of hyphens comes at the end of it, which a box
// as wide as the style then cuts. Lines are measured as Lip Gloss measures
// them, whatever the renderer measures with.
func Render(st lipgloss.Style, s string) string {
	w := st.GetWidth() - st.GetHorizontalBorderSize() - st.GetHorizontalPadding()
	if w <= 0 || st.GetInline() {
		return st.Render(s)
	}
	s, st = StyleText(s, st)
	if strings.Contains(s, "\r\n") {
		s = strings.ReplaceAll(s, "\r\n", "\n") // as Lip Gloss does before wrapping
	}
	return st.Render(linebuf.Wrap(s, ansi.GraphemeWidth, w))
}

// StyleText returns text s as Lip Gloss renders it with style before
// wrapping it, and style with those steps taken off it: after the string
// the style holds, transformed, and with tabs as spaces.
func StyleText(s string, style lipgloss.Style) (string, lipgloss.Style) {
	if v := style.Value(); v != "" {
		s, style = v+" "+s, style.SetString()
	}
	if tf := style.GetTransform(); tf != nil {
		s, style = tf(s), style.UnsetTransform()
	}
	if strings.Contains(s, "\t") {
		if tw := TabWidth(style); tw >= 0 {
			s = strings.ReplaceAll(s, "\t", strings.Repeat(" ", tw))
		}
	}
	return s, style
}

// TabWidth returns how many spaces style draws a tab as, or -1 when it keeps
// tabs. It is 4 unless the style sets it, and [lipgloss.Style.GetTabWidth]
// reports an unset width as 0, the same as one set to 0, which drops tabs.
func TabWidth(style lipgloss.Style) int {
	if tw := style.GetTabWidth(); tw != 0 {
		return tw
	}
	if zero := style.TabWidth(0); same.Style(&style, &zero) {
		return 0
	}
	return 4
}

// Cut returns the cells of s from left up to right, as [ansi.Method.Cut]
// does, which in x/ansi v0.11.9 trims the left with TruncateWc rather than
// TruncateLeftWc for [ansi.WcWidth].
func Cut(m ansi.Method, s string, left, right int) string {
	if right <= left {
		return ""
	}
	return m.TruncateLeft(m.Truncate(s, right, ""), left, "")
}

// LineWidth is the room for a line of text inside width, kept within the
// style's own width and MaxWidth, less its padding, borders, and margins.
func LineWidth(style lipgloss.Style, width int) int {
	if w := style.GetWidth(); w > 0 {
		width = min(width, w+style.GetHorizontalMargins())
	}
	if w := style.GetMaxWidth(); w > 0 {
		// Lip Gloss cuts the rendered lines, margins included, to MaxWidth.
		width = min(width, w)
	}
	return max(width-style.GetHorizontalFrameSize(), 0)
}
