// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package canvas

import (
	"strings"
	"unicode/utf8"

	"bloomfx.dev/bloom/internal/escape"
	"github.com/charmbracelet/x/ansi"
)

// Sanitize returns s with only its text, tabs, line breaks, styles, and
// hyperlinks. Use it for text from outside the program, such as a log or a
// file, which could hold any escape sequence. A string with nothing to take
// out is returned as it is.
//
// Parsing a string already drops most sequences other than styles and
// hyperlinks. It keeps APC, DCS, SOS, and PM commands in its cells, however,
// and those are written to the terminal unchanged. Images drawn with sixel or
// the Kitty graphics protocol depend on that, but it is safe only for what
// the program made itself. Sanitize takes those commands out too.
//
// It also takes out C1 control characters and bytes that are not UTF-8,
// because a terminal may read them as the start of a command.
func Sanitize(s string) string {
	for !clean(s) {
		t := strip(s)
		if t == s {
			break
		}
		// Taking a sequence out can join the text around it into another
		// sequence, so check the result again.
		s = t
	}
	return s
}

// clean reports whether s has nothing for [strip] to take out. It looks at
// each byte once, without decoding sequences. It accepts only text, tabs,
// line breaks, styles in their plainest form, and hyperlinks of printable
// ASCII. It reports false for anything else, and leaves that for strip
// to decide.
func clean(s string) bool {
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c >= 0x20 && c < 0x7f, c == '\t', c == '\n', c == '\r':
			i++
		case c == ansi.ESC:
			if i = cleanSeq(s, i); i < 0 {
				return false
			}
		case c >= utf8.RuneSelf:
			r, n := utf8.DecodeRuneInString(s[i:])
			if (r == utf8.RuneError && n == 1) || (r >= 0x80 && r < 0xa0) {
				return false
			}
			i += n
		default:
			return false
		}
	}
	return true
}

// cleanSeq returns the index past the sequence that starts at s[i], which
// must be an ESC. It accepts a style (SGR) of only numbers and separators,
// and a hyperlink (OSC 8) of only printable ASCII. For any other sequence it
// returns -1.
func cleanSeq(s string, i int) int {
	switch {
	case strings.HasPrefix(s[i:], "\x1b[") && !escape.Overflows(s[i:]):
		j := i + 2
		for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';' || s[j] == ':') {
			j++
		}
		if j < len(s) && s[j] == 'm' {
			return j + 1
		}
	case strings.HasPrefix(s[i:], "\x1b]8;"):
		return escape.OSCEnd(s, i+4)
	}
	return -1
}

// strip returns s with only its text, tabs, line breaks, styles, and
// hyperlinks. It decodes s as the canvas does when it parses s, but without a
// parser, because a parser can't hold every parameter of a very long
// sequence.
func strip(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	var state byte
	for i := 0; i < len(s); {
		seq, width, n, next := ansi.DecodeSequence(s[i:], state, nil)
		if n <= 0 {
			n = 1
		}
		state = next
		i += n
		switch {
		case escape.IsC1(seq):
		case isSGR(seq), isLink(seq), seq == "\t", seq == "\n", seq == "\r":
			out.WriteString(seq)
		case width > 0, seq != "" && seq[0] >= 0xc0:
			// This is a glyph, or one that takes no cells, such as a
			// combining mark that a sequence separated from the glyph before
			// it. Bytes that are not UTF-8 are left out, because a terminal
			// could read them as one-byte introducers. A glyph made of only
			// such bytes becomes U+FFFD in each of the cells it takes.
			if !utf8.ValidString(seq) {
				if seq = strings.ToValidUTF8(seq, ""); seq == "" && width > 0 {
					seq = strings.Repeat(string(utf8.RuneError), width)
				}
			}
			out.WriteString(seq)
		}
	}
	return out.String()
}

// isSGR reports whether seq, a whole escape sequence, sets a style, with
// no more parameters than a parser holds.
func isSGR(seq string) bool {
	var params string
	switch {
	case strings.HasPrefix(seq, "\x1b["):
		params = seq[2:]
	case seq != "" && seq[0] == ansi.CSI:
		params = seq[1:]
	default:
		return false
	}
	if params == "" || params[len(params)-1] != 'm' || escape.Overflows(seq) {
		return false
	}
	for i := range len(params) - 1 {
		if c := params[i]; (c < '0' || c > '9') && c != ';' && c != ':' {
			return false
		}
	}
	return true
}

// isLink reports whether seq, a whole escape sequence, is a hyperlink
// (OSC 8) that holds only printable characters.
func isLink(seq string) bool {
	return (strings.HasPrefix(seq, "\x1b]8;") || (seq != "" && seq[0] == ansi.OSC && strings.HasPrefix(seq[1:], "8;"))) &&
		escape.CleanLink(seq)
}
