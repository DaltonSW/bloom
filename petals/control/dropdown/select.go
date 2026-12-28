// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/redraw"
	"bloomfx.dev/petals/internal/styled"
	"bloomfx.dev/petals/internal/typeahead"
	"bloomfx.dev/petals/overlay"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// Option is one of the options of a [Select] of values of type T.
type Option[T comparable] struct {
	// Value is what picking the option picks.
	Value T
	// Label names the option, in the field once it's picked, and in the
	// menu, where typing its first letters finds it. Empty is the value, as
	// fmt.Sprint prints it, so options of strings need only their values.
	Label string
	// Detail says more about the option, beside its label in the menu, in
	// a column of its own, such as "eu-west-1" beside "Dublin".
	Detail string
	// Hint explains the option, on a line under the options while the
	// cursor is on it.
	Hint string
	// Group is the heading the option goes under. Options next to each
	// other with the same group share its heading, and a line goes between
	// one group and the next. Empty is no heading.
	Group string
	// Disabled shows the option, but it can't be picked: the cursor can
	// rest on it, so Why, beside its label, can be read, such as "no
	// quota".
	Disabled bool
	Why      string
}

// labeled returns opts with each option without a label labeled with its
// value. It copies opts only to change one.
func labeled[T comparable](opts []Option[T]) []Option[T] {
	out, copied := opts, false
	for i := range opts {
		if opts[i].Label != "" {
			continue
		}
		if !copied {
			out, copied = slices.Clone(opts), true
		}
		out[i].Label = fmt.Sprint(opts[i].Value)
	}
	return out
}

// ErrRequired is the error of a [Select.Required] select with nothing
// picked.
var ErrRequired = errors.New("required")

// ChangeMsg is another option picked by the user, or the value cleared, as
// a [Select] sends it without [Select.OnChange], and a [Combo] without
// [Combo.OnChange], which sends it for text typed in free text too.
type ChangeMsg[T comparable] struct {
	// ID is the select's or the combo's.
	ID bloom.ID
	// Index is the option's, of the options the field has now, or -1 for
	// a value cleared, free text, or a recent option that isn't one of
	// them, and Value its value, or the zero value for none.
	Index int
	Value T
	// Text is what the field shows: the option's label, or the text typed
	// in a free text combo.
	Text string
}

// PreviewMsg is the value a select shows changing while its menu is open,
// as the cursor moves over the options, before one is picked, as sent with
// [Select.Preview] on and without [Select.OnPreview], so the page can show
// it too: trying a value is free. Once the menu closes without a pick,
// it's sent again with the value picked before, Restored, to put the page
// back.
type PreviewMsg[T comparable] struct {
	// ID is the select's.
	ID bloom.ID
	// Index is the option shown, or -1 for none, and Value its value, or
	// the zero value.
	Index int
	Value T
	// Restored is set when the menu closed without a pick, and the value
	// is the one picked before it opened.
	Restored bool
}

// Select is a field showing a value, which opens a menu of options to pick
// another from. The menu floats in a layer of the select's own, so it hangs
// past the edges of a dialog the select is in, and opens above the field
// where there's no room below it. Make one with [New].
type Select[T comparable] struct {
	id     bloom.ID
	opts   []Option[T]
	rowOf  []int // the row of each option in the menu's list
	chosen int   // -1 for none

	label, placeholder string
	required, shown    bool // shown: the error shows, since Check
	clearable          bool
	typeahead, preview bool
	disabled           bool
	status             feedback.Status
	why                string

	styles  styled.Styles[SelectStyles]
	look    Look
	drawn   SelectStyles // the styles of the layout drawn last
	keys    key.Keys[SelectKeyMap]
	rowKeys key.Keys[collection.KeyMap]

	list        *list.Model
	menu        *overlay.Float
	noScrollbar bool

	focus   *bloom.Focus
	focused bool

	moved bool // the cursor moved since the menu opened
	// sent is the option the select said it shows last, for PreviewMsg, or
	// -2 for one that's gone since.
	sent int

	wide  widths           // the widest of the options' texts
	typed typeahead.Buffer // what's typed to find an option
	pinTo time.Time        // why the select can't open shows until then

	now       func() time.Time
	after     func(time.Duration) tea.Cmd // redraw.After, or nothing in tests
	onChange  func(ChangeMsg[T]) tea.Cmd
	onPreview func(PreviewMsg[T]) tea.Cmd
}

