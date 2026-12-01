// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// tabState is what's happening to a tab as it's drawn.
type tabState struct {
	active, hovered, closeHovered, disabled, focused bool
}

// stateOf returns tab i's state, with the keyboard's focus on the active
// tab, if focused is set.
func (t *Tabs[T]) stateOf(i int, focused bool) tabState {
	return tabState{
		active:       i == t.active,
		hovered:      i == t.hovered || i == t.closeHovered,
		closeHovered: i == t.closeHovered,
		disabled:     t.tabs[i].Disabled,
		focused:      focused && i == t.active,
	}
}

// markW is how wide tab i's mark is: the close mark or the modified one,
// which share their cells, or 0 for none.
func (t *Tabs[T]) markW(i int, st *TabsStyles) int {
	tab := &t.tabs[i]
	switch {
	case tab.Closable && tab.Modified:
		return max(ansi.StringWidth(st.Close), ansi.StringWidth(st.Modified))
	case tab.Closable:
		return ansi.StringWidth(st.Close)
	case tab.Modified:
		return ansi.StringWidth(st.Modified)
	}
	return 0
}

// width is how wide tab i is, drawn in lk: its padding, label, badge and
// mark, the ends either side, and a folder's sides.
func (t *Tabs[T]) width(i int, st *TabsStyles, lk TabLook) int {
	tab := &t.tabs[i]
	w := lk.Box.GetPaddingLeft() + lk.Box.GetPaddingRight() + ansi.StringWidth(tab.Label)
	if tab.Badge != "" {
		w += 1 + ansi.StringWidth(tab.Badge)
	}
	if mw := t.markW(i, st); mw > 0 {
		w += 1 + mw
	}
	return w + ansi.StringWidth(st.Before) + ansi.StringWidth(st.After)
}

// face is tab i, one row, in state s: the ends, such as a folder's sides,
// its padding, label and badge, and its mark, which a click on closes it.
func (t *Tabs[T]) face(i int, st *TabsStyles, s tabState) bloom.Child {
	tab := &t.tabs[i]
	lk := st.look(s)
	box := lk.Box.UnsetPadding()
	ink := style.Onto(lk.Label, box)
	spaces := func(n int) string { return box.Render(strings.Repeat(" ", n)) }

	// head is up to the label, end the badge and the mark after it, and
	// tail the rest: down a sidebar, the label takes the row, and the end
	// is at its far side.
	var head, end, tail strings.Builder
	if n := ansi.StringWidth(st.Before); n > 0 {
		if s.active {
			head.WriteString(lk.Ends.Render(st.Before))
		} else {
			head.WriteString(strings.Repeat(" ", n))
		}
	}
	head.WriteString(spaces(lk.Box.GetPaddingLeft()))
	head.WriteString(ink.Render(tab.Label))
	if tab.Badge != "" {
		badge := ink
		if !lk.PlainBadge {
			badge = style.Onto(st.badge(tab.Tone), box)
		}
		end.WriteString(spaces(1))
		end.WriteString(badge.Render(tab.Badge))
	}

	var mark bloom.Child
	if mw := t.markW(i, st); mw > 0 {
		end.WriteString(spaces(1))
		glyph, ms := st.Close, st.CloseStyle
		switch {
		case s.closeHovered:
			ms = st.CloseHover
		case tab.Modified && (!tab.Closable || !s.hovered):
			glyph, ms = st.Modified, st.ModifiedStyle
		case lk.PlainBadge:
			ms = ink
		}
		text := style.Onto(ms, box).Render(padTo(glyph, mw))
		if tab.Closable {
			mark = bloom.Text(text).NoWrap().On(
				on.Click(func() tea.Cmd { return t.Close(i) }),
				on.Hover(func(over bool) tea.Cmd {
					switch {
					case over:
						t.closeHovered = i
					case t.closeHovered == i:
						t.closeHovered = -1
					}
					return nil
				}),
			)
		} else {
			end.WriteString(text)
		}
	}

	tail.WriteString(spaces(lk.Box.GetPaddingRight()))
	if n := ansi.StringWidth(st.After); n > 0 {
		if s.active {
			tail.WriteString(lk.Ends.Render(st.After))
		} else {
			tail.WriteString(strings.Repeat(" ", n))
		}
	}
	parts := make([]bloom.Child, 0, 4)
	if st.Look == Vertical {
		// Down a sidebar, the label takes the row, so the badge and the
		// mark are at its end: padded in the tab's fill, which reverse
		// video, with no color, can't paint under it, and cut short, whole
		// in its tooltip, where the sidebar is narrower than it.
		text := head.String()
		parts = append(parts, bloom.Fill(bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
			if n := ctx.Width() - ansi.StringWidth(text); n > 0 {
				return bloom.Text(text + spaces(n)).NoWrap()
			}
			return bloom.Text(text).Truncate()
		})))
		if end.Len() > 0 {
			parts = append(parts, bloom.Text(end.String()).NoWrap())
		}
	} else {
		parts = append(parts, bloom.Text(head.String()+end.String()).NoWrap())
	}
	if mark != nil {
		parts = append(parts, mark)
	}
	if tail.Len() > 0 {
		parts = append(parts, bloom.Text(tail.String()).NoWrap())
	}
	return bloom.Row(parts...)
}

