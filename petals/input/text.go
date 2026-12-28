// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"regexp"
	"strings"

	"bloomfx.dev/petals/input/textedit"
	"bloomfx.dev/petals/internal/styled"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// Text is a one-line text input. Make one with [NewText].
type Text struct {
	field

	keys key.Keys[TextKeyMap]

	prefix, suffix string
	clearable      bool

	suggest    func(value string) string
	suggestion string
}

// NewText returns an empty input, focused, with the default styles and
// keys.
func NewText() *Text {
	m := &Text{
		field: newField("input", textedit.New()),
		keys:  key.NewKeys(DefaultTextKeyMap()),
	}
	m.styles = styled.New(func(sc style.Scope) Styles { return StylesFor(sc, m.look) })
	m.ed.KeyMap(m.keys.Get().Edit)
	return m
}

// SetID sets the input's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewText] made.
func (m *Text) SetID(id bloom.ID) *Text { m.id = id; return m }

// Look sets how the input's field is framed: [Inset] unless it's set.
func (m *Text) Look(l Look) *Text { m.look = l; m.styles.Reset(); return m }

// Styles sets how the input looks, whatever the theme, in place of those of
// its [Text.Look].
func (m *Text) Styles(s Styles) *Text { m.styles.Set(s); return m }

// StylesFunc sets fn to give the styles each time the input is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Text.Look]. It runs each time, so styles that are slow to make
// are best kept until what they're made from changes.
func (m *Text) StylesFunc(fn func(sc style.Scope) Styles) *Text { m.styles.Func(fn); return m }

// KeyMap sets the keys the input handles.
func (m *Text) KeyMap(km TextKeyMap) *Text {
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
func (m *Text) km() *TextKeyMap {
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
// while there is one, and turns on [TextKeyMap] Clear.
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

// WheelStep sets how many columns a step of the mouse wheel scrolls a
// value wider than the field sideways. Zero or less, the default, uses the
// Root's [bloom.WithWheelStep], 3 unless set.
func (m *Text) WheelStep(cols int) *Text { m.wheel = max(cols, 0); return m }

// Disabled stops the input from taking focus or being edited.
func (m *Text) Disabled(on bool) *Text { m.disable(on); return m }

// Suggest sets fn to suggest a whole value for what's been typed. What it
// suggests past the value shows as ghost text while the caret is at the
// end, and [TextKeyMap] Accept, or a click on it, takes it. It's asked each
// time the value changes, so it should be quick; for suggestions that take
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
func (m *Text) Ghost() string { return m.ghost(m.Focused()) }

// ghost is the ghost text shown after the value of an input focused, or
// not.
func (m *Text) ghost(focused bool) string {
	if m.suggestion == "" || m.disabled || !focused || !m.ed.AtEnd() {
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

// SetErr sets the value's error, such as from a check that took time, and
// shows it. It lasts until the value next changes, or [Text.SetValue]
// sets one, which validates it again.
func (m *Text) SetErr(err error) *Text { m.setErr(err); return m }

// OnChange sets fn to run each time the user changes the value. Without
// it, the input sends a [ChangeMsg].
func (m *Text) OnChange(fn func(ChangeMsg) tea.Cmd) *Text { m.onChange = fn; return m }

// OnSubmit sets fn to run on [TextKeyMap] Submit once the value is valid.
// Without it, the input sends a [SubmitMsg].
func (m *Text) OnSubmit(fn func(SubmitMsg) tea.Cmd) *Text { m.onSubmit = fn; return m }

// Keys adds hs to the field's node, after the input's own handlers, such as
// a key that ends the editing and moves the focus on. They take keys only
// while the input has focus, as its own do, and a key it uses, such as a
// letter it types, doesn't reach them. Bind enter or esc there with
// [TextKeyMap] Submit or Clear disabled, or with a [key.Handler.When].
func (m *Text) Keys(hs ...key.Handler) *Text { m.extra = hs; return m }

// Intercept adds hs to the field's node before the input's own handlers,
// so they take keys it would otherwise use, such as a letter it would
// type. They take keys only while the input has focus. Give them a
// [key.Handler.When], such as one that closes a filter on "?" while it's
// empty, so the input types the key otherwise.
func (m *Text) Intercept(hs ...key.Handler) *Text { m.first = hs; return m }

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

// FocusFrom has the input take focus from f, the model's focus: it's focused
// while f has its ID, and its field can be focused, so [bloom.Root] routes
// keys to it only then, and a click focuses it, with [bloom.WithFocus].
// Without it, the input keeps its own, which only [Text.Focus] and
// [Text.Blur] move: share the model's focus once anything else on screen can
// take it. Keeping its own, it's drawn focused only while the focus reaches
// it too: while the nearest node around it that can take the focus has it, if
// there is one (see [bloom.Context.Focus]).
func (m *Text) FocusFrom(f *bloom.Focus) *Text { m.focus = f; return m }

// Update handles a message while the input has focus, given f, the frame on
// screen, which tells how the input was drawn: text pasted by the terminal,
// and from the clipboard the paste key asked for. It reports whether it
// used msg. Pass it every message: it leaves key presses, which reach the
// input's node with [bloom.Root.Update], or [Text.HandleKey].
func (m *Text) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if !m.Focused() {
		return nil, false
	}
	before := m.ed.Version()
	cmd, used := m.ed.Update(msg)
	if !used {
		return nil, false
	}
	return tea.Batch(cmd, m.after(func() *bloom.Frame { return f })(m.ed.Version() != before)), true
}

// HandleKey handles key press k while the input has focus, given f, the
// frame on screen, for a program that routes keys itself rather than with
// [bloom.Root.Update]. It has the keys of the [TextKeyMap] and typing, as
// [key.Run] does, and leaves those it doesn't use, such as tab without ghost text,
// to the owner. A binding rebound to a sequence works only through the Root.
func (m *Text) HandleKey(k tea.KeyPressMsg, f *bloom.Frame) (tea.Cmd, bool) {
	if !m.Focused() {
		return nil, false
	}
	return key.Run(k, m.handlers(func() *bloom.Frame { return f })...)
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

// changed runs after the user changes the value.
func (m *Text) changed() tea.Cmd {
	m.refreshSuggestion()
	return m.field.changed()
}

func (m *Text) refreshSuggestion() {
	if m.suggest != nil {
		m.suggestion = m.suggest(m.Value())
	}
}
