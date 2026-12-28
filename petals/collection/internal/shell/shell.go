// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package shell is what the petals over a [collection.Model] share around
// its rows: the filter typed into a line above them, the focus passed on to
// the rows and the filter, and the frame they're drawn in, with the title,
// the count of what's selected, the scrollbar, and what shows when there
// are no rows. A petal keeps its own setters, messages and styles, and
// passes them on.
package shell

import (
	"strconv"
	"strings"

	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/drawfocus"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Keys are a petal's keys for its filter.
type Keys struct {
	// Filter opens the filter for typing, Apply closes it, keeping what it
	// shows, and Clear clears it and closes it.
	Filter, Apply, Clear key.Binding
}

// Styles are what a petal's shell is drawn with, of its own styles.
type Styles struct {
	// Rows are the rows' styles: the scrollbar's, and the room before their
	// text, which what shows when there are no rows lines up with.
	Rows *collection.Styles
	// Frame is the box around the petal, and FrameFocused the box while it
	// has focus, with the title and Count on its top border, if it has one.
	Frame, FrameFocused lipgloss.Style
	Title, Count        lipgloss.Style
	// Empty says there are no rows, or that the filter matched none, with
	// the query in Query, and Hint, under it, what to do about it.
	Empty, Query, Hint lipgloss.Style
}

// Model is the shell around a petal's rows. Make one with [New].
type Model struct {
	// ID is the petal's ID, the ID of its node. Set it with [Model.SetID].
	ID bloom.ID
	// Rows are the petal's rows, and Filter the filter's line above them.
	Rows   *collection.Model
	Filter *input.Text
	// Extra are the program's bindings, after the petal's own.
	Extra []key.Handler
	// Selected, when it isn't nil, says how many items are selected, for
	// the count, in place of how many keys the rows have selected.
	Selected func() int

	// Title is the petal's title. Empty is what shows when there are no
	// items, with EmptyHint under it, and NoMatch before the query when the
	// filter matches nothing.
	Title, Empty, EmptyHint, NoMatch string
	// NoScrollbar leaves the scrollbar out of the layout.
	NoScrollbar bool

	// adjust changes the rows' keys before they take them; see AdjustKeys.
	adjust func(km *collection.KeyMap)
	// rowKeys are the rows' keys. typeahead is whether the rows take
	// letters no key is bound to, while the filter isn't open.
	rowKeys    key.Keys[collection.KeyMap]
	mode       collection.SelectionMode
	typeahead  bool
	filterable bool
	filtering  bool
	held       bool
	focus      *bloom.Focus
	focused    bool
	suffix     func() string
}

// New returns the shell around rows, focused, with a filter that / opens,
// drawn in the styles filterStyles gives; suffix says, while there's a
// query, how many items it matched.
func New(rows *collection.Model, filterStyles func(style.Scope) input.Styles, suffix func() string) *Model {
	s := &Model{
		Rows:       rows,
		rowKeys:    key.NewKeys(collection.DefaultKeyMap()),
		Empty:      "Nothing here",
		NoMatch:    "Nothing matches",
		filterable: true,
		focused:    true,
		suffix:     suffix,
	}
	// The filter's enter and esc are the petal's, which apply and clear it.
	fkm := input.DefaultTextKeyMap()
	fkm.Submit = fkm.Submit.WithDisabled(true)
	fkm.Clear = fkm.Clear.WithDisabled(true)
	s.Filter = input.NewText().KeyMap(fkm).Prefix("/").Placeholder("filter").
		StylesFunc(filterStyles).
		OnChange(func(msg input.ChangeMsg) tea.Cmd {
			s.setQuery(strings.TrimSpace(msg.Value))
			return nil
		})
	s.Filter.Blur()
	return s
}

// SetID sets the petal's ID, and those of its rows and its filter under it.
func (s *Model) SetID(id bloom.ID) {
	s.ID = id
	s.Rows.SetID(id.Sub("rows"))
	s.Filter.SetID(id.Sub("filter"))
}

// RowKeyMap sets the rows' keys.
func (s *Model) RowKeyMap(km collection.KeyMap) {
	s.rowKeys.Set(km)
	s.applyKeys()
}

// Rebind has the rows and the filter take their keys from lk.
func (s *Model) Rebind(lk key.Lookup) {
	s.rowKeys.Use(lk)
	s.Filter.Rebind(lk)
	s.applyKeys()
}

// SetSelection sets how many items can be selected. Changing it clears the
// selection.
func (s *Model) SetSelection(mode collection.SelectionMode) {
	s.mode = mode
	s.Rows.Selection(mode)
}

// SetTypeahead sets whether the rows take letters no key is bound to, to
// move the cursor, while the filter isn't open.
func (s *Model) SetTypeahead(enabled bool) {
	s.typeahead = enabled
	s.applyKeys()
}

// Hold sets whether the rows and the filter take no keys at all, such as
// while something in one of the rows takes what's typed, as a cell being
// edited does.
func (s *Model) Hold(held bool) {
	if held != s.held {
		s.held = held
		s.applyKeys()
	}
}

// AdjustKeys sets fn to change the rows' keys before they take them, such
// as to turn off those the petal takes itself.
func (s *Model) AdjustKeys(fn func(km *collection.KeyMap)) {
	s.adjust = fn
	s.applyKeys()
}

// applyKeys gives the rows their keys: while the filter is open, only those
// that don't type, and while they're held, none, as AdjustKeys changes them.
func (s *Model) applyKeys() {
	km := *s.rowKeys.Get()
	switch {
	case s.held:
		km = km.Typing()
		for _, b := range []*key.Binding{&km.Up, &km.Down, &km.PageUp, &km.PageDown, &km.ExtendUp, &km.ExtendDown} {
			*b = b.WithDisabled(true)
		}
	case s.filtering:
		km = km.Typing()
	}
	if s.adjust != nil {
		s.adjust(&km)
	}
	s.Rows.KeyMap(km)
	s.Rows.Typeahead(s.typeahead && !s.filtering && !s.held)
}

// SetFilterable sets whether / opens the filter. Turning it off clears it.
func (s *Model) SetFilterable(enabled bool) {
	s.filterable = enabled
	if !enabled {
		s.ClearFilter()
	}
}

// SetFilter filters the rows by query, with the filter's line showing it,
// without opening it for typing.
func (s *Model) SetFilter(query string) {
	s.Filter.SetValue(query)
	s.setQuery(strings.TrimSpace(query))
}

// setQuery filters the rows by query, and says how many match.
func (s *Model) setQuery(query string) {
	s.Rows.Filter(query)
	s.Counted()
}

// Counted has the filter say, after a query, how many items it matched.
func (s *Model) Counted() {
	suffix := ""
	if s.query() != "" {
		suffix = s.suffix()
	}
	s.Filter.Suffix(suffix)
}

// query is the filter's query.
func (s *Model) query() string { return s.Rows.Query() }

// Filtering reports whether the filter is open for typing.
func (s *Model) Filtering() bool { return s.filtering }

// OpenFilter opens the filter for typing, if the petal is filterable.
func (s *Model) OpenFilter() {
	if s.filterable {
		s.setFiltering(true)
	}
}

// ApplyFilter closes the filter for typing, keeping what it shows.
func (s *Model) ApplyFilter() { s.setFiltering(false) }

// ClearFilter clears the filter and closes it.
func (s *Model) ClearFilter() {
	s.setFiltering(false)
	if s.Filter.Value() != "" || s.query() != "" {
		s.SetFilter("")
	}
}

// setFiltering opens or closes the filter for typing: while it's open, it
// takes the keys that type, and the rows only those that don't.
func (s *Model) setFiltering(open bool) {
	if open == s.filtering {
		return
	}
	s.filtering = open
	s.focusParts()
	s.applyKeys()
}

// focusParts focuses the rows, and the filter while it's open, as the petal
// is. With the model's focus, they stay focused, and the petal's node,
// which takes it, decides whether the focus reaches them, as it is laid out
// (see [bloom.Context.Focus]); with the petal's own, they follow it.
func (s *Model) focusParts() {
	focused := s.focus != nil || s.focused
	if focused {
		s.Rows.Focus()
	} else {
		s.Rows.Blur()
	}
	switch {
	case focused && s.filtering:
		s.Filter.Focus()
	case s.Filter.Focused():
		s.Filter.Blur()
	}
}

// FocusFrom has the petal take focus from f, the model's focus.
func (s *Model) FocusFrom(f *bloom.Focus) {
	s.focus = f
	s.focusParts()
}

// Focus focuses the petal.
func (s *Model) Focus() {
	if s.focus != nil {
		s.focus.Set(s.ID)
	}
	s.focused = true
	s.focusParts()
}

// Blur takes the focus from the petal.
func (s *Model) Blur() {
	if s.focus != nil && s.focus.Is(s.ID) {
		s.focus.Clear()
	}
	s.focused = false
	s.focusParts()
}

// Focused reports whether the petal has focus.
func (s *Model) Focused() bool {
	if s.focus != nil {
		return s.focus.Is(s.ID)
	}
	return s.focused
}

// Handlers are the petal's bindings, for its node: the filter's of k, then
// own, then the program's.
func (s *Model) Handlers(k *Keys, own ...key.Handler) []key.Handler {
	hs := make([]key.Handler, 0, 3+len(own)+len(s.Extra))
	hs = append(hs,
		key.Do(k.Filter, func() tea.Cmd { s.OpenFilter(); return nil }).When(func() bool {
			return s.filterable && !s.filtering && !s.held
		}),
		key.Do(k.Apply, func() tea.Cmd { s.ApplyFilter(); return nil }).When(func() bool { return s.filtering && !s.held }),
		key.Do(k.Clear, func() tea.Cmd { s.ClearFilter(); return nil }).When(func() bool {
			return (s.filtering || s.query() != "") && !s.held
		}),
	)
	hs = append(hs, own...)
	return append(hs, s.Extra...)
}

// Update handles a message given f, the frame on screen, and reports
// whether it used it: text the terminal pastes into the open filter.
func (s *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if s.filtering && s.Focused() {
		return s.Filter.Update(msg, f)
	}
	return nil, false
}

// HandleKey handles key press k given f, the frame on screen, in the order
// [bloom.Root.Update] would: the rows, the filter, and the petal's handlers,
// which hs gives.
func (s *Model) HandleKey(k tea.KeyPressMsg, f *bloom.Frame, hs func() []key.Handler) (tea.Cmd, bool) {
	if cmd, used := s.Rows.HandleKey(k, f); used {
		return cmd, true
	}
	if s.filtering {
		if cmd, used := s.Filter.HandleKey(k, f); used {
			return cmd, true
		}
	}
	return key.Run(k, hs()...)
}

// Around is what a petal puts around its rows in the shell's frame: lines
// above them, such as a table's header, and below them, such as its footer,
// each as wide as the rows, and what shows in place of the rows while there
// are none.
type Around struct {
	// Head goes above the rows, HeadLines tall, and Foot below them,
	// FootLines tall; either shows only when it's at least a line tall.
	Head, Foot           bloom.Child
	HeadLines, FootLines int
	// Placeholder shows in place of the rows while there are none, rather
	// than what says there are none, such as a skeleton of rows while
	// they're read.
	Placeholder bloom.Child
	// Filler goes under the rows, in the room they leave, such as the lines
	// between a table's columns, carried on down.
	Filler bloom.Child
	// Joins, when it isn't nil, joins lines drawn inside the frame to its
	// border.
	Joins *Joins
}

// Joins are the glyphs that join lines drawn inside a frame to its border,
// and where those lines are. Each goes on a side of the frame with a border,
// and no padding between it and the lines.
type Joins struct {
	// Left and Right go on the left and right borders, where lines run
	// across: the head's last line, with UnderHead, and the foot's first,
	// with OverFoot.
	Left, Right         string
	UnderHead, OverFoot bool
	// Top goes on the top border, where the lines at Columns, cells from the
	// rows' left, run down from the head, when it's the first line inside
	// the frame; Bottom goes on the bottom border, where they run on down
	// to it, when there's no foot.
	Top, Bottom string
	Columns     []int
}

// Layout lays out, in st, the filter's line while it shows, the rows in
// sight, or what to do when there are none, the title and the count of
// what's selected, and the scrollbar, in the petal's frame, which has the
// petal's handlers, hs, and k's Clear, for how to clear the filter, with
// around around the rows.
func (s *Model) Layout(ctx bloom.Context, st *Styles, k *Keys, hs []key.Handler, around Around) bloom.BoxNode {
	s.Sync()
	frame := st.Frame
	if s.ShownFocused(ctx) {
		frame = st.FrameFocused
	}
	edged := frame.GetBorderTop()
	title, count := s.Title, s.Count()

	parts := make([]bloom.Child, 0, 5)
	lead := 0 // the lines above the head
	if !edged && (title != "" || s.mode == collection.SelectMultiple) {
		parts = append(parts, bloom.Fixed(1, bloom.Row(
			bloom.Fill(bloom.Text(title).Style(st.Title).Truncate()),
			bloom.Auto(bloom.Text(count).Style(st.Count)),
		).Gap(1)))
		lead++
	}
	if line := s.FilterLine(); line != nil {
		parts = append(parts, bloom.Fixed(1, line))
		lead++
	}
	// The scrollbar goes on the frame's right border, or without one, in a
	// column beside the rows.
	bar := !s.NoScrollbar && s.Rows.Len() > 0
	edgeBar := bar && frame.GetBorderRightSize() > 0
	var body bloom.Child = s.Rows
	if around.Filler != nil && s.Rows.Len() > 0 {
		body = s.filled(st, around.Filler)
	}
	switch {
	case s.Rows.Len() == 0 && around.Placeholder != nil:
		body = around.Placeholder
	case s.Rows.Len() == 0:
		body = s.emptyView(st, &k.Clear)
	case bar && !edgeBar:
		body = bloom.Row(bloom.Fill(body), bloom.Fixed(1, s.scrollbar(ctx, st.Rows.Scrollbar, nil)))
	}
	// What goes above and below the rows is as wide as they are, short of
	// the scrollbar beside them.
	beside := func(c bloom.Child) bloom.Child {
		if bar && !edgeBar {
			return bloom.Row(bloom.Fill(c), bloom.Fixed(1, nil))
		}
		return c
	}
	if around.HeadLines > 0 {
		parts = append(parts, bloom.Fixed(around.HeadLines, beside(around.Head)))
	}
	parts = append(parts, bloom.Fill(body))
	if around.FootLines > 0 {
		parts = append(parts, bloom.Fixed(around.FootLines, beside(around.Foot)))
	}

	node := s.Node(frame, bloom.Column(parts...), hs)
	if edged {
		edge := lipgloss.NewStyle().Background(frame.GetBorderTopBackground())
		if title != "" {
			node = node.Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(style.Onto(st.Title, edge)).Truncate())
		}
		if count != "" {
			node = node.Edge(bloom.Top, bloom.End, bloom.Text(" "+count+" ").Style(style.Onto(st.Count, edge)).NoWrap())
		}
	}
	if edgeBar {
		node = s.edgeBar(ctx, st, node, frame, &around, lead)
	}
	if around.Joins != nil {
		labels := [2]int{}
		if edged && title != "" {
			labels[0] = ansi.StringWidth(" " + title + " ")
		}
		if edged && count != "" {
			labels[1] = ansi.StringWidth(" " + count + " ")
		}
		node = s.join(node, frame, &around, lead, ctx.Width(), labels)
	}
	return node
}

