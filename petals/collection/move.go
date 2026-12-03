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

// DropMsg is items moved to a new place, by a drag or the keys, as sent
// without [Model.OnDrop]. The collection doesn't move them: the program
// does, in its source, and gives the collection the items again with
// [Model.SetSource]. The cursor and the selection follow their keys there.
type DropMsg struct {
	ID bloom.ID
	// Keys are the keys of the items moved, in the order of the source: the
	// item dragged, or the one under the cursor, or with a multiple
	// selection, every selected item, when the item dragged is one of them,
	// other than those inside a selected branch, which go with it.
	Keys []string
	// Parent is the key of the branch they go into, or empty for the top
	// level. Before is the key of the item, among Parent's children, they go
	// before, or empty for after the last of them.
	Parent, Before string
	// Index is where they go among Parent's children, counted as they are
	// before the move: where Before is, or how many children there are.
	Index int
}

// dropTarget is where a drag of the rows would put what it moves.
type dropTarget struct {
	ok bool
	// row is the row the items go before, or into, or -1 for after the last
	// row.
	row  int
	into bool
}

// Movable sets whether items can be moved: dragged to another place among
// the rows, or moved with the keys, each of which sends a [DropMsg] for the
// program to move them in its source. Dropped on the text of a branch of a
// tree, they go into it, first among its children; dropped anywhere else on
// a row, they go before it, among its siblings; dragged down past the last
// row, they go after it, at the top level. A line shows where they'd go as
// they're dragged. The keys move the item under the cursor past its
// sibling before or after it, and in a tree, out of its parent, after it,
// or into the branch before it, last. Dragging moves items in place of
// taking the cursor along, and items can't be moved while a filter shows.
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

// dropped sends msg, the items moved.
func (m *Model) dropped(msg DropMsg) tea.Cmd {
	msg.ID = m.id
	if m.onDrop != nil {
		return m.onDrop(msg)
	}
	return send(msg)
}

// moveKeys are the keys of what a drag of the item with key k moves: it, or
// with a multiple selection it's in, the selection.
func (m *Model) moveKeys(k string) []string {
	if _, ok := m.selected[k]; ok && m.mode == SelectMultiple && len(m.selected) > 1 {
		return m.topSelected()
	}
	return []string{k}
}

// parentKey is the key of the parent of row r, or empty at the top level.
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

// aim works out where a drag moving the item held would put it, from the
// row under the pointer in frame f, and the pointer's x across it. Off the
// rows, other than below the last, such as on the line between two, it
// stays where it was.
func (m *Model) aim(f *bloom.Frame, cols columns, st *Styles) {
	mv := m.held.move
	if mv == nil {
		return
	}
	j, mark, below := m.rowUnder(f, mv.p)
	switch {
	case mark.ok:
		// On the line that shows where they'd go: there.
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
	// Before the item that's after the one moved, where it is already, isn't
	// a move.
	if len(mv.keys) == 1 && r.i > 0 {
		if prev := r.src.Item(r.i - 1); prev.key() == mv.keys[0] {
			return
		}
	}
	mv.target = dropTarget{ok: true, row: j}
}

// rowID is the ID of the node of row j of a collection whose items can be
// moved, which a drag finds the row under the pointer by.
func (m *Model) rowID(j int) bloom.ID {
	return m.listID + rowSep + bloom.ID(strconv.Itoa(j))
}

// markID is the ID of the line that shows where t puts what's dragged.
func (m *Model) markID(t dropTarget) bloom.ID {
	id := m.listID + rowSep + "m" + bloom.ID(strconv.Itoa(t.row))
	if t.into {
		id += "i"
	}
	return id
}

// rowSep is between a list's ID and a row's, in [Model.rowID] and
// [Model.markID].
const rowSep = "\x00row:"

// rowUnder is the row at p on screen in frame f, as it drew the rows, or -1,
// or where the line at p that shows where what's dragged goes puts it, and
// whether p is below the last row, which is in sight. It is read from the
// frame, rather than the rows' hover, which is told only once the drag that
// moved the pointer is.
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

// dropMsg is where the target puts what's moved.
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

// before is the key of the first item of src from i on that isn't one of
// keys, those moved, which go before it, and its index; or empty, and the
// count of src's items, for after the last.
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

// moveStart starts a drag moving the item held, its row now under the
// cursor, and the rows staying where they're scrolled to as it goes.
func (m *Model) moveStart() tea.Cmd {
	h := &m.held
	from := m.resolve(h.at, h.key)
	if from < 0 || m.rowAt(from).has(rowDisabled) {
		h.phase = dragMoved // a drag of nothing that can move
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

// moveDone ends a drag moving items, dropping them where it aims.
func (m *Model) moveDone(e on.Event) tea.Cmd {
	mv := m.held.move
	m.loose = false
	// The rows can have changed since it aimed, such as a branch read.
	if mv == nil || !mv.target.ok || mv.target.row >= m.count() || !e.Inside || !m.canMove() {
		return nil
	}
	return m.dropped(m.dropMsg(mv.target, mv.keys))
}

// marker is the line that shows where t puts what's dragged, at depth.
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

// withMarker is row j's node, box, with the line that shows where what's
// dragged goes, when it goes next to the row, reporting whether it does.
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

// shift moves the item under the cursor with the keys: past the sibling
// before it (by -1) or after it (by 1).
func (m *Model) shift(by int) tea.Cmd {
	r, ok := m.movableRow()
	if !ok {
		return nil
	}
	to := r.i + by
	if by > 0 {
		to++ // before the one after its next sibling
	}
	if to < 0 || to > r.src.Len() {
		return nil
	}
	keys := []string{m.curKey}
	msg := DropMsg{Keys: keys, Parent: m.parentKey(&r)}
	msg.Before, msg.Index = before(r.src, to, keys)
	return m.dropped(msg)
}

// outdent moves the item under the cursor out of its parent, after it.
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

// indent moves the item under the cursor into the branch before it, last.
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

// movableRow is the row under the cursor, when its item can be moved now.
func (m *Model) movableRow() (row, bool) {
	if !m.canMove() || m.cur < 0 || m.cur >= m.count() {
		return row{}, false
	}
	r := m.rowAt(m.cur)
	return r, !r.has(rowDisabled) && !r.has(rowInert)
}
