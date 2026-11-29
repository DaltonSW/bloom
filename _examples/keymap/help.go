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
				rows = append(rows, bloom.Fixed(1, p.row(sc, b)))
			}
		}
	}
	return bloom.Box(sc.Box(style.Idle).Padding(0, 1), bloom.Column(rows...))
}

func (p *helpPanel) row(sc style.Scope, b bloom.KeyBinding) bloom.Child {
	keyStyle, label, note := sc.ToneText(style.Primary).Bold(true), sc.Text(), ""
	switch {
	case !b.Active:
		keyStyle, label, note = sc.Subtle(), sc.Subtle(), "  inactive"
	case b.Shadowed:
		keyStyle, label, note = sc.Subtle().Strikethrough(true), sc.Subtle(), "  shadowed"
	case b.Priority:
		note = "  priority"
	}
	keys := make([]string, 0, len(b.Keys))
	for _, k := range b.Keys {
		keys = append(keys, p.look.glyph(k))
	}
	return bloom.Row(
		bloom.Fixed(18, bloom.Text(strings.Join(keys, " / ")).Style(keyStyle).Truncate()),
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
	return bloom.Text("keys: " + w.look.glyph(w.ui.Pending()) + " …").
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
	rows := []bloom.Child{bloom.Text(w.look.glyph(p) + " …").Style(sc.Heading())}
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
					bloom.Fixed(10, bloom.Text(w.look.glyph(next)).Style(sc.ToneText(style.Primary).Bold(true))),
					bloom.Text(b.Label).Style(sc.Text()),
				))
			}
		}
	}
	return bloom.Box(sc.Box(style.Idle).Padding(0, 1), bloom.Column(rows...))
}
