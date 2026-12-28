// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// DefaultDelay is how long a sequence waits for its next key before a
// [WhichKey] shows what can follow.
const DefaultDelay = 300 * time.Millisecond

// WhichKey is a popup of the keys that can follow those of a sequence
// pressed so far, such as the "g" and "f" after a leader key "space", so
// sequences and modal keymaps can be found without reading the docs. Make
// one with [NewWhichKey], and put it over the app's layout with
// [WhichKey.Attach]:
//
//	m.which = help.NewWhichKey(m.ui)
//	...
//	return m.which.Attach(page)
//
// It opens once a sequence has waited [WhichKey.Delay] for its next key,
// or at once on ? (see [bloom.SequenceKeyMap]), and lists the keys that go
// on from it, from [bloom.Root.Bindings]: the bindings keys reach in the
// frame on screen, so it can't drift from what the keys do. A key that more
// keys go on from is a group, such as "+git", which the next key opens;
// backspace goes back up a level, and esc closes it. Once it shows, the
// sequence waits for its next key with no timeout. The keys pressed so far
// are its title, each a click away from going back to it, and every entry
// is a click away from pressing its key.
//
// It has no keys of its own: those that work while a sequence waits are
// the [bloom.Root]'s (see [bloom.SequenceKeyMap]), and it reads them from
// there.
type WhichKey struct {
	id       bloom.ID
	root     *bloom.Root
	styles   styled.Styles[WhichKeyStyles]
	shape    Shape
	annotate func(*Hint)
	icon     func(Entry) string
	near     func() bloom.ID
	groups   map[string]string
}

// NewWhichKey returns a which-key of the sequences of root, the program's,
// with the default styles, and turns on root's hints (see
// [bloom.Root.SetKeyHints]), after [DefaultDelay].
func NewWhichKey(root *bloom.Root) *WhichKey {
	root.SetKeyHints(DefaultDelay)
	m := &WhichKey{id: bloom.NewID("whichkey"), root: root}
	m.styles = styled.New(func(sc style.Scope) WhichKeyStyles { return WhichKeyStylesFor(sc, m.shape) })
	return m
}

// ID returns the ID of the which-key's layer.
func (m *WhichKey) ID() bloom.ID { return m.id }

// SetID sets the ID of the which-key's layer, from which the IDs of its
// parts are made, in place of the one [NewWhichKey] made.
func (m *WhichKey) SetID(id bloom.ID) *WhichKey { m.id = id; return m }

// Shape sets where the which-key goes, and how it lays out its keys: [Sheet]
// unless it's set.
func (m *WhichKey) Shape(s Shape) *WhichKey { m.shape = s; m.styles.Reset(); return m }

// Styles sets how the which-key looks, whatever the theme, in place of those
// of its [WhichKey.Shape].
func (m *WhichKey) Styles(s WhichKeyStyles) *WhichKey { m.styles.Set(s); return m }

// StylesFunc sets fn to give the styles each time the which-key is drawn, for
// the theme it's drawn with, in place of those of its [WhichKey.Shape]. It
// runs each time, so styles that are slow to make are best kept until what
// they're made from changes.
func (m *WhichKey) StylesFunc(fn func(sc style.Scope) WhichKeyStyles) *WhichKey {
	m.styles.Func(fn)
	return m
}

func (m *WhichKey) st() WhichKeyStyles { return m.styles.On(m.root.Theme().Scope) }

// Delay sets how long a sequence waits for its next key before the
// which-key opens, and the sequence then waits for it, past the root's
// timeout (see [bloom.WithKeyTimeout]). Zero opens it at once, as helix
// does, and a negative d turns it off, leaving ? to the bindings.
func (m *WhichKey) Delay(d time.Duration) *WhichKey {
	m.root.SetKeyHints(d)
	return m
}

