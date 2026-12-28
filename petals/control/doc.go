// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package control holds the petals for choices and forms: buttons, choices,
// checkboxes and switches.
//
//   - [Button] is a clickable action that shows its key. It comes in the
//     variants and tones every petal shares.
//   - [Choice] picks one of a few options, shown as radio buttons, segments,
//     cards or a cycle.
//   - [Toggle] is a checkbox or a switch, used alone or in a [Group] under
//     a select-all.
//
// For example:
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
// [style.Variant], as [style.Scope.Tone] draws them. The variants are
// solid, soft, an outline in brackets, a ghost, and a link. The default is
// neutral and solid. A button is one row tall, or three rows with
// [Button.Boxed], which draws a line around it. [Button.Glyph] sets what
// goes before the label.
//
//	solid  soft  outline   ghost  link   boxed
//	 Save   Save  [ Save ]  Save  Save   ╭──────╮
//	                                     │ Save │
//	                                     ╰──────╯
//
// # Button keys
//
// [Button.Key] sets a key that presses the button from anywhere, for example
// ctrl+s. The key is drawn as part of the button, after the label. On a
// solid or soft button, the key has a fill of its own, one step from the
// face's fill, if the terminal can show the two apart. Otherwise the key is
// drawn on the face, quieter than the label. With [Button.Mnemonic], the key
// is shown by underlining its letter in the label instead:
//
//	solid, soft       outline, boxed     ghost, link     mnemonic
//	 Save  ctrl+s     [ Save ctrl+s ]    Save ctrl+s     Save (S underlined)
//
// The key works wherever the focus is, unless the button is inside a node
// that can take focus. It then works only while that node, or a node inside
// it, has the focus.
//
// [bloom.Root.Bindings] lists the key for help, under the key's own label,
// as a [key.Binding.Secondary] binding. The button already shows the key, so
// short help, for example a footer, leaves it out.
//
// [Button.ShowKey] shows a key that is bound elsewhere, for example on the
// dialog the button is in. Mark that binding secondary where it's bound, for
// the same reason.
//
// The button's own bindings press it while it has focus. They are in
// [DefaultButtonKeyMap], with these IDs:
//
//	button.press  enter, space  press the button, or hold it
//
// # Pressing a button
//
// A click presses the button when the mouse button comes up over it. The
// button is drawn pressed while the mouse button is down over it. A key, or
// [Button.Press], draws it pressed for a moment. A pressed button runs
// [Button.OnPress], or sends a [PressMsg] if OnPress isn't set.
//
// A click also focuses the button, but the focus isn't drawn until a key is
// pressed, as with a browser's :focus-visible (see [bloom.Focus.Visible]).
//
// [Button.Hold] makes a button that must be held down to press it, for
// an action that can't be undone. A fill grows across the button while
// it's held, and letting go early presses nothing. The mouse holds the
// button while the mouse button is down on it. A key holds it while the
// terminal repeats the key, or until the key comes up in a terminal that
// reports key releases.
//
// # Buttons that can't be pressed
//
// [Button.Disabled] dims a button and takes it out of the focus order.
//
// [Button.Status] marks a button the way [feedback] marks actions
// everywhere. The button gets a mark before its label and a tooltip that
// says why, and is dimmed if it can't run. A button whose status keeps it
// from running still takes focus, so that keyboard users can reach the
// reason. Pressing it shows the reason and runs nothing.
//
// [Button.SetLoading] shows a spinner in place of the glyph, or over the
// label if there is no glyph. The button keeps its width, and takes no
// presses while it's loading.
//
// # Routing a button
//
// The button's node carries the bindings that work while it has focus, and a
// node around it carries the button's own key. [bloom.Root.Update] routes
// keys to both. Give the button the model's focus with [Button.FocusFrom],
// so that tab and a click can focus it. If the button uses a hold or a
// spinner, pass it every message, for its timers and frames:
//
//	cmd, _ := m.save.Update(msg)
//
// A program that routes keys itself, without the Root, passes them to
// [Button.HandleKey], which handles them as [key.Run] does.
//
// # Button styles
//
// [ButtonStyles] holds how the button looks in each state. Set it
// with [Button.Styles] or [Button.StylesFunc], for a look that no
// tone and variant gives. Start from the styles of a
// [style.Scope]: [DefaultButtonStyles], [ButtonStylesFor] a tone
// and a variant, or [BoxedButtonStylesFor].
//
// The status marks are [feedback.Styles]. The flash of a press follows the
// theme's motion, so turning motion off turns the flash off, and the spinner
// stands still.
//
// # Choice looks
//
// [Choice.Look] lays a choice's options out as one of four [ChoiceLook]s,
// and [Choice.Tone] sets its [style.Tone]. [Radios] and [Cards] are laid out
// down the screen, or across with [Choice.Across]. Laid out across, they
// wrap onto more rows when there's no room for them. [Segments] and [Cycle]
// are always laid out across. Radios and cards show each option's
// [Option.Detail] under its label.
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
// A cycle shows only the chosen option, between arrows that step to the
// option before or after it. Use it where there's no room for every option,
// for example in a list of settings.
//
// The chosen segment is drawn on a fill, called the thumb. When another
// segment is chosen, the thumb slides to it across the segments between,
// using the [style.MotionChange] transition. With motion reduced or off, it
// moves at once.
//
// # Choosing
//
// A choice is one stop for tab. As with radio buttons, moving with its keys
// also chooses. The arrows choose the option before or after, passing over
// options that can't be chosen, and home and end choose the first and last.
// At the first or last option, an arrow key goes on to the nodes around the
// choice, for example to a form that moves to its next field.
//
// A cycle takes only left and right, which wrap around from the last option
// to the first. It leaves up and down to the nodes around it, for example a
// list of settings. A click on one of its arrows steps in that direction.
//
// [Option.Key], for example "b", chooses its option while the choice has
// focus. The key's letter is underlined in the label.
//
// A click chooses the option under the pointer and focuses the choice. As
// with a button, the focus isn't drawn until a key is pressed.
//
// When the user chooses another option, the choice runs [Choice.OnChange],
// or sends a [ChoiceMsg] if OnChange isn't set. A program sets the choice
// with [Choice.SetValue], [Choice.Select] and [Choice.Clear], which send
// nothing. A new choice starts with the first option that can be chosen.
// Clear leaves no option chosen.
//
// [Choice.Required] starts a choice with no option chosen, so that the user
// has to choose one. Until they do, the choice is invalid and [Choice.Err]
// returns [ErrRequired]. Call [Choice.Check] when a form is submitted, for
// example. It returns the error, and shows it under the options until one
// is chosen.
//
// [Option.Disabled] shows an option that can't be chosen, in subtle text and
// struck through. Its tooltip is [Option.Why], which also shows for a while
// after a click on the option or a press of its key. [Choice.Disabled] dims
// every option, and takes the choice out of the focus order.
//
// The choice's bindings work while it has focus. They are in
// [DefaultChoiceKeyMap], with these IDs:
//
//	choice.up     up, k     choose the option before, except in a cycle
//	choice.down   down, j   choose the option after, except in a cycle
//	choice.left   left, h   choose the option before
//	choice.right  right, l  choose the option after
//	choice.first  home      choose the first option
//	choice.last   end       choose the last option
//
// Help shows only the arrows that match the choice's layout, up and down or
// left and right. It lists each option's key by the option's label, as a
// [key.Binding.Secondary] binding, because the option already shows it. Pass
// the choice every message, for the frames of the thumb as it slides:
//
//	cmd, _ := m.plan.Update(msg)
//
// # Choice styles
//
// [ChoiceStyles] holds how each option looks in each state, the characters
// the options are drawn with, how the error looks, and how the thumb slides.
// Make it with [ChoiceStylesFor] a look and a tone, and set it with
// [Choice.Styles] or [Choice.StylesFunc].
//
// The marks of radios, the ends of a bar of segments and the arrows of a
// cycle are strings, so they can be any characters, for example "[x]" and
// "[ ]" for radios.
//
// Where colors can't show, the chosen option is still set apart by its mark,
// by a thumb in reverse video, or by a card's thick line. The focus is still
// shown by an underline.
//
// # Toggle looks
//
// [Toggle.Look] draws a toggle as one of nine [ToggleLook]s: two
// checkboxes, and seven switches for settings that take effect at once.
// [Toggle.Tone] sets its [style.Tone]. Make a toggle with [NewCheckbox] or
// [NewSwitch], which differ only in the look they start with: [Brackets] or
// [Rail]. For any other look, give [Toggle.Styles] or [Toggle.StylesFunc] a
// [ToggleStyles], starting from [ToggleStylesFor] a look and a tone.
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
//	pill           ●       ●             ●     (on a fill with round ends)
//
// A switch's knob slides to its value using the [style.MotionChange]
// transition, and the rail fills in behind it. With motion reduced or off,
// it moves at once. The rail and knob are drawn in the tone while the switch
// is on, and are quiet otherwise.
//
// No switch except [OnOff] and [Pill] needs a fill, so the others look the
// same at any color depth. The words of OnOff are drawn on a soft fill, or
// between brackets where that fill doesn't show. A Pill is then between
// parentheses. Its round ends need powerline glyphs, which some terminals
// draw themselves and others take from the font. Where colors can't show, the
// mark or the position of the knob still tells the values apart.
//
// [Toggle.Detail] is shown under the label and aligned with it, wrapped to
// the room it's given. A toggle with no label, for example a switch in a
// table, shows the focus on its mark or its switch.
//
// [Toggle.Trailing] puts the mark or the switch at the right edge of the
// width the toggle is given, for a list of settings:
//
//	Git blame                                      (  ●)
//	Show who last changed the cursor's line
//
// # Toggling
//
// A toggle is one stop for tab, and space flips it while it has focus.
// Flipping checks an unchecked or mixed toggle, and unchecks a checked one.
// A select-all flips its items instead (see Groups).
//
// A click anywhere on the toggle, including its label and detail, flips
// and focuses it. As with a button, the focus isn't drawn until a key
// is pressed.
//
// When the user changes the toggle, it runs [Toggle.OnChange], or sends a
// [ToggleMsg] if OnChange isn't set. A program sets the toggle with
// [Toggle.SetState] and [Toggle.SetChecked], which send nothing.
//
// [Toggle.Disabled] dims a toggle and takes it out of the focus order.
//
// [Toggle.Status] marks a toggle that can't be changed the way [feedback]
// marks actions everywhere. The toggle gets a mark before its label, which
// is struck through, and a tooltip that says why when the pointer is over
// it. It still takes focus, so that keyboard users can reach the reason. A
// key or a click shows the reason for a while and changes nothing.
//
// The toggle's binding is in [DefaultToggleKeyMap], with this ID:
//
//	toggle.flip  space  check or uncheck it, or turn it on or off
//
// Enter is left to the nodes around the toggle, for example a form that
// submits on it. Pass the toggle every message, for the frames of a switch's
// knob as it slides:
//
//	cmd, _ := m.wrap.Update(msg)
//
// # Groups
//
// [NewGroup] puts toggles under a select-all. The select-all is checked
// while every item is checked, unchecked while every item is unchecked, and
// [Mixed] otherwise.
//
// Flipping the select-all checks every item that can be changed, or unchecks
// them if all of those are already checked. An item that is disabled, or
// whose status keeps it from being changed, keeps its value.
//
// Each toggle is still its own stop for tab. It runs its own OnChange
// whenever the user changes it, directly or through the select-all. A Group
// is a [bloom.Child] that lays out the select-all above its items, which are
// indented to line up with its label:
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
