// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"errors"
	"fmt"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep/snapshot"
)

// The frames are steep's snapshots, in testdata: run the tests with
// UPDATE_SNAPSHOTS=true to write them anew.

// states are an input in each state worth drawing, built for a look's
// styles.
var states = []struct {
	name  string
	build func(st Styles) *Text
}{
	{"placeholder", func(st Styles) *Text {
		in := NewText().Styles(st).Label("name").Placeholder("enter a service name")
		in.Blur()
		return in
	}},
	{"focused", func(st Styles) *Text {
		return NewText().Styles(st).Label("name").Placeholder("enter a service name")
	}},
	{"ghost", func(st Styles) *Text {
		return NewText().Styles(st).Prefix("$").Suggest(Complete("kubectl rollout status deploy/api")).
			SetValue("kubectl ro")
	}},
	{"adorned", func(st Styles) *Text {
		in := NewText().Styles(st).Label("Branch").Prefix("@").Suffix("git").Limit(40).Counter(true).
			Clearable(true).SetValue("feat/petals")
		in.Blur()
		return in
	}},
	{"invalid", func(st Styles) *Text {
		in := NewText().Styles(st).Label("Port").Limit(5).Counter(true).
			Validate(func(string) error { return errors.New("must be between 1 and 65535") }).
			SetValue("80800")
		in.Check()
		return in
	}},
	{"disabled", func(st Styles) *Text {
		return NewText().Styles(st).Label("Region").SetValue("us-east-1").Disabled(true)
	}},
}

var looks = []struct {
	name string
	look Look
}{{"inset", Inset}, {"boxed", Boxed}, {"underline", Underline}, {"inline", Inline}}

func TestLooks(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope // the terminal's own 16 colors
	for _, look := range looks {
		for _, size := range [][2]int{{44, 5}, {18, 5}} {
			for _, state := range states {
				t.Run(fmt.Sprintf("%s-%s-%dx%d", look.name, state.name, size[0], size[1]), func(t *testing.T) {
					t.Parallel()
					in := state.build(StylesFor(sc, look.look))
					snapshot.RequireEqual(t, bloom.New().Render(size[0], size[1], in))
				})
			}
		}
	}
}

func TestNoColor(t *testing.T) {
	t.Parallel()

	sc := style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
	for _, look := range looks {
		for _, state := range states {
			t.Run(look.name+"-"+state.name, func(t *testing.T) {
				t.Parallel()
				in := state.build(StylesFor(sc, look.look))
				snapshot.RequireEqual(t, bloom.New().Render(44, 5, in))
			})
		}
	}
}
