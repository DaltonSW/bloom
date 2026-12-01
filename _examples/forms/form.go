// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/control"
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

// formKeys are the form's bindings, besides the text its inputs type.
type formKeys struct {
	Pick key.Binding
}

func defaultFormKeys() formKeys {
	return formKeys{
		Pick: key.New("form.pick", "pick", "enter"),
	}
}

var _ = key.Register(defaultFormKeys())

// form is the profile form: its inputs, with the language input's
// suggestions, and its buttons.
type form struct {
	st      styles
	keys    formKeys
	focus   *bloom.Focus // the model's, which moves between the inputs and buttons
	inputs  map[bloom.ID]*input.Text
	buttons struct{ reset, save *control.Button }
}

// newForm returns the form, its inputs and buttons taking focus from focus.
// Its save button runs save.
func newForm(st styles, focus *bloom.Focus, save func() tea.Cmd) *form {
	f := &form{st: st, keys: defaultFormKeys(), focus: focus, inputs: map[bloom.ID]*input.Text{}}
	f.buttons.reset = newButton(st.button, focus, buttonReset, f.reset)
	f.buttons.save = newButton(st.buttonMain, focus, buttonSave, save)
	for _, id := range []bloom.ID{fieldName, fieldEmail, fieldLanguage} {
		f.inputs[id] = input.NewText().SetID(id).FocusFrom(focus).Placeholder(fields[id].placeholder).
			Styles(input.DefaultStyles(st.theme.Scope))
	}
	// The language input's enter picks a suggestion, with the form's binding
	// on its node, rather than submitting.
	km := input.DefaultTextKeyMap()
	km.Submit = km.Submit.WithDisabled(true)
	f.inputs[fieldLanguage].KeyMap(km).Keys(key.Do(f.keys.Pick, func() tea.Cmd {
		f.inputs[fieldLanguage].SetValue(f.suggestions()[0])
		return nil
	}).When(func() bool { return len(f.suggestions()) > 0 }))
	return f
}

// value is what was typed into input id.
func (f *form) value(id bloom.ID) string { return f.inputs[id].Value() }

func (f *form) Layout(bloom.Context) bloom.Child {
	return bloom.Box(f.st.panel, bloom.Column(
		bloom.Text("Profile").Style(f.st.heading),
		f.field(fieldName),
		f.field(fieldEmail),
		f.field(fieldLanguage),
		bloom.Row(bloom.Space(), f.buttons.reset, f.buttons.save).Gap(2),
	).Gap(1))
}

// reset empties the form.
func (f *form) reset() tea.Cmd {
	for _, in := range f.inputs {
		in.SetValue("")
	}
	f.focus.Set(fieldName)
	return nil
}

func (f *form) suggestions() []string {
	q := strings.ToLower(f.value(fieldLanguage))
	var out []string
	for _, l := range languages {
		if q != "" && strings.Contains(strings.ToLower(l), q) && !strings.EqualFold(l, q) {
			out = append(out, l)
		}
	}
	return out
}

// field is input id, with its label in a column of their own.
func (f *form) field(id bloom.ID) bloom.Child {
	return bloom.Row(
		bloom.Fixed(10, bloom.Text(fields[id].label).Style(f.st.label)),
		bloom.Fill(f.inputs[id]),
	)
}

// dropdown is the layer of the language input's suggestions, and reports
// whether it is shown: while the input has focus, and has suggestions.
func (f *form) dropdown() (bloom.LayerNode, bool) {
	s := f.suggestions()
	if !f.focus.Is(fieldLanguage) || len(s) == 0 {
		return bloom.LayerNode{}, false
	}
	opts := make([]bloom.Child, len(s))
	for i, l := range s {
		opts[i] = bloom.Text(l).Style(f.st.option).On(on.Click(func() tea.Cmd {
			f.inputs[fieldLanguage].SetValue(l)
			return nil
		}))
	}
	return bloom.Layer(bloom.Box(f.st.dropdown, bloom.Column(opts...))).
		AnchorTo(fieldLanguage, bloom.Bottom), true
}