// New returns a select of opts, with nothing picked, focused, and the
// default styles and keys.
func New[T comparable](opts ...Option[T]) *Select[T] {
	m := &Select[T]{
		chosen: -1, sent: -1,
		placeholder: "Choose…",
		typeahead:   true, focused: true,
		keys:    key.NewKeys(DefaultSelectKeyMap()),
		rowKeys: key.NewKeys(DefaultRowKeyMap()),
		now:     time.Now,
		after:   redraw.After,
	}
	m.styles = styled.New(func(sc style.Scope) SelectStyles { return SelectStylesFor(sc, m.look) })
	m.drawn = m.st()
	m.list = list.New(nil).Filterable(false).HideScrollbar(true).Selection(list.SelectSingle).
		Render(m.row).
		StylesFunc(func(style.Scope) list.Styles { return m.drawn.List }).
		OnMove(func(list.Event) tea.Cmd { m.moved = true; return m.sync() }).
		OnActivate(func(e list.Event) tea.Cmd { return m.pick(index(e.Key)) }).
		OnSelect(func(list.SelectMsg) tea.Cmd { return nil })
	m.list.RowKeyMap(*m.rowKeys.Get())
	m.menu = overlay.New(nil, "").Side(bloom.Bottom, bloom.Stretch).
		StylesFunc(func(style.Scope) overlay.Styles { return m.drawn.Float }).
		KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
	m.SetID(bloom.NewID("select"))
	return m.SetOptions(opts...)
}

// index is the option of a row's key in the menu's list.
func index(k string) int {
	i, err := strconv.Atoi(k)
	if err != nil {
		return -1
	}
	return i
}

// ID returns the select's ID, the ID of its field's node in the frame,
// which takes focus, and which its menu hangs from.
func (m *Select[T]) ID() bloom.ID { return m.id }

// SetID sets the select's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [New] made.
func (m *Select[T]) SetID(id bloom.ID) *Select[T] {
	m.id = id
	m.list.SetID(id.Sub("list"))
	m.menu.SetID(id.Sub("menu")).Anchor(id)
	return m
}

// SetOptions replaces the options, keeping the value picked where one of
// them has it, and picking none otherwise. It closes the menu, putting
// back the value it previewed.
func (m *Select[T]) SetOptions(opts ...Option[T]) *Select[T] {
	v, ok := m.Value()
	previewed := m.sent != m.chosen
	m.menu.Close()
	opts = labeled(opts)
	m.opts = opts
	m.wide = widths{}
	m.rowOf = make([]int, len(opts))
	items := make(list.Items, 0, len(opts)+4)
	for i, o := range opts {
		if i == 0 || o.Group != opts[i-1].Group {
			if i > 0 {
				sep := list.Separator()
				sep.Key = "sep:" + strconv.Itoa(i)
				items = append(items, sep)
			}
			if o.Group != "" {
				h := list.Heading(o.Group)
				h.Key = "group:" + strconv.Itoa(i)
				items = append(items, h)
			}
		}
		m.wide.add(o.Label, o.Detail, o.Why, o.Group, o.Disabled, o.Hint != "")
		m.rowOf[i] = len(items)
		items = append(items, list.Item{
			Key: strconv.Itoa(i), Title: o.Label, Detail: o.Detail,
			Disabled: o.Disabled, Reason: o.Why,
		})
	}
	m.list.SetSource(items)
	m.Select(-1)
	if ok {
		m.SetValue(v)
	}
	if previewed {
		// The page shows an option that's gone, which the next message
		// the select takes puts back.
		m.sent = -2
	}
	return m
}

// Options returns the options.
func (m *Select[T]) Options() []Option[T] { return m.opts }

// Label sets the select's label: on the field's top border, in a look
// with one, and before the field otherwise.
func (m *Select[T]) Label(s string) *Select[T] { m.label = s; return m }

