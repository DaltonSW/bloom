// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package tree

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/vt"
)

// term is a program around a tree, for steep to drive through a terminal:
// a Root routes its keys and the mouse, and the line under it says where
// the cursor is and what the tree last sent. Asked for a branch's children,
// it fails the first time, and gives them the next.
type term struct {
	ui    *bloom.Root
	focus bloom.Focus
	tree  *Model
	src   Items
	tries int
	w, h  int
	last  string
}

func (a *term) Init() tea.Cmd { return nil }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	if _, key := msg.(tea.KeyPressMsg); !key {
		// The spinner's frames, and text pasted into the filter.
		tc, _ := a.tree.Update(msg, a.ui.Frame())
		cmd = tea.Batch(cmd, tc)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := a.ui.Key(msg)
		cmd = tea.Batch(cmd, kcmd)
	case ActivateMsg:
		a.last = "activated " + msg.Key
	case ExpandMsg:
		a.last = fmt.Sprintf("expanded %s %v", msg.Key, msg.Expanded)
	case LoadMsg:
		a.tries++
	case DropMsg:
		a.last = fmt.Sprintf("dropped %s in %q before %q", strings.Join(msg.Keys, ","), msg.Parent, msg.Before)
	case string: // the test's own: the children read
		if a.tries < 2 {
			a.tree.Loaded(msg, errors.New("permission denied"))
			break
		}
		for i := range a.src {
			if a.src[i].key() == msg {
				a.src[i].Children = Items{{Key: msg + "/lib", Text: "lib.go"}}
			}
		}
		a.tree.SetSource(a.src).Loaded(msg, nil)
	}
	return a, cmd
}

func (a *term) View() tea.View {
	last := "-"
	if a.last != "" {
		last = a.last
	}
	status := bloom.Text(fmt.Sprintf("on %s | %s | loads %d", cursorKey(a.tree), last, a.tries))
	return a.ui.View(a.w, a.h, bloom.Column(bloom.Fill(a.tree), bloom.Fixed(1, status)))
}

// drive runs m, of src, with the model's focus on it, in a w×h terminal, h
// rows of it and the status line, with the program quit when the test ends.
func drive(t *testing.T, m *Model, src Items, w, h int) *steep.Harness {
	t.Helper()
	a := &term{tree: m, src: src}
	a.ui = bloom.New(bloom.WithFocus(&a.focus))
	m.SetID("tree").FocusFrom(&a.focus).Focus()
	hs := steep.NewHarness(t, a, steep.WithWindowSize(w, h+1), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { hs.QuitProgram() })
	return hs
}

func TestMouseArrow(t *testing.T) {
	t.Parallel()

	src := files()
	h := drive(t, New(src), src, 60, 8)
	// The arrow is left of the text, past the space before it.
	h.Locate(reel.Contains("src/")).Offset(-2, 0).LeftClick()
	h.Wait("expanded src true").Wait("main.go")
	// A click on a leaf activates it.
	h.Locate(reel.Contains("main.go")).LeftClick()
	h.Wait("on src/main.go | activated src/main.go")
}

func TestMouseLoadAndRetry(t *testing.T) {
	t.Parallel()

	src := files()
	h := drive(t, New(src), src, 60, 8)
	h.Locate(reel.Contains("vendor/")).LeftClick()
	h.Wait("loads 1").Wait("loading…")
	h.SendProgram("vendor") // it fails
	h.Wait("✗ vendor/  permission denied  r retry")
	// A click on the mark tries again, in place.
	h.Locate(reel.Contains("✗")).LeftClick()
	h.Wait("loads 2").Wait("loading…")
	h.SendProgram("vendor")
	h.Wait("lib.go").WaitNot("loading…")
}

func TestMouseMove(t *testing.T) {
	t.Parallel()

	src := files()
	m := New(src).Movable(true).SetExpanded("src", true)
	h := drive(t, m, src, 60, 8)
	h.Wait("main.go")
	moveDrag(h, h.Locate(reel.Contains("go.mod")), h.Locate(reel.Contains("src/")))
	h.Wait(`dropped go.mod in "src" before "src/main.go"`)
	moveDrag(h, h.Locate(reel.Contains("main.go")), h.Locate(reel.Contains("go.mod")))
	h.Wait(`dropped src/main.go in "" before "go.mod"`)
}

func TestMouseFilterLine(t *testing.T) {
	t.Parallel()

	// A press on the filter's line opens it again, after enter applied it.
	src := files()
	m := New(src)
	h := drive(t, m, src, 60, 8)
	h.Type("/gen").Wait("2 matches").Key("enter")
	h.Locate(reel.Contains("/ gen")).LeftClick()
	h.Type("e").Wait("/ gene")
}

// moveDrag drags from from to to in one move of the pointer, as a drag
// interpolated across the rows between them would, as the rows are drawn
// meanwhile, drop where it passed instead.
func moveDrag(h *steep.Harness, from, to steep.Location) {
	h.Mouse(vt.MousePress, vt.MouseLeft, from.X, from.Y)
	h.Mouse(vt.MouseMotion, vt.MouseLeft, to.X, to.Y)
	h.Mouse(vt.MouseRelease, vt.MouseLeft, to.X, to.Y)
}
