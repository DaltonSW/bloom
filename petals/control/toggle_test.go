// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import (
	"strings"
	"testing"
	"time"

	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/redraw"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// toggleHarness draws toggles with a root that has the model's focus. As a
// program does, it gives every message to the root, which routes the keys,
// and to each toggle's Update. It records each change as "name:state".
type toggleHarness struct {
	t       *testing.T
	r       *bloom.Root
	focus   bloom.Focus
	view    bloom.Child
	toggles []*Toggle
	now     time.Time
	changes []string
	w, h    int
	out     string
}

func newToggleHarness(t *testing.T) *toggleHarness {
	t.Helper()
	h := &toggleHarness{t: t, now: time.Unix(0, 0), w: 40, h: 8}
	h.r = bloom.New(bloom.WithFocus(&h.focus), bloom.WithClickDelay(false))
	return h
}

// add returns a toggle named name, in look, on a scope without colors. The
// harness records its changes.
func (h *toggleHarness) add(name string, look ToggleLook) *Toggle {
	sc := style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
	tg := NewCheckbox(name).Styles(ToggleStylesFor(sc, look, style.Primary)).FocusFrom(&h.focus).
		OnChange(func(m ToggleMsg) tea.Cmd {
			h.changes = append(h.changes, name+":"+m.State.String())
			return nil
		})
	tg.now = func() time.Time { return h.now }
	h.toggles = append(h.toggles, tg)
	return tg
}

func (h *toggleHarness) draw() { h.out = screen(h.r.Render(h.w, h.h, h.view)) }

func (h *toggleHarness) send(msgs ...tea.Msg) {
	for _, msg := range msgs {
		h.r.Update(msg)
		for _, tg := range h.toggles {
			tg.Update(msg)
		}
		h.draw()
	}
}

func (h *toggleHarness) want(changes ...string) {
	h.t.Helper()
	if strings.Join(h.changes, ",") != strings.Join(changes, ",") {
		h.t.Fatalf("changed %v, want %v", h.changes, changes)
	}
	h.changes = nil
}

func TestToggleFlip(t *testing.T) {
	t.Parallel()

	tg := NewCheckbox("Wrap")
	if tg.State() != Unchecked || tg.Checked() {
		t.Fatalf("starts %v", tg.State())
	}
	tg.Flip()
	if !tg.Checked() {
		t.Fatalf("flipped to %v", tg.State())
	}
	tg.Flip()
	if tg.State() != Unchecked {
		t.Fatalf("flipped back to %v", tg.State())
	}
	// Flipping a mixed toggle checks it.
	tg.SetState(Mixed)
	tg.Flip()
	if !tg.Checked() {
		t.Fatalf("mixed flipped to %v", tg.State())
	}

	// Without OnChange, it sends a ToggleMsg.
	cmd := tg.Flip()
	if msg, ok := cmd().(ToggleMsg); !ok || msg.State != Unchecked || msg.ID != tg.ID() {
		t.Fatalf("sent %#v", cmd())
	}
	// Setting the value from the program sends nothing.
	var sent bool
	tg.OnChange(func(ToggleMsg) tea.Cmd { sent = true; return nil })
	tg.SetChecked(true)
	if sent || !tg.Checked() {
		t.Fatalf("SetChecked: sent %v, %v", sent, tg.State())
	}
}

func TestToggleKeys(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("wrap", Brackets)
	h.view = tg
	tg.Focus()
	h.draw()
	h.send(space)
	h.want("wrap:checked")
	// Enter is left to the nodes around the toggle, for example a form.
	if _, used := h.r.Key(tea.KeyPressMsg{Code: tea.KeyEnter}); used {
		t.Fatal("enter was used")
	}

	// A program that routes keys itself passes them to HandleKey.
	tg.Blur()
	if _, used := tg.HandleKey(space); used {
		t.Fatal("used a key without focus")
	}
	tg.Focus()
	if _, used := tg.HandleKey(space); !used {
		t.Fatal("didn't use space")
	}
	h.want("wrap:unchecked")
}

func TestToggleClick(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("deploys", Brackets).Detail("failed or promoted")
	h.view = tg
	h.draw()
	if h.out != "[ ] deploys\n    failed or promoted" {
		t.Fatalf("drew\n%s", h.out)
	}

	// A click on the box, the label or the detail flips the toggle and
	// focuses it.
	h.send(down(1, 0), up(1, 0))
	h.want("deploys:checked")
	if !tg.Focused() {
		t.Fatal("a click didn't focus it")
	}
	h.send(down(6, 0), up(6, 0))
	h.want("deploys:unchecked")
	h.send(down(8, 1), up(8, 1))
	h.want("deploys:checked")
}

