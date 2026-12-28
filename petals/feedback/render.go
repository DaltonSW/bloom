// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
)

// prefix returns m's prefix drawn in its style, or "" if it has none.
func (m *Mark) prefix() string {
	if m.Prefix == "" {
		return ""
	}
	return m.PrefixStyle.Render(m.Prefix)
}

// Key returns b's key drawn in status st, as help shows it (see
// [key.Kbd.Binding]). The key is dimmed if the status is, and followed by
// the status's suffix, as in "d?". It's "" for a binding without a key.
//
// It leaves out the prefix mark. Use it for a row whose text already has the
// mark, such as a menu item. [Styles.Hint] draws the key with the mark
// before it.
func (s *Styles) Key(b key.Binding, st Status) string {
	m := s.Mark(st)
	kbd := pick(m.Dim, &s.KbdDim, &s.Kbd)
	k := kbd.Binding(b)
	if k == "" || m.Suffix == "" {
		return k
	}
	return k + m.SuffixStyle.Render(m.Suffix)
}

// Marked returns text drawn in status st, such as a menu item's, with the
// status's prefix before it. The text is drawn in [Styles.Text], or in
// [Styles.TextDim] if the status is dimmed.
//
// Text without a key shows no suffix. [Unknown] text therefore looks the
// same as [Allowed] text, and only a tooltip can tell them apart.
func (s *Styles) Marked(text string, st Status) string {
	m := s.Mark(st)
	return m.prefix() + pick(m.Dim, s.TextDim, s.Text).Render(text)
}

// Hint returns b's key and label in status st, as a footer or help lists
// them, such as "⊘ d delete". A binding without a key shows only its mark
// and label.
//
// Its tooltip says why the action can't run, or may not: the app's reason in
// why, or else what st means (see [Tip]). The hint is one line, and is cut
// with "…" if it doesn't fit. An allowed hint that's cut shows its full text
// in the tooltip instead.
//
// The result is a node to place and give an ID or handlers. A click on it
// should do what its key does. If the action doesn't run (see
// [Status.Runs]), that means saying why and sending nothing.
//
// To draw a hint on a fill, such as a row under the pointer, put the fill on
// a box around it. A style rendered over the hint itself ends at each style
// inside it.
func (s *Styles) Hint(b key.Binding, st Status, why string) bloom.TextNode {
	m := s.Mark(st)
	label := pick(m.Dim, s.LabelDim, s.Label).Render(b.Label)
	if k := s.Key(b, st); k != "" {
		label = k + s.Gap + label
	}
	return bloom.Text(m.prefix() + label).Truncate().Tooltip(Tip(st, why))
}

// Item returns text in status st, drawn as by [Styles.Marked], for example
// for a menu item or a palette entry. If it doesn't fit, it's cut with "…".
// Its tooltip says why the action can't run, or may not (see [Tip]). An
// allowed item that's cut shows its full text there instead.
func (s *Styles) Item(text string, st Status, why string) bloom.TextNode {
	return bloom.Text(s.Marked(text, st)).Truncate().Tooltip(Tip(st, why))
}

func pick[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
