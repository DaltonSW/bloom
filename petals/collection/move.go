// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// DropMsg is sent when a drag or the keys move items to a new place, unless
// [Model.OnDrop] is set. The collection doesn't move the items itself. The
// program moves them in its source, and gives the collection the items again
// with [Model.SetSource]. The cursor and the selection follow the items'
// keys.
type DropMsg struct {
	ID bloom.ID
	// Keys are the keys of the items moved, in the order of the source.
	// Usually that is one item: the item dragged, or with the keys, the item
	// under the cursor. When an item in a multiple selection is dragged, it
	// is every selected item. Items inside a selected branch are left out,
	// because they move with the branch.
	Keys []string
	// Parent is the key of the branch the items go into, or empty for the
	// top level. Before is the key of the child of Parent that they go
	// before, or empty if they go after the last child.
	Parent, Before string
	// Index is the position the items go to among Parent's children, counted
	// before the move. It is the index of the item Before names, or the
	// number of children if Before is empty.
	Index int
}

// dropTarget is where a drag would put the items it moves. ok is set if it's
// a valid place.
type dropTarget struct {
	ok bool
	// row is the row the items go before, or -1 to go after the last row.
	// With into set, the items go into the branch on that row.
	row  int
	into bool
}

// Movable sets whether items can be moved, by a drag or with the keys. Each
// move sends a [DropMsg], and the program moves the items in its source.
// Items can't be moved while there is a filter.
//
// Where a drag is dropped decides where the items go, and a line shows the
// place during the drag:
//
//   - On the arrow of a tree's branch, or anywhere right of it, they go into
//     the branch, before its other children.
//   - Anywhere else on a row, they go before the item of that row, as its
//     sibling.
//   - Below the last row, they go to the end of the top level.
//
// A drag that moves items doesn't take the cursor along the rows as
// [Model.Drag] does.
//
// The keys move the item under the cursor past the sibling before or after
// it. In a tree, they also move it out of its parent, to just after the
// parent, or into the branch before it, as the last child.
func (m *Model) Movable(movable bool) *Model {
	m.movable = movable
	if !movable {
		m.held = dragState{}
	}
	return m
}

// OnDrop sets fn to run when items are moved (see [Model.Movable]). Without
// it, the collection sends a [DropMsg].
func (m *Model) OnDrop(fn func(msg DropMsg) tea.Cmd) *Model { m.onDrop = fn; return m }

// canMove reports whether items can be moved now.
func (m *Model) canMove() bool { return m.movable && m.query == "" }

// dropped runs OnDrop with msg, or sends msg without it.
func (m *Model) dropped(msg DropMsg) tea.Cmd {
	msg.ID = m.id
	if m.onDrop != nil {
		return m.onDrop(msg)
	}
	return send(msg)
}

// moveKeys returns the keys of the items that a drag of the item with key k
// moves. That is the item itself, or if it's in a multiple selection, the
// whole selection, as [Model.topSelected] returns it.
func (m *Model) moveKeys(k string) []string {
	if _, ok := m.selected[k]; ok && m.mode == SelectMultiple && len(m.selected) > 1 {
		return m.topSelected()
	}
	return []string{k}
}

// parentKey returns the key of the parent of row r, or empty at the top
// level.
func (m *Model) parentKey(r *row) string {
	if r.parent < 0 {
		return ""
	}
	return m.keyAt(r.parent)
}

// within reports whether row j is one of the items with keys ks, or inside
// one of them.
func (m *Model) within(j int, ks map[string]struct{}) bool {
	for ; j >= 0; j = m.rowAt(j).parent {
		if _, ok := ks[m.keyAt(j)]; ok {
			return true
		}
	}
	return false
}

