// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"fmt"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// undoSteps is how many steps of the undo history are kept.
const undoSteps = 1000

// step is one step of the undo history. It holds the text and the selection
// to go back to.
type step struct {
	text bloom.Snapshot
	sel  bloom.Range
}

// The kinds of edit. An edit of any kind but joinNone joins the edit before
// it into one undo step, if both are of the same kind.
const (
	joinNone   = ""
	joinTyping = "typing"
	joinDelete = "delete"
)

// motion is a way to move the caret.
type motion uint8

const (
	moveUp motion = iota
	moveDown
	movePageUp
	movePageDown
	moveLeft
	moveRight
	moveWordLeft
	moveWordRight
	moveHome
	moveEnd
	moveTop
	moveBottom
)

// motionKeys are the keys that move the caret, one binding for each motion.
type motionKeys struct {
	Up, Down, PageUp, PageDown, Left, Right, WordLeft, WordRight, Home, End, Top, Bottom key.Binding
}

// newMotionKeys returns the keys that move the caret. If selecting is true,
// it returns the keys that select while moving it, which are the same keys
// with shift.
func newMotionKeys(selecting bool) motionKeys {
	b := func(name, label string, keys ...string) key.Binding {
		if !selecting {
			return key.New("editor."+name, label, keys...).WithSecondary()
		}
		for i, k := range keys {
			// Key names list modifiers in the order ctrl, alt, shift.
			if rest, ok := strings.CutPrefix(k, "ctrl+"); ok {
				keys[i] = "ctrl+shift+" + rest
			} else {
				keys[i] = "shift+" + k
			}
		}
		return key.New("editor.select-"+name, "select "+label, keys...).WithSecondary()
	}
	// Short help shows the arrows as one hint, "↑↓←→ move". Only full help
	// lists the other keys.
	arrow := func(b key.Binding, glyph string) key.Binding {
		if selecting {
			return b
		}
		b.Help, b.Group, b.Secondary, b.Weight = glyph, "move", false, 2
		return b
	}
	return motionKeys{
		Up:        arrow(b("up", "up", "up"), "↑"),
		Down:      arrow(b("down", "down", "down"), "↓"),
		PageUp:    b("page-up", "page up", "pgup"),
		PageDown:  b("page-down", "page down", "pgdown"),
		Left:      arrow(b("left", "left", "left"), "←"),
		Right:     arrow(b("right", "right", "right"), "→"),
		WordLeft:  b("word-left", "word left", "ctrl+left"),
		WordRight: b("word-right", "word right", "ctrl+right"),
		Home:      b("home", "row start", "home"),
		End:       b("end", "row end", "end"),
		Top:       b("top", "top", "ctrl+home"),
		Bottom:    b("bottom", "bottom", "ctrl+end"),
	}
}

// motionKey is a binding of [motionKeys], with the motion it makes.
type motionKey struct {
	b *key.Binding
	m motion
}

// motions pairs each binding of km with the motion it makes.
func (km *motionKeys) motions() []motionKey {
	return []motionKey{
		{&km.Up, moveUp},
		{&km.Down, moveDown},
		{&km.PageUp, movePageUp},
		{&km.PageDown, movePageDown},
		{&km.Left, moveLeft},
		{&km.Right, moveRight},
		{&km.WordLeft, moveWordLeft},
		{&km.WordRight, moveWordRight},
		{&km.Home, moveHome},
		{&km.End, moveEnd},
		{&km.Top, moveTop},
		{&km.Bottom, moveBottom},
	}
}

// textareaKeys are the text's own bindings, apart from typing.
type textareaKeys struct {
	Move   motionKeys // move the caret
	Select motionKeys // select as the caret moves

	Newline, Tab, Backspace, Delete key.Binding
	Undo, Redo, Wrap                key.Binding
}