// Sync has the rows' keys follow the user's keymap as it changes. Call it
// as the petal is laid out, before its rows are.
func (s *Model) Sync() {
	if s.rowKeys.Sync() {
		s.applyKeys()
	}
}

// Node is the petal's node, a box in st around child, which has its ID,
// takes its keys, hs, and with the model's focus, is focused by a click: the
// Root moves that as the button goes down.
func (s *Model) Node(st lipgloss.Style, child bloom.Child, hs []key.Handler) bloom.BoxNode {
	node := bloom.Box(st, child).ID(s.ID)
	if s.focus != nil {
		return node.Keys(hs...).Focusable()
	}
	if s.focused {
		// With its own focus, blurred, the petal takes no keys.
		node = node.Keys(hs...)
	}
	return node
}

// FilterLine is the filter's line, which a press opens for typing, or nil
// while it doesn't show: while it's closed, with no query.
func (s *Model) FilterLine() bloom.Child {
	if !s.filterable || (!s.filtering && s.query() == "") {
		return nil
	}
	return bloom.Auto(s.Filter).On(on.Down(func() tea.Cmd { s.OpenFilter(); return nil }))
}

// ShownFocused reports whether the petal is drawn focused in ctx: while the
// focus reaches its rows and its filter, inside its node.
func (s *Model) ShownFocused(ctx bloom.Context) bool {
	return drawfocus.Shown(ctx, s.Focused(), s.focus)
}