// Group names the group of keys that go on from prefix, a sequence written
// as [key.Valid] takes it, such as "space g", for "git". A group without a
// name is named for what its bindings' IDs start with, up to the first
// dot, such as "git" for "git.status" and "git.push", for the label of its
// only binding, or else for how many keys it has. A name follows the keys
// it's given for, so a keymap that moves the group elsewhere leaves it
// named the default way.
func (m *WhichKey) Group(prefix, name string) *WhichKey {
	if m.groups == nil {
		m.groups = map[string]string{}
	}
	m.groups[strings.Join(strings.Fields(prefix), " ")] = name
	return m
}

// Icon sets fn to give each entry an icon, drawn in a cell before its key,
// such as a Nerd Font glyph for each group, where the app knows the font
// has them. "" draws none, or a group's [WhichKeyStyles.GroupIcon].
func (m *WhichKey) Icon(fn func(e Entry) string) *WhichKey { m.icon = fn; return m }

// Near sets fn to give the ID of the node a [Popup] goes by, such as the
// focused node's, as near the cursor as it can be. With none, or a node
// that isn't on screen, it goes in the bottom right corner.
func (m *WhichKey) Near(fn func() bloom.ID) *WhichKey { m.near = fn; return m }

// Annotate sets fn to fill in each hint as it's listed, as the bindings
// don't say themselves, such as whether its action can run (see
// [Bar.Annotate]). Give the [Bar] and the [Overlay] the same.
func (m *WhichKey) Annotate(fn func(h *Hint)) *WhichKey { m.annotate = fn; return m }

// IsOpen reports whether the which-key shows: a sequence waits for its
// next key, and its hints show (see [bloom.Root.Hinting]).
func (m *WhichKey) IsOpen() bool { return m.root.Hinting() }

// Attach returns page with the which-key over it while it's open. Wrap the
// app's whole layout, its own layers too, so it goes over them:
//
//	return m.which.Attach(bloom.Overlay(page, dialogs...))
func (m *WhichKey) Attach(page bloom.Child) bloom.Child {
	return bloom.LayoutFunc(func(bloom.Context) bloom.Child {
		var layers []bloom.LayerNode
		if m.IsOpen() {
			layers = append(layers, m.Layer())
		}
		return bloom.Overlay(page, layers...)
	})
}

// Layer returns the which-key's layer, for an app that places it itself,
// where [WhichKey.Attach] doesn't fit, while it's open:
//
//	if m.which.IsOpen() {
//		layers = append(layers, m.which.Layer())
//	}
//
// It isn't modal: keys go on to the root, whose sequence it shows. A click
// outside it ends the sequence.
func (m *WhichKey) Layer() bloom.LayerNode {
	st := m.st()
	l := bloom.Layer(bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child { return m.layout(ctx, &st) })).ID(m.id)
	near := m.nearID()
	switch {
	case st.Shape == Sheet:
		// As wide as the overlay: a size past it is clamped to it.
		l = l.Anchor(bloom.Start, bloom.End).Size(1<<15, 0)
	case st.Shape == Popup && near != "":
		l = l.AnchorTo(near, bloom.Bottom).Margin(1)
	default:
		l = l.Anchor(bloom.End, bloom.End).Margin(1)
	}
	if st.Open.Enabled() {
		l = l.Enter(st.Open.Options(), fx.Fade{})
	}
	if st.Close.Enabled() {
		l = l.Exit(st.Close.Options(), fx.Fade{})
	}
	return l
}

// nearID returns the ID of the node a popup goes by, while it's on screen,
// or "".
func (m *WhichKey) nearID() bloom.ID {
	if m.near == nil {
		return ""
	}
	id := m.near()
	if f := m.root.Frame(); id.IsZero() || f == nil {
		return ""
	} else if _, ok := f.Rect(id); !ok {
		return ""
	}
	return id
}