func defaultTextareaKeys() textareaKeys {
	return textareaKeys{
		Move:      newMotionKeys(false),
		Select:    newMotionKeys(true),
		Newline:   key.New("editor.newline", "new line", "enter").WithSecondary(),
		Tab:       key.New("editor.tab", "tab", "tab").WithSecondary(),
		Backspace: key.New("editor.backspace", "delete back", "backspace").WithSecondary(),
		Delete:    key.New("editor.delete", "delete", "delete").WithSecondary(),
		Undo:      key.New("editor.undo", "undo", "ctrl+z").WithWeight(1),
		Redo:      key.New("editor.redo", "redo", "ctrl+y", "ctrl+shift+z"),
		Wrap:      key.New("editor.wrap", "wrap", "alt+z"),
	}
}

var _ = key.Register(defaultTextareaKeys())

// textarea shows the text being edited, in its pane. It holds the buffer, the
// caret, the viewport's scroll position, and the undo history. Its handlers
// change it, so it is placed by pointer.
type textarea struct {
	st   styles
	keys textareaKeys
	say  func(string) // shows a message on the status line

	buf  *bloom.Buffer
	name string // the text's name, shown in the title
	path string // the file it is saved to, if it was opened from one

	sel    bloom.Range       // the selection, whose Head is the caret
	pos    bloom.ViewportPos // where the viewport is scrolled to
	goal   int               // the column kept while moving up and down, or -1 for none
	wrap   bool
	cursor *tea.Cursor

	undo    []step
	redo    []step
	joins   string        // the kind of the last edit, which an edit of the same kind joins
	cost    time.Duration // how long the last edit took
	changed bool          // the text changed since it was opened or saved
}

// newTextarea returns an empty text, called sample.txt.
func newTextarea() textarea {
	t := textarea{
		buf:    &bloom.Buffer{},
		name:   "sample.txt",
		goal:   -1,
		wrap:   true,
		cursor: tea.NewCursor(0, 0),
		keys:   defaultTextareaKeys(),
		say:    func(string) {},
	}
	t.cursor.Shape = tea.CursorBar
	// Use the words of code, which only "_" joins. By default, a path or a
	// URL counts as one word. This applies both to ctrl with the arrows and
	// to a double click.
	t.buf.SetWordChars("_")
	return t
}

// setStyles sets the styles the text is drawn with. The textarea keeps a copy
// of st.
func (t *textarea) setStyles(st styles) *textarea {
	t.st = st
	return t
}

// typeKey handles a key that types text, by replacing the selection with it.
// It leaves every other key to the bindings.
func (t *textarea) typeKey(f *bloom.Frame, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.IsText(msg) {
		return nil, false
	}
	t.edit(f, msg.Text, joinTyping)
	return nil, true
}

// edit replaces the selection with text, and scrolls to keep the caret in
// sight. kind is the kind of edit, for the undo history.
func (t *textarea) edit(f *bloom.Frame, text, kind string) {
	t.replace(t.sel.From(), t.sel.To(), text, kind)
	t.goal = -1
	t.show(f)
}

// erase deletes the selection. If nothing is selected, it deletes the
// character before the caret, or the one after it if forward is true.
func (t *textarea) erase(f *bloom.Frame, forward bool) {
	from, to, kind := t.sel.From(), t.sel.To(), joinNone
	if t.sel.Empty() {
		kind = joinDelete
		if forward {
			to = t.buf.Next(from)
		} else {
			from = t.buf.Prev(from)
		}
	}
	t.replace(from, to, "", kind)
	t.goal = -1
	t.show(f)
}

