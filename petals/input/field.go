// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"errors"
	"strconv"
	"strings"

	"bloomfx.dev/petals/input/textedit"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ErrRequired is the error of a required input left blank.
var ErrRequired = errors.New("required")

// ChangeMsg is the value changed by the user, as an input sends it without
// an OnChange of its own.
type ChangeMsg struct {
	// ID is the input's.
	ID    bloom.ID
	Value string
}

// SubmitMsg is a valid value submitted, as an input sends it without an
// OnSubmit of its own.
type SubmitMsg struct {
	// ID is the input's.
	ID    bloom.ID
	Value string
}

// field is what the inputs share: the text being edited, how it looks, its
// label, placeholder and counter, its validation, and its focus. [Text] and
// [Area] embed it, and set it through methods of their own, which chain.
type field struct {
	id       bloom.ID
	ed       *textedit.Model
	styles   Styles
	stylesFn func() Styles

	label, placeholder string
	counter            bool
	disabled, required bool

	validate func(value string) error
	err      error
	errFor   *string // the value SetErr's error is for, kept until it changes

	// shown is set once the error shows whatever the focus: the value was
	// submitted or checked. Before then, it shows once the focus has left
	// since the value was last edited, during editing.
	shown   bool
	edited  bool
	editing bloom.FocusSession

	focus   *bloom.Focus
	focused bool

	pos   bloom.ViewportPos // where the text is scrolled to
	wheel int               // rows, or columns, a step of the wheel scrolls; 0 for the Root's

	onChange func(ChangeMsg) tea.Cmd
	onSubmit func(SubmitMsg) tea.Cmd
	extra    []key.Handler
	first    []key.Handler // run before the input's own, from Intercept
}

func newField(prefix string, ed *textedit.Model, st Styles) field {
	return field{id: bloom.NewID(prefix), ed: ed, styles: st, focused: true}
}

// ID returns the input's ID, the ID of its field's node in the frame, which
// takes focus and which floats, such as completions, anchor to.
func (m *field) ID() bloom.ID { return m.id }

// TextID returns the ID of the viewport the text is drawn in, inside the
// field, such as for a [bloom.ScrollbarOf] drawn outside the input.
func (m *field) TextID() bloom.ID { return m.id.Sub("text") }

func (m *field) st() Styles {
	if m.stylesFn != nil {
		return m.stylesFn()
	}
	return m.styles
}

// Value returns the text in the input.
func (m *field) Value() string { return m.ed.Value() }

// Editor returns the text being edited, for moving its caret, selecting,
// and setting how cutting and pasting reach the clipboard.
func (m *field) Editor() *textedit.Model { return m.ed }

// IsDisabled reports whether the input is disabled.
func (m *field) IsDisabled() bool { return m.disabled }

// IsRequired reports whether the input needs a value.
func (m *field) IsRequired() bool { return m.required }

// disable sets whether the input is disabled, taking the focus from it.
func (m *field) disable(on bool) {
	m.disabled = on
	if on {
		m.Blur()
	}
}

// Check returns the value's error, if any, and shows it from now on, such
// as when a form is submitted.
func (m *field) Check() error {
	m.check()
	m.shown = true
	return m.err
}

// Err returns the value's error, whether it shows yet or not.
func (m *field) Err() error { return m.err }

// setErr sets the value's error, which lasts until the value changes, and
// shows it.
func (m *field) setErr(err error) {
	m.err, m.errFor, m.shown = err, nil, err != nil || m.shown
	if err != nil {
		v := m.Value()
		m.errFor = &v
	}
}

// ShowsErr reports whether the input shows its error now.
func (m *field) ShowsErr() bool {
	if m.err == nil {
		return false
	}
	return m.shown || m.edited && !m.editingHolds()
}

// editingHolds reports whether the focus hasn't left since the value was
// last edited.
func (m *field) editingHolds() bool {
	if m.focus != nil {
		return m.focus.Holds(m.editing)
	}
	return m.focused
}

// check runs the validation, keeping its error for Err, unless the error is
// SetErr's, which lasts until the value changes.
func (m *field) check() {
	if m.errFor != nil && *m.errFor == m.Value() {
		return
	}
	m.errFor = nil
	m.err = nil
	switch {
	case m.required && strings.TrimSpace(m.Value()) == "":
		m.err = ErrRequired
	case m.validate != nil:
		m.err = m.validate(m.Value())
	}
}

