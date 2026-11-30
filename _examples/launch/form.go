// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

const service = "payments"

// formKeys are the form's bindings, besides its input's.
type formKeys struct {
	Reset key.Binding
}

func defaultFormKeys() formKeys {
	return formKeys{
		Reset: key.New("form.reset", "reset", "ctrl+r"),
	}
}

var _ = key.Register(defaultFormKeys())

// form is the deploy form, where the service's name is typed in to confirm,
// and what deploying sets off: the confetti, and the LIVE badge.
type form struct {
	st    styles
	keys  formKeys
	focus *bloom.Focus // the model's, which moves between the input and the button

	in     *input.Text     // where the name is typed; enter in it deploys
	button *control.Button // deploys too
	shake  anim.Value

	deployed bool
	burst    anim.Value
	badge    anim.Value
	bursts   uint32
}

// newConfirm returns the input the service's name is typed into, which
// deploys once enter is pressed in it.
func (f *form) newConfirm() *input.Text {
	return input.NewText().SetID(inputConfirm).FocusFrom(f.focus).
		Placeholder(service).
		Styles(input.DefaultStyles(f.st.theme.Scope)).
		OnSubmit(func(input.SubmitMsg) tea.Cmd { return f.deploy() })
}

// newButton returns the deploy button, which confetti bursts from.
func (f *form) newButton() *control.Button {
	return control.NewButton("deploy").SetID(buttonDeploy).FocusFrom(f.focus).
		Styles(control.StylesFor(f.st.theme.Scope, style.Primary, style.Solid)).
		OnPress(f.deploy)
}

// reset starts over: an empty input, focused, and nothing deployed.
func (f *form) reset() tea.Cmd {
	f.deployed = false
	f.in.Disabled(false).SetValue("")
	f.focus.Set(inputConfirm)
	f.burst.Set(1)
	f.badge.Set(1)
	return nil
}

// deploy deploys the service if its name was typed in, and shakes the input,
// showing why, if not. The error lasts until the name is next edited.
func (f *form) deploy() tea.Cmd {
	if f.deployed {
		return nil
	}
	if f.in.Value() != service {
		f.in.SetErr(fmt.Errorf("type %q to confirm", service))
		return f.shake.Play(0, 1)
	}
	f.deployed = true
	f.in.Disabled(true)
	f.bursts++
	return tea.Batch(f.burst.Play(0, 1), f.badge.Play(0, 1))
}

func (f *form) Layout(bloom.Context) bloom.Child {
	// The input captures text, so typing types it, while chords, such as
	// the app's ctrl+t, still go around it.
	field := bloom.Child(f.in)
	if f.shake.Animating() {
		field = bloom.Transition(f.shake.Float(), field, fx.Shake{Amount: 3, Times: 3})
	}

	msg := bloom.Text(" ")
	if f.deployed {
		msg = bloom.Text("✓ " + service + " is live").Style(f.st.success)
	}

	return bloom.Column(
		bloom.Text("Deploy "+service+" to production").Style(f.st.heading),
		bloom.Text("Type the service name to confirm.").Style(f.st.label),
		bloom.Fixed(1, nil),
		// The button keeps its own height beside the error under the input.
		bloom.Row(bloom.Fill(field), bloom.Auto(bloom.Column(f.button))).Gap(2),
		msg,
	).Keys(key.Do(f.keys.Reset, f.reset))
}

// badgeNode is the badge in the header: STAGED, then LIVE once deployed,
// which glitches into place.
func (f *form) badgeNode() bloom.Child {
	if !f.deployed {
		return bloom.Text("STAGED").Style(f.st.staged)
	}
	b := bloom.Child(bloom.Text("LIVE").Style(f.st.live))
	if f.badge.Animating() {
		b = bloom.Transition(f.badge.Float(), b, fx.Glitch{Seed: f.bursts})
	}
	return b
}
