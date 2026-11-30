// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"errors"
	"regexp"
	"strings"

	"bloomfx.dev/petals/input/textedit"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// ErrRequired is the error of a [Text.Required] input left blank.
var ErrRequired = errors.New("required")

// ChangeMsg is the value changed by the user, as sent without
// [Text.OnChange].
type ChangeMsg struct {
	// ID is the input's.
	ID    bloom.ID
	Value string
}

// SubmitMsg is a valid value submitted, as sent without [Text.OnSubmit].
type SubmitMsg struct {
	// ID is the input's.
	ID    bloom.ID
	Value string
}

// Text is a one-line text input. Make one with [NewText].
type Text struct {
	id       bloom.ID
	ed       *textedit.Model
	styles   Styles
	stylesFn func() Styles
	keys     key.Keys[KeyMap]

	label, placeholder string
	prefix, suffix     string
	clearable, counter bool
	disabled, required bool

	suggest    func(value string) string
	suggestion string
	validate   func(value string) error
	err        error
	errFor     *string // the value SetErr's error is for, kept until it changes

	// shown is set once the error shows whatever the focus: the value was
	// submitted or checked. Before then, it shows once the focus has left
	// since the value was last edited, during editing.
	shown   bool
	edited  bool
	editing bloom.FocusSession

	focus   *bloom.Focus
	focused bool

	onChange func(ChangeMsg) tea.Cmd
	onSubmit func(SubmitMsg) tea.Cmd
	extra    []key.Handler
	first    []key.Handler // run before the input's own, from Intercept

	pos bloom.ViewportPos // where the text is scrolled to, sideways
}

// NewText returns an empty input, focused, with the default styles and
// keys.
func NewText() *Text {
	m := &Text{
		id: bloom.NewID("input"), ed: textedit.New(), focused: true,
		keys:   key.NewKeys(DefaultKeyMap()),
		styles: DefaultStyles(style.Default().Scope),
	}
	m.ed.KeyMap(m.keys.Get().Edit)
	return m
}

// ID returns the input's ID, the ID of its field's node in the frame, which
// takes focus and which floats, such as completions, anchor to.
func (m *Text) ID() bloom.ID { return m.id }

// SetID sets the input's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewText] made.
func (m *Text) SetID(id bloom.ID) *Text { m.id = id; return m }

// textID is the ID of the viewport of the text.
func (m *Text) textID() bloom.ID { return m.id.Sub("text") }

// Styles sets how the input looks.
func (m *Text) Styles(s Styles) *Text { m.styles = s; return m }

// StylesFunc sets fn to give the styles each time the input is drawn, in
// place of those set with Styles, such as to follow a theme that changes.
func (m *Text) StylesFunc(fn func() Styles) *Text { m.stylesFn = fn; return m }

func (m *Text) st() Styles {
	if m.stylesFn != nil {
		return m.stylesFn()
	}
	return m.styles
}

// KeyMap sets the keys the input handles.
func (m *Text) KeyMap(km KeyMap) *Text {
	m.keys.Set(km)
	m.ed.KeyMap(m.keys.Get().Edit)
	return m
}

// Rebind has the input take its keys from lk, such as the user's keymap,
// by their IDs.
func (m *Text) Rebind(lk key.Lookup) *Text {
	m.keys.Use(lk)
	m.ed.KeyMap(m.keys.Get().Edit)
	return m
}

// km returns the keys in effect, handing the editing keys on to the editor
// when the lookup changed them.
func (m *Text) km() *KeyMap {
	if m.keys.Sync() {
		m.ed.KeyMap(m.keys.Get().Edit)
	}
	return m.keys.Get()
}

// Label sets the input's label: on the top edge of a field with a top
// border, as in the [Boxed] look, and before the field otherwise.
func (m *Text) Label(s string) *Text { m.label = s; return m }

// Placeholder sets the text shown while the input is empty.
func (m *Text) Placeholder(s string) *Text { m.placeholder = s; return m }

// Prefix sets what goes before the text in the field, such as an icon or a
// currency sign.
func (m *Text) Prefix(s string) *Text { m.prefix = s; return m }

