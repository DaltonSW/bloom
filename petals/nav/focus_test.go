// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"testing"

	"bloomfx.dev/bloom"
	"charm.land/lipgloss/v2"
)

func TestOwnFocusInPane(t *testing.T) {
	t.Parallel()

	// Tabs that keep their own focus must look focused only while the
	// pane they're in has the model's focus. Their keys reach them
	// through that pane.
	inPane := func(c bloom.Child, focused bool) string {
		var f bloom.Focus
		if focused {
			f.Set("pane")
		}
		r := bloom.New(bloom.WithFocus(&f))
		return r.Render(30, 3, bloom.Box(lipgloss.NewStyle(), c).ID("pane").Focusable())
	}
	tabs := func() *Tabs[string] {
		return NewTabs(Tab[string]{Value: "logs", Label: "Logs"}, Tab[string]{Value: "metrics", Label: "Metrics"})
	}
	focused, blurred := tabs(), tabs()
	focused.Focus()
	blurred.Blur()
	if inPane(focused, true) == inPane(blurred, true) {
		t.Fatal("focused and blurred look the same")
	}
	if inPane(focused, false) != inPane(blurred, true) {
		t.Fatal("drawn focused in a pane without the focus")
	}
}
