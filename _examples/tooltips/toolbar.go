// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
)

// The IDs of the toolbar's buttons, which the focus moves between.
const (
	actionRefresh  bloom.ID = "refresh"
	actionDeploy   bloom.ID = "deploy"
	actionRollback bloom.ID = "rollback"
	actionStop     bloom.ID = "stop"
	actionSettings bloom.ID = "settings"
)

// toolButton describes a button of the toolbar: its icon and its tooltip.
type toolButton struct {
	id   bloom.ID
	icon string
	tip  string
	opts []bloom.TipOption
}

var tools = []toolButton{
	{id: actionRefresh, icon: "⟳", tip: "Refresh"},
	{id: actionDeploy, icon: "▶", tip: "Deploy"},
	{id: actionRollback, icon: "↶", tip: "Roll back"},
	{id: actionStop, icon: "■", tip: "Stop"},
	{id: actionSettings, icon: "⚙", tip: "Settings", opts: []bloom.TipOption{bloom.TipSide(bloom.Right)}},
}

// newTools returns the toolbar's buttons, which are icons with tooltips.
// They share focus, and each runs press with its ID.
func newTools(focus *bloom.Focus, press func(id bloom.ID) tea.Cmd) []*control.Button {
	out := make([]*control.Button, len(tools))
	for i, tb := range tools {
		out[i] = control.NewButton(tb.icon).SetID(tb.id).Variant(style.Soft).FocusFrom(focus).
			Tooltip(tb.tip, tb.opts...).
			OnPress(func() tea.Cmd { return press(tb.id) })
	}
	return out
}

// toolbar is the line at the top. It shows the title, the buttons, and a
// note of what was done last. The model builds it anew each frame.
type toolbar struct {
	st      *styles
	buttons []*control.Button
	note    string
}

func (b toolbar) Layout(bloom.Context) bloom.Child {
	bar := []bloom.Child{bloom.Text("Deployments").Style(b.st.title), bloom.Fixed(1, nil)}
	for _, btn := range b.buttons {
		bar = append(bar, btn)
	}
	bar = append(bar, bloom.Space(), bloom.Text(b.note).Style(b.st.label))
	return bloom.Row(bar...).Gap(1)
}
