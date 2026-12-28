// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"context"
	"slices"
	"strconv"
	"time"

	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/match"
	"bloomfx.dev/petals/internal/styled"
	"bloomfx.dev/petals/overlay"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// CreateMsg is the user asking for an option of what's typed, which none
// of the options is, as a [Combo.Creatable] combo sends it without
// [Combo.OnCreate].
type CreateMsg struct {
	// ID is the combo's.
	ID bloom.ID
	// Text is what's typed, without the spaces at its ends.
	Text string
}

// The keys of the menu's rows that aren't options. An option's row is
// keyed "o" and its index, and a recent option's "r" and its index.
const (
	keyCreate  = "create"
	keyLoading = "loading"
	keyFailed  = "failed"
	keyRecent  = "group:recent"
)

// Combo is a text input that suggests options as it's typed into, in a
// menu under it, the letters that matched lit up: a combobox, or an
// autocomplete. In a strict combo, the default, the value is one of the
// options; in free text, it's whatever is typed, and an option where one
// matches it. The menu floats in a layer of the combo's own, as a
// [Select]'s does. Make one with [NewCombo].
type Combo[T comparable] struct {
	in     *input.Text
	opts   []Option[T]
	recent []Option[T]
	keep   int // how many recent picks to keep

	picked    Option[T] // the value, while has is set
	has       bool
	committed string // the text as it was last picked or taken
	// filtering is set once what's typed has been edited since it was last
	// picked or taken, so the menu matches it; until then, the menu shows
	// every option.
	filtering bool

	strict, ghostOnly, creatable bool
	matcher                      collection.Matcher
	empty                        string

	list    *list.Model
	menu    *overlay.Float
	okeys   []string   // the options' rows' keys, made once for each option set
	creates string     // what the menu's create row creates, or empty without one
	wide    widths     // the widest of the options' and the recent ones' texts
	f       match.Func // what's typed, compiled, to light up where rows match
	// dismissed is set while the menu was closed without a pick, until
	// what's typed changes, or it's opened again.
	dismissed bool
	moved     bool // the user moved the cursor since what's typed changed

	load      func(ctx context.Context, query string) ([]Option[T], error)
	stop      context.CancelFunc // cancels the request on its way, or nil
	loadDelay time.Duration
	seq       int  // the request for options asked for last
	loading   bool // a request is on its way
	loaded    bool // the options are those of a request, for loadedFor
	loadedFor string
	loadErr   error
	spinner   *feedback.Spinner
	spin      func() tea.Cmd // the spinner's Start, or its beats left out in tests

	styles styled.Styles[ComboStyles]
	look   Look
	drawn  ComboStyles // the styles of the layout drawn last
	keys   key.Keys[ComboKeyMap]

	had bool // the combo had focus at its last Update

	onChange func(ChangeMsg[T]) tea.Cmd
	onCreate func(CreateMsg) tea.Cmd
}

// NewCombo returns a strict combo of opts, with nothing picked, focused,
// and the default styles and keys.
func NewCombo[T comparable](opts ...Option[T]) *Combo[T] {
	m := &Combo[T]{
		in:        input.NewText(),
		strict:    true,
		matcher:   collection.Fuzzy,
		empty:     "No matches",
		loadDelay: 120 * time.Millisecond,
		keys:      key.NewKeys(DefaultComboKeyMap()),
	}
	m.styles = styled.New(func(sc style.Scope) ComboStyles { return ComboStylesFor(sc, m.look) })
	m.drawn = m.st()
	m.in.StylesFunc(func(style.Scope) input.Styles { return m.drawn.Input }).OnChange(m.edited)
	m.list = list.New(nil).Filterable(false).HideScrollbar(true).SkipDisabled(true).
		Selection(list.SelectSingle).
		Render(m.row).
		StylesFunc(func(style.Scope) list.Styles { return m.drawn.List }).
		OnMove(func(list.Event) tea.Cmd { m.ghost(); return nil }).
		OnActivate(func(e list.Event) tea.Cmd { return m.activate(e.Key) }).
		OnSelect(func(list.SelectMsg) tea.Cmd { return nil })
	// The field takes the keys; the list in the menu takes the mouse.
	m.list.RowKeyMap(collection.KeyMap{})
	m.menu = overlay.New(nil, "").Side(bloom.Bottom, bloom.Stretch).
		StylesFunc(func(style.Scope) overlay.Styles { return m.drawn.Float }).
		KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
	m.spinner = feedback.NewSpinner("Searching…").
		StylesFunc(func(style.Scope) feedback.SpinnerStyles { return m.drawn.Loading })
	m.spin = m.spinner.Start
	m.SetID(bloom.NewID("combo"))
	return m.SetOptions(opts...)
}

