// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package feedback holds the petals that say how things stand. Its
// [Status] is one vocabulary for whether an action can run, marked the
// same way wherever the action shows, in a footer, help, a menu, a button
// or a command palette, so users learn the marks once:
//
//	allowed      d delete
//	unknown      d? delete     not checked yet, so it can still be tried
//	denied     ⊘ d delete      not allowed
//	unavailable ∅ d delete     not possible here
//	read-only  ◇ d delete      the app's read-only mode blocks it
//	pending    ⧗ d delete      runs once something else, such as an approval
//
// Denied, unavailable and read-only are dimmed, and read-only and pending
// are marked in the info tone, since neither is a problem with what the
// user may do. Color is never the only sign: each has its mark.
//
//	st := feedback.DefaultStyles(theme.On(style.Surface))
//
//	footer := bloom.Row(
//		st.Hint(keys.Edit, feedback.Allowed, ""),
//		st.Hint(keys.Delete, feedback.Denied, "needs delete on secret/"),
//	).Gap(2)
//
// # Why it can't run
//
// Every marked hint and item has a tooltip saying why it can't run, or may
// not: the app's own reason, or else what its status means, as [Tip] says.
// An action that doesn't run (see [Status.Runs]) still answers its key and
// its click, by saying why and sending nothing, rather than doing nothing.
//
// # Where it shows
//
//   - In a footer or help: [Styles.Hint], a key and its label, marked.
//   - In a menu or palette: [Styles.Item], or [Styles.Marked] for text to
//     place yourself.
//   - On a button: its [Mark.Prefix] before its label, in the button's own
//     style, and [Styles.State] for its [style.Scope.Tone], which dims it
//     where its status does.
//
// # Styles
//
// [Styles] has a [Mark] for each status, made of the three ways a status
// shows: a prefix mark before it, a suffix after its key, as unknown's "?",
// and dimming. [DefaultStyles] draws keys bold, as a footer does, and
// [StylesFor] with the app's own [key.Kbd], such as keycaps. The petal
// takes no keys of its own.
package feedback
