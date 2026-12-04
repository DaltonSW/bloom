// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback_test

import (
	"errors"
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

// A progress bar of a fraction, its edge moving in eighths of a cell, the
// percent after it, and a label of its own before it.
func ExampleProgress() {
	p := feedback.NewProgress().Set(0.62)
	row := bloom.Row(bloom.Auto(bloom.Text("Indexing")), bloom.Fill(p)).Gap(1)

	fmt.Println(trim(bloom.Render(32, 1, row)))
	// Output:
	// Indexing ███████████▏░░░░░░  62%
}

// A download, in bytes: how much is done of the total.
func ExampleProgress_Total() {
	p := feedback.NewProgress().Total(48e6).Unit(feedback.Bytes).Readouts(feedback.Count)
	p.Set(18.2e6)

	fmt.Println(trim(bloom.Render(36, 1, p)))
	// Output:
	// █████████░░░░░░░░░░░░░░░ 18 MB/48 MB
}

// The package's bars: blocks, a thin line, and segments, one for each step
// of a total that's whole.
func ExampleBar() {
	sc := style.Default().Scope
	for _, bar := range []feedback.Bar{feedback.BlockBar, feedback.LineBar, feedback.SegmentBar} {
		p := feedback.NewProgress().Styles(feedback.ProgressStylesFor(sc, bar)).
			Total(8).Set(5).Readouts(feedback.Count)
		fmt.Println(trim(bloom.Render(24, 1, p)))
	}
	// Output:
	// ████████████▌░░░░░░░ 5/8
	// ━━━━━━━━━━━━╾─────── 5/8
	// ■ ■ ■ ■ ■ □ □ □ 5/8
}

// Amounts as a count, and in bytes.
func ExampleBytes() {
	fmt.Println(feedback.Number(7), feedback.Number(12_345), feedback.Bytes(512), feedback.Bytes(18.2e6))
	// Output:
	// 7 12k 512 B 18 MB
}

// Steps run one after another, as the program says how each went: the
// first that fails stops the checklist, skipping those yet to run, and
// shows why under it.
func ExampleChecklist() {
	c := feedback.NewChecklist(
		feedback.Step{Label: "Lint"},
		feedback.Step{Label: "Compile"},
		feedback.Step{Label: "Test"},
		feedback.Step{Label: "Publish"},
	).Title("Release")

	// As each step finishes, the next starts: in a program, Start's
	// command is returned, along with the one that runs the step.
	k, _ := c.Next()
	c.Start(k)
	c.Done(k)
	k, _ = c.Next()
	c.Start(k)
	c.Fail(k, errors.New("layer.go:88: undefined: Anchor"))
	_, more := c.Next()

	fmt.Println(trim(bloom.Render(40, 6, c)))
	fmt.Println(c.Status(), more)
	// Output:
	// Release                           failed
	// ✓ Lint                              0.0s
	// ✗ Compile                           0.0s
	//   │ layer.go:88: undefined: Anchor
	// ⊘ Test
	// ⊘ Publish
	// failed false
}

// Sub-steps joined to their step as a tree, the step standing as they do,
// done once they've all finished. A step that's done folds its sub-steps
// away, until it's expanded, such as by a click on it.
func ExampleChecklistStylesFor() {
	c := feedback.NewChecklist(
		feedback.Step{Label: "Run tests", Steps: []feedback.Step{
			{Label: "bloom/layer"}, {Label: "bloom/focus"}, {Label: "bloom/fx"},
		}},
		feedback.Step{Label: "Publish"},
	).Styles(feedback.ChecklistStylesFor(style.Default().Scope, feedback.ChecklistTree))
	c.Start("bloom/layer")
	c.Done("bloom/layer")
	c.Skip("bloom/focus")
	c.Done("bloom/fx")
	c.Expand("Run tests", true)

	fmt.Println(trim(bloom.Render(30, 5, c)))
	fmt.Println(c.State("Run tests"), c.Status())
	// Output:
	// ✓ Run tests               0.0s
	// ├ ✓ bloom/layer           0.0s
	// ├ ⊘ bloom/focus
	// └ ✓ bloom/fx              0.0s
	// ○ Publish
	// done running
}