// Suffix sets what goes after the text in the field, such as a unit.
func (m *Text) Suffix(s string) *Text { m.suffix = s; return m }

// Clearable shows a button at the end of the field that clears the value,
// while there is one, and turns on [KeyMap] Clear.
func (m *Text) Clearable(on bool) *Text { m.clearable = on; return m }

// Counter shows how many characters the value holds, and of how many with
// a [Text.Limit]: on the top edge of a field with a top border, and at the
// end of the field otherwise.
func (m *Text) Counter(on bool) *Text { m.counter = on; return m }

// Limit caps the value at n characters, as graphemes, cutting what's typed
// or pasted to fit. Zero, the default, is no limit.
func (m *Text) Limit(n int) *Text { m.ed.Limit(n); return m }

// Restrict lets in only the characters fn allows, such as
// [unicode.IsDigit]: others are dropped from what's typed or pasted. See
// [textedit.Model.Restrict].
func (m *Text) Restrict(fn func(r rune) bool) *Text { m.ed.Restrict(fn); return m }

// Pattern turns away an edit that would leave a value re doesn't match,
// such as `^\d{0,3}(\.\d{0,2})?$` for an amount. Every value on the way to
// one it matches must match too. Nil matches all. See
// [textedit.Model.Accept].
func (m *Text) Pattern(re *regexp.Regexp) *Text {
	if re == nil {
		m.ed.Accept(nil)
	} else {
		m.ed.Accept(re.MatchString)
	}
	return m
}

// Disabled stops the input from taking focus or being edited.
func (m *Text) Disabled(on bool) *Text {
	m.disabled = on
	if on {
		m.Blur()
	}
	return m
}

// IsDisabled reports whether the input is disabled.
func (m *Text) IsDisabled() bool { return m.disabled }

// Suggest sets fn to suggest a whole value for what's been typed. What it
// suggests past the value shows as ghost text while the caret is at the
// end, and [KeyMap] Accept, or a click on it, takes it. It's asked each time
// the value changes, so it should be quick; for suggestions that take
// time, such as from a server, use [Text.SetSuggestion]. See [Complete].
func (m *Text) Suggest(fn func(value string) string) *Text {
	m.suggest = fn
	m.refreshSuggestion()
	return m
}

// SetSuggestion sets the suggested value, which shows as ghost text while
// the value is the start of it.
func (m *Text) SetSuggestion(s string) *Text { m.suggestion = s; return m }

// Complete returns a function for [Text.Suggest] that suggests the first of
// options that starts with what's typed, once something is.
func Complete(options ...string) func(value string) string {
	return func(value string) string {
		if value == "" {
			return ""
		}
		for _, o := range options {
			if len(o) > len(value) && strings.HasPrefix(o, value) {
				return o
			}
		}
		return ""
	}
}

// Ghost returns the ghost text shown after the value, if any.
func (m *Text) Ghost() string {
	if m.suggestion == "" || m.disabled || !m.Focused() || !m.ed.AtEnd() {
		return ""
	}
	v := m.Value()
	if len(m.suggestion) <= len(v) || !strings.HasPrefix(m.suggestion, v) {
		return ""
	}
	return m.suggestion[len(v):]
}

// Validate sets fn to check the value, as it changes. Its error shows under
// the field once the focus leaves after an edit, or the value is submitted,
// and from then on as the value changes, until it's valid. A required
// input checks for a value first, so fn sees only values that aren't blank.
// fn runs with each change, so it should be quick; for checks that take
// time, use [Text.SetErr].
func (m *Text) Validate(fn func(value string) error) *Text {
	m.validate = fn
	m.check()
	return m
}

// Required makes the input invalid while its value is blank, with
// [ErrRequired].
func (m *Text) Required(on bool) *Text {
	m.required = on
	m.check()
	return m
}

// IsRequired reports whether the input needs a value.
func (m *Text) IsRequired() bool { return m.required }

// Check returns the value's error, if any, and shows it from now on, such
// as when a form is submitted.
func (m *Text) Check() error {
	m.check()
	m.shown = true
	return m.err
}