// ID returns the combo's ID, the ID of its field's node in the frame, which
// takes focus, and which its menu hangs from.
func (m *Combo[T]) ID() bloom.ID { return m.in.ID() }

// SetID sets the combo's ID, such as one of the program's for
// [bloom.Focus] to focus, in place of the one [NewCombo] made.
func (m *Combo[T]) SetID(id bloom.ID) *Combo[T] {
	m.in.SetID(id)
	m.list.SetID(id.Sub("list"))
	m.menu.SetID(id.Sub("menu")).Anchor(id)
	return m
}

// Input returns the combo's text input, for what the combo doesn't set
// itself, such as a prefix, a limit, validation, or what submitting does.
// Its styles, its OnChange, its suggestions and Intercept are the combo's.
func (m *Combo[T]) Input() *input.Text { return m.in }

// SetOptions replaces the options, keeping the value picked, and what's
// typed. A combo that loads its options (see [Combo.Load]) shows these
// until it has loaded some.
func (m *Combo[T]) SetOptions(opts ...Option[T]) *Combo[T] {
	m.setOptions(opts)
	m.loaded = false
	m.rebuild()
	return m
}

// setOptions makes opts the options, with the keys of their rows, and how
// wide the menu is to fit them: it stays as wide as they are typed into.
func (m *Combo[T]) setOptions(opts []Option[T]) {
	m.opts = labeled(opts)
	m.okeys = m.okeys[:0]
	for i := range m.opts {
		m.okeys = append(m.okeys, "o"+strconv.Itoa(i))
	}
	m.measure()
}

// measure sets how wide the options and the recent ones are.
func (m *Combo[T]) measure() {
	m.wide = widths{}
	for _, opts := range [][]Option[T]{m.opts, m.recent} {
		for i := range opts {
			o := &opts[i]
			m.wide.add(o.Label, o.Detail, o.Why, o.Group, o.Disabled, o.Hint != "")
		}
	}
}

// Options returns the options, as set, or as last loaded.
func (m *Combo[T]) Options() []Option[T] { return m.opts }

// Label sets the combo's label: on the field's top border, in a look with
// one, and before the field otherwise.
func (m *Combo[T]) Label(s string) *Combo[T] { m.in.Label(s); return m }

// Placeholder sets the text shown while nothing is typed.
func (m *Combo[T]) Placeholder(s string) *Combo[T] { m.in.Placeholder(s); return m }

// Clearable shows a button at the end of the field that clears what's
// typed, and the input's clear key, esc, while the menu is closed.
func (m *Combo[T]) Clearable(on bool) *Combo[T] { m.in.Clearable(on); return m }

// Required makes the combo invalid while nothing is typed, with
// [input.ErrRequired], which in a strict combo is while nothing is picked.
func (m *Combo[T]) Required(on bool) *Combo[T] { m.in.Required(on); return m }

// IsRequired reports whether the combo needs a value.
func (m *Combo[T]) IsRequired() bool { return m.in.IsRequired() }

// Check returns the combo's error, if any, and shows it under the field
// from now on, such as when a form is submitted.
func (m *Combo[T]) Check() error { return m.in.Check() }

// Err returns the combo's error, whether it shows yet or not.
func (m *Combo[T]) Err() error { return m.in.Err() }

