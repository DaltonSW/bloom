// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// sidebarKeys are the sidebar's bindings, which select a service.
type sidebarKeys struct {
	Up, Down key.Binding
}

func defaultSidebarKeys() sidebarKeys {
	return sidebarKeys{
		Up:   key.New("sidebar.up", "previous", "up").WithHelp("↑").WithGroup("select").WithWeight(1),
		Down: key.New("sidebar.down", "next", "down").WithHelp("↓").WithGroup("select"),
	}
}

var _ = key.Register(defaultSidebarKeys())

// sidebar is the list of services, which can be clicked, and which springs
// open and shut. It keeps which service is selected, which the rest of the
// screen shows.
type sidebar struct {
	st       styles
	keys     sidebarKeys
	open     bool // whether the sidebar is open
	selected int  // the selected service
}

// handlers select the service before or after the one selected. The whole
// screen shows the selection, so they work whichever pane has the focus:
// the model puts them on its outermost node, as the sidebar's own is in a
// pane that can take the focus, which would take them only while it has it.
func (s *sidebar) handlers() []key.Handler {
	return []key.Handler{
		key.Do(s.keys.Up, func() tea.Cmd {
			s.selected = (s.selected + len(services) - 1) % len(services)
			return nil
		}),
		key.Do(s.keys.Down, func() tea.Cmd {
			s.selected = (s.selected + 1) % len(services)
			return nil
		}),
	}
}

// Layout is the sidebar's list of services.
func (s *sidebar) Layout(bloom.Context) bloom.Child {
	items := make([]bloom.Child, 0, len(services)+1)
	for i, name := range services {
		st := s.st.item
		if i == s.selected {
			st = s.st.selected
		}
		items = append(items, bloom.Text("● "+name).Style(st).Truncate().
			On(on.Click(func() tea.Cmd { s.selected = i; return nil })))
	}
	items = append(items, bloom.Space())
	return bloom.Column(items...)
}
