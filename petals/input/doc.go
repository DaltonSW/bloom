// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package input holds the text-entry petals, which share one editing core,
// [bloomfx.dev/petals/input/textedit]. [Text] is a one-line field, and
// [Area] multi-line text that grows with what's typed:
//
//	port := input.NewText().Label("Port").Restrict(unicode.IsDigit).Limit(5).Counter(true).
//		Validate(checkPort).FocusFrom(&m.focus)
//	msg := input.NewArea().Label("Commit message").Rows(4, 10).Limit(500).Counter(true).
//		FocusFrom(&m.focus)
//
// Most of what follows is said of a Text, and holds for an Area too, but
// where the Area section says otherwise.
//
// # Editing
//
// Typing, the readline keys, shift to select, undo and redo, and cutting and
// pasting are the editing core's. The text is a [bloom.Viewport] with a
// caret, so the mouse is bloom's: a click places the caret, a drag or a
// shift+click selects, and a double click selects a word; Root.CopySelection
// copies what's selected, as it does any other selection. The terminal's own
// cursor is shown at the caret, and the text scrolls sideways to keep it in
// sight.
//
// What goes in is cleaned: escape sequences and control characters are
// dropped, a tab is a space, and pasted lines are joined with spaces.
// [Text.Restrict] lets in only some characters, such as digits,
// [Text.Pattern] only edits that leave a value it matches, and [Text.Limit]
// only so many characters.
//
// # Around the text
//
// [Text.Placeholder] shows while the input is empty, and [Text.Prefix] and
// [Text.Suffix] sit either side of the text, such as an icon or a unit.
// [Text.Suggest] completes what's typed with ghost text, which tab, right at
// the end of the value, or a click takes. [Text.Clearable] adds a button that
// clears the value, and [Text.Counter] counts its characters, of its limit.
// [Text.Label] goes before the field, or on its top edge with the counter in
// a look with a border.
//
// # Text areas
//
// An [Area] is as tall as its text, wrapped at words, between the least and
// most rows of [Area.Rows], past which it scrolls, keeping the caret in
// sight; with no most, it grows into the room it's given. Enter starts a
// line, up and down move by the rows lines wrap to, keeping to a column,
// and pgup and pgdown by the field's height. [Area.Wrap] turns wrapping off,
// for lines that scroll sideways. What's pasted keeps its lines and tabs.
//
// The wheel scrolls the text, by the Root's [bloom.WithWheelStep] rows a
// step, or [Area.WheelStep]'s, and a scrollbar shows on the field's right
// border, or in its last column without one, while the text doesn't all
// fit. [Area.HideScrollbar] leaves them out, for scrollbars drawn outside
// the area, such as on a box around it, following [Area.TextID].
// [Area.LineNumbers] numbers the lines, and [Area.Prompt] and
// [Area.PromptFunc] put a prompt before each row. Its label goes above the
// field and its counter below it, unless the field has a top border to put
// them on. It has no suffix, prefix, suggestions or clear button.
//
// # Validation
//
// [Text.Validate] and [Text.Required] check the value as it changes. Its
// error shows under the field, with the field in its invalid style and a
// mark at its end, once the focus leaves after an edit, or the value is
// submitted or checked with [Text.Check], and from then on as it changes, so
// nothing turns red while the first characters are typed.
//
// # Routing
//
// The field's node has the input's keys, for [bloom.Root.Update] to route to it
// while it has focus, and it captures text, so typing "q" types rather than
// quits. Give the input the model's focus with [Text.FocusFrom], and tab and
// a click move the focus to it. Text the terminal pastes is not a key: pass
// the input every message, with the frame on screen.
//
//	cmd, _ := m.name.Update(msg, m.ui.Frame())
//
// A program that routes keys itself, without the Root, gives them to
// [Text.HandleKey], which handles them as [key.Run] does: the escape hatch,
// without the Root's sequences.
//
// [Text.Keys] adds the owner's handlers to the field's node, after the
// input's own, such as a key that ends the editing.
//
// The input sends a [ChangeMsg] as the user changes the value, and a
// [SubmitMsg] when a valid value is submitted, unless [Text.OnChange] and
// [Text.OnSubmit] say otherwise.
//
// # Keys
//
// The input's bindings, in [DefaultTextKeyMap], by ID, besides those of the
// editing core (see [textedit.DefaultKeyMap]):
//
//	input.accept  tab    take the ghost text (right and end do too, at the end)
//	input.submit  enter  check the value, and send it once it's valid
//	input.clear   esc    clear a clearable input, while it holds a value
//
// An area's, in [DefaultAreaKeyMap], besides the editing core's, whose
// textedit.newline, enter, starts a line:
//
//	area.submit   alt+enter, ctrl+enter  check the value, and send it once it's valid
//
// A message composer that sends on enter binds area.submit to enter, which
// comes before the editing core's keys, and textedit.newline to shift+enter.
//
// # Styles
//
// [Text.Look] is how the field is set apart: a filled [Inset] well, [Boxed]
// in a line with the label on it, an [Underline], or [Inline] with no frame
// at all. For anything else, give [Text.Styles] or [Text.StylesFunc] a
// [Styles], made from a [style.Scope] with [DefaultStyles] or [StylesFor] a
// [Look]. A Text and an Area share them, each using the slots it has parts
// for.
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [bloom.WithWheelStep]: https://pkg.go.dev/bloomfx.dev/bloom#WithWheelStep
package input
