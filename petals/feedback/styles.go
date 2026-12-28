// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Mark is how one [Status] shows. It combines up to three things: a prefix,
// a suffix after the key, and dimming.
type Mark struct {
	// Prefix goes before the key or the text, and includes the space
	// after it, such as "⊘ ". PrefixStyle draws it. If it's empty,
	// there's no prefix.
	Prefix      string
	PrefixStyle lipgloss.Style
	// Suffix goes right after the key, such as the "?" of "d? delete".
	// SuffixStyle draws it. Text without a key shows no suffix.
	Suffix      string
	SuffixStyle lipgloss.Style
	// Dim draws the action as disabled. The key, text and label are
	// drawn in [Styles.KbdDim], [Styles.TextDim] and [Styles.LabelDim].
	// [Styles.State] returns [style.Disabled], for a button drawn in
	// its tone.
	Dim bool
}

// Styles is how each [Status] is marked, and how the marked keys, labels and
// text are drawn. Get one from [DefaultStyles] or [StylesFor].
type Styles struct {
	// Allowed, Unknown, Denied, Unavailable, ReadOnly and Pending are the
	// marks of each status.
	Allowed, Unknown, Denied, Unavailable, ReadOnly, Pending Mark

	// Kbd draws a hint's key, and KbdDim draws it dimmed.
	Kbd, KbdDim key.Kbd
	// Label draws a hint's label, which goes after its key, and LabelDim
	// draws it dimmed. Gap goes between the key and the label.
	Label, LabelDim lipgloss.Style
	Gap             string
	// Text draws marked text that has no key, such as a menu item's. TextDim
	// draws it dimmed.
	Text, TextDim lipgloss.Style
}

// DefaultStyles returns the styles for drawing on sc, with keys in bold
// ([key.Bare]), as in a footer.
func DefaultStyles(sc style.Scope) Styles { return StylesFor(sc, key.Bare) }

// StylesFor returns the styles for drawing on sc, with keys drawn by kbd,
// such as [key.Chips] or [key.Brackets]. The marks are:
//
//	allowed      d delete
//	unknown      d? delete     not checked yet, so it can still be tried
//	denied     ⊘ d delete      dimmed: not allowed
//	unavailable ∅ d delete     dimmed: not possible here
//	read-only  ◇ d delete      dimmed, its mark in the info tone
//	pending    ⧗ d delete      its mark in the info tone
//
// Read-only and pending are in the info tone, because neither is a problem
// with what the user may do.
//
// The marks are plain text that most fonts have, not Nerd Font icons. The
// width of ⊘, ∅ and ◇ is ambiguous: a terminal set to draw them two cells
// wide, as for CJK text, misaligns what follows them. For such a terminal,
// set each [Mark.Prefix] to another mark, for example one from an icon set.
func StylesFor(sc style.Scope, kbd func(style.Scope, style.State) key.Kbd) Styles {
	off, info := sc.Subtle(), sc.ToneText(style.Info)
	return Styles{
		Unknown:     Mark{Suffix: "?", SuffixStyle: sc.ToneText(style.Warning).Bold(true)},
		Denied:      Mark{Prefix: "⊘ ", PrefixStyle: off, Dim: true},
		Unavailable: Mark{Prefix: "∅ ", PrefixStyle: off, Dim: true},
		ReadOnly:    Mark{Prefix: "◇ ", PrefixStyle: info, Dim: true},
		Pending:     Mark{Prefix: "⧗ ", PrefixStyle: info},
		Kbd:         kbd(sc, style.Idle),
		KbdDim:      kbd(sc, style.Disabled),
		Label:       sc.Muted(),
		LabelDim:    off,
		Gap:         " ",
		Text:        sc.Text(),
		TextDim:     off,
	}
}

// Mark returns the mark of status st. A status that isn't one of the
// package's gets the mark of [Allowed].
func (s *Styles) Mark(st Status) Mark {
	switch st {
	case Unknown:
		return s.Unknown
	case Denied:
		return s.Denied
	case Unavailable:
		return s.Unavailable
	case ReadOnly:
		return s.ReadOnly
	case Pending:
		return s.Pending
	case Allowed:
	}
	return s.Allowed
}

// State returns the style state of a part in status st, such as a
// button, for drawing it with [style.Scope.Tone]. It's [style.Disabled]
// if the status is dimmed, or else [style.Idle]. Combine it with the
// part's own states.
func (s *Styles) State(st Status) style.State {
	if s.Mark(st).Dim {
		return style.Disabled
	}
	return style.Idle
}