// ShowsErr reports whether the combo shows its error now.
func (m *Combo[T]) ShowsErr() bool { return m.in.ShowsErr() }

// Disabled stops the combo from opening or taking focus, and dims it.
func (m *Combo[T]) Disabled(on bool) *Combo[T] {
	m.in.Disabled(on)
	if on {
		m.menu.Close()
	}
	return m
}

// IsDisabled reports whether the combo is disabled.
func (m *Combo[T]) IsDisabled() bool { return m.in.IsDisabled() }

// Strict sets whether the value has to be one of the options, which it
// does by default. A strict combo puts back the label of the value picked
// when the focus leaves, or enter is pressed, with text that isn't an
// option's; with none typed, it picks none. Off, it takes free text: the
// value is what's typed, and an option where one's label is what's typed.
func (m *Combo[T]) Strict(on bool) *Combo[T] { m.strict = on; return m }

// GhostOnly sets whether the combo leaves its menu closed, and suggests
// only with ghost text after what's typed: the first option whose label
// starts with it, which [ComboKeyMap] Down and Up go through, and Accept
// picks. It's off by default.
func (m *Combo[T]) GhostOnly(on bool) *Combo[T] {
	m.ghostOnly = on
	if on {
		m.menu.Close()
	}
	m.rebuild()
	return m
}

// Matcher sets how what's typed matches the options' labels:
// [collection.Fuzzy], the default, or [collection.Contains], or one of the
// program's own. The options that match go best first.
func (m *Combo[T]) Matcher(fn collection.Matcher) *Combo[T] {
	if fn == nil {
		fn = collection.Fuzzy
	}
	m.matcher = fn
	m.rebuild()
	return m
}

// Empty sets what the menu says when no option matches what's typed, "No
// matches" by default.
func (m *Combo[T]) Empty(s string) *Combo[T] { m.empty = s; return m }

// Creatable sets whether the menu offers to create an option of what's
// typed, after the options, while none of them is it: picked, the combo
// runs [Combo.OnCreate], or sends a [CreateMsg]. The program adds the
// option, and picks it with [Combo.SetValue]; until then, the field keeps
// what was typed. In free text, the text is taken as the value too.
func (m *Combo[T]) Creatable(on bool) *Combo[T] {
	m.creatable = on
	m.rebuild()
	return m
}

// OnCreate turns on [Combo.Creatable], and sets fn to run when the user
// asks for an option of what's typed, in place of sending a [CreateMsg].
func (m *Combo[T]) OnCreate(fn func(CreateMsg) tea.Cmd) *Combo[T] {
	m.onCreate = fn
	return m.Creatable(fn != nil)
}

// Recent sets how many of the options picked last the combo keeps, which
// the menu shows first, under a heading, while nothing is typed. Zero, the
// default, keeps none.
func (m *Combo[T]) Recent(n int) *Combo[T] {
	m.keep = max(n, 0)
	m.recent = m.recent[:min(len(m.recent), m.keep)]
	m.measure()
	m.rebuild()
	return m
}

// SetRecent sets the options picked last, latest first, such as those kept
// from the last time the program ran, up to as many as [Combo.Recent]
// keeps. They needn't be among the options.
func (m *Combo[T]) SetRecent(opts ...Option[T]) *Combo[T] {
	m.recent = slices.Clone(labeled(opts[:min(len(opts), m.keep)]))
	m.measure()
	m.rebuild()
	return m
}

// RecentOptions returns the options picked last, latest first.
func (m *Combo[T]) RecentOptions() []Option[T] { return m.recent }