// handlers returns the text's bindings, for its node. The node captures text,
// so a letter is typed and doesn't reach a binding on a node around it.
// Chords, for example the app's ctrl+s, still reach those nodes.
//
// frame returns the frame on screen. The handlers read the rows of the text
// from it, because it knows how the lines wrap.
func (t *textarea) handlers(frame func() *bloom.Frame) []key.Handler {
	hs := []key.Handler{
		key.Captures(key.CaptureText),
		key.Func(func(msg tea.KeyPressMsg) (tea.Cmd, bool) { return t.typeKey(frame(), msg) }),
	}
	for _, mv := range t.keys.Move.motions() {
		hs = append(hs, key.Do(*mv.b, func() tea.Cmd { t.move(frame(), mv.m, false); return nil }))
	}
	for _, mv := range t.keys.Select.motions() {
		hs = append(hs, key.Do(*mv.b, func() tea.Cmd { t.move(frame(), mv.m, true); return nil }))
	}
	step := func(do func() (string, bool)) func() tea.Cmd {
		return func() tea.Cmd {
			if s, ok := do(); ok {
				t.say(s)
			}
			t.goal = -1
			t.show(frame())
			return nil
		}
	}
	return append(hs,
		key.Do(t.keys.Newline, func() tea.Cmd { t.edit(frame(), "\n"+t.indent(), joinNone); return nil }),
		key.Do(t.keys.Tab, func() tea.Cmd { t.edit(frame(), "\t", joinTyping); return nil }),
		key.Do(t.keys.Backspace, func() tea.Cmd { t.erase(frame(), false); return nil }),
		key.Do(t.keys.Delete, func() tea.Cmd { t.erase(frame(), true); return nil }),
		key.Do(t.keys.Undo, step(t.undoStep)),
		key.Do(t.keys.Redo, step(t.redoStep)),
		key.Do(t.keys.Wrap, func() tea.Cmd {
			t.wrap = !t.wrap
			t.say(map[bool]string{true: "wrapping at words", false: "not wrapping; lines scroll sideways"}[t.wrap])
			return nil
		}),
	)
}

func (t *textarea) Layout(ctx bloom.Context) bloom.Child {
	caretLine := t.sel.Head.Line
	text := bloom.Viewport(t.buf).ID(paneText).At(t.pos).LineNumbers(t.st.numbers).
		Caret(&t.sel).OnCaret(t.caretMoved).Cursor(t.cursor).
		OnScroll(func(p bloom.ViewportPos) tea.Cmd { t.pos = p; return nil }).
		LineStyle(func(line int) lipgloss.Style {
			if line == caretLine {
				return t.st.current
			}
			return lipgloss.Style{}
		})
	if t.wrap {
		text = text.Wrap(bloom.WrapWords)
	}

	name := t.name
	if t.changed {
		name += " ●"
	}
	pane := bloom.Box(t.st.panel, text).Keys(t.handlers(ctx.Frame)...).
		Edge(bloom.Top, bloom.Start, bloom.Text(name).Style(t.st.title)).
		Edge(bloom.Top, bloom.End, bloom.Text(count(t.buf.Len())+" lines").Style(t.st.counter)).
		Edge(bloom.Right, bloom.Stretch, bloom.ScrollbarOf(paneText).
			Style(t.st.bar).HoverStyle(t.st.barHover))
	if !t.wrap {
		pane = pane.Edge(bloom.Bottom, bloom.Stretch, bloom.ScrollbarOf(paneText).Horizontal().
			Style(t.st.bar).HoverStyle(t.st.barHover))
	}
	return pane
}

// move moves the caret by mv, and scrolls to keep it in sight. If extend is
// true, it extends the selection to the caret. Otherwise it collapses the
// selection to the caret.
func (t *textarea) move(f *bloom.Frame, mv motion, extend bool) {
	v, _ := f.Viewport(paneText)
	sel, head, page := t.sel, t.sel.Head, max(v.Rows-1, 1)
	switch mv {
	// Up, down and paging keep the caret's column. The other motions forget
	// it.
	case moveUp, moveDown:
		n := 1
		if mv == moveUp {
			n = -1
		}
		t.moveTo(v.MoveRows(sel, n, t.column(v)), extend)
		t.show(f)
		return
	case movePageUp, movePageDown:
		// Scroll a page, and keep the caret on the same row of the viewport.
		n := page
		if mv == movePageUp {
			n = -page
		}
		sel, t.pos = v.ScrollRows(sel, n, t.column(v))
		t.moveTo(sel, extend)
		return

	case moveLeft:
		if !extend && !sel.Empty() {
			sel = sel.WithHead(sel.From())
		} else {
			sel = sel.WithHead(t.buf.Prev(head))
		}
	case moveRight:
		if !extend && !sel.Empty() {
			sel = sel.WithHead(sel.To())
		} else {
			sel = sel.WithHead(t.buf.Next(head))
		}
	case moveWordLeft:
		sel = sel.WithHead(t.buf.PrevWord(head))
	case moveWordRight:
		sel = sel.WithHead(t.buf.NextWord(head))
	// Home and end go to the ends of the row the caret is drawn on. On a row
	// that the line wraps after, end goes to the very end, and the caret
	// stays on that row.
	case moveHome:
		sel = v.RowStart(sel)
	case moveEnd:
		sel = v.RowEnd(sel)
	case moveTop:
		sel = sel.WithHead(bloom.Pos{})
	case moveBottom:
		sel = sel.WithHead(t.buf.End())
	}
	t.goal = -1
	t.moveTo(sel, extend)
	t.show(f)
}

