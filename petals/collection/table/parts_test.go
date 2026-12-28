// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/petals/collection/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

var plain = lipgloss.NewStyle()

// cards draws a table its own way, using only what the package exports, as a
// program would. It has a line of titles and draws each row as a card of two
// lines, with the first cell above the others.
type cards struct{ *table.Model[*fruit] }

func (v cards) Layout(ctx bloom.Context) bloom.Child {
	p := v.Parts(ctx, table.Sizes{Gutter: 2, Gap: 1, Sort: 2, RowGap: 1})
	lines := []bloom.Child{}
	if f := p.Filter(); f != nil {
		lines = append(lines, bloom.Fixed(1, f))
	}
	lines = append(lines, bloom.Fixed(1, p.Line(nil, nil, func(h table.Header[*fruit]) bloom.Child {
		title := h.Title
		if h.Sorted {
			title += map[bool]string{false: "+", true: "-"}[h.Desc]
		}
		edge := bloom.Text(map[bool]string{true: "|"}[h.Edge]).On(h.EdgeHandlers()...)
		return bloom.Row(bloom.Fill(bloom.Text(title).On(h.Handlers()...)), bloom.Fixed(1, edge))
	})))
	if rows := p.Rows(v.card); rows != nil {
		lines = append(lines, bloom.Fill(rows))
	} else {
		lines = append(lines, bloom.Fill(bloom.Text("nothing for "+v.Query())))
	}
	lines = append(lines, bloom.Fixed(1, p.Line(nil, nil, func(h table.Header[*fruit]) bloom.Child {
		sum, _ := h.Footer()
		return bloom.Text(sum).On(h.FooterHandlers()...)
	})))
	return p.Box(plain, bloom.Column(lines...))
}

func (v cards) card(r table.Row[*fruit]) bloom.Child {
	mark := " "
	if r.Cursor {
		mark = ">"
	}
	if r.Heading {
		return bloom.Text(fmt.Sprintf("%s [%s] %d folded=%v", mark, r.Group, r.Size, r.Folded))
	}
	if r.Selected {
		mark += "x"
	}
	cell := func(c int) bloom.Child {
		x := r.Cell(c)
		if in := x.Input(); in != nil {
			return bloom.Box(plain, in).On(x.Handlers()...)
		}
		s := x.Value
		if x.Current {
			s = "<" + s + ">"
		}
		return bloom.Text(s).On(x.Handlers()...)
	}
	arrow := bloom.Text(map[bool]string{true: "v"}[r.Openable]).On(r.OpenHandlers()...)
	if d := r.Detail(); d != nil {
		return bloom.Row(bloom.Fixed(2, arrow), bloom.Fill(d))
	}
	return bloom.Row(bloom.Fixed(2, bloom.Text(mark)), bloom.Fill(bloom.Column(
		bloom.Fixed(1, bloom.Row(bloom.Fill(cell(0)), bloom.Fixed(1, arrow))),
		bloom.Fixed(1, bloom.Row(bloom.Fixed(10, cell(1)), bloom.Fixed(10, cell(2)))),
	)))
}

func newCards() cards {
	rows := make([]*fruit, 0, 4)
	for _, f := range fruits() {
		rows = append(rows, &f)
	}
	return cards{table.New(
		table.NewColumn("NAME", func(f *fruit) string { return f.Name }).Sortable(),
		table.NewColumn("COLOR", func(f *fruit) string { return f.Color }).Editable(nil),
		table.NewColumn("WEIGHT", func(f *fruit) string { return grams(*f) }).
			Sort(func(a, b *fruit) int { return a.Weight - b.Weight }).
			Footer(func(rows []*fruit) string { return "n=" + strconv.Itoa(len(rows)) }),
	).Key(func(f *fruit) string { return f.Name }).SetRows(rows)}
}

// TestPartsDrawsOnlyTheView checks that everything drawn comes from the
// program's layout, and nothing from the table's own look.
func TestPartsDrawsOnlyTheView(t *testing.T) {
	t.Parallel()

	v := newCards()
	v.SortBy(2, true).Selection(table.SelectMultiple).SetSelected("banana")
	got := show(v, 40, 14)
	want := strings.TrimPrefix(`
  NAME   COLOR  WEIGHT-
> apple
  red       180g

 xbanana
  yellow    120g

  lime
  green     60g

  cherry
  red       8g

                n=4`, "\n")
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if n := v.SelectedLen(); n != 1 {
		t.Fatalf("%d selected, want 1", n)
	}

	// The same model can still draw the table's own look.
	if own := show(v.Model, 40, 10); !strings.Contains(own, "▎") || !strings.Contains(own, "WEIGHT ▼") {
		t.Fatalf("own look:\n%s", own)
	}
}

// term is a program around v. Its last line shows what happened last.
type term struct {
	ui    *bloom.Root
	focus bloom.Focus
	v     cards
	w, h  int
	last  string
}

func (a *term) Init() tea.Cmd { return nil }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	}
	return a, cmd
}

func (a *term) View() tea.View {
	_, k, _ := a.v.CursorRow()
	status := bloom.Text(fmt.Sprintf("on %s:%d w%d %s.", k, a.v.CursorColumn(), a.v.Width(0), a.last))
	return a.ui.ViewSize(a.w, a.h, bloom.Column(bloom.Fill(a.v), bloom.Fixed(1, status)))
}

