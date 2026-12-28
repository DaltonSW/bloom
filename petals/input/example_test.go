// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input_test

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// show draws c, without its styles, trimming the spaces at the ends of its
// lines.
func show(c bloom.Child, w, h int) string {
	lines := strings.Split(ansi.Strip(bloom.Render(w, h, c)), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// typeText types s into in, a key at a time, as a program that routes keys
// itself does.
func typeText(in *input.Text, s string) {
	for _, r := range s {
		in.HandleKey(tea.KeyPressMsg{Code: r, Text: string(r)}, nil)
	}
}

// A field for a port: digits only, five at most, with a counter, checked
// as it's submitted.
func Example() {
	port := input.NewText().Label("Port").Restrict(unicode.IsDigit).Limit(5).Counter(true).
		Validate(func(v string) error {
			if n, _ := strconv.Atoi(v); n < 1 || n > 65535 {
				return errors.New("must be between 1 and 65535")
			}
			return nil
		})

	typeText(port, "80a80-0")
	fmt.Println(port.Value(), port.Err())
	port.Check() // as a form does when it's submitted
	fmt.Println(show(port, 40, 2))
	// Output:
	// 80800 must be between 1 and 65535
	// Port  80800                       5/5 ✗
	//      must be between 1 and 65535
}

// Ghost text completes what's typed, and tab takes it.
func ExampleComplete() {
	cmd := input.NewText().Prefix("$").Suggest(input.Complete("git status", "git switch main"))
	typeText(cmd, "git sw")
	fmt.Println(show(cmd, 40, 1))
	cmd.HandleKey(tea.KeyPressMsg{Code: tea.KeyTab}, nil)
	fmt.Println(cmd.Value())
	// Output:
	//  $ git switch main                [tab]
	// git switch main
}

// Each look of the field, a label on a boxed field's border.
func ExampleStylesFor() {
	sc := style.Default().Scope
	for _, look := range []input.Look{input.Inset, input.Boxed, input.Underline, input.Inline} {
		in := input.NewText().Styles(input.StylesFor(sc, look)).Label("Branch").
			Clearable(true).SetValue("feat/petals")
		in.Blur()
		fmt.Println(show(in, 32, 3))
	}
	// Output:
	// Branch  feat/petals           ×
	// ╭─ Branch ─────────────────────╮
	// │ feat/petals                × │
	// ╰──────────────────────────────╯
	// Branch feat/petals             ×
	//        ─────────────────────────
	// Branch feat/petals             ×
}

// typeArea types s into a, a key at a time, a newline with enter.
func typeArea(a *input.Area, s string) {
	for _, r := range s {
		msg := tea.KeyPressMsg{Code: r, Text: string(r)}
		if r == '\n' {
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		}
		a.HandleKey(msg, nil)
	}
}

// A commit message, boxed with its label and counter on the border, that
// grows from 2 rows to 4 as it's typed, its lines wrapping at words.
func ExampleArea() {
	msg := input.NewArea().Styles(input.StylesFor(style.Default().Scope, input.Boxed)).
		Label("Commit message").Rows(2, 4).Limit(500).Counter(true)
	msg.Blur()
	fmt.Println(show(msg, 40, 6))

	msg.Focus()
	typeArea(msg, "fix(router): keep the trailing slash\n\nCompare cleaned paths.")
	fmt.Println(show(msg, 40, 6))
	// Output:
	// ╭─ Commit message ───────────── 0/500 ─╮
	// │                                      │
	// │                                      │
	// ╰──────────────────────────────────────╯
	// ╭─ Commit message ──────────── 60/500 ─╮
	// │ fix(router): keep the trailing       │
	// │ slash                                │
	// │                                      │
	// │ Compare cleaned paths.               │
	// ╰──────────────────────────────────────╯
}

// Line numbers and a prompt go before the rows, a number on a line's first.
func ExampleArea_LineNumbers() {
	quote := input.NewArea().Rows(1, 4).LineNumbers(true).Prompt("> ").
		SetValue("Keyboard first,\nmouse equal: anything that looks clickable is.")
	quote.Blur()
	fmt.Println(show(quote, 36, 4))
	// Output:
	//  1 > Keyboard first,
	//  2 > mouse equal: anything that
	//    > looks clickable is.
}
