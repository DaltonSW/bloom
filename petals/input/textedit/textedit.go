// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package textedit is the editing behind every text-entry petal: the keys
// that move a caret and change a [bloom.Buffer], typing, undo and redo,
// cutting and pasting, and what text is let in. It draws nothing. The
// petal draws the buffer with a [bloom.Viewport] given the model's
// [Model.Caret], and bloom does what the mouse does with it: placing the
// caret, selecting, and copying.
//
//	ed := textedit.New().Limit(40).Restrict(unicode.IsDigit)
//	vp := bloom.Viewport(ed.Buffer()).Caret(ed.Caret())
//
// Positions are a line and a byte offset into it, always on a grapheme
// boundary, so a caret never lands inside an emoji or a combining mark.
//
// # Text let in
//
// Everything put in, typed, pasted or set, is cleaned first: escape
// sequences and control characters are dropped, and a single-line model
// turns a tab into a space and a run of line breaks into one, dropping
// those at either end, so a pasted line that ends in a newline goes in as
// the line. [Model.Restrict] then drops the characters it doesn't allow,
// [Model.Limit] cuts what doesn't fit, and [Model.Accept] turns away an edit
// that would leave a value it doesn't accept.
//
// # Keys
//
// The keys are bound by ID, for [key.Map] to rebind them:
//
//	textedit.left                  left, ctrl+b
//	textedit.right                 right, ctrl+f
//	textedit.word-left             alt+left, ctrl+left, alt+b
//	textedit.word-right            alt+right, ctrl+right, alt+f
//	textedit.line-start            home, ctrl+a
//	textedit.line-end              end, ctrl+e
//	textedit.doc-start             ctrl+home
//	textedit.doc-end               ctrl+end
//	textedit.up                    up (multiline)
//	textedit.down                  down (multiline)
//	textedit.page-up               pgup (multiline)
//	textedit.page-down             pgdown (multiline)
//	textedit.select-left           shift+left
//	textedit.select-right          shift+right
//	textedit.select-word-left      ctrl+shift+left, alt+shift+left
//	textedit.select-word-right     ctrl+shift+right, alt+shift+right
//	textedit.select-line-start     shift+home
//	textedit.select-line-end       shift+end
//	textedit.select-up             shift+up (multiline)
//	textedit.select-down           shift+down (multiline)
//	textedit.select-all            alt+a
//	textedit.backspace             backspace, ctrl+h, shift+backspace
//	textedit.delete                delete, ctrl+d
//	textedit.delete-word-back      ctrl+w, alt+backspace, ctrl+backspace
//	textedit.delete-word-forward   alt+delete, alt+d, ctrl+delete
//	textedit.delete-to-line-start  ctrl+u
//	textedit.delete-to-line-end    ctrl+k
//	textedit.newline               enter, shift+enter (multiline)
//	textedit.undo                  ctrl+z
//	textedit.redo                  ctrl+y, ctrl+shift+z
//	textedit.cut                   ctrl+x (with a selection)
//	textedit.paste                 ctrl+v
//
// [Model.Handlers] are the bindings for a petal's node, for bloom's
// Root.Update to route to, and [Model.HandleKey] handles them for a program
// that routes keys itself.
//
// [key.Map]: https://pkg.go.dev/bloomfx.dev/bloom/key#Map
package textedit

