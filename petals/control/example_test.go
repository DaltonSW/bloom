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
		Styles(control.ButtonStylesFor(sc, style.Primary, style.Solid)).
		OnPress(func() tea.Cmd {
			fmt.Println("saved")
			return nil
		})

	fmt.Println(show(save, 30, 1))
	// A program that routes keys itself passes them on; one that routes
	// them with Root.Key needn't.
	save.HandleKey(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	// Output:
	//  ✓ Save ctrl+s
	// saved
}

// Every variant, in one tone.
func ExampleButtonStylesFor() {
	sc := style.Default().Scope
	var row []bloom.Child
	for _, v := range style.Variants() {
		row = append(row, control.NewButton("Save").Styles(control.ButtonStylesFor(sc, style.Primary, v)))
	}
	fmt.Println(show(bloom.Row(row...).Gap(1), 40, 1))
	// Output:
	//  Save   Save  [ Save ]  Save  Save
}

// A boxed button, three rows tall.
func ExampleBoxedButtonStylesFor() {
	sc := style.Default().Scope
	b := control.NewButton("Save").Styles(control.BoxedButtonStylesFor(sc, style.Primary, style.Outline))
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

// A choice of deploy strategies, as radios, one of which can't be chosen.
func ExampleNewChoice() {
	c := control.NewChoice(
		control.Option[string]{Value: "rolling", Label: "Rolling", Detail: "one pod at a time"},
		control.Option[string]{Value: "bluegreen", Label: "Blue/green", Detail: "swap all at once"},
		control.Option[string]{Value: "canary", Label: "Canary", Disabled: true, Why: "needs a service mesh"},
	).OnChange(func(msg control.ChoiceMsg[string]) tea.Cmd {
		fmt.Println("chose", msg.Value)
		return nil
	})

	fmt.Println(show(c, 30, 5))
	// A program that routes keys itself passes them on; one that routes
	// them with Root.Key needn't.
	c.Focus()
	c.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	// Canary, the last, can't be chosen, so this down goes on to the owner.
	c.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	// Output:
	// (•) Rolling
	//     one pod at a time
	// ( ) Blue/green
	//     swap all at once
	// ( ) Canary
	// chose bluegreen
}

// Every look.
func ExampleChoiceStylesFor() {
	sc := style.Default().Scope
	for _, look := range control.ChoiceLooks() {
		c := control.NewChoice(
			control.Option[int]{Value: 1, Label: "Day"},
			control.Option[int]{Value: 7, Label: "Week"},
			control.Option[int]{Value: 30, Label: "Month"},
		).Styles(control.ChoiceStylesFor(sc, look, style.Primary)).Across(true)
		c.SetValue(7)
		fmt.Println(show(c, 50, 3))
	}
	// Output:
	// ( ) Day  (•) Week  ( ) Month
	// │ Day  Week  Month │
	// ╭───────╮ ╭───────╮ ╭───────╮
	// │ Day   │ │ Week  │ │ Month │
	// ╰───────╯ ╰───────╯ ╰───────╯
	// ‹ Week  ›
}

// The radio marks, and the ends of segments or the arrows of a cycle, are
// strings of the styles, to draw in any characters.
func ExampleChoiceStyles_marks() {
	st := control.ChoiceStylesFor(style.Default().Scope, control.Radios, style.Primary)
	st.On, st.Off = "[x]", "[ ]"
	c := control.NewChoice(
		control.Option[string]{Value: "s", Label: "Small"},
		control.Option[string]{Value: "l", Label: "Large"},
	).Styles(st)
	fmt.Println(show(c, 20, 2))

	st = control.ChoiceStylesFor(style.Default().Scope, control.Cycle, style.Primary)
	st.Open, st.Close = "<", ">"
	fmt.Println(show(c.Styles(st), 20, 1))
	// Output:
	// [x] Small
	// [ ] Large
	// < Small >
}

// A required choice starts with none chosen, and is invalid until the user
// chooses one, such as for a form.
func ExampleChoice_Required() {
	c := control.NewChoice(
		control.Option[string]{Value: "s", Label: "Small"},
		control.Option[string]{Value: "l", Label: "Large"},
	).Required(true)
	fmt.Println(c.Check())
	fmt.Println(show(c, 20, 3))
	// Output:
	// required
	// ( ) Small
	// ( ) Large
	// ✗ required
}

// An option's key chooses it, its letter underlined in the label.
func ExampleOption_key() {
	c := control.NewChoice(
		control.Option[string]{Value: "a", Label: "Apples", Key: "a"},
		control.Option[string]{Value: "p", Label: "Pears", Key: "p"},
	).Across(true)
	c.Focus()
	c.HandleKey(tea.KeyPressMsg{Code: 'p', Text: "p"})
	v, _ := c.Value()
	fmt.Println(v)
	// Output:
	// p
}

// A checkbox, with a detail under its label, flipped by its key.
func ExampleNewCheckbox() {
	deploys := control.NewCheckbox("Deploys").Detail("when one fails or is promoted").
		OnChange(func(msg control.ToggleMsg) tea.Cmd {
			fmt.Println("deploys", msg.State)
			return nil
		})
	fmt.Println(show(deploys, 40, 2))
	// A program that routes keys itself passes them on; one that routes
	// them with Root.Key needn't.
	deploys.Focus()
	deploys.HandleKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	fmt.Println(show(deploys, 40, 1))
	// Output:
	// [ ] Deploys
	//     when one fails or is promoted
	// deploys checked
	// [x] Deploys
}

// A switch, for a setting that takes effect at once.
func ExampleNewSwitch() {
	deploy := control.NewSwitch("Auto-deploy")
	fmt.Println(show(deploy, 30, 1))
	deploy.SetChecked(true)
	fmt.Println(show(deploy, 30, 1))
	// Output:
	// ○─── Auto-deploy
	// ━━━● Auto-deploy
}

// Every look, checked and not.
func ExampleToggleStylesFor() {
	sc := style.Default().Scope
	for _, look := range control.ToggleLooks() {
		st := control.ToggleStylesFor(sc, look, style.Primary)
		on := control.NewCheckbox("On").Styles(st).SetChecked(true)
		off := control.NewCheckbox("Off").Styles(st)
		fmt.Println(show(bloom.Row(on, off).Gap(2), 40, 1))
	}
	// Output:
	// [x] On  [ ] Off
	// ☑ On  ☐ Off
	// ━━━● On  ○─── Off
	// ━━━● On  ●━━━ Off
	// ···● On  ●··· Off
	// [  ■] On  [■  ] Off
	// (  ●) On  (●  ) Off
	// [  ON ] On  [ OFF ] Off
}

// A group under a select-all, which is mixed while only some of its items
// are checked. Flipped, it checks every item that can be changed: billing
// can't, so it stays mixed.
func ExampleNewGroup() {
	all := control.NewCheckbox("Notify me about")
	g := control.NewGroup(all,
		control.NewCheckbox("Deploys").SetChecked(true),
		control.NewCheckbox("Incidents"),
		control.NewCheckbox("Billing").Status(feedback.Denied, "admins only"),
	)
	fmt.Println(show(g, 30, 4))
	all.Flip()
	fmt.Println(all.State())
	fmt.Println(show(g, 30, 4))
	// Output:
	// [-] Notify me about
	//     [x] Deploys
	//     [ ] Incidents
	//     [ ] ⊘ Billing
	// mixed
	// [-] Notify me about
	//     [x] Deploys
	//     [x] Incidents
	//     [ ] ⊘ Billing
}
