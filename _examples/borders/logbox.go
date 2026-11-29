// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// logKeys are the log's bindings.
type logKeys struct {
	Left, Right key.Binding
}

func defaultLogKeys() logKeys {
	return logKeys{
		Left:  key.New("log.left", "scroll left", "left").WithHelp("←"),
		Right: key.New("log.right", "scroll right", "right").WithHelp("→"),
	}
}

var _ = key.Register(defaultLogKeys())

// logBox is a log of long lines, which scroll sideways rather than wrap,
// with a horizontal scrollbar on its bottom edge and its name down its side.
type logBox struct {
	st    styles
	keys  logKeys
	lines *bloom.Buffer
	at    bloom.ViewportPos
}

// handlers scroll the log sideways with left and right, from where it was
// in the frame on screen. Like the list's, they go on the log's node.
func (l *logBox) handlers(frame func() *bloom.Frame) []key.Handler {
	return []key.Handler{
		key.Do(l.keys.Left, func() tea.Cmd {
			log, _ := frame().Viewport(paneLog)
			l.at = log.Left(4)
			return nil
		}),
		key.Do(l.keys.Right, func() tea.Cmd {
			log, _ := frame().Viewport(paneLog)
			l.at = log.Right(4)
			return nil
		}),
	}
}

func (l *logBox) Layout(ctx bloom.Context) bloom.Child {
	return bloom.Box(l.st.pane, bloom.Viewport(l.lines).ID(paneLog).At(l.at).Style(l.st.text).
		OnScroll(func(p bloom.ViewportPos) tea.Cmd { l.at = p; return nil })).
		Edge(bloom.Left, bloom.Center, bloom.Text("LOG").Style(l.st.side)).
		Edge(bloom.Bottom, bloom.Stretch, bloom.ScrollbarOf(paneLog).Horizontal().
			Style(l.st.scrollbar).HoverStyle(l.st.onBar)).
		Keys(l.handlers(ctx.Frame)...)
}
