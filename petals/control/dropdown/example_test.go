// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control/dropdown"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// show draws s, without its styles, trimming the spaces at the ends of its
// lines.
func show(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// A select of a few plans, one picked.
func Example() {
	plan := dropdown.New(
		dropdown.Option[string]{Value: "free", Label: "Free"},
		dropdown.Option[string]{Value: "team", Label: "Team"},
		dropdown.Option[string]{Value: "business", Label: "Business"},
	).Label("Plan")
	plan.SetValue("team")

	fmt.Println(show(bloom.Render(24, 1, plan)))
	// Output:
	// Plan  Team            ▾
}

// The field and the page preview the option under the cursor as it moves,
// until it's picked, or the menu closes and puts the value back.
func ExampleSelect_OnPreview() {
	// A theme with motion off, so the menu opens at once in a frame drawn
	// without a program's frames to fade it in.
	sc := style.New(style.Derive(style.Colors{}, style.Depth16), style.WithMotion(anim.Off)).Scope
	page := "Frankfurt"
	region := dropdown.New(
		dropdown.Option[string]{Value: "Dublin", Label: "Dublin", Detail: "eu-west-1"},
		dropdown.Option[string]{Value: "Frankfurt", Label: "Frankfurt", Detail: "eu-central-1"},
		dropdown.Option[string]{Value: "Paris", Label: "Paris", Detail: "eu-west-3"},
	).Styles(dropdown.DefaultStyles(sc)).OnPreview(func(msg dropdown.PreviewMsg[string]) tea.Cmd {
		page = msg.Value
		return nil
	})
	region.SetValue("Frankfurt")

	ui := bloom.New()
	layout := bloom.Column(bloom.Fixed(1, region), bloom.Fill(nil))
	region.Open()
	ui.Render(30, 7, layout)
	region.Update(tea.KeyPressMsg{Code: tea.KeyDown}, ui.Frame())

	fmt.Println(show(ui.Render(30, 7, layout)))
	fmt.Println("page:", page)
	// Output:
	//  Paris                      ▴
	// ╭────────────────────────────╮
	// │    Dublin     eu-west-1    │
	// │  ✓ Frankfurt  eu-central-1 │
	// │▎   Paris      eu-west-3    │
	// ╰───────────── esc restores ─╯
	// page: Paris
}

// A select framed in a line, its label on the line.
func ExampleStylesFor() {
	sc := style.Default().Scope
	size := dropdown.New(
		dropdown.Option[int]{Value: 12, Label: "12 pt"},
		dropdown.Option[int]{Value: 14, Label: "14 pt"},
	).Label("Font size").Styles(dropdown.StylesFor(sc, dropdown.Boxed))
	size.SetValue(14)

	fmt.Println(show(bloom.Render(24, 3, size)))
	// Output:
	// ╭─ Font size ──────────╮
	// │ 14 pt              ▾ │
	// ╰──────────────────────╯
}