func drive(t *testing.T, v cards) *steep.Harness {
	t.Helper()
	a := &term{v: v}
	a.ui = bloom.New(bloom.WithFocus(&a.focus))
	v.SetID("table").FocusFrom(&a.focus).Focus()
	v.OnEdit(func(e table.EditMsg[*fruit]) tea.Cmd {
		e.Row.Color = e.Value
		v.Refresh()
		a.last = "edited " + e.Key
		return nil
	}).OnContext(func(m table.ContextMsg[*fruit]) tea.Cmd {
		a.last = fmt.Sprintf("menu %d %s%s at %d,%d", m.Target, m.Key, m.Group, m.X, m.Y)
		return nil
	})
	h := steep.NewHarness(t, a, steep.WithWindowSize(44, 16), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

// TestPartsWork checks that the mouse and the keys do the same in a
// program's own layout as in the table's own look.
func TestPartsWork(t *testing.T) {
	t.Parallel()

	t.Run("titles", func(t *testing.T) {
		t.Parallel()
		h := drive(t, newCards())
		name := h.Locate(reel.Contains("NAME"))
		name.LeftClick()
		h.Wait("NAME+")
		name.LeftClick()
		h.Wait("NAME-")
		// The edge is the last cell of the column, which is 6 cells wide.
		edge := name.Offset(5, 0)
		edge.Hover()
		h.Wait("|")
		edge.LeftDrag(edge.Offset(4, 0))
		h.Wait("w10")
		name.RightClick()
		h.Wait("menu 2")
		h.Locate(reel.Contains("n=4")).RightClick()
		h.Wait("menu 4")
	})
	t.Run("rows", func(t *testing.T) {
		t.Parallel()
		h := drive(t, newCards())
		h.Locate(reel.Contains("120g")).LeftClick()
		h.Wait("on banana").Wait("> banana")
		h.Key("down").Wait("on cherry")
		// The menu key opens the menu under the whole card, whatever its height.
		h.Key("shift+f10").Wait("menu 0 cherry at 2,9")
		h.Key("/").Type("zzz").Wait("nothing for zzz")
		h.Key("esc").Wait("> apple")
	})
	t.Run("cells", func(t *testing.T) {
		t.Parallel()
		v := newCards()
		v.Cursor(table.CursorCell)
		h := drive(t, v)
		h.Wait("<apple>")
		h.Key("right").Wait("<red>")
		yellow := h.Locate(reel.Contains("yellow"))
		yellow.LeftClick()
		h.Wait("<yellow>").Wait("on banana:1")
		h.Key("e").Key("ctrl+u").Type("green").Wait("green ").WaitNot("yellow")
		// A click elsewhere commits the edit.
		h.Locate(reel.Contains("cherry")).LeftClick()
		h.Wait("edited banana")
		h.Locate(reel.Contains("60g")).RightClick()
		h.Wait("menu 1 lime").Wait("<60g>")
	})
	t.Run("details", func(t *testing.T) {
		t.Parallel()
		v := newCards()
		v.Openable(func(f *fruit) bool { return f.Name == "banana" }).
			Detail(func(f *fruit) bloom.Child { return bloom.Text(f.Name + " in detail") })
		h := drive(t, v)
		h.Locate(reel.Contains("v")).LeftClick()
		h.Wait("banana in detail").Wait("on banana")
		h.Key("o").WaitNot("in detail")
	})
	t.Run("groups", func(t *testing.T) {
		t.Parallel()
		v := newCards()
		v.GroupBy(func(f *fruit) string { return f.Color })
		h := drive(t, v)
		h.Locate(reel.Contains("[red] 2 folded=false")).LeftClick()
		h.Wait("> [red] 2 folded=true").WaitNot("apple")
		h.Key("right").Wait("apple")
	})
}

// TestPartsColumns checks that columns scroll and are left out to fit the
// room that a program's own layout says there is, as in the table's own
// look.
func TestPartsColumns(t *testing.T) {
	t.Parallel()

	var got *table.Parts[fruit]
	m := table.New(
		table.NewColumn("NAME", func(f fruit) string { return f.Name }).Pin(),
		table.NewColumn("COLOR", func(f fruit) string { return f.Color }),
		table.NewColumn("WEIGHT", grams),
	).SetRows(fruits())
	draw := func(sz table.Sizes) {
		bloom.Render(60, 6, bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
			got = m.Parts(ctx, sz)
			return got.Box(plain, nil)
		}))
	}
	draw(table.Sizes{})
	if len(got.Headers) != 3 || got.Before || got.After || got.Width != 60 {
		t.Fatalf("whole: %+v", got)
	}
	draw(table.Sizes{Width: 15, Gutter: 1, Gap: 1})
	if len(got.Headers) != 2 || got.Before || !got.After || got.Width != 15 || got.Headers[1].X != 8 {
		t.Fatalf("narrow: %+v", got)
	}
	// When Stacked, no column is left out for lack of width, so there's nothing
	// to scroll.
	draw(table.Sizes{Width: 15, Stacked: true})
	if len(got.Headers) != 3 || got.Before || got.After || m.ScrollColumns(1) {
		t.Fatalf("stacked: %+v", got)
	}
	draw(table.Sizes{Width: 15, Gutter: 1, Gap: 1})
	if !m.ScrollColumns(1) || m.ScrollColumns(1) {
		t.Fatal("scrolled the wrong way")
	}
	draw(table.Sizes{Width: 15, Gutter: 1, Gap: 1})
	if h := got.Headers; h[0].Title != "NAME" || !h[0].Pinned || h[1].Title != "WEIGHT" || !got.Before || got.After {
		t.Fatalf("scrolled: %+v", got)
	}
}
