// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Fold folds group g, hiding its rows under its heading, or with folded
// unset, shows them again. A cursor on one of its rows moves onto its
// heading. The filter shows the rows it matches in a folded group, and the
// footer counts them all. A group stays folded as the rows are given again,
// and is folded when it first shows, if it's folded before then.
func (m *Model[T]) Fold(g string, folded bool) *Model[T] {
	if folded {
		m.folded[g] = true
	} else {
		delete(m.folded, g)
	}
	if m.group != nil {
		m.rows.SetExpanded(groupKey(g), !folded)
	}
	return m
}

// Folded reports whether group g is folded.
func (m *Model[T]) Folded(g string) bool { return m.folded[g] }

// FoldAll folds every group, or with folded unset, shows all their rows. A
// cursor on a row moves onto its group's heading.
func (m *Model[T]) FoldAll(folded bool) *Model[T] {
	in, inGroup := m.cursorGroup()
	ks := make([]string, 0, len(m.heads))
	for _, h := range m.heads {
		g := m.view[h].group
		ks = append(ks, groupKey(g))
		if folded {
			m.folded[g] = true
		}
	}
	if !folded {
		clear(m.folded)
	}
	m.rows.SetExpandedKeys(!folded, ks...)
	if folded && inGroup {
		m.rows.SetCursor(groupKey(in))
	}
	return m
}

// cursorGroup is the group of the row, or the heading, under the cursor,
// and whether it's in one.
func (m *Model[T]) cursorGroup() (string, bool) {
	r, ok := m.rows.Cursor()
	if !ok || m.group == nil {
		return "", false
	}
	e, ok := m.entryOf(r.Source, r.Index)
	return e.group, ok
}

// onHeading reports whether the cursor is on a group's heading, and which.
func (m *Model[T]) onHeading() (string, bool) {
	r, ok := m.rows.Cursor()
	if !ok {
		return "", false
	}
	return groupOf(r.Key)
}

// foldKey folds the group of the row or the heading under the cursor, or
// shows its rows again, as [KeyMap] Fold does.
func (m *Model[T]) foldKey() tea.Cmd {
	g, ok := m.cursorGroup()
	if !ok {
		return nil
	}
	m.Fold(g, !m.folded[g])
	return m.moved()
}

// foldAllKey folds every group while any shows its rows, or otherwise
// shows them all, as [KeyMap] FoldAll does.
func (m *Model[T]) foldAllKey() tea.Cmd {
	m.FoldAll(slices.ContainsFunc(m.heads, func(h int) bool { return !m.folded[m.view[h].group] }))
	return m.moved()
}

// side is what [KeyMap] Left, for dir -1, or Right, for 1, does: on a
// group's heading, folds the group, or shows its rows; elsewhere, moves a
// cell cursor, or scrolls the columns.
func (m *Model[T]) side(dir int) tea.Cmd {
	if g, ok := m.onHeading(); ok {
		m.Fold(g, dir < 0)
		return nil
	}
	return m.step(dir)
}

// canSide reports whether [KeyMap] Left, for dir -1, or Right, for 1, can do
// anything: fold a group, or show its rows, on its heading, or move.
func (m *Model[T]) canSide(dir int) bool {
	if g, ok := m.onHeading(); ok {
		return m.folded[g] == (dir > 0)
	}
	return m.canStep(dir)
}