// Focus focuses the input, unless it's disabled.
func (m *field) Focus() tea.Cmd {
	if m.disabled {
		return nil
	}
	if m.focus != nil {
		m.focus.Set(m.id)
	}
	m.focused = true
	return nil
}

// Blur takes the focus from the input.
func (m *field) Blur() {
	if m.focus != nil && m.focus.Is(m.id) {
		m.focus.Clear()
	}
	m.focused = false
	m.ed.ClearSelection()
	// Leaving after an edit shows the error, as the shared focus does.
	m.shown = m.shown || m.edited
}

// focusedIn reports whether the input is drawn focused, laid out in ctx:
// as it has the model's focus, or without it, as Focus and Blur set it, and
// the focus reaches it, as it does keys (see [bloom.Context.Focus]).
func (m *field) focusedIn(ctx bloom.Context) bool {
	focused := m.Focused()
	if in, ok := ctx.Focus(); ok && m.focus == nil {
		focused = focused && in
	}
	return focused
}

// Focused reports whether the input has focus.
func (m *field) Focused() bool {
	if m.disabled {
		return false
	}
	if m.focus != nil {
		return m.focus.Is(m.id)
	}
	return m.focused
}

// scroll keeps the caret in sight, given f, the frame the input was last
// drawn in.
func (m *field) scroll(f *bloom.Frame) {
	if f == nil {
		return
	}
	if v, ok := f.Viewport(m.TextID()); ok {
		m.pos = v.Show(m.ed.Range())
	}
}

// submit sends the value, once it's valid.
func (m *field) submit() tea.Cmd {
	if m.Check() != nil {
		return nil
	}
	msg := SubmitMsg{ID: m.id, Value: m.Value()}
	if m.onSubmit != nil {
		return m.onSubmit(msg)
	}
	return func() tea.Msg { return msg }
}

// changed runs after the user changes the value.
func (m *field) changed() tea.Cmd {
	// An edit after the focus came back shows the error the leaving did.
	if m.edited && !m.editingHolds() {
		m.shown = true
	}
	m.edited = true
	if m.focus != nil {
		m.editing = m.focus.Session()
	}
	m.check()
	msg := ChangeMsg{ID: m.id, Value: m.Value()}
	if m.onChange != nil {
		return m.onChange(msg)
	}
	return func() tea.Msg { return msg }
}

// look returns the box around the text as the input is now, drawn focused
// or not, and the style of its label.
func (m *field) look(st *Styles, focused bool) (box, label lipgloss.Style) {
	invalid := m.ShowsErr()
	switch {
	case m.disabled:
		return st.Disabled, st.LabelDisabled
	case invalid && focused:
		return st.InvalidFocused, st.LabelInvalid
	case invalid:
		return st.Invalid, st.LabelInvalid
	case focused:
		return st.Focused, st.LabelFocused
	}
	return st.Field, st.Label
}

// inkOf is the colors and attributes of box, without its frame, for what's
// drawn in it.
func inkOf(box lipgloss.Style) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(box.GetForeground()).Background(box.GetBackground()).
		Bold(box.GetBold()).Italic(box.GetItalic()).Faint(box.GetFaint()).
		Underline(box.GetUnderline()).Reverse(box.GetReverse())
}

// count is the counter, how many characters the value holds, of its
// limit, and its style.
func (m *field) count(st *Styles) (string, lipgloss.Style) {
	n, limit := m.ed.Count(), m.ed.MaxLen()
	s, cs := strconv.Itoa(n), st.Counter
	if limit > 0 {
		s += "/" + strconv.Itoa(limit)
		if n >= limit {
			cs = st.CounterFull
		}
	}
	return s, cs
}

// keyed gives node the handlers hs, and with the model's focus, makes it
// take focus, as the input is now: a disabled input takes neither keys nor
// focus.
func (m *field) keyed(node bloom.BoxNode, hs func() []key.Handler) bloom.BoxNode {
	switch {
	case m.disabled:
	case m.focus != nil:
		// A click on it focuses it, with the model's focus: the Root moves
		// that as the button goes down, and gives it keys while it has it.
		return node.Keys(hs()...).Focusable()
	case m.focused:
		// Without the model's focus, the node can't take it, so it takes
		// keys wherever the focus is: only while the input is focused.
		return node.Keys(hs()...)
	}
	return node
}
