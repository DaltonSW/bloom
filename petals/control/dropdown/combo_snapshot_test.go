// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"testing"

	"getsteep.dev/steep/snapshot"
)

// typed presses keys on c in a w×h screen, with its field at row y, and
// returns the frame. Each of keys is a key or text to type.
func typed(c *Combo[string], w, h, y int, keys ...string) string {
	r := newComboRig(c, w, h, y)
	for _, k := range keys {
		if len([]rune(k)) > 1 && k != "down" && k != "up" && k != "esc" && k != "tab" && k != "enter" {
			r.typing(k)
			continue
		}
		r.key(k)
	}
	return r.ui.Render(w, h, r.layout())
}

func TestComboFrames(t *testing.T) {
	t.Parallel()

	for name, sc := range depths() {
		t.Run(name+"-matches", func(t *testing.T) {
			t.Parallel()
			// The letters that match are highlighted, options are loading,
			// and there's a row to create what's typed.
			c := NewCombo(services()...).Styles(DefaultComboStyles(sc)).Creatable(true)
			c.loading = true
			snapshot.RequireEqual(t, typed(c, 40, 12, 1, "kbn"))
		})
		t.Run(name+"-recent", func(t *testing.T) {
			t.Parallel()
			// With nothing typed, the recent options come first.
			c := NewCombo(services()...).Styles(ComboStylesFor(sc, Boxed)).Label("Service").Recent(3).
				SetRecent(services()[4], services()[0])
			snapshot.RequireEqual(t, typed(c, 40, 16, 1, "down"))
		})
		t.Run(name+"-ghost", func(t *testing.T) {
			t.Parallel()
			// The ghost text of the option under the cursor shows, with the
			// key that accepts it.
			c := NewCombo(services()...).Styles(DefaultComboStyles(sc)).GhostOnly(true)
			snapshot.RequireEqual(t, typed(c, 40, 3, 1, "chec"))
		})
	}
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		c := NewCombo(services()...).Styles(ComboStylesFor(depths()["16"], Underline))
		snapshot.RequireEqual(t, typed(c, 40, 8, 1, "zzz"))
	})
	t.Run("failed", func(t *testing.T) {
		t.Parallel()
		c := NewCombo(services()...)
		c.loadErr = errNoRegistry
		snapshot.RequireEqual(t, typed(c, 40, 8, 1, "kube"))
	})
	t.Run("above", func(t *testing.T) {
		t.Parallel()
		// There's no room below the field, so the menu opens above it.
		c := NewCombo(services()...)
		snapshot.RequireEqual(t, typed(c, 40, 12, 10, "e"))
	})
	t.Run("narrow", func(t *testing.T) {
		t.Parallel()
		c := NewCombo(services()...).Creatable(true)
		r := newComboRig(c, 20, 10, 0)
		r.typing("bundle-control-plane")
		snapshot.RequireEqual(t, r.ui.Render(20, 10, r.layout()))
	})
}
