// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package feedback holds the petals that say how things stand: a
// [Spinner], for something working, a [Progress] bar, for how far along it
// is, a [Checklist], for steps that run in the open, and [Status], for
// whether an action can run.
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
// [Spinner.Spin] sets it, and [Spinner.Tone] colors it in one tone, or along
// a gradient of several that flows across it. Its label can shimmer, a band
// of light sweeping across it ([Spinner.Shimmer]), or be followed by dots
// that count up ([Spinner.Ellipsis]). [Spinner.Reverse] runs it all
// backwards: the spin, the gradient's flow and the shimmer. Its time can
// turn to the warning tone once it's slow ([Spinner.SlowAfter]), and
// [Spinner.Delay] keeps it hidden for work that's done before it would be
// worth showing. [Spinner.Entrance] has it come in a cell and a
// character at a time, at random, as if tuned in. For anything else, give
// [Spinner.Styles] or [Spinner.StylesFunc] a [SpinnerStyles], from
// [SpinnerStylesFor] a spin and its tones.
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
// # Progress bars
//
// A [Progress] bar is how far along something is: a bar, filled as much as
// is done, with readouts after it, the percent, the count, the rate, and
// the time spent and left ([Readout]):
//
//	Downloading ████████▋░░░░░  62% 18 MB/s eta 7s
//
//	m.dl = feedback.NewProgress().Total(size).
//		Unit(feedback.Bytes).Readouts(feedback.Percent | feedback.Rate | feedback.ETA)
//	return m.dl.Start() // in Init, or once the work starts
//
//	// as the work moves on:
//	return m, m.dl.Add(float64(n))
//
//	// in Update, for every message:
//	if cmd, ok := m.dl.Update(msg); ok {
//		return m, cmd
//	}
//
// It has no label of its own: put one beside it, so a label can be styled,
// truncated, or lined up in a column with others, as you like:
//
//	bloom.Row(bloom.Fixed(12, bloom.Text("Downloading").Truncate()), bloom.Fill(m.dl)).Gap(1)
//
// Its values are fractions, from 0 to 1, until [Progress.Total] sets how
// much there is. [Progress.To] and [Progress.Add] spring the fill to the
// new value, and [Progress.Set] jumps there. Its edge moves in eighths of
// a cell. The rate is a moving average of the last few seconds, which
// fades once the work stalls, and the time left is worked out from it.
//
// [Progress.Bar] is what it's drawn of: [BlockBar], [LineBar], a thin gauge,
// or [SegmentBar], a segment for each step. [Progress.Tone] colors it in one
// tone, or along a gradient of several, which spans what's done, or with
// [Progress.Across] the whole bar, so more of it shows as the bar fills.
// [Progress.Thresholds] colors it, and its percent, by how much is done, such
// as a disk turning to the warning tone once it's 70% full. For anything
// else, give [Progress.Styles] or [Progress.StylesFunc] a [ProgressStyles],
// from [ProgressStylesFor] a bar and its tones, whose [ProgressStyles.Color]
// colors each cell, a [ColorFunc] of how much is done and where the cell is.
// Where colors blend, a block bar draws its fill in half cells,
// each of two colors, so a gradient is smooth, and its track as a fill of
// the track's color ([ProgressStyles.TrackFill]). With 16 colors or none,
// it's drawn of whole cells and the track's glyph.
// [Progress.Inside] draws the percent over the bar's middle.
//
// While its total isn't known, a band of light sweeps across the bar, to
// say it's working. [Progress.Glint] passes a band of light over the
// fill of a bar whose total is known, while the work moves on. Bars share
// the beats of the spinners in the program, on a [Metronome], and ask for
// them only while what they draw moves with time: as they sweep or glint,
// or show a time or a rate. With motion reduced or off, the fill jumps to
// each value, there's no glint, and the sweep stands still in the middle,
// breathing while motion is reduced.
//
// # Checklists
//
// A [Checklist] is steps that run in the open: each shows where it stands,
// how long it took, and what it printed. Steps can have sub-steps, and a
// step with them stands as they do. The first step that fails stops it
// there: the steps yet to run are skipped, and what's done stays done.
//
//	╭─ CI ──────────────────── running ─╮
//	│ ✓ Checkout                   0.6s │
//	│ ⠹ Run tests                   14s │
//	│   ✓ bloom/layer              3.1s │
//	│   ⠹ bloom/focus               11s │
//	│     │ === RUN TestFocusRing/wraps │
//	│ ○ Publish                         │
//	╰───────────────────────────────────╯
//
//	m.ci = feedback.NewChecklist(
//		feedback.Step{Key: "checkout", Label: "Checkout"},
//		feedback.Step{Key: "test", Label: "Run tests", Steps: tests},
//		feedback.Step{Key: "publish", Label: "Publish"},
//	).Title("CI").FocusFrom(&m.focus)
//
//	// as each step starts, and goes:
//	return m, m.ci.Start("checkout")
//	m.ci.Print("checkout", line)
//	m.ci.Done("checkout") // or Warn("checkout", warning), Fail("checkout", err), or Skip
//
//	// in Update, for every message:
//	if cmd, ok := m.ci.Update(msg); ok {
//		return m, cmd
//	}
//
// The program runs the steps, and says how each goes. [Checklist.Next] is
// the next step yet to run, for running them one after another, until one
// fails. A step can finish with a warning, !, which doesn't stop it. A
// step that's running shows the last line it printed, one that warned, what
// it warned of, and one that failed, its last lines and why it failed. A
// click on a step shows what it printed, in a viewport scrolled to its end,
// following it as it prints, or hides it; on a step with sub-steps, it
// shows or hides them, which a step that's done folds away.
//
// What a step prints is kept in a [bloom.Buffer], all of it, which
// [Checklist.Output] returns. It's an [io.Writer], which takes a line in
// parts, and starts a line over at a carriage return, as a terminal shows a
// progress meter, so what a command writes can be written to it as it comes,
// in Update. The program can show it elsewhere too, such as in a viewport of
// its own, or have [Checklist.Detail] show something else under a step in
// place of it, such as a log viewer with a search.
//
// [Checklist.Look] lays it out as a [ChecklistLook]: [ChecklistPlain],
// its sub-steps indented, [ChecklistTree], joined to their step with lines,
// or [ChecklistBoxed], in a box with the title and where it stands on its
// border, showing more of what a running step prints. Running steps are
// spinners, which turn together, and share their beats with the program's
// other spinners.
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
// Only a [Checklist] takes keys, while it has focus ([ChecklistKeyMap]):
//
//	checklist.up         ↑/k     the step before
//	checklist.down       ↓/j     the step after
//	checklist.first      home    the first step
//	checklist.last       end     the last step
//	checklist.toggle     enter   show or hide what's under the step: its output, or its sub-steps (also space)
//	checklist.open       →/l     show it, or move to its first sub-step
//	checklist.close      ←/h     hide it, or move to the step it's under
//	checklist.page-up    pgup    scroll what the step printed, expanded, up a page
//	checklist.page-down  pgdown  scroll it down a page
//
// The other petals take no keys of their own, and have no keymap.
package feedback
