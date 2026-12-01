// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
)

// filterNames are the tabs over the list, each a prefix of the paths it
// shows.
var filterNames = []string{"all", "kv", "pki", "db"}

// statusMsg is what the status line says, sent by a click on one of the
// list's icons.
type statusMsg string

// secretsKeys are the list's bindings. Its filter tabs have their own.
type secretsKeys struct {
	Up, Down key.Binding
}

func defaultSecretsKeys() secretsKeys {
	return secretsKeys{
		Up:   key.New("secrets.up", "up", "up").WithHelp("↑"),
		Down: key.New("secrets.down", "down", "down").WithHelp("↓"),
	}
}

var _ = key.Register(defaultSecretsKeys())

// secrets is the scrolled list of paths, with its title, filter tabs, and
// position on its border, icons down its left side, and a scrollbar on its
// right side that can be dragged.
type secrets struct {
	st      styles
	keys    secretsKeys
	phase   *anim.Sequence // the loop its border effect runs on, which the model keeps
	filters *nav.Tabs[string]
	paths   []string
	listed  *bloom.Buffer // the paths the filter shows
	at      bloom.ViewportPos
}

// handlers scroll the list with up and down, from where it was in the
// frame on screen. They go on the list's node, which takes keys wherever
// the focus is, as nothing can take it.
func (s *secrets) handlers(frame func() *bloom.Frame) []key.Handler {
	scroll := func(to func(bloom.ViewportView) bloom.ViewportPos) func() tea.Cmd {
		return func() tea.Cmd {
			list, _ := frame().Viewport(paneList)
			s.at = to(list)
			return nil
		}
	}
	return []key.Handler{
		key.Do(s.keys.Up, scroll(func(v bloom.ViewportView) bloom.ViewportPos { return v.Up(1) })),
		key.Do(s.keys.Down, scroll(func(v bloom.ViewportView) bloom.ViewportPos { return v.Down(1) })),
	}
}

// newFilters returns the filter tabs, on the list's border, which tab
// goes round, as well as a click, showing the paths each filter does.
func (s *secrets) newFilters() *nav.Tabs[string] {
	km := nav.DefaultTabsKeyMap().FocusedOnly()
	km.Next = km.Next.WithKeys("tab").WithDisabled(false)
	km.Next.Label = "next filter"
	tabs := make([]nav.Tab[string], len(filterNames))
	for i, f := range filterNames {
		tabs[i] = nav.Tab[string]{Value: f, Label: f}
	}
	return nav.NewTabs(tabs...).KeyMap(km).
		Styles(nav.TabsStylesFor(s.st.theme.Scope, nav.OnBorder, style.Primary)).
		OnChange(func(nav.TabMsg[string]) tea.Cmd {
			s.showFilter()
			return nil
		})
}

// shown returns the paths the filter shows.
func (s *secrets) shown() []string {
	f, _ := s.filters.Value()
	if f == filterNames[0] {
		return s.paths
	}
	var out []string
	for _, p := range s.paths {
		if strings.HasPrefix(p, f+"/") {
			out = append(out, p)
		}
	}
	return out
}

// showFilter lists the paths the filter shows, from the top.
func (s *secrets) showFilter() {
	s.at = bloom.ViewportPos{}
	s.listed.SetLines(s.shown()...)
}

func (s *secrets) Layout(ctx bloom.Context) bloom.Child {
	// The position is where the list is now, a page as tall as it was in
	// the last frame, which the frame itself is a step behind while nothing
	// else draws a new one.
	v, _ := ctx.Frame().Viewport(paneList)
	n, rows := s.listed.Len(), max(v.Rows, 1)
	first := min(max(s.at.Line, 0), max(n-rows, 0))
	// The scrollbar drags the list with the list's OnScroll.
	box := bloom.Box(s.st.pane, bloom.Viewport(s.listed).ID(paneList).At(s.at).Style(s.st.text).
		OnScroll(func(p bloom.ViewportPos) tea.Cmd { s.at = p; return nil })).
		Edge(bloom.Top, bloom.Start, bloom.Text("◆ secrets").Style(s.st.title)).
		Edge(bloom.Top, bloom.End, s.filters).
		Edge(bloom.Bottom, bloom.End, bloom.Text(fmt.Sprintf("%d-%d of %d",
			min(first+1, n), min(first+rows, n), n)).Style(s.st.label)).
		Edge(bloom.Right, bloom.Stretch, bloom.ScrollbarOf(paneList).
			Style(s.st.scrollbar).HoverStyle(s.st.onBar))
	// Single glyphs down the side, each one a button.
	for _, a := range sideButtons {
		box = box.Edge(bloom.Left, bloom.Start, bloom.Text(a.glyph).Style(s.st.icon).HoverStyle(s.st.onTip).
			On(on.Click(on.Msg(statusMsg("clicked "+a.glyph+": "+a.does)))))
	}
	return box.BorderFx(s.phase.Float(), fx.Chase{From: s.st.accent, To: s.st.pink}).Keys(s.handlers(ctx.Frame)...)
}

// sideButtons are the glyphs down the side of the list, and what each does.
var sideButtons = []struct {
	glyph string
	does  string
}{{"+", "new secret"}, {"✎", "edit"}, {"⧉", "copy path"}, {"✕", "delete"}}
