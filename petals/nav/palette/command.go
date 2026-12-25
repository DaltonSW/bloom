// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"context"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
)

// Command is an entry of the palette: something to run, or a page of
// more to pick from.
type Command struct {
	// ID names the command, for the palette to remember it as one run
	// lately (see [Model.Recent]). It's unique among the commands of a
	// page. A command made from a binding has the binding's ID.
	ID string
	// Title is what the command does, as the query matches it, such as
	// "Toggle sidebar".
	Title string
	// Detail is beside the title, quieter, such as where the command is
	// from, or what it acts on.
	Detail string
	// Keywords are other words the query matches the command by, not
	// shown, such as "dark" for a theme's command.
	Keywords []string
	// Group is the heading the command is listed under, such as "Go to".
	// Commands of the same group are listed together, in the order of the
	// first of them.
	Group string
	// Binding is the key that runs the command outside the palette, shown
	// at the right edge of its row. Leave it empty for none.
	Binding key.Binding

	// Status is whether the command can run, marked as the
	// [bloomfx.dev/petals/feedback] petal marks it, with Why, the app's
	// own reason, shown in place of its detail. A command that doesn't
	// run (see [feedback.Status.Runs]) stays listed, dimmed, and the
	// cursor can rest on it, but it doesn't run.
	Status feedback.Status
	Why    string

	// Current marks the command as what's in effect now, such as the
	// theme in use, on a page of choices: the cursor starts on it.
	Current bool

	// Run is what the command does, once the palette has closed. To go on
	// to more commands, give it a Page, rather than open the palette again
	// here: the frame on screen is still the palette's.
	Run func() tea.Cmd
	// Page opens a page in the palette's place, in place of running, such
	// as a list of themes to pick from. It's called as the page opens.
	Page func() Page
	// Preview shows what the command would do while the cursor rests on
	// it, such as a theme tried on: the page's [Page.Revert] puts it back
	// if the palette leaves the page without running a command.
	Preview func() tea.Cmd
}

// runs reports whether c runs when picked.
func (c *Command) runs() bool { return c.Status.Runs() }

// LoadFunc gives a page's commands for the query, such as from a search
// that takes a while. It sends them with send as they arrive, any number
// at a time, and returns once there are no more, with an error if it
// couldn't finish. It runs on a goroutine of its own.
//
// ctx is canceled once its commands are no longer wanted, as the query is
// edited, or the page closes: it can stop then, and what it sends is
// dropped.
type LoadFunc func(ctx context.Context, query string, send func(cmds ...Command)) error

// Page is a set of commands the palette shows in place of the first one,
// such as a list of themes to pick from, opened by a [Command.Page], or by
// typing a mode's prefix (see [Model.Mode]).
type Page struct {
	// Title names the page, before the query, as a crumb: "Theme".
	Title string
	// Placeholder is shown in the query while it's empty.
	Placeholder string
	// Commands are the page's commands, matched to the query, best first.
	Commands []Command
	// Load gives more commands for the query, as they arrive, after
	// Commands, as given rather than ranked. It's asked as the page opens,
	// and as typing pauses (see [Model.LoadDelay]). A spinner at the end
	// of the query's row says more are on their way meanwhile, and a row
	// under the commands says why, if loading fails.
	Load LoadFunc
	// Empty is what the page says when no command matches the query, "No
	// matches" by default.
	Empty string
	// Revert puts back what [Command.Preview] showed, as the palette
	// leaves the page without running a command: going back, or closing.
	Revert func() tea.Cmd
}
