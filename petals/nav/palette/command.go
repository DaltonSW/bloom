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

// Command is an entry of the palette. It either runs something, or opens a
// page of more commands to pick from.
type Command struct {
	// ID names the command. The palette uses it to remember which
	// commands ran recently (see [Model.Recent]). It must be unique among
	// the commands of a page. A command made from a binding has the
	// binding's ID.
	ID string
	// Title says what the command does, such as "Toggle sidebar". The query
	// matches it.
	Title string
	// Detail is quieter text beside the title, such as where the command
	// comes from or what it acts on.
	Detail string
	// Keywords are other words that the query matches the command by, such
	// as "dark" for a command that sets a theme. They aren't shown.
	Keywords []string
	// Group is the heading the command is listed under, such as "Go to".
	// Commands of the same group are listed together. The groups are in the
	// order of their first commands.
	Group string
	// Binding is the key that runs the command outside the palette. It is
	// shown at the right edge of the command's row. Leave it empty to show
	// no key.
	Binding key.Binding

	// Status is whether the command can run, marked as in the
	// [bloomfx.dev/petals/feedback] petal. Why is the app's own reason,
	// shown in place of the detail. A command that can't run (see
	// [feedback.Status.Runs]) stays listed but dimmed. The cursor can rest
	// on it, but picking it does nothing.
	Status feedback.Status
	Why    string

	// Current marks the command as the choice in effect now, such as the
	// theme in use, on a page of choices. The cursor starts on it.
	Current bool

	// Run does the command's work, after the palette has closed. To offer
	// more commands, set Page instead of opening the palette again from Run,
	// because the frame on screen is still the palette's.
	Run func() tea.Cmd
	// Page opens a page in the palette instead of running the command, such
	// as a list of themes to pick from. It's called when the page opens.
	Page func() Page
	// Preview shows what the command would do while the cursor rests on
	// it, for example by trying on a theme. If the palette leaves the
	// page without running a command, the page's [Page.Revert] undoes
	// the preview.
	Preview func() tea.Cmd
}

// runs reports whether c does anything when picked.
func (c *Command) runs() bool { return c.Status.Runs() }

// LoadFunc loads a page's commands for the query, for example with a search
// that takes a while. It passes them to send as they arrive, any number at a
// time, and returns once there are no more. It returns an error if it
// couldn't finish. It runs on its own goroutine.
//
// ctx is canceled when the commands are no longer wanted, because the query
// changed or the page closed. The function can stop then, and anything it
// still sends is dropped.
type LoadFunc func(ctx context.Context, query string, send func(cmds ...Command)) error

// Page is a set of commands that the palette shows in place of its first
// page, such as a list of themes to pick from. It is opened by a
// [Command.Page], or by typing a mode's prefix (see [Model.Mode]).
type Page struct {
	// Title names the page, such as "Theme". It is shown as a crumb before
	// the query, or in the title row of a [Dialog].
	Title string
	// Placeholder is shown in the query's place while the query is empty.
	Placeholder string
	// Commands are the page's own commands. Those that match the query are
	// listed, best first.
	Commands []Command
	// Load loads more commands for the query. They are listed after Commands
	// as they arrive, in the order given rather than ranked. Load is called
	// when the page opens, and when typing pauses (see [Model.LoadDelay]).
	//
	// Until it's done, a spinner shows at the end of the query's row. If it
	// fails, a row under the commands says why.
	Load LoadFunc
	// Empty is what the page says when no command matches the query. The
	// default is "No matches".
	Empty string
	// Revert undoes what [Command.Preview] showed. It runs when the palette
	// leaves the page without running a command, by going back or closing.
	Revert func() tea.Cmd
}
