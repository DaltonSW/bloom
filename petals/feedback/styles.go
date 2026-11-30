// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Mark is how one [Status] shows, from three things, which a status
// combines: a mark before what it marks, a suffix after its key, and
// dimming.
type Mark struct {
	// Prefix goes before the key, or the text, with the space after it,
	// such as "⊘ ", in PrefixStyle. Empty is none.
	Prefix      string
	PrefixStyle lipgloss.Style
	// Suffix goes right after the key, such as the "?" of "d? delete", in
	// SuffixStyle. Text without a key shows none.
	Suffix      string
	SuffixStyle lipgloss.Style
	// Dim draws the key and the text as disabled: [Styles.KbdDim],
	// [Styles.TextDim] and [Styles.LabelDim], and [style.Disabled] from
	// [Styles.State], for a button in its tone.
	Dim bool
}

// Styles is how each [Status] is marked, and how what it marks is drawn.
// Build them from a scope with [DefaultStyles] or [StylesFor].
type Styles struct {
	// Allowed, Unknown, Denied, Unavailable, ReadOnly and Pending are how
	// each status is marked.
	Allowed, Unknown, Denied, Unavailable, ReadOnly, Pending Mark

	// Kbd draws a hint's key, and KbdDim one that's dimmed.
	Kbd, KbdDim key.Kbd
	// Label is a hint's label, after its key, and LabelDim one that's
	// dimmed. Gap goes between the key and the label.
	Label, LabelDim lipgloss.Style
	Gap             string
	// Text is marked text without a key, such as a menu item's, and
	// TextDim that text dimmed.
	Text, TextDim lipgloss.Style
}

// DefaultStyles returns the styles for drawing on sc, with keys drawn bold
// ([key.Bare]), as they are in a footer.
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
// Read-only and pending are in the info tone, as neither is a problem with
// what the user may do. The marks are text, not Nerd Font icons, which most
// fonts have. ⊘, ∅ and ◇ are ambiguous in width: a terminal set to draw
// them two cells wide, as for CJK text, misaligns what follows them. Set
// each [Mark.Prefix] to the app's own marks, such as those of an icon set,
// in place of them.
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

// Mark returns how status st is marked. A status it doesn't know is marked
// as [Allowed].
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

// State is the style state of a part in status st, for drawing it from
// [style.Scope.Tone], such as a button: [style.Disabled] where st is
// dimmed, and [style.Idle] otherwise. Add the part's own states to it.
func (s *Styles) State(st Status) style.State {
	if s.Mark(st).Dim {
		return style.Disabled
	}
	return style.Idle
}
