// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strconv"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// toastEffects holds the effects the toast can show, in the order of keys
// 1-6.
var toastEffects = []struct {
	name string
	fx   []fx.Effect
}{
	{"fade", []fx.Effect{fx.Fade{}}},
	{"slide", []fx.Effect{fx.Slide{From: fx.Right}}},
	{"wipe", []fx.Effect{fx.Wipe{From: fx.Left}}},
	{"dissolve", []fx.Effect{fx.Dissolve{Seed: 7}}},
	{"typewriter", []fx.Effect{fx.Typewriter{}}},
	{"scramble", []fx.Effect{fx.Scramble{Seed: 3}, fx.Fade{}}},
}

// toastKeys are the toast's bindings. A binding runs one action, so there is
// one for each of toastEffects, on 1-6.
type toastKeys struct {
	Effects []key.Binding
}

func defaultToastKeys() toastKeys {
	km := toastKeys{Effects: make([]key.Binding, len(toastEffects))}
	for i, e := range toastEffects {
		km.Effects[i] = key.New("toast."+e.name, e.name, strconv.Itoa(i+1))
	}
	return km
}

var _ = key.Register(defaultToastKeys())

// toast is a note in the corner, which appears with one of toastEffects.
type toast struct {
	st     styles
	keys   toastKeys
	shown  anim.Presence
	effect int // index into toastEffects
}

// show shows the toast with effect i of toastEffects for a moment.
func (t *toast) show(i int) tea.Cmd {
	t.effect = i
	return t.shown.ShowFor(1500 * time.Millisecond)
}

// handlers returns bindings that show the toast with each effect. The model
// puts them on its outermost node. They can't go on the toast's layer, which
// isn't drawn while the toast is hidden, and takes no keys then.
func (t *toast) handlers() []key.Handler {
	out := make([]key.Handler, len(t.keys.Effects))
	for i, b := range t.keys.Effects {
		out[i] = key.Do(b, func() tea.Cmd { return t.show(i) })
	}
	return out
}

// Layer returns the toast's layer, in the bottom right corner.
func (t *toast) Layer() bloom.LayerNode {
	e := toastEffects[t.effect]
	text := bloom.Text("✓ " + e.name + "\nan effect on a layer's cells")

	return bloom.Layer(bloom.Box(t.st.toast, text)).
		Anchor(bloom.End, bloom.End).
		Margin(2).
		Presence(t.shown, e.fx...)
}