// tip is tab i's tooltip: why it can't be switched to, for a disabled one,
// and its Tip otherwise.
func (t *Tabs[T]) tip(i int) string {
	if t.tabs[i].Disabled {
		return t.tabs[i].Why
	}
	return t.tabs[i].Tip
}

// events gives tab i's node its click, which switches to it, its middle
// click, which asks to close it, and its pointer.
func (t *Tabs[T]) events(i int) []on.Handler {
	return []on.Handler{
		on.Click(func() tea.Cmd { return t.Switch(i) }),
		on.MiddleClick(func() tea.Cmd { return t.Close(i) }),
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				t.hovered = i
			case t.hovered == i:
				t.hovered = -1
			}
			return nil
		}),
	}
}

// Layout implements [bloom.Child]: the tabs, laid out as the styles'
// [TabsLook] says, across or down, with as many as fit around the active
// one, and a marker for those that don't on each side that has more. It
// doesn't change the tabs; the handlers it makes do, when they run.
func (t *Tabs[T]) Layout(ctx bloom.Context) bloom.Child {
	st := t.st()
	// The focus shows as a browser's :focus-visible does: not once a click
	// put it here, until a key is pressed.
	focused := t.Focused() && (t.focus == nil || t.focus.Visible())

	var body bloom.Child
	if st.Look == Vertical {
		body = t.down(ctx, &st, focused)
	} else {
		body = t.across(ctx, &st, focused)
	}
	node := bloom.Auto(body).ID(t.id).On(on.Scroll(t.wheel))
	if t.focus != nil || t.focused {
		node = node.Keys(t.focusedKeys(st.Look == Vertical)...)
	}
	if t.focus != nil {
		// A click focuses them, with the model's focus: the Root moves that
		// as the button goes down, and gives them keys while they have it.
		node = node.Focusable()
	}
	// The keys that work wherever the focus is are on a node around the
	// tabs, which can't take focus.
	switch st.Look {
	case Pill, CompactPill, OnBorder:
		// At their own size, however much room they're given.
		return bloom.Column(bloom.Auto(bloom.Row(node))).Keys(t.anywhereKeys()...)
	case Vertical:
		return bloom.Row(bloom.Fill(node)).Keys(t.anywhereKeys()...)
	case Underline, Folder, Powerline:
	}
	// Across the room they're given.
	return bloom.Column(node).Keys(t.anywhereKeys()...)
}

// wheel switches to the tab before or after as the wheel turns over the
// tabs, leaving the turn to the nodes around them past either end.
func (t *Tabs[T]) wheel(dx, dy int) tea.Cmd {
	d := dy
	if d == 0 {
		d = dx
	}
	switch {
	case d < 0:
		return t.move(-1)
	case d > 0:
		return t.move(1)
	}
	return nil
}

// glides reports whether the indicator glides to the tab that becomes
// active, on a layer of its own, rather than being drawn under it.
func glides(st *TabsStyles) bool { return st.Glide.Enabled() && st.Glide.Move }

// piece is one of what's laid out across: a tab, a gap between two, or a
// marker of those that don't fit.
type piece struct {
	node bloom.Child // one row
	w, x int
	tab  int // the tab's index, or -1
}

// fit returns the first and last tabs that fit in width cells around tab
// active, each ws[i] wide, gap cells apart, with lead and trail cells
// before and after them all, and a marker of mw cells, and gap, on each
// side with more. With no width to fit, as when measured, they all fit.
func fit(ws []int, active, width, gap, lead, trail, markL, markR int) (first, last int) {
	n := len(ws)
	cost := func(a, b int) int {
		w := lead + trail + gap*(b-a)
		for i := a; i <= b; i++ {
			w += ws[i]
		}
		if a > 0 {
			w += markL
		}
		if b < n-1 {
			w += markR
		}
		return w
	}
	if width <= 0 || cost(0, n-1) <= width {
		return 0, n - 1
	}
	// Out from the active tab, a tab on each side in turn, while they fit.
	// The active one shows, whether it fits or not.
	first, last = max(active, 0), max(active, 0)
	for grew := true; grew; {
		grew = false
		if last+1 < n && cost(first, last+1) <= width {
			last, grew = last+1, true
		}
		if first > 0 && cost(first-1, last) <= width {
			first, grew = first-1, true
		}
	}
	return first, last
}