// Err returns the value's error, whether it shows yet or not.
func (m *Text) Err() error { return m.err }

// SetErr sets the value's error, such as from a check that took time, and
// shows it. It lasts until the value next changes, or [Text.SetValue]
// sets one, which validates it again.
func (m *Text) SetErr(err error) *Text {
	m.err, m.errFor, m.shown = err, nil, err != nil || m.shown
	if err != nil {
		v := m.Value()
		m.errFor = &v
	}
	return m
}

// ShowsErr reports whether the input shows its error now.
func (m *Text) ShowsErr() bool {
	if m.err == nil {
		return false
	}
	return m.shown || m.edited && !m.editingHolds()
}

// editingHolds reports whether the focus hasn't left since the value was
// last edited.
func (m *Text) editingHolds() bool {
	if m.focus != nil {
		return m.focus.Holds(m.editing)
	}
	return m.focused
}

// check runs the validation, keeping its error for [Text.Err], unless the
// error is SetErr's, which lasts until the value changes.
func (m *Text) check() {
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

// OnChange sets fn to run each time the user changes the value. Without
// it, the input sends a [ChangeMsg].
func (m *Text) OnChange(fn func(ChangeMsg) tea.Cmd) *Text { m.onChange = fn; return m }

// OnSubmit sets fn to run on [KeyMap] Submit once the value is valid.
// Without it, the input sends a [SubmitMsg].
func (m *Text) OnSubmit(fn func(SubmitMsg) tea.Cmd) *Text { m.onSubmit = fn; return m }

// Keys adds hs to the field's node, after the input's own handlers, such as
// a key that ends the editing and moves the focus on. They take keys only
// while the input has focus, as its own do, and a key it uses, such as a
// letter it types, doesn't reach them. Bind enter or esc there with
// [KeyMap] Submit or Clear disabled, or with a [key.Handler.When].
func (m *Text) Keys(hs ...key.Handler) *Text { m.extra = hs; return m }

// Intercept adds hs to the field's node before the input's own handlers,
// so they take keys it would otherwise use, such as a letter it would
// type. They take keys only while the input has focus. Give them a
// [key.Handler.When], such as one that closes a filter on "?" while it's
// empty, so the input types the key otherwise.
func (m *Text) Intercept(hs ...key.Handler) *Text { m.first = hs; return m }

// Value returns the text in the input.
func (m *Text) Value() string { return m.ed.Value() }

// SetValue replaces the value, with the caret at its end, and forgets
// undo. It doesn't send a [ChangeMsg].
func (m *Text) SetValue(s string) *Text {
	m.ed.Reset(s)
	m.pos = bloom.ViewportPos{}
	m.refreshSuggestion()
	m.errFor = nil // a value set anew, even the same one, drops SetErr's
	m.check()
	return m
}

// Editor returns the text being edited, for moving its caret, selecting,
// and setting how cutting and pasting reach the clipboard.
func (m *Text) Editor() *textedit.Model { return m.ed }

// FocusFrom has the input take focus from f, the model's focus: it's
// focused while f has its ID, and its field can be focused, so
// [bloom.Root] routes keys to it only then, and a click focuses it, with
// [bloom.WithFocus]. Without it, the input keeps its own, which only
// [Text.Focus] and [Text.Blur] move: share the model's focus once anything
// else on screen can take it.
func (m *Text) FocusFrom(f *bloom.Focus) *Text { m.focus = f; return m }

// Focus focuses the input, unless it's disabled.
func (m *Text) Focus() tea.Cmd {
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
func (m *Text) Blur() {
	if m.focus != nil && m.focus.Is(m.id) {
		m.focus.Clear()
	}
	m.focused = false
	m.ed.ClearSelection()
	// Leaving after an edit shows the error, as the shared focus does.
	m.shown = m.shown || m.edited
}

// Focused reports whether the input has focus.
func (m *Text) Focused() bool {
	if m.disabled {
		return false
	}
	if m.focus != nil {
		return m.focus.Is(m.id)
	}
	return m.focused
}

// Update handles a message while the input has focus, given f, the frame on
// screen, which tells how the input was drawn: text pasted by the terminal,
// and from the clipboard the paste key asked for. It reports whether it used
// msg.
//
// A program that routes keys with [bloom.Root.Key] gives it every message
// but keys, which reach the input's node there. For a program that routes
// keys itself, it handles the keys of the [KeyMap] and typing as [key.Run]
// does, leaving those it doesn't use, such as tab without ghost text, to the
// owner. A binding rebound to a sequence works only through Root.Key.
func (m *Text) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if !m.Focused() {
		return nil, false
	}
	frame := func() *bloom.Frame { return f }
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return key.Run(msg, m.handlers(frame)...)
	case tea.PasteMsg, tea.ClipboardMsg:
		before := m.ed.Version()
		cmd, used := m.ed.Update(msg)
		if !used {
			return nil, false
		}
		return tea.Batch(cmd, m.after(frame)(m.ed.Version() != before)), true
	}
	return nil, false
}

