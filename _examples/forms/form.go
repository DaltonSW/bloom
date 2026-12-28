// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/control/dropdown"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// fields are the labels and placeholders of the form's inputs, by ID.
var fields = map[bloom.ID]struct { //nolint:exhaustive // Only inputs have labels.
	label       string
	placeholder string
}{
	fieldName:     {"Name", "Ada Lovelace"},
	fieldEmail:    {"Email", "ada@example.com"},
	fieldLanguage: {"Language", "start typing…"},
}

var languages = []string{
	"Go", "Rust", "Python", "TypeScript", "Zig",
	"Haskell", "OCaml", "Elixir", "Gleam", "Kotlin",
}

// form is the profile form, with its inputs and buttons. The language input
// is a combo, which suggests languages in a menu that floats below it.
type form struct {
	st       styles
	focus    *bloom.Focus // the model's focus, which moves between the inputs and buttons
	inputs   map[bloom.ID]*input.Text
	language *dropdown.Combo[string]
	buttons  struct{ reset, save *control.Button }
}

// newForm returns the form. Its inputs and buttons share focus, and its save
// button runs save.
func newForm(st styles, focus *bloom.Focus, save func() tea.Cmd) *form {
	f := &form{st: st, focus: focus, inputs: map[bloom.ID]*input.Text{}}
	f.buttons.reset = newButton(style.Neutral, focus, buttonReset, f.reset)
	f.buttons.save = newButton(style.Primary, focus, buttonSave, save)
	for _, id := range []bloom.ID{fieldName, fieldEmail} {
		f.inputs[id] = input.NewText().SetID(id).FocusFrom(focus).Placeholder(fields[id].placeholder)
	}
	opts := make([]dropdown.Option[string], len(languages))
	for i, l := range languages {
		opts[i] = dropdown.Option[string]{Value: l}
	}
	// Enter picks the language under the cursor. The rest of the language
	// that starts with what is typed shows as ghost text after it. When the
	// focus leaves, text that isn't one of the languages is replaced by the
	// last one picked.
	f.language = dropdown.NewCombo(opts...).SetID(fieldLanguage).FocusFrom(focus).
		Placeholder(fields[fieldLanguage].placeholder)
	return f
}

// value returns what is typed in the input with ID id.
func (f *form) value(id bloom.ID) string {
	if id == fieldLanguage {
		return f.language.Text()
	}
	return f.inputs[id].Value()
}

// Update passes msg to the inputs that need it. The input with focus needs
// text pasted in the terminal. The language combo needs every message, so
// that it notices the focus leaving.
func (f *form) Update(msg tea.Msg, frame *bloom.Frame) tea.Cmd {
	cmd, _ := f.language.Update(msg, frame)
	if in, ok := f.inputs[f.focus.Current()]; ok {
		icmd, _ := in.Update(msg, frame)
		cmd = tea.Batch(cmd, icmd)
	}
	return cmd
}

func (f *form) Layout(bloom.Context) bloom.Child {
	return bloom.Box(f.st.panel, bloom.Column(
		bloom.Text("Profile").Style(f.st.heading),
		f.field(fieldName, f.inputs[fieldName]),
		f.field(fieldEmail, f.inputs[fieldEmail]),
		f.field(fieldLanguage, f.language),
		bloom.Row(bloom.Space(), f.buttons.reset, f.buttons.save).Gap(2),
	).Gap(1))
}

// reset empties the form, and moves the focus to the first input.
func (f *form) reset() tea.Cmd {
	for _, in := range f.inputs {
		in.SetValue("")
	}
	f.language.Clear()
	f.focus.Set(fieldName)
	return nil
}

// field returns input in with its label, which has a column of its own.
func (f *form) field(id bloom.ID, in bloom.Child) bloom.Child {
	return bloom.Row(
		bloom.Fixed(10, bloom.Text(fields[id].label).Style(f.st.label)),
		bloom.Fill(in),
	)
}