// across lays the tabs out in a row, as every look but [Vertical] does.
func (t *Tabs[T]) across(ctx bloom.Context, st *TabsStyles, focused bool) bloom.Child {
	n := len(t.tabs)
	if n == 0 {
		return t.decorate(st, nil)
	}
	// The active tab is as wide as at rest, but for its padding past that,
	// as a compact pill's: the tabs after it move over to make room, and
	// the row is as wide whichever tab is active.
	extra := max(st.Active.Box.GetHorizontalPadding()-st.Idle.Box.GetHorizontalPadding(), 0)
	lead := 0
	if st.Look == Folder {
		lead = 1
	}
	ws := make([]int, n)
	for i := range t.tabs {
		ws[i] = t.width(i, st, st.Idle)
	}
	markGap := max(st.Gap, 1)
	prevW, nextW := ansi.StringWidth(st.Prev), ansi.StringWidth(st.Next)
	first, last := fit(ws, t.active, ctx.Width(), st.Gap, lead, extra, prevW+markGap, nextW+markGap)

	pieces := make([]piece, 0, 2*(last-first)+6)
	x := 0
	add := func(p piece) {
		p.x = x
		x += p.w
		pieces = append(pieces, p)
	}
	// spacer is n cells between two pieces, with the separator in their
	// middle, for sep, between two tabs.
	spacer := func(n int, sep bool) {
		if n > 0 {
			add(piece{node: bloom.Text(t.gap(st, n, sep)).NoWrap(), w: n, tab: -1})
		}
	}
	spacer(lead, false)
	if first > 0 {
		add(piece{node: t.marker(st, st.Prev, first-1, -1), w: prevW, tab: -1})
		spacer(markGap, false)
	}
	for i := first; i <= last; i++ {
		if i > first {
			spacer(st.Gap, true)
		}
		s := t.stateOf(i, focused)
		add(piece{node: t.face(i, st, s), w: t.width(i, st, st.look(s)), tab: i})
	}
	if last < n-1 {
		spacer(markGap, false)
		add(piece{node: t.marker(st, st.Next, last+1, 1), w: nextW, tab: -1})
	}
	return t.decorate(st, pieces)
}

// gap is n cells between two tabs, with the separator in their middle,
// for a gap between two tabs, sep.
func (t *Tabs[T]) gap(st *TabsStyles, n int, sep bool) string {
	sw := ansi.StringWidth(st.Separator)
	if !sep || sw == 0 || sw > n {
		return strings.Repeat(" ", n)
	}
	l := (n - sw) / 2
	return strings.Repeat(" ", l) + st.SeparatorStyle.Render(st.Separator) + strings.Repeat(" ", n-sw-l)
}

// marker is a marker of the tabs that don't fit, which a click on
// switches to the nearest that isn't disabled, from from on, by dir, and
// whose tooltip lists them.
func (t *Tabs[T]) marker(st *TabsStyles, s string, from, dir int) bloom.Child {
	var names []string
	for i := from; i >= 0 && i < len(t.tabs); i += dir {
		names = append(names, t.tabs[i].Label)
	}
	if dir < 0 {
		slices.Reverse(names)
	}
	return bloom.Text(s).Style(st.More).HoverStyle(st.MoreHover).NoWrap().
		Tooltip(strings.Join(names, ", ")).
		On(on.Click(func() tea.Cmd {
			if i := t.step(from-dir, dir); i >= 0 {
				return t.Switch(i)
			}
			return nil
		}))
}