// Load sets fn to give the options for what's typed, such as from a
// server, in place of matching the options set. It's asked once typing
// pauses for [Combo.LoadDelay], and as the menu opens, in a command of
// its own, so it can take its time; a row under the options says more are
// on their way meanwhile, as those it has are matched to what's typed. The
// options it gives show as given, the letters that match lit up. An error
// shows on that row in their place, keeping the options it had.
//
// ctx is canceled once the options fn is giving are no longer wanted, as
// what's typed is edited, asking for others, or another function is set:
// fn can stop then, and what it gives is dropped. It's canceled too once
// they arrive, to release it.
func (m *Combo[T]) Load(fn func(ctx context.Context, query string) ([]Option[T], error)) *Combo[T] {
	if m.loading {
		// What the last function gives is no longer wanted.
		m.seq++
		m.loading = false
		m.spinner.Finish(feedback.Running)
	}
	m.cancel()
	m.load, m.loaded, m.loadErr = fn, false, nil
	m.rebuild()
	return m
}

// LoadDelay sets how long typing pauses before [Combo.Load] is asked for
// options, 120ms by default, so it isn't asked for each letter typed.
func (m *Combo[T]) LoadDelay(d time.Duration) *Combo[T] { m.loadDelay = max(d, 0); return m }

// LoadingText sets what the menu says while options load, "Searching…" by
// default.
func (m *Combo[T]) LoadingText(s string) *Combo[T] { m.spinner.Label(s); return m }

// Look sets how the combo's field is framed: [Inset] unless it's set.
func (m *Combo[T]) Look(l Look) *Combo[T] {
	m.look = l
	m.styles.Reset()
	return m
}

// Styles sets how the combo looks, whatever the theme, in place of those of
// its [Combo.Look].
func (m *Combo[T]) Styles(s ComboStyles) *Combo[T] {
	m.styles.Set(s)
	return m
}

// StylesFunc sets fn to give the styles each time the combo is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Combo.Look]. It runs each time, so styles that are slow to
// make are best kept until what they're made from changes.
func (m *Combo[T]) StylesFunc(fn func(sc style.Scope) ComboStyles) *Combo[T] {
	m.styles.Func(fn)
	return m
}

func (m *Combo[T]) st() ComboStyles { return m.styles.Get() }

// KeyMap sets the combo's own keys. Those of its input are set with
// [Combo.Input].
func (m *Combo[T]) KeyMap(km ComboKeyMap) *Combo[T] {
	m.keys.Set(km)
	m.menu.KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
	return m
}

// Rebind has the combo take its keys from lk, such as the user's keymap,
// by their IDs: its own, and its input's.
func (m *Combo[T]) Rebind(lk key.Lookup) *Combo[T] {
	m.keys.Use(lk)
	m.in.Rebind(lk)
	m.menu.KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
	return m
}

// km returns the combo's keys, as the user's keymap has them now.
func (m *Combo[T]) km() *ComboKeyMap {
	if m.keys.Sync() {
		m.menu.KeyMap(overlay.KeyMap{Close: m.keys.Get().Close})
	}
	return m.keys.Get()
}

// OnChange sets fn to run when the user picks another option, clears the
// value, or in free text, takes other text. Without it, the combo sends a
// [ChangeMsg].
func (m *Combo[T]) OnChange(fn func(ChangeMsg[T]) tea.Cmd) *Combo[T] {
	m.onChange = fn
	return m
}

// FocusFrom has the combo take focus from f, the model's focus: it's
// focused while f has its ID, and its field can be focused, so tab and a
// click focus it, with [bloom.WithFocus], and its menu closes as the focus
// leaves it. Without it, the combo keeps its own, which only
// [Combo.Focus] and [Combo.Blur] move.
func (m *Combo[T]) FocusFrom(f *bloom.Focus) *Combo[T] {
	m.in.FocusFrom(f)
	m.menu.Focus(f)
	return m
}

// Focus focuses the combo, unless it's disabled.
func (m *Combo[T]) Focus() tea.Cmd { return m.in.Focus() }

// Blur takes the focus from the combo, closing its menu, and taking what's
// typed as a strict combo does.
func (m *Combo[T]) Blur() tea.Cmd {
	m.in.Blur()
	m.had = false
	return tea.Batch(m.menu.Close(), m.commit())
}

// Focused reports whether the combo has focus.
func (m *Combo[T]) Focused() bool { return m.in.Focused() }

// IsOpen reports whether the menu is open.
func (m *Combo[T]) IsOpen() bool { return m.menu.IsOpen() }