func TestToggleDisabled(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("wrap", Brackets).Disabled(true)
	h.view = tg
	h.draw()
	tg.Focus()
	if tg.Focused() {
		t.Fatal("focused while disabled")
	}
	h.send(down(1, 0), up(1, 0))
	if cmd := tg.Flip(); cmd != nil {
		t.Fatal("Flip ran while disabled")
	}
	h.want()
	if tg.Checked() {
		t.Fatal("changed while disabled")
	}
}

func TestToggleStatus(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("billing", Brackets).Status(feedback.Denied, "admins only")
	h.view = tg
	h.draw()
	if h.out != "[ ] ⊘ billing" {
		t.Fatalf("drew %q", h.out)
	}

	// The toggle still takes focus, so that keyboard users can reach
	// the reason. A key or a click shows the reason for a while and
	// changes nothing.
	tg.Focus()
	if !tg.Focused() {
		t.Fatal("not focused")
	}
	h.send(space)
	h.want()
	if !tg.pinned() || tg.Checked() {
		t.Fatalf("a key: shows why %v, checked %v", tg.pinned(), tg.Checked())
	}
	h.now = h.now.Add(redraw.TipFor)
	if tg.pinned() {
		t.Fatal("why still shows")
	}
	h.send(down(6, 0), up(6, 0))
	h.want()
	if !tg.pinned() {
		t.Fatal("a click didn't show why")
	}

	// A status that runs lets the toggle change as usual.
	tg.Status(feedback.Pending, "")
	h.send(space)
	h.want("billing:checked")
}

func TestToggleFocusVisible(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("wrap", Brackets)
	tg.Styles(DefaultCheckboxStyles(style.Default().Scope))
	h.view = tg
	h.draw()
	underlined := func() bool { return strings.Contains(h.r.Render(h.w, h.h, tg), "\x1b[4m") }
	h.send(down(1, 0), up(1, 0))
	if !tg.Focused() || underlined() {
		t.Fatalf("a click: focused %v, shows it %v", tg.Focused(), underlined())
	}
	h.send(letter('x'))
	if !underlined() {
		t.Fatal("a key didn't show the focus")
	}
	// Without a label, the focus shows on the mark.
	tg.Label("")
	if !strings.Contains(h.r.Render(h.w, h.h, tg), ";4m[x]") {
		t.Fatalf("the mark doesn't show the focus: %q", h.r.Render(h.w, h.h, tg))
	}
}

func TestToggleSwitch(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	h.w = 20
	var rows []bloom.Child
	for _, look := range ToggleLooks() {
		if look.Switch() {
			rows = append(rows, h.add(look.String(), look))
		}
	}
	h.view = bloom.Column(rows...)
	drawn := func(s CheckState) string {
		for _, tg := range h.toggles {
			tg.SetState(s)
		}
		h.draw()
		return h.out
	}
	for _, tc := range []struct {
		state CheckState
		want  string
	}{
		{Unchecked, "○─── rail\n●━━━ heavyrail\n●··· dots\n[■  ] square\n(●  ) round\n[ OFF ] onoff\n(●  ) pill"},
		{Checked, "━━━● rail\n━━━● heavyrail\n···● dots\n[  ■] square\n(  ●) round\n[  ON ] onoff\n(  ●) pill"},
		{Mixed, "──◐─ rail\n━━●━ heavyrail\n··●· dots\n[ ■ ] square\n( ● ) round\n[   – ] onoff\n( ● ) pill"},
	} {
		if got := drawn(tc.state); got != tc.want {
			t.Fatalf("%v:\n%s", tc.state, got)
		}
	}

	// A click on a switch flips it.
	drawn(Unchecked)
	h.send(down(1, 0), up(1, 0))
	h.want("rail:checked")
}

func TestToggleTrailing(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	h.w = 24
	tg := h.add("blame", Pill).Detail("who changed the line").Trailing(true)
	h.view = tg
	h.draw()
	if h.out != "blame              (●  )\nwho changed the line" {
		t.Fatalf("drew\n%s", h.out)
	}

	// A click on the label, the switch or the room between them flips it.
	h.send(down(1, 0), up(1, 0))
	h.want("blame:checked")
	h.send(down(12, 0), up(12, 0))
	h.want("blame:unchecked")
	h.send(down(21, 0), up(21, 0))
	h.want("blame:checked")

	// The label is cut before the switch is.
	h.w = 9
	h.now = h.now.Add(time.Minute) // let the knob come to rest
	h.draw()
	if line, _, _ := strings.Cut(h.out, "\n"); line != "bl… (  ●)" {
		t.Fatalf("narrow, drew %q", line)
	}

	// Without a label, the switch is still at the right edge.
	tg.Label("").Detail("")
	h.draw()
	if h.out != "    (  ●)" {
		t.Fatalf("without a label, drew %q", h.out)
	}
	// It needs only its own width, as in a column of a table.
	h.w = 5
	h.draw()
	if h.out != "(  ●)" {
		t.Fatalf("at its own width, drew %q", h.out)
	}

	// The items of a group stay indented under a trailing select-all.
	h.w = 12
	h.view = NewGroup(h.add("all", Brackets).Trailing(true), h.add("a", Brackets).Trailing(true))
	h.draw()
	if h.out != "all      [ ]\n  a      [ ]" {
		t.Fatalf("group drew\n%s", h.out)
	}
}

