// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import "strconv"

// Status is whether an action can run. Footers, help, menus, buttons and
// command palettes all use the same statuses, so each mark means the same
// thing wherever it shows.
type Status uint8

// Statuses.
const (
	// Allowed is for an action that can run. It shows no mark.
	Allowed Status = iota
	// Unknown is for an action that hasn't been checked yet, so it can
	// still be tried. For example, the user's permission for it hasn't been
	// looked up.
	Unknown
	// Denied is for an action that isn't allowed, for example by the
	// user's permissions.
	Denied
	// Unavailable is for an action that isn't possible here for anyone, for
	// example on a sealed server, or on a version that doesn't have it.
	Unavailable
	// ReadOnly is for an action blocked by a setting of the app, such as a
	// read-only mode, rather than by the user's permissions.
	ReadOnly
	// Pending is for an action that's allowed once something else happens,
	// such as someone approving it. It still runs, and then waits for that.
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

// Runs reports whether an action in status s goes ahead when it's used. It
// does for [Allowed], for [Unknown], which is tried, and for [Pending],
// which waits.
//
// It doesn't for [Denied], [Unavailable] and [ReadOnly]. The key and click
// of such an action should still respond, by showing the text from [Tip] and
// sending nothing.
func (s Status) Runs() bool { return s == Allowed || s == Unknown || s == Pending }

var reasons = [numStatuses]string{
	"",
	"Not checked yet, so it may not run",
	"You aren't allowed to do this",
	"Not possible here",
	"Read-only: changes are turned off",
	"Runs once it's approved",
}

// Reason returns what status s means, such as "Not possible here" for
// [Unavailable]. Use it in a tooltip when the app has nothing more specific
// to say. It's "" for [Allowed].
func (s Status) Reason() string {
	if int(s) < numStatuses {
		return reasons[s]
	}
	return ""
}

// Tip returns the tooltip of an action in status s. If why isn't empty, Tip
// returns it. It's the app's own reason, such as "needs delete on secret/".
// Otherwise Tip returns [Status.Reason]. For [Allowed] it always returns "",
// because an allowed action has no tooltip.
func Tip(s Status, why string) string {
	switch {
	case s == Allowed:
		return ""
	case why != "":
		return why
	}
	return s.Reason()
}
