// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
)

// helpPanel lists the bindings keys reach now, by scope, innermost first:
// inactive ones dim, and those a binding before them takes every key of
// struck out. It declares nothing itself: it reads Root.Bindings, the same
// declarations the keys run, as it's laid out, so the root draws it as the
// frame has them.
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

// rowKeys are how a row draws its keys, built once a frame rather than per
// row.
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

// whichKey shows, while a sequence waits for its next key, the keys pressed
// so far and what each next key would do.
type whichKey struct {
	ui   *bloom.Root
	look *look
}

// Pending reports whether a sequence waits for its next key.
func (w *whichKey) Pending() bool { return w.ui.Pending() != "" }

// Indicator is the keys pressed so far, for the footer.
func (w *whichKey) Indicator() bloom.Child {
	return bloom.Text("keys: " + key.Format(w.ui.Pending()) + " …").
		Style(w.look.theme.ToneText(style.Warning).Bold(true))
}

// Layer is the popup of next keys, for the app's overlay.
func (w *whichKey) Layer() bloom.LayerNode {
	return bloom.Layer(w).Anchor(bloom.End, bloom.End).Offset(-3, -3)
}

// Layout implements [bloom.Child].
func (w *whichKey) Layout(bloom.Context) bloom.Child {
	sc := w.look.theme.On(style.Overlay)
	p := w.ui.Pending()
	kbd := w.look.keys(sc, style.Idle)
	rows := []bloom.Child{bloom.Text(key.Format(p) + " …").Style(sc.Heading())}
	for _, s := range w.ui.Bindings() {
		for _, b := range s.Bindings {
			if !b.Active || b.Shadowed {
				continue
			}
			for _, k := range b.Keys {
				if !key.HasPrefix(k, p) || k == p {
					continue
				}
				next := strings.TrimSpace(strings.TrimPrefix(strings.Join(strings.Fields(k), " "), p))
				rows = append(rows, bloom.Row(
					bloom.Fixed(12, bloom.Text(kbd.Render(next))),
					bloom.Text(b.Label).Style(sc.Text()),
				))
			}
		}
	}
	return bloom.Box(sc.Box(style.Idle).Padding(0, 1), bloom.Column(rows...))
}
