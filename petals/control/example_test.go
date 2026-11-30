// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/feedback"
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

// A save button, pressed by its key from anywhere, which it shows.
func Example() {
	sc := style.Default().Scope
	save := control.NewButton("Save").Glyph("✓").
		Key(key.New("app.save", "save", "ctrl+s")).
		Styles(control.StylesFor(sc, style.Primary, style.Solid)).
		OnPress(func() tea.Cmd {
			fmt.Println("saved")
			return nil
		})

	fmt.Println(show(save, 30, 1))
	// A program that routes keys itself passes them on; one that routes
	// them with Root.Key needn't.
	save.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	// Output:
	//  ✓ Save ctrl+s
	// saved
}

// Every variant, in one tone.
func ExampleStylesFor() {
	sc := style.Default().Scope
	var row []bloom.Child
	for _, v := range style.Variants() {
		row = append(row, control.NewButton("Save").Styles(control.StylesFor(sc, style.Primary, v)))
	}
	fmt.Println(show(bloom.Row(row...).Gap(1), 40, 1))
	// Output:
	//  Save   Save  [ Save ]  Save  Save
}

// A boxed button, three rows tall.
func ExampleBoxedStylesFor() {
	sc := style.Default().Scope
	b := control.NewButton("Save").Styles(control.BoxedStylesFor(sc, style.Primary, style.Outline))
	fmt.Println(show(b, 20, 3))
	// Output:
	// ╭──────╮
	// │ Save │
	// ╰──────╯
}

// The key as a letter of the label.
func ExampleButton_Mnemonic() {
	b := control.NewButton("Open").Key(key.New("app.open", "open", "o")).Mnemonic(true)
	fmt.Println(show(b, 20, 1))
	// Output:
	//  Open
}

// A button that can't run says why, and a press runs nothing.
func ExampleButton_Status() {
	b := control.NewButton("Deploy").Status(feedback.Denied, "needs a green build").
		OnPress(func() tea.Cmd {
			fmt.Println("deployed")
			return nil
		})
	fmt.Println(show(b, 20, 1))
	b.Press()
	// Output:
	//  ⊘ Deploy
}
