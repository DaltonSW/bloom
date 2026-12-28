// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "testing"

// A move into a directory that isn't there keeps the nodes where they are.
func TestMoveMissingParent(t *testing.T) {
	t.Parallel()

	root := project()
	root.move([]string{"README.md"}, "gone", "")
	if root.find("README.md") == nil {
		t.Fatal("the node moved was lost")
	}
}
