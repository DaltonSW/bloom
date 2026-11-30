// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay

import "bloomfx.dev/bloom/key"

// KeyMap is a [Float]'s bindings, which work while it is open.
type KeyMap struct {
	// Close closes the float, giving the focus back to what had it when the
	// float opened.
	Close key.Binding
}

// DefaultKeyMap returns esc to close.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Close: key.New("overlay.close", "close", "esc"),
	}
}

var _ = key.Register(DefaultKeyMap())
