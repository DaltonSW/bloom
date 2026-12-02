// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package feedback holds the petals that say how things stand: a
// [Spinner], for something working, and [Status], for whether an action
// can run.
//
// # Spinners
//
// A [Spinner] is a small animated glyph, with a label, if it has one, and
// the time spent, if it shows it. It finishes with a mark of how it went:
//
//	⠹ Building bloom 12s
//	✓ Built bloom 14s
//
//	m.build = feedback.NewSpinner("Building bloom").ShowElapsed(0).Delay(150 * time.Millisecond)
//	return m.build.Start() // in Init, or once the work starts
//
//	// in Update, for every message:
//	if cmd, ok := m.build.Update(msg); ok {
//		return m, cmd
//	}
//	// once the work is done:
//	m.build.Finish(feedback.Succeeded)
//
// How it moves is a [Spin], its frames. The package has spins of one cell,
// [Dots], [Braille], [Line], [Arc], [Bounce], [Pulse], [Clock] and [Grow],
// and of more, [Meter], [Points] and [Orbit], and makes spins of any width:
// [Scanner], a light that sweeps along a track, its trail fading; [Wave],
// bars that rise and fall like a level meter; and [Scramble], braille that
// changes at random, or [ScrambleOf], glyphs of one's own that do. [NewSpin]
// makes one of frames of one's own. Each cell of a frame is lit from 0 to
// 1, so trails fade and pulses swell, in color, or in steps of bold, plain
// and dim where colors can't be mixed.
//
// [SpinnerStylesFor] colors a spin in one tone, or along a gradient of
// several that flows across it. Its label can shimmer, a band of light
// sweeping across it ([SpinnerStyles.Shimmer]), or be followed by dots that
// count up ([SpinnerStyles.Ellipsis]). [SpinnerStyles.Reverse] runs it all
// backwards: the spin, the gradient's flow and the shimmer. Its time can
// turn to the warning tone once it's slow ([Spinner.SlowAfter]), and
// [Spinner.Delay] keeps it hidden for work that's done before it would be
// worth showing. [SpinnerStyles.Entrance] has it come in a cell and a
// character at a time, at random, as if tuned in.
//
// A spinner is drawn again only as what it draws changes, such as with each
// frame of its spin, and not at all while it isn't laid out, such as in a
// tab that isn't shown, until it shows again. The spinners in a program
// share their beats, as they're passed each other's, so a page of them, such
// as a step of a build each, is drawn together, at most 20 times a second,
// rather than once for each. A [Metronome] given to some of them sets how
// often they're drawn, apart from the rest:
//
//	slow := feedback.NewMetronome().FPS(10)
//	s := feedback.NewSpinner("Indexing").Metronome(slow)
//
// With motion reduced, the spin stands still as "…", breathing in and out
// where colors can be mixed, and with motion off, it's still. The time
// spent still counts up.
//
// # Status
//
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
// [StylesFor] with the app's own [key.Kbd], such as keycaps.
//
// # Keys
//
// The petals take no keys of their own, and have no keymap.
package feedback