// Placeholder sets the text shown while nothing is picked, "Choose…" by
// default.
func (m *Select[T]) Placeholder(s string) *Select[T] { m.placeholder = s; return m }

// Clearable sets whether the select shows a button that clears its value,
// while one is picked, for a value that's optional. Its Clear key clears
// it too.
func (m *Select[T]) Clearable(on bool) *Select[T] { m.clearable = on; return m }

// Required makes the select invalid while nothing is picked, with
// [ErrRequired], such as for a form that won't go on without an answer.
func (m *Select[T]) Required(on bool) *Select[T] { m.required = on; return m }

// IsRequired reports whether the user has to pick an option.
func (m *Select[T]) IsRequired() bool { return m.required }

// Err returns the select's error, [ErrRequired] while it's required with
// nothing picked, whether it shows yet or not.
func (m *Select[T]) Err() error {
	if m.required && m.chosen < 0 {
		return ErrRequired
	}
	return nil
}

// Check returns the select's error, if any, and shows it under the field
// from now on, while there is one, such as when a form is submitted.
func (m *Select[T]) Check() error {
	m.shown = true
	return m.Err()
}

// ShowsErr reports whether the select shows its error now.
func (m *Select[T]) ShowsErr() bool { return m.shown && m.Err() != nil }

// Typeahead sets whether typing the first letters of an option's label
// moves the cursor to it, opening the menu if it's closed. It's on by
// default. Off, letters are left to the nodes around the select.
func (m *Select[T]) Typeahead(on bool) *Select[T] { m.typeahead = on; return m }

// HideScrollbar sets whether the menu's scrollbar is left out: on its
// border, or without one, in a column beside the options while they
// scroll. It shows by default.
func (m *Select[T]) HideScrollbar(hide bool) *Select[T] { m.noScrollbar = hide; return m }

// Preview sets whether the field shows the option under the cursor while
// the menu is open, and the select sends a [PreviewMsg] as it changes, for
// a page that shows it too. It's off by default, and [Select.OnPreview]
// turns it on.
func (m *Select[T]) Preview(on bool) *Select[T] { m.preview = on; return m }

// Disabled stops the select from opening or taking focus, and dims it.
// For one option, see [Option.Disabled].
func (m *Select[T]) Disabled(disabled bool) *Select[T] {
	m.disabled = disabled
	if disabled {
		m.Blur()
	}
	return m
}

// IsDisabled reports whether the select is disabled.
func (m *Select[T]) IsDisabled() bool { return m.disabled }

// Status sets whether the select can be changed, and why not, marked as
// [feedback] marks an action everywhere: a status that doesn't run (see
// [feedback.Status.Runs]) strikes the value through, puts its mark in
// place of the arrow, and why in the field's tooltip. The select still
// takes focus, so the keyboard reaches why, and a key or a click that would
// open it shows why for a while.
func (m *Select[T]) Status(s feedback.Status, why string) *Select[T] {
	m.status, m.why = s, why
	if !m.opens() {
		m.menu.Close()
	}
	return m
}

// opens reports whether the menu can open.
func (m *Select[T]) opens() bool { return !m.disabled && m.status.Runs() }

// Look sets how the select's field is framed: [Inset] unless it's set.
func (m *Select[T]) Look(l Look) *Select[T] {
	m.look = l
	m.styles.Reset()
	return m
}

// Styles sets how the select looks, whatever the theme, in place of those of
// its [Select.Look].
func (m *Select[T]) Styles(s SelectStyles) *Select[T] {
	m.styles.Set(s)
	return m
}

// StylesFunc sets fn to give the styles each time the select is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Select.Look]. It runs each time, so styles that are slow to
// make are best kept until what they're made from changes.
func (m *Select[T]) StylesFunc(fn func(sc style.Scope) SelectStyles) *Select[T] {
	m.styles.Func(fn)
	return m
}

func (m *Select[T]) st() SelectStyles { return m.styles.Get() }

// KeyMap sets the select's own keys.
func (m *Select[T]) KeyMap(km SelectKeyMap) *Select[T] {
	m.keys.Set(km)
	m.syncKeys()
	return m
}