func TestToggleSlide(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	tg := h.add("wrap", Rail)
	st := ToggleStylesFor(style.Default().Scope, Rail, style.Primary)
	if !st.Slide.Enabled() {
		t.Skip("motion is off")
	}
	st.Slide.Ease = nil // linear, to measure
	tg.Styles(st)
	h.view = tg
	h.draw()
	tg.Focus()

	h.send(space)
	h.want("wrap:checked")
	if at := tg.knobAt(); at != 0 {
		t.Fatalf("knob at %v as the slide starts", at)
	}
	if !tg.frames.Animating() {
		t.Fatal("no frames for the slide")
	}
	h.now = h.now.Add(st.Slide.Duration / 2)
	if at := tg.knobAt(); at != 0.5 {
		t.Fatalf("knob at %v halfway", at)
	}

	// Flipped again during the slide, the knob turns back from where it is.
	h.send(space)
	if at := tg.knobAt(); at != 0.5 {
		t.Fatalf("knob at %v as it turns", at)
	}
	h.now = h.now.Add(st.Slide.Duration)
	if at := tg.knobAt(); at != 0 {
		t.Fatalf("knob at %v at the end", at)
	}
	tg.Update(tea.FocusMsg{})
	if tg.frames.Animating() {
		t.Fatal("frames still run once the slide is over")
	}

	// A checkbox doesn't slide, and neither does a switch with motion
	// reduced or off.
	box := h.add("box", Brackets)
	box.Flip()
	if box.frames.Animating() {
		t.Fatal("a checkbox slides")
	}
	for _, l := range []anim.MotionLevel{anim.Reduced, anim.Off} {
		th := style.New(style.Derive(style.Colors{}, style.DepthNone), style.WithMotion(l))
		if ToggleStylesFor(th.Scope, Rail, style.Primary).Slide.Enabled() {
			t.Fatalf("motion %v still slides", l)
		}
	}
}

func TestGroup(t *testing.T) {
	t.Parallel()

	h := newToggleHarness(t)
	all := h.add("all", Brackets)
	a, b := h.add("a", Brackets), h.add("b", Brackets)
	locked := h.add("locked", Brackets).Status(feedback.Denied, "")
	g := NewGroup(all, a, b, locked)
	h.view = g
	h.draw()
	if h.out != "[ ] all\n    [ ] a\n    [ ] b\n    [ ] ⊘ locked" {
		t.Fatalf("drew\n%s", h.out)
	}

	// Checking one item makes the select-all mixed.
	h.send(down(5, 1), up(5, 1))
	h.want("a:checked", "all:mixed")

	// The select-all checks every item that can be changed. One can't be, so
	// the select-all stays mixed. Flipped again, it unchecks the items.
	all.Focus()
	h.send(space)
	h.want("b:checked")
	if all.State() != Mixed {
		t.Fatalf("select-all is %v", all.State())
	}
	h.send(space)
	h.want("a:unchecked", "b:unchecked", "all:unchecked")

	// When the program sets the select-all, every item is set. When it sets
	// an item, the select-all is updated. Neither sends anything.
	all.SetChecked(true)
	if !a.Checked() || !b.Checked() || !locked.Checked() {
		t.Fatal("SetChecked on the select-all didn't check every item")
	}
	b.SetChecked(false)
	if all.State() != Mixed {
		t.Fatalf("select-all is %v", all.State())
	}
	// A mixed item makes the select-all mixed, even though no item
	// is checked.
	a.SetChecked(false)
	locked.SetChecked(false)
	b.SetState(Mixed)
	if all.State() != Mixed {
		t.Fatalf("with a mixed item, select-all is %v", all.State())
	}
	b.SetChecked(false)
	h.want()

	// Checking the last unchecked item checks the select-all.
	a.SetChecked(true)
	locked.SetChecked(true)
	h.send(down(5, 2), up(5, 2))
	h.want("b:checked", "all:checked")
	h.draw()
	if h.out != "[x] all\n    [x] a\n    [x] b\n    [x] ⊘ locked" {
		t.Fatalf("drew\n%s", h.out)
	}
}
