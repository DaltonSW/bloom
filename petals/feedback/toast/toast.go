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
// second line and actions. It's a value: make one with [Info], [Success],
// [Warning], [Error], [Neutral] or [Loading], set the rest with its
// methods, which return a changed copy, and show it with [Stack.Show]:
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

// Action is a button on a toast, such as Undo: its key works while the
// toast shows, wherever the focus is, and a click on it works too. Either
// dismisses the toast, and runs Run.
type Action struct {
	// Label is the button's label, such as "Undo".
	Label string
	// Key is the binding that runs it, shown on the button. A binding
	// without keys shows none, and only a click, or enter while the toast
	// has focus, runs it.
	Key key.Binding
	// Run is what it does. Nil only dismisses the toast.
	Run func() tea.Cmd
}

// Of returns a toast in tone t titled title, such as for a tone the other
// constructors don't name, like [style.Primary].
func Of(t style.Tone, title string) Toast { return Toast{tone: t, title: title} }

// Neutral returns a toast without a status, titled title.
func Neutral(title string) Toast { return Of(style.Neutral, title) }

// Info returns a toast in the info tone, for news, titled title.
func Info(title string) Toast { return Of(style.Info, title) }

// Success returns a toast in the success tone, for something done, titled
// title.
func Success(title string) Toast { return Of(style.Success, title) }

// Warning returns a toast in the warning tone, for something to look at,
// titled title.
func Warning(title string) Toast { return Of(style.Warning, title) }

// Error returns a toast in the danger tone, for something that failed,
// titled title. It shows for longer than the others: see [Stack.Durations].
func Error(title string) Toast { return Of(style.Danger, title) }

// Loading returns a toast for work under way, titled title, such as
// "Publishing release": a spinner in place of its glyph, and no countdown,
// as it shows until it's settled, by [Stack.Promise], or by showing a toast
// with the same [Toast.ID] in its place.
func Loading(title string) Toast { return Toast{tone: style.Neutral, title: title, loading: true} }

// ID sets the toast's ID. Showing a toast with the ID of one still shown
// changes that one in place, rather than adding another, such as a
// [Loading] toast settling into a [Success] one, or a count going up. It's
// "" by default: each toast shown is a new one, but for duplicates, which
// count up instead (see [Stack.Show]).
func (t Toast) ID(id string) Toast { t.id = id; return t }

// Detail sets the second line, quieter than the title, such as the
// server's message. Text that doesn't fit wraps.
func (t Toast) Detail(s string) Toast { t.detail = s; return t }

// Glyph sets what goes before the title, in place of the tone's, such as
// an icon of the app's own. "" is the tone's, from [Styles].
func (t Toast) Glyph(s string) Toast { t.glyph = s; return t }

// Action adds a button labeled label, which kb runs, wherever the focus is,
// while the toast shows: see [Action]. A toast with an action shows for
// longer, so there's time to use it.
func (t Toast) Action(label string, kb key.Binding, run func() tea.Cmd) Toast {
	t.actions = append(slices.Clip(t.actions), Action{Label: label, Key: kb, Run: run})
	return t
}

// Duration sets how long the toast shows before it goes on its own, not
// counting the time it's paused. Zero is the stack's own, by its tone and
// whether it has actions (see [Stack.Durations]); less than zero shows it
// until it's dismissed.
func (t Toast) Duration(d time.Duration) Toast { t.duration = d; return t }

// same reports whether t and o say the same thing, so showing o while t
// shows counts t up rather than adding o.
func (t Toast) same(o *Toast) bool {
	return t.tone == o.tone && t.title == o.title && t.detail == o.detail && t.loading == o.loading &&
		t.glyph == o.glyph
}