// aim works out where a drag that moves items would put them, from the row
// under the pointer in frame f and the pointer's x across the row. When the
// pointer is off the rows, for example on the line between two of them, the
// target stays as it was. Below the last row is an exception, and is a
// target of its own.
func (m *Model) aim(f *bloom.Frame, cols columns, st *Styles) {
	mv := m.held.move
	if mv == nil {
		return
	}
	j, mark, below := m.rowUnder(f, mv.p)
	switch {
	case mark.ok:
		// The pointer is on the line that shows where the items would go, so
		// keep that place.
		mv.target = mark
		return
	case below:
		mv.target = dropTarget{ok: true, row: -1}
		return
	case j < 0:
		return
	}
	mv.target = dropTarget{}
	if m.within(j, mv.set) {
		return
	}
	r := m.rowAt(j)
	at := cols.lead + st.Pad + cols.indent*r.depth // where its arrow starts
	if r.has(rowBranch) && !r.has(rowInert) && cols.branch > 0 && mv.x >= at {
		mv.target = dropTarget{ok: true, row: j, into: true}
		return
	}
	// A single item dropped before the item that follows it wouldn't move.
	if len(mv.keys) == 1 && r.i > 0 {
		if prev := r.src.Item(r.i - 1); prev.key() == mv.keys[0] {
			return
		}
	}
	mv.target = dropTarget{ok: true, row: j}
}

// rowID returns the ID of row j's node in a collection whose items can be
// moved. A drag uses it to find the row under the pointer.
func (m *Model) rowID(j int) bloom.ID {
	return m.listID + rowSep + bloom.ID(strconv.Itoa(j))
}

// markID returns the ID of the line that shows where t puts the items
// dragged.
func (m *Model) markID(t dropTarget) bloom.ID {
	id := m.listID + rowSep + "m" + bloom.ID(strconv.Itoa(t.row))
	if t.into {
		id += "i"
	}
	return id
}

// rowSep separates a list's ID from a row's in [Model.rowID] and
// [Model.markID].
const rowSep = "\x00row:"

// rowUnder finds what's at p on screen in frame f. It returns the row there,
// or -1. If p is on the line that shows where the items dragged would go, it
// returns that place as mark. below reports whether the last row is in sight
// and p is below it.
//
// It reads the frame rather than the rows' hover, because the hover handlers
// run only after the drag event for the same pointer move.
func (m *Model) rowUnder(f *bloom.Frame, p image.Point) (row int, mark dropTarget, below bool) {
	n := m.count()
	if f == nil || n == 0 {
		return -1, dropTarget{}, false
	}
	prefix := string(m.listID + rowSep)
	for _, id := range slices.Backward(f.Hit(p.X, p.Y)) {
		rest, ok := strings.CutPrefix(string(id), prefix)
		if !ok {
			continue
		}
		num, isMark := strings.CutPrefix(rest, "m")
		num, into := strings.CutSuffix(num, "i")
		j, err := strconv.Atoi(num)
		switch {
		case err != nil || j >= n:
		case isMark:
			return -1, dropTarget{ok: true, row: j, into: into}, false
		default:
			return j, dropTarget{}, false
		}
	}
	if r, ok := f.Rect(m.rowID(n - 1)); ok && p.Y >= r.Max.Y {
		return -1, dropTarget{}, true
	}
	return -1, dropTarget{}, false
}

// dropMsg returns the message that says target t is where the items with
// keys go.
func (m *Model) dropMsg(t dropTarget, keys []string) DropMsg {
	msg := DropMsg{Keys: keys}
	switch {
	case t.row < 0:
		msg.Index = m.src.Len()
	case t.into:
		r := m.rowAt(t.row)
		msg.Parent = m.keyAt(t.row)
		msg.Before, msg.Index = before(r.src.Item(r.i).Children, 0, keys)
	default:
		r := m.rowAt(t.row)
		msg.Parent, msg.Before, msg.Index = m.parentKey(&r), m.keyAt(t.row), r.i
	}
	return msg
}

// before returns the key and index of the item that the moved items go
// before. That is the first item of src, from index i on, that isn't one of
// keys, the items moved. If there is none, they go after the last item, and
// it returns an empty key and the length of src.
func before(src Source, i int, keys []string) (key string, at int) {
	if src == nil {
		return "", 0
	}
	for ; i < src.Len(); i++ {
		it := src.Item(i)
		if k := it.key(); !slices.Contains(keys, k) {
			return k, i
		}
	}
	return "", src.Len()
}

// moveStart starts a drag that moves the item held. It puts the cursor on
// the item's row, and keeps the rows from following the cursor during the
// drag.
func (m *Model) moveStart() tea.Cmd {
	h := &m.held
	from := m.resolve(h.at, h.key)
	if from < 0 || m.rowAt(from).has(rowDisabled) {
		h.phase = dragMoved // the drag has nothing to move
		return nil
	}
	keys := m.moveKeys(h.key)
	set := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		set[k] = struct{}{}
	}
	h.phase, h.move = dragMoved, &moveState{keys: keys, set: set}
	cmd := m.MoveTo(from, 1)
	m.off, m.loose = m.offset(), true
	return cmd
}