// Entry is a key that can follow those pressed so far, as a [WhichKey]
// lists it: one that runs a binding, or a group, that more keys go on
// from, or both.
type Entry struct {
	// Key is the next key, as [key.Valid] takes it, such as "g".
	Key string
	// Hint is the binding Key finishes, if any: its ID is "" for a group
	// whose keys run nothing by themselves.
	Hint Hint
	// Group names the keys that go on from Key, such as "git", and Size
	// is how many bindings they press. Both are zero for a key no more
	// keys go on from.
	Group string
	Size  int

	order int
}

// IsGroup reports whether more keys go on from e.
func (e Entry) IsGroup() bool { return e.Size > 0 }

// Entries returns the keys that can follow pending, a sequence written as
// [key.Valid] takes it, such as "space", of the bindings of scopes, from
// [bloom.Root.Bindings], in the order the which-key lists them, and the
// hint of the binding on pending itself, if one is, which runs as the wait
// for the next key ends. It's for an app that draws them its own way.
func (m *WhichKey) Entries(scopes []bloom.KeyScope, pending string) (entries []Entry, self *Hint) {
	return m.entries(m.st().GroupsFirst, scopes, pending)
}

// entries is [WhichKey.Entries], with groups first where first is set.
func (m *WhichKey) entries(first bool, scopes []bloom.KeyScope, pending string) (entries []Entry, self *Hint) {
	prefix := strings.Fields(pending)
	if len(prefix) == 0 {
		return nil, nil
	}
	entries, self, members := m.collect(scopes, prefix)
	for i := range entries {
		e := &entries[i]
		if e.IsGroup() {
			e.Group = m.groupName(strings.Join(append(slices.Clone(prefix), e.Key), " "), members[e.Key])
		}
	}
	slices.SortStableFunc(entries, func(a, b Entry) int {
		if first && a.IsGroup() != b.IsGroup() {
			if a.IsGroup() {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.order, b.order), compareKeys(a.Key, b.Key))
	})
	return entries, self
}

// collect returns the entries of the keys that can follow prefix, of the
// bindings of scopes, unnamed and unsorted, the hint of the binding on
// prefix itself, if one is, and the bindings of each group, by its key.
func (m *WhichKey) collect(scopes []bloom.KeyScope, prefix []string) (entries []Entry, self *Hint, members map[string][]Hint) {
	n := len(prefix)
	at := map[string]int{} // where each next key is in entries
	members = map[string][]Hint{}
	add := func(h Hint, strokes []string) {
		next := strokes[n]
		i, ok := at[next]
		if !ok {
			i = len(entries)
			at[next] = i
			entries = append(entries, Entry{Key: next, order: h.Order})
		}
		e := &entries[i]
		switch {
		case len(strokes) > n+1:
			if !slices.ContainsFunc(members[next], func(o Hint) bool { return o.ID == h.ID }) {
				members[next] = append(members[next], h)
				e.Size++
			}
			e.order = min(e.order, h.Order)
		case e.Hint.ID == "":
			// What keys reach first takes the key.
			e.Hint = h
		}
	}
	for _, s := range scopes {
		for _, b := range s.Bindings {
			for _, k := range b.Keys {
				strokes := strings.Fields(k)
				if len(strokes) < n || !slices.Equal(strokes[:n], prefix) {
					continue
				}
				h, ok := HintOf(b, s.ID, m.annotate)
				switch {
				case !ok:
				case len(strokes) > n:
					add(h, strokes)
				case self == nil && h.Active:
					self = &h
				}
			}
		}
	}
	return entries, self, members
}

// groupName returns the name of the group of keys that go on from prefix,
// of the bindings members.
func (m *WhichKey) groupName(prefix string, members []Hint) string {
	if name, ok := m.groups[prefix]; ok {
		return name
	}
	if len(members) == 1 {
		return members[0].Label
	}
	common := ""
	for i, h := range members {
		p, _, ok := strings.Cut(h.ID, ".")
		if !ok || (i > 0 && p != common) {
			common = ""
			break
		}
		common = p
	}
	if common != "" {
		return common
	}
	return strconv.Itoa(len(members)) + " keys"
}

