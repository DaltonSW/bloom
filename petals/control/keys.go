// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import "bloomfx.dev/bloom/key"

// ButtonKeyMap holds the keys a [Button] handles while it has focus. The key
// that presses the button from anywhere is separate: see [Button.Key].
type ButtonKeyMap struct {
	// Press presses the button. For a button with [Button.Hold] set, it
	// holds the button instead.
	Press key.Binding
}

// DefaultButtonKeyMap returns enter and space to press.
func DefaultButtonKeyMap() ButtonKeyMap {
	return ButtonKeyMap{
		Press: key.New("button.press", "press", "enter", "space"),
	}
}

// Registered so that a [key.Map] knows the button's IDs.
var _ = key.Register(DefaultButtonKeyMap())

// ChoiceKeyMap holds the keys a [Choice] handles while it has focus. Each
// option's own key is set on the option instead: see [Option.Key]. An
// option's key wins over these, so a "Logs" option with the key "l" takes l
// away from Right.
type ChoiceKeyMap struct {
	// Up and Left choose the option before the chosen one, and Down and
	// Right choose the option after it. They pass over disabled options.
	//
	// Radios and cards take the arrows of both directions, however they are
	// laid out, as radio buttons do. At the first or last option, they leave
	// the key to the nodes around the choice, for example a form that moves
	// to its next field.
	//
	// [Cycle] takes only Left and Right, which wrap around from the last
	// option to the first. It leaves Up and Down to the nodes around it, for
	// example a list of settings.
	Up, Down, Left, Right key.Binding
	// First and Last choose the first or last option that can be chosen.
	First, Last key.Binding
}

// DefaultChoiceKeyMap returns the arrows, and h, j, k and l, to choose the
// option before or after the one chosen, and home and end to choose the
// first or last.
func DefaultChoiceKeyMap() ChoiceKeyMap {
	return ChoiceKeyMap{
		Up:    key.New("choice.up", "previous option", "up", "k").WithGroup("choose").WithOrder(-1),
		Down:  key.New("choice.down", "next option", "down", "j").WithGroup("choose").WithOrder(-1),
		Left:  key.New("choice.left", "previous option", "left", "h").WithGroup("choose").WithOrder(-1),
		Right: key.New("choice.right", "next option", "right", "l").WithGroup("choose").WithOrder(-1),
		First: key.New("choice.first", "first option", "home").WithSecondary(),
		Last:  key.New("choice.last", "last option", "end").WithSecondary(),
	}
}

// Registered so that a [key.Map] knows the choice's IDs.
var _ = key.Register(DefaultChoiceKeyMap())

// ToggleKeyMap holds the keys a [Toggle] handles while it has focus.
type ToggleKeyMap struct {
	// Flip checks or unchecks the toggle, or turns a switch on or off.
	Flip key.Binding
}

// DefaultToggleKeyMap returns space to flip. Enter is left to the nodes
// around the toggle, for example a form that submits on it.
func DefaultToggleKeyMap() ToggleKeyMap {
	return ToggleKeyMap{
		Flip: key.New("toggle.flip", "toggle", "space"),
	}
}

// Registered so that a [key.Map] knows the toggle's IDs.
var _ = key.Register(DefaultToggleKeyMap())
