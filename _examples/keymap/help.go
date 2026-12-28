// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
)

// helpPanel lists the bindings that keys reach now, by scope, innermost
// first. Inactive bindings are dimmed. A binding is struck out if earlier
// ones take all of its keys.
//
// The panel declares no bindings itself. It reads Root.Bindings, which lists
// the same declarations the keys run, each time it is laid out, so it always
// matches the frame being drawn.
type helpPanel struct {
	ui   *bloom.Root
	look *look
}

// Layout implements [bloom.Child].
func (p *helpPanel) Layout(bloom.Context) bloom.Child {
	sc := p.look.theme.On(style.Surface)
	off := p.look.keys(sc, style.Disabled)
	keys := &rowKeys{idle: p.look.keys(sc, style.Idle), inactive: off, shadowed: off}
	keys.shadowed.Key = off.Key.Strikethrough(true)
	rows := []bloom.Child{
		bloom.Fixed(1, bloom.Text("Bindings, innermost first").Style(sc.Heading())),
	}
	for _, s := range p.ui.Bindings() {
		name := string(s.ID)
		if s.Modal {
			name += " (modal)"
		}
		rows = append(rows, bloom.Fixed(1, nil), bloom.Fixed(1, bloom.Text(name).Style(sc.ToneText(style.Secondary))))
		for _, b := range s.Bindings {
			if !b.Hidden {
				rows = append(rows, bloom.Fixed(1, p.row(sc, keys, b)))
			}
		}
	}
	return bloom.Box(sc.Box(style.Idle).Padding(0, 1), bloom.Column(rows...))
}

// rowKeys holds the ways a row can draw its keys. It is built once per frame
// rather than once per row.
type rowKeys struct {
	idle, inactive, shadowed key.Kbd
}

func (p *helpPanel) row(sc style.Scope, keys *rowKeys, b bloom.KeyBinding) bloom.Child {
	kbd, label, note := &keys.idle, sc.Text(), ""
	switch {
	case !b.Active:
		kbd, label, note = &keys.inactive, sc.Subtle(), "  inactive"
	case b.Shadowed:
		kbd, label, note = &keys.shadowed, sc.Subtle(), "  shadowed"
	case b.Priority:
		note = "  priority"
	}
	return bloom.Row(
		bloom.Fixed(24, bloom.Text(kbd.Keys(b.Keys...)).Truncate()),
		bloom.Text(b.Label).Style(label),
		bloom.Text(note).Style(sc.Subtle()),
	)
}
