// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package control holds the petals of choices and forms. [Button] is a
// clickable action that shows its key, in the variants and tones every
// petal shares, [Choice] is one of a few options, as radio buttons,
// segments, cards or a cycle, and [Toggle] is a checkbox or a switch, alone
// or in a [Group] under a select-all:
//
//	save := control.NewButton("Save").Key(keys.Save).FocusFrom(&m.focus).
//		Tone(style.Primary).OnPress(m.save)
//
//	plan := control.NewChoice(
//		control.Option[string]{Value: "free", Label: "Free", Detail: "1 seat"},
//		control.Option[string]{Value: "team", Label: "Team", Detail: "10 seats"},
//	).FocusFrom(&m.focus).Look(control.Cards)
//
//	wrap := control.NewSwitch("Wrap lines").FocusFrom(&m.focus).OnChange(m.setWrap)
//
// # Button looks
//
// [Button.Tone] and [Button.Variant] draw a button in any [style.Tone] and
// [style.Variant], one row tall, as [style.Scope.Tone] draws them: solid,
// soft, an outline in brackets, a ghost, or a link. It's neutral and solid
// unless they're set. [Button.Boxed] frames it in a line, three rows tall.
// [Button.Glyph] goes before the label.
//
//	solid  soft  outline   ghost  link   boxed
//	 Save   Save  [ Save ]  Save  Save   ╭──────╮
//	                                     │ Save │
//	                                     ╰──────╯
//
// # Button keys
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
// The button's own bindings, in [DefaultButtonKeyMap], by ID, which press it
// while it has focus:
//
//	button.press  enter, space  press the button, or hold it
//
// # Pressing a button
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
// # Buttons that can't be pressed
//
// [Button.Disabled] dims a button and takes it out of the focus order.
// [Button.Status] marks it as [feedback] marks an action everywhere: a mark
// before its label, dimmed where it can't run, and why in its tooltip. A
// button whose status keeps it from running still takes focus, so the
// keyboard reaches why, and a press shows why rather than running.
// [Button.SetLoading] shows a spinner in place of the glyph, or over the
// label, keeping the button's width, and takes no presses meanwhile.
//
// # Routing a button
//
// The button's node has its keys, for [bloom.Root.Update] to route to it, and
// its own key on a node around it. Give it the model's focus with
// [Button.FocusFrom], and tab and a click move the focus to it. Pass a
// button that's held or loads every message, for its hold and its spinner:
//
//	cmd, _ := m.save.Update(msg)
//
// A program that routes keys itself, without the Root, gives them to
// [Button.HandleKey], which handles them as [key.Run] does.
//
// # Button styles
//
// [ButtonStyles] is how the button looks in each state, for looks its tone
// and variant don't give, set with [Button.Styles] or [Button.StylesFunc].
// Start from a [style.Scope]'s: [DefaultButtonStyles], [ButtonStylesFor] a
// tone and a variant, or [BoxedButtonStylesFor]. Its
// marks are [feedback.Styles], and its flash is the theme's motion, so
// motion turned off turns it off, and the spinner stands still.
//
// # Choice looks
//
// [Choice.Look] lays a choice's options out as one of four [ChoiceLook]s,
// and [Choice.Tone] sets its [style.Tone]. [Radios] and [Cards] are laid out down,
// or across with [Choice.Across], where they wrap onto more rows when
// there's no room for them; [Segments] and [Cycle] are always across.
// Each option's [Option.Detail] is under its label, for radios and cards.
//
//	radios                 segments                    cards
//	( ) Rolling            │ Logs  Metrics  Traces │   ╭─────────╮ ╭─────────╮
//	    one pod at a time                              │ Starter │ │ Team    │
//	(•) Blue/green                                     │ $0      │ │ $12     │
//	    swap all at once                               ╰─────────╯ ╰─────────╯
//
//	cycle
//	‹  weekly  ›
//
// A cycle shows only the option chosen, between arrows that step to the
// one before or after it, as in a list of settings, where there's no room
// for every option.
//
// The thumb of segments, the fill the option chosen is on, slides to the
// next one chosen, over those between, as [style.MotionChange] moves: with
// motion reduced or off, it moves at once.
//
// # Choosing
//
// A choice is one stop for tab, and its keys choose as they move, as radio
// buttons do: the arrows choose the option before or after, passing over
// those that can't be chosen, and home and end the first and last. At the
// first or last option, an arrow goes on to the nodes around the choice,
// such as a form that moves on with it. A cycle takes only left and right,
// which go round from the last option to the first, and leaves up and down
// to the nodes around it, such as a list of settings; a click on one of
// its arrows steps by it. [Option.Key], such as "b", chooses
// its option while the choice has focus, its letter underlined in the
// label. A click chooses the option it's on, and focuses the choice,
// without showing the focus until a key is pressed, as a button does.
//
// Chosen by the user, the choice runs [Choice.OnChange], or sends a
// [ChoiceMsg]. [Choice.SetValue], [Choice.Select] and [Choice.Clear] set
// it for a program, sending nothing. A new choice has its first option
// that can be chosen chosen; Clear leaves none chosen.
//
// [Choice.Required] starts a choice with none chosen, so the user has to
// choose, and makes it invalid until they do: [Choice.Err] is
// [ErrRequired]. [Choice.Check], such as when a form is submitted, returns
// the error and shows it under the options, until one is chosen.
//
// [Option.Disabled] shows an option that can't be chosen, subtle and struck
// through, with [Option.Why] in its tooltip, which a click on it, or its
// key, shows for a while. [Choice.Disabled] dims every option, and takes
// the choice out of the focus order.
//
// The choice's bindings, in [DefaultChoiceKeyMap], by ID, which choose
// while it has focus:
//
//	choice.up     up, k     choose the option before, but in a cycle
//	choice.down   down, j   choose the option after, but in a cycle
//	choice.left   left, h   choose the option before
//	choice.right  right, l  choose the option after
//	choice.first  home      choose the first option
//	choice.last   end       choose the last option
//
// Help shows the arrows the choice is laid out by, and lists each option's
// key by its label, as [key.Binding.Secondary], as the option shows it.
// Pass the choice every message, for the frames of the thumb as it slides:
//
//	cmd, _ := m.plan.Update(msg)
//
// # Choice styles
//
// [ChoiceStyles], from [ChoiceStylesFor] a look and a tone, and set with
// [Choice.Styles] or [Choice.StylesFunc], is how each option looks in each state, the marks of
// radios, the ends of the bar of segments or the arrows of a cycle, the
// error, and how the thumb slides. The marks, ends and arrows are strings,
// for any characters, such as "[x]" and "[ ]" for radios. Where
// colors can't show, the option chosen is still set apart: by its mark, by
// the thumb in reverse video, or by a card's thick line, and the focus by
// an underline.
//
// # Toggle looks
//
// [Toggle.Look] draws a toggle as one of eight [ToggleLook]s, two
// checkboxes, and six switches, for settings that take effect at once, and
// [Toggle.Tone] sets its [style.Tone]. Make one with [NewCheckbox] or
// [NewSwitch], which differ only in the look they start with: [Brackets] and
// [Rail]. For anything else, give [Toggle.Styles] or [Toggle.StylesFunc] a
// [ToggleStyles], from [ToggleStylesFor] a look and a tone.
//
//	             checked   unchecked   mixed
//	brackets     [x]       [ ]         [-]
//	glyphs       ☑         ☐           ⊟
//	rail         ━━━●      ○───        ──◐─
//	heavyrail    ━━━●      ●━━━        ━━●━
//	dots         ···●      ●···        ··●·
//	square       [  ■]     [■  ]       [ ■ ]
//	round        (  ●)     (●  )       ( ● )
//	onoff         ON       OFF           –
//
// A switch's knob slides to its value, as [style.MotionChange] moves, the
// rail filling in behind it: with motion reduced or off, it moves at once.
// Its rail and knob are in the tone while it's on, and quiet otherwise. But
// for [OnOff], whose words sit in a well of the soft fill, or between
// brackets where that doesn't show, none needs a fill, so each looks the
// same at any depth; and where colors can't show, the value is still set
// apart, by the mark, or by where the knob is.
//
// [Toggle.Detail] is under the label, in line with it, wrapped to the room
// it's given. A toggle with no label, such as a switch in a table, shows
// the focus on its mark, or its switch.
//
// # Toggling
//
// A toggle is a stop for tab, and space flips it while it has focus: from
// checked to unchecked, and from unchecked or mixed to checked, but for a
// select-all, which flips its items (see Groups). A click
// anywhere on it, its label and detail too, flips it and focuses it,
// without showing the focus until a key is pressed, as a button does.
// Changed by the user, it runs [Toggle.OnChange], or sends a [ToggleMsg].
// [Toggle.SetState] and [Toggle.SetChecked] set it for a program, sending
// nothing.
//
// [Toggle.Disabled] dims a toggle and takes it out of the focus order.
// [Toggle.Status] marks one that can't be changed as [feedback] marks an
// action everywhere: a mark before its label, which is struck through, and
// why in its tooltip, on hover. It still takes focus, so the keyboard
// reaches why, and a key or a click shows it for a while, changing nothing.
//
// The toggle's bindings, in [DefaultToggleKeyMap], by ID:
//
//	toggle.flip  space  check or uncheck it, or turn it on or off
//
// Enter is left to the nodes around it, such as a form that submits on
// it. Pass the toggle every message, for the frames of a switch's knob as it slides:
//
//	cmd, _ := m.wrap.Update(msg)
//
// # Groups
//
// [NewGroup] puts toggles under a select-all, which is checked or
// unchecked while every item is, and [Mixed] otherwise. Flipped, it
// checks every item that can be changed, or unchecks them once each one
// is: an item that's disabled, or whose status keeps it from being
// changed, keeps its value. Each toggle is still its own stop for tab, and
// runs its own OnChange as the user changes it, through the select-all or
// not. A Group is a [bloom.Child] that lays the select-all out over its
// items, indented to its label:
//
//	[-] Notify me about
//	    [x] Deploys
//	        when one fails or is promoted
//	    [ ] Incidents
//	    [x] ⊘ Billing
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Tone
// [style.MotionChange]: https://pkg.go.dev/bloomfx.dev/bloom/style#MotionChange
// [style.Variant]: https://pkg.go.dev/bloomfx.dev/bloom/style#Variant
// [style.Scope.Tone]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope.Tone
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Focus.Visible]: https://pkg.go.dev/bloomfx.dev/bloom#Focus.Visible
package control
