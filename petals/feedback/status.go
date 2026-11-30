// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import "strconv"

// Status is whether an action can run: one vocabulary for footers, help,
// menus, buttons and a command palette, so each mark means the same thing
// wherever it shows.
type Status uint8

// Statuses.
const (
	// Allowed can run. It shows no mark.
	Allowed Status = iota
	// Unknown hasn't been checked yet, such as a permission not yet asked
	// for, so it can still be tried.
	Unknown
	// Denied isn't allowed, such as by the user's permissions.
	Denied
	// Unavailable isn't possible here, whoever asks, such as on a server
	// that's sealed, or on a version that lacks it.
	Unavailable
	// ReadOnly is blocked by a setting of the app's own, such as a
	// read-only mode, rather than by what the user may do.
	ReadOnly
	// Pending is allowed, once something else happens, such as someone
	// approving it. It still runs, and waits on that.
	Pending
)

const numStatuses = int(Pending) + 1

var statusNames = [numStatuses]string{"allowed", "unknown", "denied", "unavailable", "read-only", "pending"}

// Statuses returns every status, from [Allowed] to [Pending].
func Statuses() []Status {
	out := make([]Status, numStatuses)
	for i := range out {
		out[i] = Status(i) //nolint:gosec // bounded by numStatuses
	}
	return out
}

// String returns the status's name, such as "read-only".
func (s Status) String() string {
	if int(s) < numStatuses {
		return statusNames[s]
	}
	return "status(" + strconv.Itoa(int(s)) + ")"
}

// Runs reports whether an action in status s goes ahead when it's used:
// [Allowed], [Unknown], which is tried, and [Pending], which waits.
// [Denied], [Unavailable] and [ReadOnly] don't. Its key and its click still
// answer, by saying why, as [Tip] does, and sending nothing.
func (s Status) Runs() bool { return s == Allowed || s == Unknown || s == Pending }

var reasons = [numStatuses]string{
	"",
	"Not checked yet, so it may not run",
	"You aren't allowed to do this",
	"Not possible here",
	"Read-only: changes are turned off",
	"Runs once it's approved",
}

// Reason says what status s means, for a tooltip, when the app has nothing
// more particular to say, such as "Not possible here" for [Unavailable].
// It's "" for [Allowed].
func (s Status) Reason() string {
	if int(s) < numStatuses {
		return reasons[s]
	}
	return ""
}

// Tip is the tooltip of an action in status s: why, the app's own account
// of it, such as "needs delete on secret/", or else [Status.Reason]. It's
// "" for [Allowed], which has no tooltip, whatever why is.
func Tip(s Status, why string) string {
	switch {
	case s == Allowed:
		return ""
	case why != "":
		return why
	}
	return s.Reason()
}