// edgeBar puts the rows' scrollbar on the right border of node, drawn in
// frame, beside the rows only, not what's above and below them, with lead
// lines above the head.
func (s *Model) edgeBar(ctx bloom.Context, st *Styles, node bloom.BoxNode, frame lipgloss.Style, around *Around, lead int) bloom.BoxNode {
	above := lead + max(around.HeadLines, 0)
	rows := ctx.Height() - frame.GetVerticalFrameSize() - above - max(around.FootLines, 0)
	if rows <= 0 {
		return node
	}
	// Along the side, from its corner at 0, to the rows' first line.
	at := frame.GetBorderTopSize() + frame.GetPaddingTop() + above
	bar := s.scrollbar(ctx, st.Rows.Scrollbar, &frame)
	return node.EdgeAt(bloom.Right, at, bloom.Column(bloom.Fixed(rows, bar)))
}

// filled is the rows, with filler under them in the room they leave.
func (s *Model) filled(st *Styles, filler bloom.Child) bloom.Child {
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		// Each row is a line tall, or more with something under it.
		n, gap := s.Rows.Len(), max(st.Rows.Gap, 0)
		if n+gap*max(n-1, 0) >= ctx.Height() {
			return s.Rows
		}
		return bloom.Column(bloom.Auto(s.Rows), bloom.Fill(filler))
	})
}

