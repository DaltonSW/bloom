// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast_test

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback/toast"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// theme is used by the examples. Its motion is off, so toasts show at once.
var theme = style.New(style.Derive(style.Colors{}, style.Depth16), style.WithMotion(anim.Off))

// Toasts stack in the bottom right corner with the newest nearest the edge,
// each counting down. Showing a toast that says the same as one that's shown
// counts that one up.
func ExampleStack_Show() {
	ui := bloom.New(bloom.WithTheme(theme))
	s := toast.New(ui)
	s.Show(toast.Success("Deployed web-api").Detail("v2.14.0 · 3 replicas"))
	s.Show(toast.Error("Connection lost"))
	s.Show(toast.Error("Connection lost"))

	fmt.Println(trim(ui.Render(44, 12, s.Attach(bloom.Text("page")))))
	// Output:
	// page
	//                ╭──────────────────────────╮
	//                │ ✓ Deployed web-api       │
	//                │   v2.14.0 · 3 replicas   │
	//                │   ━━━━━━━━━━━━━━━━━━━━━━ │
	//                ╰──────────────────────────╯
	//
	//                ╭──────────────────────────╮
	//                │ ✗ Connection lost ×2     │
	//                │   ━━━━━━━━━━━━━━━━━━━━━━ │
	//                ╰──────────────────────────╯
}

// With a queue, toasts past the most shown wait until others go, and a count
// says how many.
func ExampleStack_Queue() {
	ui := bloom.New(bloom.WithTheme(theme))
	s := toast.New(ui).Max(1).Queue(true)
	s.Show(toast.Error("Couldn't publish"))
	s.Show(toast.Success("Deployed web-api"))
	s.Show(toast.Info("Build cache warmed"))
	fmt.Println(trim(ui.Render(40, 7, s.Attach(bloom.Text("page")))))
	// Output:
	// page
	//                                +2 more
	//            ╭──────────────────────────╮
	//            │ ✗ Couldn't publish       │
	//            │   ━━━━━━━━━━━━━━━━━━━━━━ │
	//            ╰──────────────────────────╯
}

// A toast with an Undo button, whose key works wherever the focus is while
// the toast shows. It's drawn as a pill: one line, filled with its tone.
func ExampleToast_Action() {
	ui := bloom.New(bloom.WithTheme(theme))
	s := toast.New(ui).Variant(toast.Pill)
	undo := key.New("app.undo", "undo", "u")
	s.Show(toast.Neutral("Moved 3 files to the trash").Action("Undo", undo, func() tea.Cmd {
		return nil // put the files back
	}))

	fmt.Println(trim(ui.Render(48, 3, s.Attach(bloom.Text("page")))))
	// Output:
	// page
	//        • Moved 3 files to the trash  Undo u
}

// A toast for work under way spins until the work is done. The result then
// takes its place.
func ExampleStack_Promise() {
	ui := bloom.New(bloom.WithTheme(theme))
	s := toast.New(ui)
	cmd := s.Promise(toast.Loading("Publishing release"), func() toast.Toast {
		return toast.Success("Published v2.14.0")
	})
	fmt.Println(trim(ui.Render(40, 6, s.Attach(bloom.Text("page")))))

	// A program runs the work, and passes the message it returns to
	// the stack.
	work := cmd().(tea.BatchMsg)
	s.Update(work[len(work)-1]())
	fmt.Println(trim(ui.Render(40, 6, s.Attach(bloom.Text("page")))))
	// Output:
	// page
	//
	//            ╭──────────────────────────╮
	//            │ … Publishing release     │
	//            ╰──────────────────────────╯
	//
	// page
	//            ╭──────────────────────────╮
	//            │ ✓ Published v2.14.0      │
	//            │   ━━━━━━━━━━━━━━━━━━━━━━ │
	//            ╰──────────────────────────╯
}

func trim(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