// compareKeys orders keys as which-key lists them: single characters
// before named keys, such as "enter", and each by letter, a lowercase one
// before its uppercase.
func compareKeys(a, b string) int {
	ca, cb := utf8.RuneCountInString(a) == 1, utf8.RuneCountInString(b) == 1
	if ca != cb {
		if ca {
			return -1
		}
		return 1
	}
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return -strings.Compare(a, b)
}

// cell is an entry as the which-key draws it, measured.
type cell struct {
	e                   Entry
	icon, key, label    string
	iconW, keyW, labelW int
	more                int // for the note of the keys that don't fit: how many
}

// maxLabel is the most cells an entry's label takes; past it, it's cut.
const maxLabel = 32

// layout lays out the which-key's box in the space ctx gives it.
func (m *WhichKey) layout(ctx bloom.Context, st *WhichKeyStyles) bloom.Child {
	pending := m.root.Pending()
	strokes := strings.Fields(pending)
	entries, self := m.entries(st.GroupsFirst, m.root.Bindings(), pending)

	cells := make([]cell, len(entries))
	icons := false
	for i, e := range entries {
		cells[i] = m.cell(st, e)
		icons = icons || cells[i].icon != ""
	}

	box := st.Box
	innerW := max(ctx.Width()-box.GetHorizontalFrameSize(), 1)
	innerH := max(ctx.Height()-box.GetVerticalFrameSize(), 1)
	grid, gridW := arrange(st, cells, icons, innerW, innerH, func(e Entry) tea.Cmd { return m.press(pending, e) })

	edge := lipgloss.NewStyle()
	if bg := box.GetBorderTopBackground(); style.HasColor(bg) {
		edge = edge.Background(bg)
	}
	crumbs, crumbW := m.crumbs(st, strokes, edge)
	// The box is as wide as its edges need: on a box without a bottom
	// border, both are on the top one, a cell apart.
	bottom := box.GetBorderBottom()
	room := innerW
	if !bottom {
		room = innerW - crumbW - 1
	}
	footer, footerW := m.footer(st, strokes, self, edge, room)
	need := max(crumbW, footerW)
	if !bottom && footerW > 0 {
		need = crumbW + 1 + footerW
	}
	node := bloom.Box(box, bloom.Row(bloom.Fixed(min(max(gridW, need), innerW), grid))).
		Edge(bloom.Top, bloom.Start, crumbs).
		On(on.ClickOutside(func() tea.Cmd { return m.root.SetPending("") }))
	if bottom {
		node = node.Edge(bloom.Bottom, bloom.End, footer)
	} else {
		node = node.Edge(bloom.Top, bloom.End, footer)
	}
	return node
}

// cell returns e as the which-key draws it.
func (m *WhichKey) cell(st *WhichKeyStyles, e Entry) cell {
	fs := &st.Hints
	c := cell{e: e}
	if m.icon != nil {
		c.icon = m.icon(e)
	}
	if c.icon == "" && e.IsGroup() {
		c.icon = st.GroupIcon
	}
	status := e.Hint.Status
	if e.IsGroup() {
		status = feedback.Allowed
	}
	if mk := fs.Mark(status); mk.Prefix != "" {
		c.key = mk.PrefixStyle.Render(mk.Prefix)
	}
	b := key.Binding{Keys: []string{e.Key}}
	c.key += fs.Key(b, status)
	if e.IsGroup() {
		c.label = st.GroupMark + e.Group
	} else {
		c.label = e.Hint.Label
	}
	c.iconW, c.keyW = ansi.StringWidth(c.icon), ansi.StringWidth(c.key)
	c.labelW = min(ansi.StringWidth(c.label), maxLabel)
	return c
}

// columnRows is how many rows a column of [Columns] has, before it takes
// more for want of room.
const columnRows = 8