// join joins the lines inside node, drawn in frame w wide, to its border,
// as around's Joins have them, with lead lines above the head, and labels
// the widths of the title and the count on the top border, if any.
func (s *Model) join(node bloom.BoxNode, frame lipgloss.Style, around *Around, lead, w int, labels [2]int) bloom.BoxNode {
	j := around.Joins
	glyph := func(g string) bloom.Child { return bloom.Text(g).Style(borderStyle(frame)) }
	top := frame.GetBorderTopSize() + frame.GetPaddingTop()
	bottom := frame.GetBorderBottomSize() + frame.GetPaddingBottom()
	across := func(y int) {
		if j.Left != "" && frame.GetBorderLeftSize() > 0 && frame.GetPaddingLeft() == 0 {
			node = node.EdgeAt(bloom.Left, y, glyph(j.Left))
		}
		if j.Right != "" && frame.GetBorderRightSize() > 0 && frame.GetPaddingRight() == 0 {
			node = node.EdgeAt(bloom.Right, y, glyph(j.Right))
		}
	}
	if j.UnderHead && around.HeadLines > 0 {
		across(top + lead + around.HeadLines - 1)
	}
	if j.OverFoot && around.FootLines > 0 {
		across(-(bottom + around.FootLines))
	}
	left := frame.GetBorderLeftSize() + frame.GetPaddingLeft()
	down := func(side bloom.Direction, g string, open func(x int) bool) {
		for _, x := range j.Columns {
			if open(left + x) {
				node = node.EdgeAt(side, left+x, glyph(g))
			}
		}
	}
	if j.Top != "" && lead == 0 && around.HeadLines > 0 && frame.GetBorderTopSize() > 0 && frame.GetPaddingTop() == 0 {
		// The title and the count on the border, a cell in from its corners,
		// keep a cell of it either side clear of joins.
		down(bloom.Top, j.Top, func(x int) bool {
			return (labels[0] == 0 || x > 2+labels[0]) && (labels[1] == 0 || x < w-3-labels[1])
		})
	}
	shown := s.Rows.Len() > 0 || around.Placeholder != nil
	if j.Bottom != "" && around.FootLines <= 0 && shown && frame.GetBorderBottomSize() > 0 && frame.GetPaddingBottom() == 0 {
		down(bloom.Bottom, j.Bottom, func(int) bool { return true })
	}
	return node
}

