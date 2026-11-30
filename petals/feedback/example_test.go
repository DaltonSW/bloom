// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback_test

import (
	"fmt"
	"strings"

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

// trim strips s of its styles and of the spaces that end its lines.
func trim(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
