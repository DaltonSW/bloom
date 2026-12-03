// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/control/dropdown"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// fields are the labels and placeholders of the form's inputs.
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

// form is the profile form: its inputs, the language's a combo, which
// suggests languages in a menu that floats below it, and its buttons.
type form struct {
	st       styles
	focus    *bloom.Focus // the model's, which moves between the inputs and buttons
	inputs   map[bloom.ID]*input.Text
	language *dropdown.Combo[string]
	buttons  struct{ reset, save *control.Button }
}

// newForm returns the form, its inputs and buttons taking focus from focus.
// Its save button runs save.
func newForm(st styles, focus *bloom.Focus, save func() tea.Cmd) *form {
	f := &form{st: st, focus: focus, inputs: map[bloom.ID]*input.Text{}}
	f.buttons.reset = newButton(st.button, focus, buttonReset, f.reset)
	f.buttons.save = newButton(st.buttonMain, focus, buttonSave, save)
	for _, id := range []bloom.ID{fieldName, fieldEmail} {
		f.inputs[id] = input.NewText().SetID(id).FocusFrom(focus).Placeholder(fields[id].placeholder).
			Styles(input.DefaultStyles(st.theme.Scope))
	}
	opts := make([]dropdown.Option[string], len(languages))
	for i, l := range languages {
		opts[i] = dropdown.Option[string]{Value: l}
	}
	// Enter picks the language under the cursor, the ghost text of the one
	// that starts with what's typed shows after it, and a language that
	// isn't one of them goes back as the focus leaves.
	f.language = dropdown.NewCombo(opts...).SetID(fieldLanguage).FocusFrom(focus).
		Placeholder(fields[fieldLanguage].placeholder).Styles(dropdown.DefaultComboStyles(st.theme.Scope))
	return f
}

// value is what was typed into input id.
func (f *form) value(id bloom.ID) string {
	if id == fieldLanguage {
		return f.language.Text()
	}
	return f.inputs[id].Value()
}

// Update gives the form's inputs what isn't a key, which Root.Key routes:
// text the terminal pastes, to the one with focus, and the language
// everything, so it sees the focus leave.
func (f *form) Update(msg tea.Msg, frame *bloom.Frame) tea.Cmd {
	if _, ok := msg.(tea.KeyPressMsg); ok {
		msg = nil
	}
	cmd, _ := f.language.Update(msg, frame)
	if in, ok := f.inputs[f.focus.Current()]; ok && msg != nil {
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

// reset empties the form.
func (f *form) reset() tea.Cmd {
	for _, in := range f.inputs {
		in.SetValue("")
	}
	f.language.Clear()
	f.focus.Set(fieldName)
	return nil
}

// field is the input with ID id, with its label in a column of their own.
func (f *form) field(id bloom.ID, in bloom.Child) bloom.Child {
	return bloom.Row(
		bloom.Fixed(10, bloom.Text(fields[id].label).Style(f.st.label)),
		bloom.Fill(in),
	)
}