// moveTo sets the selection to sel, whose Head has been moved. Without
// extend, it first collapses sel to its Head. Either way, the next edit
// starts a new undo step.
func (t *textarea) moveTo(sel bloom.Range, extend bool) {
	if !extend {
		sel = sel.Collapse()
	}
	t.sel, t.joins = sel, joinNone
}

// column returns the column to keep while moving up and down. It is the
// caret's column before the first of those moves.
func (t *textarea) column(v bloom.ViewportView) int {
	if t.goal < 0 {
		t.goal = v.Column(t.sel)
	}
	return t.goal
}

// show scrolls the viewport as little as possible to bring the caret into
// sight.
func (t *textarea) show(f *bloom.Frame) {
	if v, ok := f.Viewport(paneText); ok {
		t.pos = v.Show(t.sel)
	}
}

// replace replaces the text between from and to with text, and puts the caret
// after it. It adds a step to the undo history, unless the edit joins the
// last one. An edit joins the edit before it if both are of the same kind and
// that kind isn't joinNone. Consecutive typing is therefore undone at once.
func (t *textarea) replace(from, to bloom.Pos, text, kind string) {
	if from == to && text == "" {
		return
	}
	if kind == joinNone || kind != t.joins {
		t.undo = append(t.undo, step{text: t.buf.Snapshot(), sel: t.sel})
		if len(t.undo) > undoSteps {
			t.undo = t.undo[1:]
		}
	}
	t.redo = t.redo[:0]
	start := time.Now()
	c := t.buf.Replace(from, to, text)
	t.cost = time.Since(start)
	t.sel = bloom.Range{Anchor: c.End(), Head: c.End()}
	t.joins, t.changed = kind, true
}

// undoStep takes back the last step of the undo history, and restores the
// text and the selection from before it. It returns a message for the status
// line, and whether there was a step to undo.
func (t *textarea) undoStep() (string, bool) {
	if t.travel(&t.undo, &t.redo) {
		return fmt.Sprintf("undone; %d more to undo", len(t.undo)), true
	}
	return "", false
}

// redoStep repeats the step that was undone last. It returns a message for
// the status line, and whether there was a step to redo.
func (t *textarea) redoStep() (string, bool) {
	if t.travel(&t.redo, &t.undo) {
		return fmt.Sprintf("redone; %d more to redo", len(t.redo)), true
	}
	return "", false
}

// travel restores the last step of from and removes it. It first saves the
// current text and selection as a step of to, so that the move can be
// reversed. It reports whether from had a step.
func (t *textarea) travel(from, to *[]step) bool {
	if len(*from) == 0 {
		return false
	}
	*to = append(*to, step{text: t.buf.Snapshot(), sel: t.sel})
	s := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	start := time.Now()
	t.buf.Restore(s.text)
	t.cost = time.Since(start)
	t.sel, t.joins, t.changed = s.sel, joinNone, true
	return true
}

// indent returns the spaces and tabs that the caret's line starts with, up to
// the caret. A new line starts with the same ones.
func (t *textarea) indent() string {
	at := t.sel.From()
	text := t.buf.Text(at.Line)[:at.Col]
	return text[:len(text)-len(strings.TrimLeft(text, " \t"))]
}

// caretMoved runs when the mouse moves the caret. It forgets the column kept
// for moving up and down, and makes the next edit start a new undo step.
func (t *textarea) caretMoved(bloom.Range) tea.Cmd {
	t.goal, t.joins = -1, joinNone
	return nil
}
