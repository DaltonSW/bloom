// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback_test

import (
	"fmt"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"github.com/charmbracelet/x/ansi"
)

// A footer of hints, each marked with whether its action can run.
func ExampleStyles_Hint() {
	st := feedback.DefaultStyles(style.Default().On(style.Surface))
	edit := key.New("app.edit", "edit", "e")
	del := key.New("app.delete", "delete", "d")
	seal := key.New("app.seal", "seal", "S")

	footer := bloom.Row(
		st.Hint(edit, feedback.Unknown, ""),
		st.Hint(del, feedback.Denied, "needs delete on secret/"),
		st.Hint(seal, feedback.Pending, "runs once two operators approve"),
	).Gap(2)

	fmt.Println(trim(bloom.Render(40, 1, footer)))
	// Output:
	// e? edit  ⊘ d delete  ⧗ S seal
}

// A menu's items, marked as a footer marks their keys: what can't run is
// dimmed, its tooltip saying why.
func ExampleStyles_Item() {
	st := feedback.DefaultStyles(style.Default().On(style.Overlay))
	menu := bloom.Column(
		bloom.Fixed(1, st.Item("Open", feedback.Allowed, "")),
		bloom.Fixed(1, st.Item("Rename", feedback.ReadOnly, "")),
		bloom.Fixed(1, st.Item("Delete", feedback.Unavailable, "the mount is sealed")),
	)

	fmt.Println(trim(bloom.Render(12, 3, menu)))
	// Output:
	// Open
	// ◇ Rename
	// ∅ Delete
}

// A button in its tone, dimmed with its status, with its mark before its
// label, in the button's own style, so the mark keeps the button's fill.
func ExampleStyles_State() {
	sc := style.Default().On(style.Raised)
	st := feedback.DefaultStyles(sc)
	status := feedback.Denied

	button := sc.Tone(style.Danger, style.Solid, st.State(status)).Padding(0, 1)
	node := bloom.Text(st.Mark(status).Prefix + "Delete").Style(button).Tooltip(feedback.Tip(status, ""))

	fmt.Println(trim(bloom.Render(12, 1, bloom.Row(bloom.Auto(node)))))
	// Output:
	//  ⊘ Delete
}

// Spinners that have finished, each with a mark of how it went, and the
// time it took.
func ExampleSpinner_Finish() {
	sc := style.Default().Scope
	steps := []struct {
		label string
		o     feedback.Outcome
	}{
		{"Built bloom", feedback.Succeeded},
		{"Linted, with 2 warnings", feedback.Warned},
		{"Tests failed", feedback.Failed},
		{"Deploy canceled", feedback.Canceled},
	}
	rows := make([]bloom.Child, 0, len(steps))
	for _, step := range steps {
		s := feedback.NewSpinner(step.label).Styles(feedback.DefaultSpinnerStyles(sc))
		s.Start()
		rows = append(rows, s.Finish(step.o))
	}

	fmt.Println(trim(bloom.Render(30, len(rows), bloom.Column(rows...))))
	// Output:
	// ✓ Built bloom
	// ! Linted, with 2 warnings
	// ✗ Tests failed
	// – Deploy canceled
}

// A spin's frames, unstyled, as a button draws them in its own style.
func ExampleSpin_Text() {
	for _, sp := range []feedback.Spin{feedback.Dots, feedback.Meter, feedback.Scanner(5)} {
		frames := make([]string, 0, 4)
		for i := range 4 {
			frames = append(frames, sp.Text(i))
		}
		fmt.Println(strings.Join(frames, " "))
	}
	// Output:
	// ⠋ ⠙ ⠹ ⠸
	// ▱▱▱ ▰▱▱ ▰▰▱ ▰▰▰
	// ●···· •●··· ••●·· •••●·
}

// A spin of one's own: a half circle that turns.
func ExampleNewSpin() {
	sp := feedback.NewSpin(100*time.Millisecond, "◐", "◓", "◑", "◒")
	fmt.Println(sp.Len(), sp.Width(), sp.Period(), sp.Text(sp.Index(250*time.Millisecond)))
	// Output:
	// 4 1 400ms ◑
}

// Spinners given a metronome of their own share its beats, apart from the
// rest of the program's, at most 10 times a second: one asks for the next
// beat, the other finds it on its way.
func ExampleMetronome() {
	beat := feedback.NewMetronome().FPS(10)
	a := feedback.NewSpinner("Fetching").Metronome(beat)
	b := feedback.NewSpinner("Compiling").Metronome(beat)
	fmt.Println(a.Start() != nil, b.Start() != nil)
	// Output:
	// true false
}

// Glyphs of one's own, changing at random: bits.
func ExampleScrambleOf() {
	sp := feedback.ScrambleOf(8, "01")
	fmt.Println(sp.Width(), strings.Trim(sp.Text(0), "01") == "")
	// Output:
	// 8 true
}

// trim strips s of its styles and of the spaces that end its lines.
func trim(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