// Value returns the value of the option picked, and whether one is.
func (m *Combo[T]) Value() (T, bool) { return m.picked.Value, m.has }

// Text returns what's typed.
func (m *Combo[T]) Text() string { return m.in.Value() }

// SetValue picks the first option of value v, of the options, or else the
// recent ones, putting its label in the field, and reports whether there
// is one. It doesn't run [Combo.OnChange].
func (m *Combo[T]) SetValue(v T) bool {
	for _, opts := range [][]Option[T]{m.opts, m.recent} {
		for _, o := range opts {
			if o.Value == v {
				m.take(o)
				return true
			}
		}
	}
	return false
}

// SetText puts s in the field, picking the option whose label it is, or
// none. It doesn't run [Combo.OnChange].
func (m *Combo[T]) SetText(s string) *Combo[T] {
	if o, _, ok := m.exact(s); ok {
		m.take(o)
		return m
	}
	m.drop(s)
	return m
}

// Clear empties the field and picks none, as [Combo.SetValue] does.
func (m *Combo[T]) Clear() *Combo[T] { m.drop(""); return m }

// take makes o the value, with its label in the field.
func (m *Combo[T]) take(o Option[T]) {
	m.picked, m.has, m.committed = o, true, o.Label
	m.reset(o.Label)
}

// drop makes no option the value, with s in the field.
func (m *Combo[T]) drop(s string) {
	m.picked, m.has, m.committed = Option[T]{}, false, s
	m.reset(s)
}

// reset puts s in the field, as picked or taken: the menu shows every
// option until it's edited.
func (m *Combo[T]) reset(s string) {
	if m.in.Value() != s {
		m.in.SetValue(s)
	}
	m.filtering = false
	m.rebuild()
}

// Open opens the menu, with every option in it, or those matching what's
// typed once it's edited, and asks for options to load, unless they're
// loaded. It does nothing to a disabled or [Combo.GhostOnly] combo.
func (m *Combo[T]) Open() tea.Cmd {
	if m.in.IsDisabled() || m.ghostOnly {
		return nil
	}
	m.dismissed = false
	var load tea.Cmd
	if m.load != nil && !m.loading && !m.fresh() {
		load = m.request()
	}
	if m.menu.IsOpen() {
		return load
	}
	m.rebuild()
	m.moved = false
	return tea.Batch(load, m.show())
}

// Close closes the menu without picking.
func (m *Combo[T]) Close() tea.Cmd {
	m.dismissed = true
	return m.menu.Close()
}

// show opens the menu while there's something for it to show, and closes
// it while there isn't, unless it was closed without a pick, or the combo
// suggests with ghost text alone.
func (m *Combo[T]) show() tea.Cmd {
	switch {
	case m.ghostOnly || m.dismissed || !m.Focused() || m.in.IsDisabled():
		return nil
	case m.list.Len() > 0 || m.query() != "":
		return m.menu.Open()
	}
	return m.menu.Close()
}

// query is what the options are matched to: what's typed, once it's been
// edited since it was last picked or taken.
func (m *Combo[T]) query() string {
	if !m.filtering {
		return ""
	}
	return m.in.Value()
}

// fresh reports whether the options are those loaded for the query.
func (m *Combo[T]) fresh() bool { return m.loaded && m.loadedFor == m.query() }

// edited runs as the user changes what's typed: the menu matches it, and
// opens.
func (m *Combo[T]) edited(input.ChangeMsg) tea.Cmd {
	m.filtering, m.dismissed, m.moved = true, false, false
	var load tea.Cmd
	if m.load != nil {
		load = m.request()
	}
	m.rebuild()
	return tea.Batch(load, m.show())
}

// HandleKey handles key press k while the combo has focus, given f, the
// frame on screen, as [key.Run] does. It's for a program that routes keys
// itself rather than with [bloom.Root.Update].
func (m *Combo[T]) HandleKey(k tea.KeyPressMsg, f *bloom.Frame) (tea.Cmd, bool) {
	m.in.Intercept(m.handlers()...)
	cmd, used := m.in.HandleKey(k, f)
	return tea.Batch(cmd, m.leave()), used
}

