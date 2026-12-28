// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// The widths of the table's columns, except the image's, which takes the
// remaining space.
const (
	serviceWidth = 10
	statusWidth  = 11
	secretWidth  = 14
)

// The statuses of a deployment.
const (
	statusHealthy  = "healthy"
	statusDegraded = "degraded"
	statusRolling  = "rolling"
	statusFailed   = "failed"
)

// deployment is a row of the table. If its status needs explaining, note is
// the text of the status's tooltip.
type deployment struct {
	service string
	image   string
	status  string
	note    string
	secret  string
}

var deployments = []deployment{
	{"api", "registry.internal/platform/api:v2.14.3-rc.1+build.8812", statusHealthy, "", "sk_live_4eC39HqLyjWDarjtT1"},
	{"web", "registry.internal/web:v5.2.0", statusHealthy, "", "sk_live_9fA02LmQpZbXcVt7Rk"},
	{"payments", "registry.internal/payments/ledger-api:2026.11.3-hotfix.2", statusDegraded, "2 of 3 replicas ready · restarted 4m ago", "sk_live_T7yH1nBvC3xZqW8e"},
	{"search", "registry.internal/search:v1.9.4", statusHealthy, "", "sk_live_Mn5Kp2Qs8Xr4Tv1w"},
	{"worker", "registry.internal/jobs/worker-batch:v3.0.0-beta.7-arm64", statusRolling, "rolling out · 4 of 6 pods updated", "sk_live_Hb6Gc9Jd2Ke5Lf8m"},
	{"mailer", "registry.internal/notify/mailer:v0.8.1-patch.3", statusFailed, "CrashLoopBackOff · exit code 137 (out of memory)", "sk_live_Qa3Wz7Ex1Rc5Tv9y"},
}

// tableKeys are the table's bindings, which move the selection.
type tableKeys struct {
	Up, Down key.Binding
}

func defaultTableKeys() tableKeys {
	return tableKeys{
		Up:   key.New("table.up", "up", "up", "k").WithHelp("↑/k").WithGroup("move"),
		Down: key.New("table.down", "down", "down", "j").WithHelp("↓/j").WithGroup("move"),
	}
}

var _ = key.Register(defaultTableKeys())

// table is the table of deployments. A click or the keyboard selects a row.
type table struct {
	st       styles
	keys     tableKeys
	selected int // the selected row, or -1
}

func (t *table) Layout(bloom.Context) bloom.Child {
	rows := []bloom.Child{tableRow(bloom.Text(""),
		bloom.Text("SERVICE").Style(t.st.header), bloom.Text("IMAGE").Style(t.st.header),
		bloom.Text("STATUS").Style(t.st.header), bloom.Text("SECRET").Style(t.st.header))}
	for i := range deployments {
		rows = append(rows, t.deploymentRow(i))
	}
	return bloom.Column(rows...).Keys(t.handlers()...)
}

// handlers returns the handlers that move the selection up and down. The
// table takes no focus, so they work wherever the focus is.
func (t *table) handlers() []key.Handler {
	return []key.Handler{
		key.Do(t.keys.Up, func() tea.Cmd {
			t.selected = max(t.selected-1, 0)
			return nil
		}),
		key.Do(t.keys.Down, func() tea.Cmd {
			t.selected = min(t.selected+1, len(deployments)-1)
			return nil
		}),
	}
}

// tableRow returns a row of the table: the mark of the selected row, then
// the cells, each in its column.
func tableRow(mark, service, image, status, secret bloom.TextNode) bloom.FlexNode {
	return bloom.Row(
		bloom.Fixed(1, mark),
		bloom.Fixed(serviceWidth, service.Truncate()),
		bloom.Fill(image.Truncate()),
		bloom.Fixed(statusWidth, status),
		bloom.Fixed(secretWidth, secret.Truncate()),
	).Gap(1)
}

// deploymentRow returns row i of the table. Its image and secret are cut to
// fit. The image unfolds under the pointer, and is pinned open while the row
// is selected. The secret never shows in full.
func (t *table) deploymentRow(i int) bloom.Child {
	d := deployments[i]
	mark := bloom.Text("")
	if i == t.selected {
		mark = bloom.Text("›").Style(t.st.marker)
	}
	image := bloom.Text(d.image).Style(t.st.text).TooltipOpen(i == t.selected)
	secret := bloom.Text(d.secret).Style(t.st.label).NoTooltip()
	row := tableRow(mark, bloom.Text(d.service).Style(t.st.text), image, t.status(d), secret)
	return row.On(on.Click(func() tea.Cmd {
		t.selected = i
		return nil
	}))
}

// status returns the status cell of d, with its note as a tooltip.
func (t *table) status(d deployment) bloom.TextNode {
	var st lipgloss.Style
	var icon string
	var opts []bloom.TipOption
	switch d.status {
	case statusHealthy:
		st, icon = t.st.healthy, "●"
	case statusDegraded:
		st, icon = t.st.degraded, "◐"
	case statusRolling:
		st, icon = t.st.rolling, "◌"
	case statusFailed:
		st, icon = t.st.failed, "✕"
		opts = append(opts, bloom.TipStyle(t.st.failedTip))
	}
	return bloom.Text(icon+" "+d.status).Style(st).Tooltip(d.note, opts...)
}