// arrange lays cells out in columns, top to bottom then left to right, in
// at most w by h cells, with an icon cell before each key where icons is
// set. Cells that don't fit give way to a note of how many there are.
// A click on an entry runs press with it. It returns them, and how wide
// they are.
func arrange(st *WhichKeyStyles, cells []cell, icons bool, w, h int, press func(Entry) tea.Cmd) (node bloom.Child, width int) {
	if len(cells) == 0 {
		const none = "no keys go on from here"
		return bloom.Text(none).Style(st.More).NoWrap(), ansi.StringWidth(none)
	}
	arrowW := ansi.StringWidth(st.Arrow)
	iconGap := 0
	if icons {
		iconGap = 1
	}
	cellW := func(c *cell) int { return c.iconW + iconGap + c.keyW + arrowW + c.labelW }
	widest := 0
	for i := range cells {
		widest = max(widest, cellW(&cells[i]))
	}
	n := len(cells)
	fit := max(1, (w+st.Gap)/(min(widest, w)+st.Gap)) // columns that fit
	var rows int
	switch st.Shape {
	case Sheet:
		rows = (n + fit - 1) / fit
	case Popup:
		rows = n
	case Columns:
		rows = min(n, columnRows)
	}
	rows = min(max(rows, (n+fit-1)/fit), h)
	if room := rows * fit; n > room {
		more := n - room + 1
		cells = append(cells[:room-1:room-1], cell{more: more})
	}
	cols := (len(cells) + rows - 1) / rows

	columns := make([]bloom.Child, 0, cols)
	total := 0
	for c := range cols {
		col := cells[c*rows : min((c+1)*rows, len(cells))]
		iconW, keyW, labelW := 0, 0, 0
		for i := range col {
			iconW, keyW, labelW = max(iconW, col[i].iconW), max(keyW, col[i].keyW), max(labelW, col[i].labelW)
		}
		colW := iconW + iconGap + keyW + arrowW + labelW
		if icons && iconW == 0 {
			colW -= iconGap
		}
		colW = min(colW, max(w-total, 1))
		rowsOf := make([]bloom.Child, 0, len(col))
		for i := range col {
			rowsOf = append(rowsOf, bloom.Fixed(1, entryRow(st, &col[i], iconW, iconGap, keyW, press)))
		}
		if c > 0 {
			total += st.Gap
		}
		total += colW
		columns = append(columns, bloom.Fixed(colW, bloom.Column(rowsOf...)))
		if total >= w {
			break
		}
	}
	return bloom.Fixed(rows, bloom.Row(columns...).Gap(st.Gap)), min(total, w)
}

// entryRow draws c, in columns of the widths given, pressed by a click
// with press.
func entryRow(st *WhichKeyStyles, c *cell, iconW, iconGap, keyW int, press func(Entry) tea.Cmd) bloom.Child {
	if c.more > 0 {
		return bloom.Text("+" + strconv.Itoa(c.more) + " more").Style(st.More).NoWrap()
	}
	var parts []bloom.Child
	if iconW > 0 {
		parts = append(parts, bloom.Fixed(iconW+iconGap, bloom.Text(st.IconStyle.Render(c.icon)).NoWrap()))
	}
	label := st.Hints.Label
	switch {
	case c.e.IsGroup():
		label = st.Group
	case st.Hints.Mark(c.e.Hint.Status).Dim:
		label = st.Hints.LabelDim
	}
	parts = append(parts,
		bloom.Fixed(keyW, bloom.Text(c.key).NoWrap()),
		bloom.Auto(bloom.Text(st.ArrowStyle.Render(st.Arrow)).NoWrap()),
		bloom.Fill(bloom.Text(label.Render(c.label)).Truncate()),
	)
	node := bloom.Box(lipgloss.NewStyle(), bloom.Row(parts...)).Tooltip(feedback.Tip(c.e.Hint.Status, c.e.Hint.Why))
	if c.e.IsGroup() || c.e.Hint.Active && c.e.Hint.ID != "" {
		e := c.e
		node = node.HoverStyle(st.Hover).On(on.Click(func() tea.Cmd { return press(e) }))
	}
	return node
}