// RowKeyMap sets the keys that move through the options of an open menu,
// and pick one, as the list in it takes them: [DefaultRowKeyMap] by
// default.
func (m *Select[T]) RowKeyMap(km collection.KeyMap) *Select[T] {
	m.rowKeys.Set(km)
	m.syncKeys()
	return m
}

// Rebind has the select take its keys from lk, such as the user's keymap,
// by their IDs: its own, and those of the options in its menu.
func (m *Select[T]) Rebind(lk key.Lookup) *Select[T] {
	m.keys.Use(lk)
	m.rowKeys.Use(lk)
	m.syncKeys()
	return m
}

// syncKeys gives the menu's list and float their keys, as the keymap
// has them now.
func (m *Select[T]) syncKeys() {
	m.keys.Sync()
	m.rowKeys.Sync()
	m.list.RowKeyMap(*m.rowKeys.Get())
	m.menu.KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
}

// km returns the select's keys, as the user's keymap has them now.
func (m *Select[T]) km() *SelectKeyMap {
	if m.keys.Sync() || m.rowKeys.Sync() {
		m.syncKeys()
	}
	return m.keys.Get()
}

// OnChange sets fn to run when the user picks another option, or clears
// the value. Without it, the select sends a [ChangeMsg].
func (m *Select[T]) OnChange(fn func(ChangeMsg[T]) tea.Cmd) *Select[T] {
	m.onChange = fn
	return m
}

// OnPreview turns previewing on (see [Select.Preview]), and sets fn to run
// as the value the select shows changes while its menu is open, and once
// more as it closes without a pick, in place of sending a [PreviewMsg].
func (m *Select[T]) OnPreview(fn func(PreviewMsg[T]) tea.Cmd) *Select[T] {
	m.onPreview = fn
	m.preview = fn != nil
	return m
}

// FocusFrom has the select take focus from f, the model's focus: it's
// focused while f has its ID, and its field can be focused, so tab and a
// click focus it, with [bloom.WithFocus], and its menu closes as the focus
// leaves it, putting back the value it previewed. Without it, the select
// keeps its own, which only [Select.Focus] and [Select.Blur] move.
func (m *Select[T]) FocusFrom(f *bloom.Focus) *Select[T] {
	m.focus = f
	m.menu.Focus(f)
	return m
}

// Focus focuses the select, unless it's disabled.
func (m *Select[T]) Focus() tea.Cmd {
	if m.disabled {
		return nil
	}
	if m.focus != nil {
		m.focus.Set(m.id)
	}
	m.focused = true
	return nil
}

// Blur takes the focus from the select, closing its menu.
func (m *Select[T]) Blur() {
	if m.focus != nil && m.focus.Is(m.id) {
		m.focus.Clear()
	}
	m.focused = false
	m.menu.Close()
}

// Focused reports whether the select has focus.
func (m *Select[T]) Focused() bool {
	if m.disabled {
		return false
	}
	if m.focus != nil {
		return m.focus.Is(m.id)
	}
	return m.focused
}

// Index returns the index of the option picked, or -1 for none.
func (m *Select[T]) Index() int { return m.chosen }

// Value returns the value of the option picked, and whether one is.
func (m *Select[T]) Value() (T, bool) { return m.valueAt(m.chosen), m.chosen >= 0 }

// valueAt is option i's value, or the zero value for -1.
func (m *Select[T]) valueAt(i int) T {
	if i < 0 || i >= len(m.opts) {
		var zero T
		return zero
	}
	return m.opts[i].Value
}

// SetValue picks the first option of value v, whether or not it can be
// picked by the user, reporting whether there is one. It doesn't run
// [Select.OnChange].
func (m *Select[T]) SetValue(v T) bool {
	for i, o := range m.opts {
		if o.Value == v {
			m.Select(i)
			return true
		}
	}
	return false
}

// Select picks option i, as [Select.SetValue] does, or none for -1.
func (m *Select[T]) Select(i int) *Select[T] {
	if i < -1 || i >= len(m.opts) {
		return m
	}
	m.chosen = i
	if !m.menu.IsOpen() {
		m.sent = i
	}
	if i >= 0 {
		m.list.SetSelected(strconv.Itoa(i))
	} else {
		m.list.SetSelected()
	}
	return m
}