// handlers are the input's bindings, for its field's node, syncing with the
// frame on screen, as frame finds it, after each runs.
func (m *Text) handlers(frame func() *bloom.Frame) []key.Handler {
	km := m.km()
	after := m.after(frame)
	ghost := func() bool { return m.Ghost() != "" }
	hs := []key.Handler{key.Captures(key.CaptureText)}
	hs = append(hs, m.first...)
	hs = append(hs,
		key.Do(km.Accept, func() tea.Cmd { return m.accept(frame) }).When(ghost),
		// Right and end take the ghost text too, at the end of the value,
		// as shells do, before the editor's bindings of the same keys, which
		// move the caret otherwise.
		key.Do(km.Edit.Right, func() tea.Cmd { return m.accept(frame) }).When(ghost),
		key.Do(km.Edit.LineEnd, func() tea.Cmd { return m.accept(frame) }).When(ghost),
		key.Do(km.Submit, m.submit),
		key.Do(km.Clear, func() tea.Cmd { return m.clear(frame) }).When(func() bool {
			return m.clearable && !m.ed.Empty()
		}),
	)
	hs = append(hs, m.ed.Handlers(after)...)
	return append(hs, m.extra...)
}

// after returns what runs after a key or a paste does something: the caret
// kept in sight, and with changed, what follows a change.
func (m *Text) after(frame func() *bloom.Frame) func(changed bool) tea.Cmd {
	return func(changed bool) tea.Cmd {
		m.scroll(frame())
		if !changed {
			return nil
		}
		return m.changed()
	}
}

// accept takes the ghost text.
func (m *Text) accept(frame func() *bloom.Frame) tea.Cmd {
	ghost := m.Ghost()
	if ghost == "" || !m.ed.Insert(ghost) {
		return nil
	}
	return m.after(frame)(true)
}

// clear empties the value, as an edit that can be undone.
func (m *Text) clear(frame func() *bloom.Frame) tea.Cmd {
	if m.ed.Empty() {
		return nil
	}
	m.ed.SetValue("")
	return m.after(frame)(true)
}

// submit sends the value, once it's valid.
func (m *Text) submit() tea.Cmd {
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
func (m *Text) changed() tea.Cmd {
	// An edit after the focus came back shows the error the leaving did.
	if m.edited && !m.editingHolds() {
		m.shown = true
	}
	m.edited = true
	if m.focus != nil {
		m.editing = m.focus.Session()
	}
	m.refreshSuggestion()
	m.check()
	msg := ChangeMsg{ID: m.id, Value: m.Value()}
	if m.onChange != nil {
		return m.onChange(msg)
	}
	return func() tea.Msg { return msg }
}

func (m *Text) refreshSuggestion() {
	if m.suggest != nil {
		m.suggestion = m.suggest(m.Value())
	}
}

// scroll keeps the caret in sight, given f, the frame the input was last
// drawn in.
func (m *Text) scroll(f *bloom.Frame) {
	if f == nil {
		return
	}
	if v, ok := f.Viewport(m.textID()); ok {
		m.pos = v.Show(m.ed.Range())
	}
}
