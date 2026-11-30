// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
)

// prefix draws m's mark, with its space, in its style, or "" for none.
func (m *Mark) prefix() string {
	if m.Prefix == "" {
		return ""
	}
	return m.PrefixStyle.Render(m.Prefix)
}

// Key draws b's key in status st, as help shows it (see [key.Kbd.Binding]):
// dimmed where st is, with its suffix after it, such as "d?", but without
// its mark, for a row whose text has the mark already, such as a menu
// item's. [Styles.Hint] puts the mark before it. It's "" for a binding
// without a key.
func (s *Styles) Key(b key.Binding, st Status) string {
	m := s.Mark(st)
	kbd := pick(m.Dim, &s.KbdDim, &s.Kbd)
	k := kbd.Binding(b)
	if k == "" || m.Suffix == "" {
		return k
	}
	return k + m.SuffixStyle.Render(m.Suffix)
}

// Marked draws text in status st, such as a menu item's: its mark before
// it, and the text in [Styles.Text], or [Styles.TextDim] where st is
// dimmed. Text without a key shows no suffix, so an [Unknown] one reads as
// [Allowed], but for its tooltip.
func (s *Styles) Marked(text string, st Status) string {
	m := s.Mark(st)
	return m.prefix() + pick(m.Dim, s.TextDim, s.Text).Render(text)
}

// Hint is b's key and what it does, in status st, as a footer or help lists
// it, such as "⊘ d delete", with a tooltip that says why it can't run, or
// may not: why, or else what st means (see [Tip]). A binding without a key
// shows its mark and label, without the key and the gap after it.
//
// It's one line, cut with "…" where it doesn't fit, whose tooltip, for an
// allowed hint, is its full text once it's cut. It's a node to place and
// give an ID or handlers; on a part with a fill of its own, such as a row
// under the pointer, put the fill on a box around it, as a style rendered
// over the hint's own ends at each of them. A click on it should do what its key does,
// which for an action that doesn't run (see [Status.Runs]) is to say why,
// and send nothing.
func (s *Styles) Hint(b key.Binding, st Status, why string) bloom.TextNode {
	m := s.Mark(st)
	label := pick(m.Dim, s.LabelDim, s.Label).Render(b.Label)
	if k := s.Key(b, st); k != "" {
		label = k + s.Gap + label
	}
	return bloom.Text(m.prefix() + label).Truncate().Tooltip(Tip(st, why))
}

// Item is text in status st, as [Styles.Marked] draws it, cut to fit with
// "…", with a tooltip that says why it can't run, or may not (see [Tip]),
// or for an allowed item, its full text once it's cut, such as a menu
// item's or a palette entry's.
func (s *Styles) Item(text string, st Status, why string) bloom.TextNode {
	return bloom.Text(s.Marked(text, st)).Truncate().Tooltip(Tip(st, why))
}

func pick[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