// moveDone ends a drag that moves items, and drops them at its target.
func (m *Model) moveDone(e on.Event) tea.Cmd {
	mv := m.held.move
	m.loose = false
	// The rows can have changed since the target was worked out, for example
	// because a branch's children were read.
	if mv == nil || !mv.target.ok || mv.target.row >= m.count() || !e.Inside || !m.canMove() {
		return nil
	}
	return m.dropped(m.dropMsg(mv.target, mv.keys))
}

// marker returns the line that shows where t puts the items dragged,
// indented to depth.
func (m *Model) marker(st *Styles, cols columns, t dropTarget, depth int) bloom.Child {
	ch := st.SeparatorChar
	if lipgloss.Width(ch) == 0 {
		ch = "─"
	}
	line := bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		return bloom.Text(strings.Repeat(ch, max(ctx.Width()/lipgloss.Width(ch), 0))).Style(st.Drop)
	})
	row := bloom.Row(bloom.Fixed(cols.lead+st.Pad+cols.indent*depth, nil), bloom.Fill(line))
	return bloom.Fixed(1, bloom.Box(lipgloss.NewStyle(), row).ID(m.markID(t)))
}

// withMarker returns box, the node of row j, with the line that shows where
// the items dragged would go, if that place is next to the row. It reports
// whether it added the line.
func (m *Model) withMarker(st *Styles, cols columns, j, depth int, box bloom.Child) (bloom.Child, bool) {
	mv := m.held.move
	if mv == nil || !mv.target.ok {
		return box, false
	}
	t := mv.target
	switch {
	case t.row == j && t.into:
		return bloom.Column(bloom.Auto(box), m.marker(st, cols, t, depth+1)), true
	case t.row == j:
		return bloom.Column(m.marker(st, cols, t, depth), bloom.Auto(box)), true
	case t.row < 0 && j == m.count()-1:
		return bloom.Column(bloom.Auto(box), m.marker(st, cols, t, 0)), true
	}
	return box, false
}

// shift moves the item under the cursor for a key press: past the sibling
// before it if by is -1, or after it if by is 1.
func (m *Model) shift(by int) tea.Cmd {
	r, ok := m.movableRow()
	if !ok {
		return nil
	}
	to := r.i + by
	if by > 0 {
		to++ // go before the item after the next sibling
	}
	if to < 0 || to > r.src.Len() {
		return nil
	}
	keys := []string{m.curKey}
	msg := DropMsg{Keys: keys, Parent: m.parentKey(&r)}
	msg.Before, msg.Index = before(r.src, to, keys)
	return m.dropped(msg)
}

// outdent moves the item under the cursor out of its parent, to just after
// the parent.
func (m *Model) outdent() tea.Cmd {
	r, ok := m.movableRow()
	if !ok || r.parent < 0 {
		return nil
	}
	p := m.rowAt(r.parent)
	keys := []string{m.curKey}
	msg := DropMsg{Keys: keys, Parent: m.parentKey(&p)}
	msg.Before, msg.Index = before(p.src, p.i+1, keys)
	return m.dropped(msg)
}

// indent moves the item under the cursor into the branch before it, as the
// last child.
func (m *Model) indent() tea.Cmd {
	r, ok := m.movableRow()
	if !ok || r.i == 0 {
		return nil
	}
	prev := r.src.Item(r.i - 1)
	if !prev.branch() || prev.Inert || prev.Disabled {
		return nil
	}
	msg := DropMsg{Keys: []string{m.curKey}, Parent: prev.key()}
	if prev.Children != nil {
		msg.Index = prev.Children.Len()
	}
	return m.dropped(msg)
}

// movableRow returns the row under the cursor, and whether its item can be
// moved now.
func (m *Model) movableRow() (row, bool) {
	if !m.canMove() || m.cur < 0 || m.cur >= m.count() {
		return row{}, false
	}
	r := m.rowAt(m.cur)
	return r, !r.has(rowDisabled) && !r.has(rowInert)
}