// borderStyle is the style frame draws its border in, for drawing on it.
func borderStyle(frame lipgloss.Style) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(frame.GetBorderTopForeground()).Background(frame.GetBorderTopBackground())
}

// Scrollbar is the rows' scrollbar in bars, laid out in ctx, for placing
// somewhere other than where the shell puts it.
func (s *Model) Scrollbar(ctx bloom.Context, bars bloom.ScrollbarStyle) bloom.ScrollbarNode {
	return s.scrollbar(ctx, bars, nil)
}

// scrollbar is the rows' scrollbar in bars, laid out in ctx; on frame's
// right border, when it's given, a thumb with no color of its own takes the
// border's, so it reads as part of it.
func (s *Model) scrollbar(ctx bloom.Context, bars bloom.ScrollbarStyle, frame *lipgloss.Style) bloom.ScrollbarNode {
	if _, unset := bars.ThumbStyle.GetForeground().(lipgloss.NoColor); unset && frame != nil {
		bars.ThumbStyle = bars.ThumbStyle.Foreground(frame.GetBorderRightForeground())
	}
	return s.Rows.Scrollbar(ctx).Style(bars)
}

// Count is how many items are selected, in a multiple selection with any.
func (s *Model) Count() string {
	if s.mode != collection.SelectMultiple {
		return ""
	}
	n := s.Rows.SelectedLen()
	if s.Selected != nil {
		n = s.Selected()
	}
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n) + " selected"
}

// emptyView says there are no rows, and what to do about it: clear the
// filter with clearKey, when it matched nothing.
func (s *Model) emptyView(st *Styles, clearKey *key.Binding) bloom.Child {
	text, hint := bloom.Text(s.Empty).Style(st.Empty), s.EmptyHint
	if q := s.query(); q != "" {
		text = bloom.Text(st.Empty.Render(s.NoMatch+" ") + st.Query.Render(q))
		hint = ""
		if clearKey.Enabled() {
			hint = clearKey.HelpKey() + " clears the filter"
		}
	}
	pad := st.Rows.Pad + lipgloss.Width(st.Rows.Lead)
	lines := []bloom.Child{bloom.Fixed(1, text.Truncate())}
	if hint != "" {
		lines = append(lines, bloom.Auto(bloom.Text(hint).Style(st.Hint)))
	}
	return bloom.Row(bloom.Fixed(pad, nil), bloom.Fill(bloom.Column(lines...)))
}
