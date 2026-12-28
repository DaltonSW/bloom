// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay_test

import (
	"fmt"
	"image"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/overlay"
	"github.com/charmbracelet/x/ansi"
)

// A popover a cell away from the button it hangs from, whose arrow
// points at it across the gap.
func ExampleFloat_Attach() {
	ui := bloom.New()
	pop := overlay.New(ui, "deploy").Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)
	pop.Open()

	button := bloom.Text("[deploy]").ID("deploy").On(on.Press(pop.Toggle))
	card := bloom.Column(bloom.Text("api → prod-eu-1"), bloom.Text("last: 2h ago"))
	layout := bloom.Column(bloom.Fixed(1, bloom.Row(bloom.Fixed(8, nil), bloom.Auto(pop.Attach(button, card)))))

	fmt.Println(trim(ui.Render(28, 6, layout)))
	// Output:
	//         [deploy]
	//            │
	//    ╭───────┴───────╮
	//    │api → prod-eu-1│
	//    │last: 2h ago   │
	//    ╰───────────────╯
}

// A context menu, with its top-left corner where it was right clicked, in
// the app's own overlay.
func ExampleFloat_At() {
	ui := bloom.New()
	menu := overlay.New(ui, "files").Side(bloom.BottomRight, bloom.Start)
	// Where on.RightClickAt reported the click, relative to the list.
	at := image.Pt(3, 1)
	menu.At(image.Rectangle{Min: at, Max: at}).Open()

	files := bloom.Column(bloom.Text("go.mod"), bloom.Text("main.go"), bloom.Text("view.go")).ID("files")
	items := bloom.Column(bloom.Text("Open"), bloom.Text("Rename"), bloom.Text("Delete"))
	layout := bloom.Overlay(files, menu.Layer(items))

	fmt.Println(trim(ui.Render(16, 6, layout)))
	// Output:
	// go.mod
	// mai╭──────╮
	// vie│Open  │
	//    │Rename│
	//    │Delete│
	//    ╰──────╯
}

// trim strips s of its styles and of the spaces that end its lines.
func trim(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