// Clear picks no option, as [Select.SetValue] does.
func (m *Select[T]) Clear() *Select[T] { return m.Select(-1) }

// IsOpen reports whether the menu is open.
func (m *Select[T]) IsOpen() bool { return m.menu.IsOpen() }

// Open opens the menu, with the cursor on the value picked, or on the
// first option, unless the select is disabled, or its status keeps it from
// opening, which shows why for a while.
func (m *Select[T]) Open() tea.Cmd {
	if !m.opens() {
		return m.blocked()
	}
	if m.menu.IsOpen() || len(m.opts) == 0 {
		return nil
	}
	if m.chosen >= 0 {
		m.list.SetCursor(strconv.Itoa(m.chosen))
	} else {
		m.list.Collection().Home()
	}
	// The cursor is where the menu opens; it hasn't moved yet.
	m.typed, m.moved = typeahead.Buffer{}, false
	return m.menu.Open()
}

// Close closes the menu without picking, putting back the value it
// previewed.
func (m *Select[T]) Close() tea.Cmd {
	if !m.menu.IsOpen() {
		return nil
	}
	return tea.Batch(m.menu.Close(), m.sync())
}

// toggle opens the menu, or closes it without picking.
func (m *Select[T]) toggle() tea.Cmd {
	if m.menu.IsOpen() {
		return m.Close()
	}
	return m.Open()
}

// blocked shows why the select can't open, for a while.
func (m *Select[T]) blocked() tea.Cmd {
	if m.disabled || feedback.Tip(m.status, m.why) == "" {
		return nil
	}
	m.pinTo = m.now().Add(redraw.TipFor)
	return m.after(redraw.TipFor)
}

// pinned reports whether why the select can't open shows now.
func (m *Select[T]) pinned() bool { return m.now().Before(m.pinTo) }

// pick picks option i for the user, closing the menu, and sends what
// changed.
func (m *Select[T]) pick(i int) tea.Cmd {
	if i < 0 || i >= len(m.opts) || m.opts[i].Disabled {
		return nil
	}
	changed := i != m.chosen
	m.chosen, m.sent = i, i
	closed := m.menu.Close()
	if !changed {
		return closed
	}
	return tea.Batch(closed, m.changed())
}

// clear clears the value for the user, and sends what changed.
func (m *Select[T]) clear() tea.Cmd {
	if m.chosen < 0 {
		return nil
	}
	m.Select(-1)
	return m.changed()
}

// changed sends the value picked, as the user changed it.
func (m *Select[T]) changed() tea.Cmd {
	msg := ChangeMsg[T]{ID: m.id, Index: m.chosen, Value: m.valueAt(m.chosen)}
	if m.chosen >= 0 {
		msg.Text = m.opts[m.chosen].Label
	}
	if m.onChange != nil {
		return m.onChange(msg)
	}
	return func() tea.Msg { return msg }
}

// cursor returns the option under the menu's cursor, or -1.
func (m *Select[T]) cursor() int {
	if _, k, ok := m.list.Cursor(); ok {
		return index(k)
	}
	return -1
}

// showing returns the option the field shows: the one under the cursor,
// previewed, while the menu is open and the cursor has moved onto one that
// can be picked, and the one picked otherwise.
func (m *Select[T]) showing() int {
	if m.preview && m.moved && m.menu.IsOpen() {
		if i := m.cursor(); i >= 0 && !m.opts[i].Disabled {
			return i
		}
	}
	return m.chosen
}

// sync sends a [PreviewMsg] once the option the field shows has changed,
// such as when the cursor moved, or the menu closed without a pick.
func (m *Select[T]) sync() tea.Cmd {
	i := m.showing()
	if i == m.sent {
		return nil
	}
	m.sent = i
	if !m.preview {
		return nil
	}
	msg := PreviewMsg[T]{ID: m.id, Index: i, Value: m.valueAt(i), Restored: !m.menu.IsOpen()}
	if m.onPreview != nil {
		return m.onPreview(msg)
	}
	return func() tea.Msg { return msg }
}

