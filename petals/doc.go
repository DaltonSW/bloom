// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package petals is bloom's library of ready-made widgets, each in a package
// of its category: [bloomfx.dev/petals/collection], the model behind every
// list-like petal, [bloomfx.dev/petals/collection/list], a list to move
// through, filter and pick from, and [bloomfx.dev/petals/collection/tree], a
// tree whose branches expand and read their children as they're asked for,
// [bloomfx.dev/petals/overlay] for what floats over the rest,
// [bloomfx.dev/petals/feedback] for saying how things stand, such as whether
// an action can run, [bloomfx.dev/petals/input] for entering text,
// [bloomfx.dev/petals/control] for choices and actions, such as buttons,
// radio buttons, checkboxes and switches,
// [bloomfx.dev/petals/control/dropdown] for fields that open a menu of
// options, such as a select or a combobox, [bloomfx.dev/petals/nav] for
// moving around a program, such as tabs, [bloomfx.dev/petals/nav/palette],
// a command palette of every action, searchable from one box,
// [bloomfx.dev/petals/help] for the keys that work now, and more to come.
//
// Every petal is drawn from [bloomfx.dev/bloom/style] roles, never colors,
// takes its keys from a [bloomfx.dev/bloom/key] keymap with stable IDs, and
// is placed in a layout like any other bloom child.
package petals