// press does what e's key does after pending, for a click: a group opens,
// and a binding runs, ending the sequence.
func (m *WhichKey) press(pending string, e Entry) tea.Cmd {
	if e.IsGroup() {
		return m.root.SetPending(pending + " " + e.Key)
	}
	return m.run(e.Hint.ID)
}

// run ends the sequence, and runs the binding with id.
func (m *WhichKey) run(id string) tea.Cmd {
	m.root.SetPending("")
	cmd, _ := m.root.Run(id)
	return cmd
}

// crumbs is the which-key's title: the keys pressed so far, each a click
// away from going back to it, on a border of edge's fill, and how wide it
// is.
func (m *WhichKey) crumbs(st *WhichKeyStyles, strokes []string, edge lipgloss.Style) (node bloom.Child, width int) {
	pad := bloom.Text(" ").Style(edge)
	parts := []bloom.Child{pad}
	w := 2
	for i, k := range strokes {
		if i > 0 {
			parts = append(parts, bloom.Text(st.CrumbSep).Style(st.CrumbSepStyle.Inherit(edge)).NoWrap())
			w += ansi.StringWidth(st.CrumbSep)
		}
		back := strings.Join(strokes[:i+1], " ")
		k = key.Format(k)
		w += ansi.StringWidth(k)
		crumb := bloom.Text(k).Style(st.Crumb.Inherit(edge)).NoWrap()
		if i < len(strokes)-1 {
			crumb = crumb.HoverStyle(st.Crumb.Inherit(st.Hover)).On(on.Click(func() tea.Cmd { return m.root.SetPending(back) }))
		}
		parts = append(parts, crumb)
	}
	return bloom.Row(append(parts, pad)...), w
}

// footer is the hints of the keys that work while the sequence waits: the
// binding on the keys pressed so far, self, which runs as the wait ends,
// back, to the level before, and cancel. Each is a click away. Those that
// don't fit in room cells go, cancel first, as esc goes without saying,
// then back. It returns them, and how wide they are.
func (m *WhichKey) footer(st *WhichKeyStyles, strokes []string, self *Hint, edge lipgloss.Style, room int) (node bloom.Child, width int) {
	fs := &st.Hints
	sk := m.root.SequenceKeys()
	type item struct {
		text string
		fn   func() tea.Cmd
	}
	var items []item // in the order they go, the last first
	add := func(k, label string, fn func() tea.Cmd) {
		items = append(items, item{text: k + fs.Gap + fs.Label.Inherit(edge).Render(label), fn: fn})
	}
	if self != nil {
		id := self.ID
		add(st.SepStyle.Inherit(edge).Render("…"), self.Label, func() tea.Cmd { return m.run(id) })
	}
	if len(strokes) > 1 && sk.Back.Enabled() {
		back := strings.Join(strokes[:len(strokes)-1], " ")
		add(fs.Kbd.Binding(sk.Back), sk.Back.Label, func() tea.Cmd { return m.root.SetPending(back) })
	}
	if sk.Cancel.Enabled() {
		add(fs.Kbd.Binding(sk.Cancel), sk.Cancel.Label, func() tea.Cmd { return m.root.SetPending("") })
	}
	sepW := ansi.StringWidth(st.Sep)
	for ; len(items) > 0; items = items[:len(items)-1] {
		width = 2 + sepW*(len(items)-1) // a cell of padding each end
		for _, it := range items {
			width += ansi.StringWidth(it.text)
		}
		if width <= room {
			break
		}
	}
	if len(items) == 0 {
		return nil, 0
	}
	pad := bloom.Text(" ").Style(edge)
	parts := []bloom.Child{pad}
	for i, it := range items {
		if i > 0 {
			parts = append(parts, bloom.Text(st.Sep).Style(st.SepStyle.Inherit(edge)).NoWrap())
		}
		parts = append(parts, bloom.Text(it.text).Style(edge).NoWrap().HoverStyle(st.Hover).On(on.Click(it.fn)))
	}
	return bloom.Row(append(parts, pad)...), width
}
