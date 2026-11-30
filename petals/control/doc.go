// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package control holds the petals of choices and forms. [Button] is a
// clickable action that shows its key, in the variants and tones every
// petal shares:
//
//	save := control.NewButton("Save").Key(keys.Save).FocusFrom(&m.focus).
//		Styles(control.StylesFor(sc, style.Primary, style.Solid)).
//		OnPress(m.save)
//
// # Looks
//
// [StylesFor] draws a button in any [style.Tone] and [style.Variant], one
// row tall, as [style.Scope.Tone] draws them: solid, soft, an outline in
// brackets, a ghost, or a link. [BoxedStylesFor] frames it in a line,
// three rows tall. [Button.Glyph] goes before the label.
//
//	solid  soft  outline   ghost  link   boxed
//	 Save   Save  [ Save ]  Save  Save   ╭──────╮
//	                                     │ Save │
//	                                     ╰──────╯
//
// # Keys
//
// [Button.Key] is the key that presses the button from anywhere, such as
// ctrl+s. It's a part of the button, after the label: a solid or soft
// button's on a fill of its own a step from the face's, where the terminal
// shows the two apart, and otherwise in the face, quieter than the label.
// With [Button.Mnemonic] it's the label's letter, underlined, instead:
//
//	solid, soft       outline, boxed     ghost, link     mnemonic
//	 Save  ctrl+s     [ Save ctrl+s ]    Save ctrl+s     Save (S underlined)
//
// The key takes keys as long as no node the button is inside has focus, or
// one of them does, and [bloom.Root.Bindings] lists it, by its label, for
// help, as a [key.Binding.Secondary] one: as the button shows it, short
// help, such as a footer, leaves it out. [Button.ShowKey] shows a key bound
// elsewhere, such as on the dialog the button is in; mark that one
// secondary where it's bound, for the same.
//
// The button's own bindings, in [DefaultKeyMap], by ID, which press it
// while it has focus:
//
//	button.press  enter, space  press the button, or hold it
//
// # Pressing
//
// A click presses the button as the mouse button comes up over it, and it
// shows pressed while the button is down. A click focuses it too, without
// showing the focus, which shows once a key is pressed, as a browser's
// :focus-visible does (see [bloom.Focus.Visible]). A key, or
// [Button.Press], flashes it pressed. Pressed, it runs [Button.OnPress],
// or sends a [PressMsg].
//
// [Button.Hold] makes a button that's held to press, for an action that
// can't be undone: its fill grows across it, and letting go sooner presses
// nothing. The mouse holds it down; a key holds it while the terminal
// repeats it, or until the key comes up, in a terminal that reports that.
//
// # Can't press
//
// [Button.Disabled] dims a button and takes it out of the focus order.
// [Button.Status] marks it as [feedback] marks an action everywhere: a mark
// before its label, dimmed where it can't run, and why in its tooltip. A
// button whose status keeps it from running still takes focus, so the
// keyboard reaches why, and a press shows why rather than running.
// [Button.SetLoading] shows a spinner in place of the glyph, or over the
// label, keeping the button's width, and takes no presses meanwhile.
//
// # Routing
//
// The button's node has its keys, for [bloom.Root.Key] to route to it, and
// its own key on a node around it. Give it the model's focus with
// [Button.FocusFrom], and tab and a click move the focus to it. Pass a
// button that's held or loads the program's other messages, for its hold
// and its spinner:
//
//	cmd, _ := m.save.Update(msg)
//
// A program that routes keys itself, without Root.Key, passes it keys too,
// which it handles as [key.Run] does.
//
// # Styles
//
// [Styles] is how the button looks in each state, from a [style.Scope]:
// [DefaultStyles], a neutral solid button, [StylesFor] a tone and a
// variant, or [BoxedStylesFor]. Its marks are [feedback.Styles], and its
// flash is the theme's motion, so motion turned off turns it off, and the
// spinner stands still.
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Tone
// [style.Variant]: https://pkg.go.dev/bloomfx.dev/bloom/style#Variant
// [style.Scope.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope.Tone
// [bloom.Root.Key]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Key
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Focus.Visible]: https://pkg.go.dev/bloomfx.dev/bloom#Focus.Visible
package control
