// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"slices"
	"time"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// Toast is one notification: what happened, in a tone, with an optional
// second line and actions.
//
// It's a value. Make one with [Info], [Success], [Warning], [Error],
// [Neutral] or [Loading]. Set the rest with its methods, which return a
// changed copy. Show it with [Stack.Show]:
//
//	m.toasts.Show(toast.Success("Deployed web-api").Detail("v2.14.0 · 3 replicas"))
type Toast struct {
	id       string
	tone     style.Tone
	title    string
	detail   string
	glyph    string
	actions  []Action
	duration time.Duration
	loading  bool
}

// Action is a button on a toast, such as Undo. Clicking it dismisses the
// toast and calls Run. So does its key, wherever the focus is, while the
// toast shows.
type Action struct {
	// Label is the button's label, such as "Undo".
	Label string
	// Key is the binding that runs the action, shown on the button. If it
	// has no keys, the button shows none. The action then runs only on a
	// click, or with [KeyMap] Act while the toast has focus.
	Key key.Binding
	// Run is called when the action is used. If it's nil, the action only
	// dismisses the toast.
	Run func() tea.Cmd
}

// Of returns a toast in tone t with the given title. Use it for a tone that
// has no constructor of its own, such as [style.Primary].
func Of(t style.Tone, title string) Toast { return Toast{tone: t, title: title} }

// Neutral returns a toast with the given title, for something without
// a status.
func Neutral(title string) Toast { return Of(style.Neutral, title) }

// Info returns a toast in the info tone with the given title, for news.
func Info(title string) Toast { return Of(style.Info, title) }

// Success returns a toast in the success tone with the given title, for
// something that's done.
func Success(title string) Toast { return Of(style.Success, title) }

// Warning returns a toast in the warning tone with the given title, for
// something to look at.
func Warning(title string) Toast { return Of(style.Warning, title) }

// Error returns a toast in the danger tone with the given title, for
// something that failed. It shows for longer than the others: see
// [Stack.Durations].
func Error(title string) Toast { return Of(style.Danger, title) }

// Loading returns a toast for work under way with the given title, such as
// "Publishing release". It shows a spinner in place of its glyph and has no
// countdown. It shows until [Stack.Promise] replaces it, or until a toast
// with the same [Toast.ID] is shown.
func Loading(title string) Toast { return Toast{tone: style.Neutral, title: title, loading: true} }

// ID sets the toast's ID. If a toast with the same ID still shows or waits,
// showing this one changes it in place, rather than adding another. Use
// it, for example, to turn a [Loading] toast into a [Success] one, or to
// update a count.
//
// By default the ID is "", and each toast shown is a new one. The exception
// is a toast that says the same as one that shows or waits, which is counted up
// instead (see [Stack.Show]).
func (t Toast) ID(id string) Toast { t.id = id; return t }

// Detail sets the second line, which is quieter than the title, such as the
// server's message. Text that doesn't fit wraps, except in a [Pill], where
// it's cut.
func (t Toast) Detail(s string) Toast { t.detail = s; return t }

// Glyph sets what goes before the title, such as an icon of the app's own.
// If it's "", the toast shows its tone's glyph from [Styles].
func (t Toast) Glyph(s string) Toast { t.glyph = s; return t }

// Action adds a button with the given label. While the toast shows, a click
// on the button or the key kb calls run: see [Action]. A toast with an
// action shows for longer, so there's time to use it.
func (t Toast) Action(label string, kb key.Binding, run func() tea.Cmd) Toast {
	t.actions = append(slices.Clip(t.actions), Action{Label: label, Key: kb, Run: run})
	return t
}

// Duration sets how long the toast shows before it goes on its own, not
// counting time while it's paused. Zero uses the stack's duration for the
// toast's tone and actions (see [Stack.Durations]). A negative duration
// shows the toast until it's dismissed.
func (t Toast) Duration(d time.Duration) Toast { t.duration = d; return t }

// same reports whether t and o say the same thing. If they do, showing o
// while t shows or waits counts t up rather than adding o.
func (t Toast) same(o *Toast) bool {
	return t.tone == o.tone && t.title == o.title && t.detail == o.detail && t.loading == o.loading &&
		t.glyph == o.glyph
}