import (
	"slices"
	"strings"
	"unicode"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Pos is a place in the text: a line, and a byte offset into that line.
type Pos = bloom.Pos

// Range is a run of text from its Anchor to its Head, the caret.
type Range = bloom.Range

// undoLimit is how many edits Undo can go back.
const undoLimit = 200

// edit is a kind of change, for grouping changes into one undo step.
type edit uint8

const (
	editNone edit = iota
	editType
	editDelete
)

// step is the text with its caret, as undo puts it back.
type step struct {
	text bloom.Snapshot
	sel  Range
}

// Rows moves a caret by the rows the text is laid out in, such as the
// [bloom.ViewportView] of the viewport a text area draws its text in,
// whose lines wrap. Without one, a line is a row, a character to a cell.
type Rows interface {
	// MoveRows moves sel's Head n rows down, or up, to column of the row.
	MoveRows(sel Range, n, column int) Range
	// Column is the column of its row sel's Head is drawn at.
	Column(sel Range) int
}

// Model is text being edited. Make one with [New]. Its zero value is not
// ready to use.
type Model struct {
	buf       *bloom.Buffer
	sel       Range // the caret is its Head
	multiline bool
	limit     int // most graphemes the text may hold; 0 for no limit
	allow     func(r rune) bool
	accept    func(value string) bool
	keys      KeyMap
	goal      int  // the column up and down keep to; -1 for the caret's
	rows      Rows // what moves by rows; nil for a line a row
	page      int  // rows a page moves; 0 for the default

	undo, redo []step
	last       edit // the kind of the last change, while it can be grouped
	version    uint64

	onCut   func(text string) tea.Cmd
	onPaste func() tea.Cmd
	pasting bool // a paste asked for the clipboard, and waits for it

	// count is Count, as of the buffer's revision countRev, so a counter
	// drawn every frame doesn't walk the text each time.
	count    int
	countRev uint64
	counted  bool
}

// New returns an empty, single-line model with the default keys.
func New() *Model {
	m := &Model{
		buf: &bloom.Buffer{}, keys: DefaultKeyMap(), goal: -1,
		onCut: tea.SetClipboard, onPaste: readClipboard,
	}
	// Empty text is one empty line, as it is once edited, rather than none:
	// a viewport draws a gutter, such as a line's number, beside it.
	m.buf.SetLines("")
	return m
}

// Multiline lets the text hold more than one line, and turns on the keys
// that move between lines. Turning it off joins the lines with spaces.
func (m *Model) Multiline(on bool) *Model {
	m.multiline = on
	if !on && m.buf.Len() > 1 {
		m.buf.SetLines(m.clean(m.buf.String()))
		m.sel = m.clampRange(m.sel)
		m.changed()
	}
	return m
}

// IsMultiline reports whether the text may hold more than one line.
func (m *Model) IsMultiline() bool { return m.multiline }

// Limit caps the text at n graphemes, cutting what is put in to fit. Zero,
// the default, is no limit.
func (m *Model) Limit(n int) *Model { m.limit = max(n, 0); return m }

// MaxLen returns the limit set with [Model.Limit], or 0 for none.
func (m *Model) MaxLen() int { return m.limit }

// Restrict lets in only the characters fn allows, such as
// [unicode.IsDigit] for a number: the others are dropped from what is typed
// or pasted, so "1-800" pastes as "1800". Nil, the default, allows all.
func (m *Model) Restrict(fn func(r rune) bool) *Model { m.allow = fn; return m }

// Accept turns away an edit that would leave a value fn doesn't accept, as
// though the key wasn't pressed. It sees every value along the way, so it
// must accept the start of any value it accepts whole: a regular
// expression such as `^\d{0,3}(\.\d{0,2})?$`, not `^\d{1,3}\.\d{2}$`. Nil,
// the default, accepts all. Values set by the program are not checked.
func (m *Model) Accept(fn func(value string) bool) *Model { m.accept = fn; return m }

// KeyMap replaces the keys the model handles.
func (m *Model) KeyMap(k KeyMap) *Model { m.keys = k; return m }

// Keys returns the keys the model handles.
func (m *Model) Keys() KeyMap { return m.keys }

// OnCut sets what cutting does with the text it takes. The default sets
// the terminal's clipboard with OSC 52. Copying is bloom's: Root.CopySelection
// copies the model's selection, as it does any other.
func (m *Model) OnCut(fn func(text string) tea.Cmd) *Model { m.onCut = fn; return m }

// OnPaste sets what the paste key does to fetch the clipboard: a command
// whose message is a [tea.ClipboardMsg] or a [tea.PasteMsg], for
// [Model.Update]. The default reads the terminal's clipboard with OSC 52,
// which not every terminal answers; a program with its own clipboard access
// can use it instead. Nil turns the paste key off. Text the terminal pastes
// itself, as with ctrl+shift+v, comes as a [tea.PasteMsg] whatever the keys.
func (m *Model) OnPaste(fn func() tea.Cmd) *Model { m.onPaste = fn; return m }

// SetRows sets what moves the caret up and down by rows, such as the view
// of the viewport the text was last drawn in. Nil moves a line at a time.
func (m *Model) SetRows(r Rows) *Model { m.rows = r; return m }

// Buffer returns the text, for a viewport to show. Change it through the
// model, so the caret and undo follow.
func (m *Model) Buffer() *bloom.Buffer { return m.buf }

// Caret returns the model's own range, for bloom to draw and the mouse to
// set, as [bloom.ViewportNode.Caret] takes it.
func (m *Model) Caret() *Range { return &m.sel }

// Version changes each time the text does, so an owner can tell whether a
// message changed it.
func (m *Model) Version() uint64 { return m.version }

// Value returns the text, its lines joined with "\n".
func (m *Model) Value() string { return m.buf.String() }

// Empty reports whether there is no text.
func (m *Model) Empty() bool { return m.buf.Len() <= 1 && m.buf.Text(0) == "" }

// SetValue replaces the text and puts the caret at its end, as an edit that
// can be undone. It is cleaned and cut to the limit, but not restricted.
func (m *Model) SetValue(s string) *Model {
	if s == m.Value() {
		return m
	}
	m.save(editNone)
	m.set(s)
	return m
}

// Reset replaces the text, puts the caret at its end, and forgets undo.
func (m *Model) Reset(s string) *Model {
	m.set(s)
	m.undo, m.redo, m.last = nil, nil, editNone
	return m
}

func (m *Model) set(s string) {
	// Each line as it is: SetContent would take a newline at the end as
	// ending the last line, as a log's, rather than starting another.
	m.buf.SetLines(strings.Split(m.capped(m.clean(s), 0), "\n")...)
	end := m.buf.End()
	m.sel = Range{Anchor: end, Head: end}
	m.goal = -1
	m.changed()
}

// Len returns how many lines there are, always at least one.
func (m *Model) Len() int { return max(m.buf.Len(), 1) }

// Line returns line i.
func (m *Model) Line(i int) string { return m.buf.Text(i) }

// Count returns how many graphemes the text holds, as [Model.Limit] counts
// them.
func (m *Model) Count() int {
	if rev := m.buf.Rev(); !m.counted || m.countRev != rev {
		m.count, m.countRev, m.counted = graphemes(m.Value()), rev, true
	}
	return m.count
}

// Cursor returns where the caret is.
func (m *Model) Cursor() Pos { return m.sel.Head }

// AtEnd reports whether the caret is at the end of the text, with nothing
// selected.
func (m *Model) AtEnd() bool { return m.sel.Empty() && m.sel.Head == m.buf.End() }

// Range returns the selection, with the caret at its Head.
func (m *Model) Range() Range { return m.sel }

// Selection returns the start and end of the selection, in order, and
// whether anything is selected.
func (m *Model) Selection() (start, end Pos, ok bool) {
	return m.sel.From(), m.sel.To(), !m.sel.Empty()
}

// SelectedText returns the selected text, or "".
func (m *Model) SelectedText() string {
	if m.sel.Empty() {
		return ""
	}
	return m.buf.TextIn(m.sel.From(), m.sel.To())
}

// SetRange sets the selection, such as from the mouse, clamped to the
// text.
func (m *Model) SetRange(r Range) {
	m.goal, m.last = -1, editNone
	m.sel = m.clampRange(r)
}

// SetCursor moves the caret to p, which is moved to the nearest grapheme
// boundary. With extend, the selection runs from where it started to p;
// otherwise nothing is selected.
func (m *Model) SetCursor(p Pos, extend bool) {
	m.moveTo(Range{Anchor: m.sel.Anchor, Head: m.clamp(p)}, extend)
	m.goal = -1
}

// Select selects from a to b, leaving the caret at b.
func (m *Model) Select(a, b Pos) {
	m.sel = Range{Anchor: m.clamp(a), Head: m.clamp(b)}
	m.goal, m.last = -1, editNone
}

// SelectAll selects all the text.
func (m *Model) SelectAll() { m.Select(Pos{}, m.buf.End()) }

// ClearSelection keeps the caret where it is and selects nothing.
func (m *Model) ClearSelection() { m.sel = m.sel.Collapse() }

// Insert puts s at the caret, in place of the selection, as typing does:
// cleaned, restricted, cut to the limit, and turned away if not accepted.
// It reports whether the text changed.
func (m *Model) Insert(s string) bool {
	// Nothing left to insert changes nothing: a rejected letter typed over
	// a selection leaves it, as deleting is the delete keys'.
	s = m.restrict(m.clean(s))
	if s == "" {
		return false
	}
	if m.limit > 0 { // counting takes as long as the text, so only with a limit
		s = m.capped(s, graphemes(m.Value())-graphemes(m.SelectedText()))
		if s == "" {
			return false
		}
	}
	// Typing a character at a time is one step until a space, and a word,
	// a paste, or a replaced selection is a step of its own.
	kind := editType
	if strings.ContainsAny(s, " \n") || !m.sel.Empty() || nextBoundary(s, 0) < len(s) {
		kind = editNone
	}
	return m.edit(m.sel.From(), m.sel.To(), s, kind)
}

// Replace puts s in place of the text from from to to, as an edit that can
// be undone, keeping the selection on the text it was on. It is cleaned,
// but not restricted, limited, or checked.
func (m *Model) Replace(from, to Pos, s string) {
	m.save(editNone)
	sel := m.sel
	c := m.buf.Replace(m.clamp(from), m.clamp(to), m.clean(s))
	m.sel = c.MapRange(sel)
	m.goal = -1
	m.changed()
}

// Delete removes the selection, reporting whether it did.
func (m *Model) Delete() bool {
	if m.sel.Empty() {
		return false
	}
	return m.edit(m.sel.From(), m.sel.To(), "", editNone)
}

// DeleteMotion removes the text between the caret and where motion would
// move it, or the selection when there is one, reporting whether the text
// changed.
func (m *Model) DeleteMotion(motion Motion) bool {
	if !m.sel.Empty() {
		return m.Delete()
	}
	return m.deleteTo(m.target(motion).Head)
}

// deleteTo deletes the selection, when there is one, or else from the
// caret to p.
func (m *Model) deleteTo(p Pos) bool {
	if !m.sel.Empty() {
		return m.Delete()
	}
	if p == m.sel.Head {
		return false
	}
	from, to := m.sel.Head, p
	if to.Before(from) {
		from, to = to, from
	}
	return m.edit(from, to, "", editDelete)
}

// Move moves the caret by motion. With extend, the selection grows or
// shrinks with it; otherwise a selection collapses to the side moved
// toward, as editors do for left and right.
func (m *Model) Move(motion Motion, extend bool) {
	if !motion.vertical() {
		m.goal = -1
	}
	if !extend && !m.sel.Empty() && (motion == Left || motion == Right) {
		to := m.sel.From()
		if motion == Right {
			to = m.sel.To()
		}
		m.moveTo(Range{Anchor: to, Head: to}, false)
		return
	}
	m.moveTo(m.target(motion), extend)
}

// Undo goes back an edit, reporting whether there was one.
func (m *Model) Undo() bool {
	if len(m.undo) == 0 {
		return false
	}
	m.redo = append(m.redo, m.snapshot())
	m.restore(m.undo[len(m.undo)-1])
	m.undo = m.undo[:len(m.undo)-1]
	return true
}

// Redo goes forward an edit undone, reporting whether there was one.
func (m *Model) Redo() bool {
	if len(m.redo) == 0 {
		return false
	}
	m.undo = append(m.undo, m.snapshot())
	m.restore(m.redo[len(m.redo)-1])
	m.redo = m.redo[:len(m.redo)-1]
	return true
}

// CanUndo reports whether there is an edit to undo, and CanRedo one to
// redo.
func (m *Model) CanUndo() bool { return len(m.undo) > 0 }

// CanRedo reports whether there is an edit undone to redo.
func (m *Model) CanRedo() bool { return len(m.redo) > 0 }

// Cut takes the selection out, and returns the command that puts it on
// the clipboard, or nil when nothing is selected.
func (m *Model) Cut() tea.Cmd {
	text := m.SelectedText()
	if text == "" || m.onCut == nil || !m.Delete() {
		return nil
	}
	return m.onCut(text)
}

// moveTo puts the caret at to's Head, keeping to's Anchor with extend.
func (m *Model) moveTo(to Range, extend bool) {
	if !extend {
		to = to.Collapse()
	}
	m.sel = to
	m.last = editNone
}

func (m *Model) changed() { m.version++ }

// edit puts s in place of the text from start to end, as a change of kind,
// leaving the caret after it, unless the value it leaves isn't accepted.
func (m *Model) edit(start, end Pos, s string, kind edit) bool {
	if m.accept != nil {
		v := m.Value()
		a, b := m.buf.Offset(start), m.buf.Offset(end)
		if !m.accept(v[:a] + s + v[b:]) {
			return false
		}
	}
	m.save(kind)
	c := m.buf.Replace(start, end, s)
	m.sel = Range{Anchor: c.End(), Head: c.End()}
	m.goal = -1
	m.changed()
	return true
}

// save keeps the text for undo before a change of kind, unless it carries
// on the last change of the same kind.
func (m *Model) save(kind edit) {
	if kind != editNone && kind == m.last {
		return
	}
	m.undo = append(m.undo, m.snapshot())
	if len(m.undo) > undoLimit {
		m.undo = slices.Delete(m.undo, 0, len(m.undo)-undoLimit)
	}
	m.redo = m.redo[:0]
	m.last = kind
}

func (m *Model) snapshot() step { return step{text: m.buf.Snapshot(), sel: m.sel} }

func (m *Model) restore(s step) {
	m.buf.Restore(s.text)
	m.sel = m.clampRange(s.sel)
	m.goal, m.last = -1, editNone
	m.changed()
}

// clean drops escape sequences and control characters from s, and turns
// its line ends into newlines, or for a single-line model, turns tabs into
// spaces and runs of line breaks into one, dropping those at either end.
func (m *Model) clean(s string) string {
	if s == "" {
		return s
	}
	if strings.ContainsRune(s, ansi.ESC) {
		s = ansi.Strip(s)
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	if !m.multiline {
		s = strings.Trim(s, "\n")
	}
	var b strings.Builder
	b.Grow(len(s))
	breaks := false // a line break is waiting, for a single-line model
	for _, r := range s {
		switch {
		case r == '\n' && m.multiline, r == '\t' && m.multiline:
			b.WriteRune(r)
		case r == '\n':
			breaks = true
		case r == '\t':
			b.WriteByte(' ')
		case unicode.IsControl(r), r == '\u2028', r == '\u2029': // line and paragraph separators
		default:
			if breaks {
				b.WriteByte(' ')
				breaks = false
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

// restrict drops the characters of s that aren't allowed. Line breaks of a
// multiline model are always allowed.
func (m *Model) restrict(s string) string {
	if m.allow == nil {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == '\n' || m.allow(r) {
			return r
		}
		return -1
	}, s)
}

// capped cuts s so that the text, holding have graphemes without it, stays
// within the limit.
func (m *Model) capped(s string, have int) string {
	if m.limit == 0 {
		return s
	}
	room := m.limit - have
	if room <= 0 {
		return ""
	}
	i, n := 0, 0
	for i < len(s) && n < room {
		i = nextBoundary(s, i)
		n++
	}
	if i < len(s) {
		// A copy, so a long paste cut short isn't kept whole behind it.
		return strings.Clone(s[:i])
	}
	return s
}

// clamp keeps p inside the text, on a grapheme boundary.
func (m *Model) clamp(p Pos) Pos {
	p = m.buf.Clamp(p)
	line := m.Line(p.Line)
	i := 0
	for i < p.Col {
		next := nextBoundary(line, i)
		if next > p.Col {
			break
		}
		i = next
	}
	p.Col = i
	return p
}

func (m *Model) clampRange(r Range) Range {
	r.Anchor, r.Head = m.clamp(r.Anchor), m.clamp(r.Head)
	return r
}

// graphemes returns how many graphemes s holds.
func graphemes(s string) int {
	n := 0
	for i := 0; i < len(s); i = nextBoundary(s, i) {
		n++
	}
	return n
}

// nextBoundary returns the grapheme boundary after byte i of s.
func nextBoundary(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	g, _ := ansi.FirstGraphemeCluster(s[i:], ansi.GraphemeWidth)
	return i + max(len(g), 1)
}

// readClipboard asks the terminal for its clipboard, with OSC 52.
func readClipboard() tea.Cmd { return tea.ReadClipboard }

// Column returns how many cells into its line p is, a tab counted as one,
// as up and down keep to without [Model.SetRows].
func (m *Model) Column(p Pos) int {
	p = m.clamp(p)
	return cellWidth(m.Line(p.Line)[:p.Col])
}

// cellWidth returns how many cells s takes, with a tab as one cell.
func cellWidth(s string) int {
	return ansi.StringWidth(s) + strings.Count(s, "\t")
}