// decorate lays pieces out as st's look does: on a rule, as folders, or
// on a bar, with each tab's events.
func (t *Tabs[T]) decorate(st *TabsStyles, pieces []piece) bloom.Child {
	rule := func(n int) bloom.Child {
		return bloom.Text(st.Rule.Render(strings.Repeat(st.RuleChar, n))).NoWrap()
	}
	ruleFill := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child { return rule(ctx.Width()) })
	glide := glides(st) && st.Look == Underline
	var at *piece // the active tab's, if it's laid out

	cols := make([]bloom.Child, 0, len(pieces)+1)
	for k := range pieces {
		p := &pieces[k]
		active := p.tab >= 0 && p.tab == t.active
		if active {
			at = p
		}
		var col bloom.Child
		switch st.Look {
		case Underline:
			under := rule(p.w)
			if active && !glide {
				under = indicator(st, p.w)
			}
			col = bloom.Column(bloom.Fixed(1, p.node), bloom.Fixed(1, under))
		case Folder:
			top, bottom := bloom.Child(nil), rule(p.w)
			if active {
				b := st.Border
				top = bloom.Text(st.Frame.Render(b.TopLeft + strings.Repeat(b.Top, max(p.w-2, 0)) + b.TopRight)).NoWrap()
				bottom = bloom.Text(st.Frame.Render(b.BottomRight) + strings.Repeat(" ", max(p.w-2, 0)) + st.Frame.Render(b.BottomLeft)).NoWrap()
			}
			col = bloom.Column(bloom.Fixed(1, top), bloom.Fixed(1, p.node), bloom.Fixed(1, bottom))
		case Pill, CompactPill, Powerline, OnBorder, Vertical:
			col = p.node
		}
		slot := bloom.Fixed(p.w, col)
		if p.tab >= 0 {
			slot = slot.ID(t.id.Sub(p.tab)).On(t.events(p.tab)...).Tooltip(t.tip(p.tab))
		}
		cols = append(cols, slot)
	}

	var row bloom.Child
	switch st.Look {
	case Underline:
		cols = append(cols, bloom.Fill(bloom.Column(bloom.Fixed(1, nil), bloom.Fixed(1, ruleFill))))
		row = bloom.Row(cols...)
	case Folder:
		cols = append(cols, bloom.Fill(bloom.Column(bloom.Fixed(2, nil), bloom.Fixed(1, ruleFill))))
		row = bloom.Row(cols...)
	case Powerline:
		row = bloom.Box(st.Bar, bloom.Row(append(cols, bloom.Fill(nil))...))
	case Pill, CompactPill, OnBorder, Vertical:
		row = bloom.Row(cols...)
	}
	if !glide || at == nil {
		return row
	}
	// The indicator floats over the active tab's stretch of the rule, so it
	// glides along the rule to the next.
	return bloom.Overlay(row, bloom.Layer(indicator(st, at.w)).
		ID(t.id.Sub("indicator")).
		Place(image.Rect(at.x, 1, at.x+at.w, 2)).
		Animate(st.Glide.Options()...))
}

// indicator is the indicator, w cells of it.
func indicator(st *TabsStyles, w int) bloom.Child {
	return bloom.Text(st.Indicator.Render(strings.Repeat(st.IndicatorChar, w))).NoWrap()
}

// down lays the tabs out in a column, as [Vertical] does: a row each, the
// active one on its fill with the indicator before it, and as many as fit
// in the height it's given around the active one, with a row on each side
// with more saying how many.
func (t *Tabs[T]) down(ctx bloom.Context, st *TabsStyles, focused bool) bloom.Child {
	n := len(t.tabs)
	if n == 0 {
		return nil
	}
	ones := make([]int, n)
	for i := range ones {
		ones[i] = 1
	}
	first, last := fit(ones, t.active, ctx.Height(), 0, 0, 0, 1, 1)
	glide := glides(st)
	iw := ansi.StringWidth(st.IndicatorChar)

	rows := make([]bloom.Child, 0, last-first+3)
	more := func(s string, count, from, dir int) {
		label := s + " " + strconv.Itoa(count)
		rows = append(rows, bloom.Fixed(1, bloom.Row(
			bloom.Fixed(iw, nil),
			bloom.Fill(t.marker(st, " "+label, from, dir)),
		)))
	}
	if first > 0 {
		more(st.Prev, first, first-1, -1)
	}
	at := -1
	for i := first; i <= last; i++ {
		s := t.stateOf(i, focused)
		lk := st.look(s)
		mark := bloom.Child(nil)
		if s.active {
			at = len(rows)
			if !glide {
				mark = indicator(st, iw)
			}
		}
		row := bloom.Row(
			bloom.Fixed(iw, mark),
			bloom.Fill(bloom.Box(lk.Box.UnsetPadding(), t.face(i, st, s))),
		)
		rows = append(rows, bloom.Fixed(1, row).ID(t.id.Sub(i)).On(t.events(i)...).Tooltip(t.tip(i)))
	}
	if last < n-1 {
		more(st.Next, n-1-last, last+1, 1)
	}
	col := bloom.Column(rows...)
	if !glide || at < 0 {
		return col
	}
	return bloom.Overlay(col, bloom.Layer(indicator(st, iw)).
		ID(t.id.Sub("indicator")).
		Place(image.Rect(0, at, iw, at+1)).
		Animate(st.Glide.Options()...))
}

// padTo is s with spaces after it, to w cells.
func padTo(s string, w int) string {
	if n := w - ansi.StringWidth(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}