// Update handles the combo's own messages, given f, the frame on screen,
// reporting whether it used msg: the options it loads, text the terminal
// pastes, and given the model's focus, closing its menu, and taking what's
// typed, once the focus has moved out of it.
//
// Pass it every message, after [bloom.Root.Update] has had it, so it sees
// the focus move. It leaves key presses, which reach the combo's field
// there, or [Combo.HandleKey].
func (m *Combo[T]) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	var cmds []tea.Cmd
	used := false
	switch msg := msg.(type) {
	case loadMsg:
		if msg.id != m.ID() {
			break
		}
		used = true
		if msg.seq == m.seq && m.load != nil {
			cmds = append(cmds, m.fetch())
		}
	case loadedMsg[T]:
		if msg.id != m.ID() {
			break
		}
		used = true
		if msg.seq == m.seq {
			m.cancel()
			m.loading, m.loaded, m.loadedFor, m.loadErr = false, msg.err == nil, msg.query, msg.err
			m.spinner.Finish(feedback.Running)
			if msg.err == nil {
				m.setOptions(msg.opts)
			}
			m.rebuild()
			// The menu may have closed since it asked, such as on a pick,
			// and stays closed.
			if m.menu.IsOpen() {
				cmds = append(cmds, m.show())
			}
		}
	case tea.PasteMsg, tea.ClipboardMsg:
		cmd, ok := m.in.Update(msg, f)
		cmds, used = append(cmds, cmd), ok
	}
	if cmd, ok := m.spinner.Update(msg); ok {
		cmds, used = append(cmds, cmd), true
	}
	cmd, _ := m.menu.Update(msg, f)
	return tea.Batch(append(cmds, cmd, m.leave())...), used
}

// leave takes what's typed, as the menu closes, once the focus has left.
func (m *Combo[T]) leave() tea.Cmd {
	left := m.had && !m.Focused()
	m.had = m.Focused()
	if !left {
		return nil
	}
	return tea.Batch(m.menu.Close(), m.commit())
}

// handlers are the combo's bindings, which go on its field before its
// input's own, so the keys that move through the options and pick one
// come before those that edit.
func (m *Combo[T]) handlers() []key.Handler {
	km := m.km()
	open := m.menu.IsOpen
	ghost := func() bool { m.ghost(); return m.in.Ghost() != "" }
	return []key.Handler{
		key.Do(km.Accept, m.accept).When(ghost),
		key.Do(km.Close, m.Close).When(open),
		key.Do(km.Down, func() tea.Cmd { return m.step(1) }).When(func() bool { return m.listing() || !m.ghostOnly }),
		key.Do(km.Up, func() tea.Cmd { return m.step(-1) }).When(m.listing),
		key.Do(km.PageDown, func() tea.Cmd { return m.step(m.list.Collection().Page()) }).When(open),
		key.Do(km.PageUp, func() tea.Cmd { return m.step(-m.list.Collection().Page()) }).When(open),
		// Help lists pick while there's an option to pick; the key itself
		// is taken below.
		key.Show(km.Pick).When(func() bool { return m.listing() && m.pickable() }),
		key.Func(func(k tea.KeyPressMsg) (tea.Cmd, bool) {
			if !km.Pick.Matches(k) {
				return nil, false
			}
			// The option under the cursor, but in free text, only once the
			// cursor has moved onto it: the text typed is taken as it is.
			if m.listing() && m.query() != "" && m.pickable() && (m.strict || m.moved || m.cursor() == keyCreate) {
				return m.activate(m.cursor()), true
			}
			if m.menu.IsOpen() && m.query() == "" && m.pickable() {
				return m.activate(m.cursor()), true
			}
			// Without one, what's typed is taken, and enter goes on to the
			// input, which submits it.
			m.dismissed = true
			return tea.Batch(m.menu.Close(), m.commit()), false
		}),
	}
}