// find moves the cursor to the next option whose label starts with what's
// been typed, with s typed now, opening the menu if it's closed.
func (m *Select[T]) find(s string) tea.Cmd {
	// The first letter moves past the cursor, as a letter repeated does,
	// but not past where the menu opens with nothing picked: the first
	// option.
	past := m.menu.IsOpen() || m.chosen >= 0
	open := m.Open()
	prefix, next := m.typed.Type(m.now(), s)
	from := max(m.cursor(), 0)
	if next && past {
		from++
	}
	i := typeahead.Find(len(m.opts), from, prefix, m.findable)
	var moved tea.Cmd
	if i >= 0 {
		moved = m.list.Collection().MoveTo(m.rowOf[i], 1)
	}
	return tea.Batch(open, moved, m.after(typeahead.Timeout+50*time.Millisecond))
}

// typingNow returns what's been typed to find an option, while it still
// goes on with the next letter.
func (m *Select[T]) typingNow() string { return m.typed.Typed(m.now()) }

// typeKey finds an option by the text of k, if it types and the select
// finds options by their labels. Space goes on what's being typed, and is
// otherwise left to the keys that open the menu and pick. While the menu is
// closed, a letter no option starts with is left to the nodes around the
// select, such as the program's own keys.
func (m *Select[T]) typeKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.typeahead || !m.opens() || !key.IsText(k) {
		return nil, false
	}
	if k.Text == " " && m.typingNow() == "" {
		return nil, false
	}
	if !m.menu.IsOpen() && typeahead.Find(len(m.opts), 0, k.Text, m.findable) < 0 {
		return nil, false
	}
	return m.find(k.Text), true
}

// findable is option i's label, and whether typing can find it: it can be
// picked.
func (m *Select[T]) findable(i int) (string, bool) { return m.opts[i].Label, !m.opts[i].Disabled }

// handlers are the field's bindings: while the menu is open, it captures
// every key, so the options take the arrows before the nodes around the
// select do, and letters find options before the program's keys run.
func (m *Select[T]) handlers() []key.Handler {
	km := m.km()
	open := m.menu.IsOpen
	return []key.Handler{
		key.Captures(key.CaptureAll).When(open),
		key.Func(m.typeKey),
		key.Do(km.Open, m.Open).When(func() bool { return !open() }),
		key.Do(km.Clear, m.clear).When(func() bool { return !open() && m.clearable && m.chosen >= 0 && m.opens() }),
	}
}

// HandleKey handles the keys of the field and of the open menu while the
// select has focus, given f, the frame on screen, as [key.Run] does. It's
// for a program that routes keys itself rather than with
// [bloom.Root.Update].
func (m *Select[T]) HandleKey(k tea.KeyPressMsg, f *bloom.Frame) (tea.Cmd, bool) {
	if !m.Focused() && !m.menu.IsOpen() {
		return nil, false
	}
	if cmd, used := key.Run(k, m.handlers()...); used {
		return cmd, true
	}
	if !m.menu.IsOpen() {
		return nil, false
	}
	if cmd, used := m.list.HandleKey(k, f); used {
		return cmd, true
	}
	return m.menu.HandleKey(k, f)
}

// Update handles the select's own messages, given f, the frame on screen,
// reporting whether it used msg: its menu closing, which puts back the
// value it previewed, and, given the model's focus, closing its menu once
// the focus has moved out of it, or its field has left the screen.
//
// Pass it every message, after [bloom.Root.Update] has had it, so the menu
// closes as the focus moves before the next frame is drawn. It leaves key
// presses, which reach the select's nodes there, or [Select.HandleKey].
func (m *Select[T]) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if msg, ok := msg.(overlay.ClosedMsg); ok && msg.ID == m.menu.ID() {
		return m.sync(), true
	}
	cmd, _ := m.menu.Update(msg, f)
	if !m.menu.IsOpen() {
		// Closed some other way than Close, such as by Blur, the menu
		// puts back the value it previewed now.
		cmd = tea.Batch(cmd, m.sync())
	}
	return cmd, false
}
