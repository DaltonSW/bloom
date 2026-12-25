// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// Binding is an action's keys.
type Binding struct {
	// ID names the action for rebinding, as "<widget>.<action>", such as
	// "listbox.up". Bindings that mean the same thing share one, so one
	// rebinding reaches all of them.
	ID string
	// Label says what the action does, such as "page up".
	Label string
	// Keys are the keys or sequences that press it, such as "ctrl+r", "G"
	// or "g g" (see [Valid]). With none, it is turned off.
	Keys []string
	// Help is the key as help shows it, such as "↑/k", in place of the
	// first of Keys. It is shown as it is, whatever [Glyphs] the program
	// writes keys in.
	Help string
	// Disabled turns the binding off, keeping its keys: it takes no keys,
	// and bloom's Root.Bindings leaves it out, so help, which-key and the
	// palette don't list it. For a binding that works only some of the
	// time, listed as inactive meanwhile, use [Handler.When].
	Disabled bool
	// Hidden leaves the binding out of help, while it still works, as for a
	// second way to press something already shown.
	Hidden bool
	// Secondary leaves the binding out of short help, such as a footer, which
	// has room for the keys that matter most, while full help, such as a
	// list of every key, still lists it, as for undo in a text input.
	Secondary bool
	// Group names the bindings that short help shows as one hint, of each
	// one's key, labeled Group, such as "move" for up and down: "↑↓ move".
	// Full help lists each on its own.
	Group string
	// Order is where help lists the binding among those it lists with it,
	// lowest first, and those of the same Order in the order keys reach
	// them, as all are by default, at zero: such as -1 for the keys that
	// move, to lead a footer, or 1 for quit, to end it.
	Order int
	// Weight is how much the binding matters to short help, such as a
	// footer, too narrow for all of them: those of the lowest Weight are
	// left out first. It's zero by default; quit, kept the longest, might
	// be 1.
	Weight int
	// Priority lets the binding take its keys before the focused node does,
	// such as ctrl+s to save from inside a text input. A text input still
	// takes plain text first (see [CaptureText]), and an open popup takes
	// every key first (see [CaptureAll]). A priority binding also reaches
	// past a modal layer, as ctrl+c to quit should.
	Priority bool
}

// New returns a binding of id, which does what label says, on keys.
func New(id, label string, keys ...string) Binding {
	return Binding{ID: id, Label: label, Keys: keys}
}

// WithHelp returns b, shown in help as k.
func (b Binding) WithHelp(k string) Binding {
	b.Help = k
	return b
}

// WithKeys returns b on keys instead, such as for a site that wants other
// defaults than the widget's.
func (b Binding) WithKeys(keys ...string) Binding {
	b.Keys = keys
	return b
}

// WithPriority returns b as a [Binding.Priority] binding.
func (b Binding) WithPriority() Binding {
	b.Priority = true
	return b
}

// WithHidden returns b left out of help.
func (b Binding) WithHidden() Binding {
	b.Hidden = true
	return b
}

// WithSecondary returns b as a [Binding.Secondary] binding, listed in full
// help only.
func (b Binding) WithSecondary() Binding {
	b.Secondary = true
	return b
}

// WithGroup returns b in the [Binding.Group] named group, which short help
// shows as one hint, labeled group.
func (b Binding) WithGroup(group string) Binding {
	b.Group = group
	return b
}

// WithOrder returns b listed in help at [Binding.Order] n, lowest first.
func (b Binding) WithOrder(n int) Binding {
	b.Order = n
	return b
}

// WithWeight returns b of [Binding.Weight] n, kept in short help over
// those of lower weight.
func (b Binding) WithWeight(n int) Binding {
	b.Weight = n
	return b
}

// WithDisabled returns b turned off while disabled is true.
func (b Binding) WithDisabled(disabled bool) Binding {
	b.Disabled = disabled
	return b
}

// Enabled reports whether b has keys and isn't turned off.
func (b Binding) Enabled() bool { return !b.Disabled && len(b.Keys) > 0 }

// HelpKey is how help shows b's key, as written, or "" when it has none.
// See [Binding.Glyph] to write it in the program's glyphs.
func (b Binding) HelpKey() string {
	if b.Help != "" || len(b.Keys) == 0 {
		return b.Help
	}
	return b.Keys[0]
}

// Glyph is how help shows b's key, in the glyphs the program writes keys
// in (see [SetGlyphs]), or "" when it has none. Draw it as a keycap or in
// brackets with [Kbd.Binding].
func (b Binding) Glyph() string {
	if b.Help != "" || len(b.Keys) == 0 {
		return b.Help
	}
	return Format(b.Keys[0])
}

// Matches reports whether msg presses b: b is enabled, and one of its keys,
// not a sequence, is msg. It is for matching keys in an Update; a sequence
// needs [Binding.Match].
func (b Binding) Matches(msg tea.KeyPressMsg) bool {
	if !b.Enabled() {
		return false
	}
	for _, k := range b.Keys {
		if is(msg, k) {
			return true
		}
	}
	return false
}

// Matches reports whether msg presses any of bs.
func Matches(msg tea.KeyPressMsg, bs ...Binding) bool {
	for i := range bs {
		if bs[i].Matches(msg) {
			return true
		}
	}
	return false
}

// Match is how far a run of key presses goes toward a binding.
type Match uint8

const (
	// NoMatch is a run of keys that presses none of a binding's keys.
	NoMatch Match = iota
	// Partial is a run of keys that starts one of a binding's sequences,
	// which more keys may finish.
	Partial
	// Full is a run of keys that is one of a binding's keys or sequences.
	Full
)

var matchNames = [...]string{"none", "partial", "full"}

// String returns the match's name, such as "partial".
func (m Match) String() string {
	if int(m) < len(matchNames) {
		return matchNames[m]
	}
	return "match(" + strconv.Itoa(int(m)) + ")"
}

// Match reports how far the key presses, in the order they came, go toward
// b: [Full] when they are one of its keys, [Partial] when they start one of
// its sequences, and [NoMatch] otherwise, or when b is not enabled. A full
// match wins over a partial one.
func (b Binding) Match(pressed ...tea.KeyPressMsg) Match {
	if !b.Enabled() || len(pressed) == 0 {
		return NoMatch
	}
	best := NoMatch
	for _, k := range b.Keys {
		switch matchSeq(k, pressed) {
		case Full:
			return Full
		case Partial:
			best = Partial
		case NoMatch:
		}
	}
	return best
}

// matchSeq reports how far pressed goes toward k, a key or a sequence.
func matchSeq(k string, pressed []tea.KeyPressMsg) Match {
	i := 0
	for stroke := range strings.FieldsSeq(k) {
		if i == len(pressed) {
			return Partial
		}
		if !is(pressed[i], stroke) {
			return NoMatch
		}
		i++
	}
	if i == len(pressed) && i > 0 {
		return Full
	}
	return NoMatch
}

// HasPrefix reports whether the key or sequence k starts with the keys of
// prefix, a key or a sequence written as [Valid] takes them, such as to list
// the sequences that go on from the keys pressed so far.
func HasPrefix(k, prefix string) bool {
	ks, ps := strings.Fields(k), strings.Fields(prefix)
	if len(ps) > len(ks) {
		return false
	}
	for i := range ps {
		if ks[i] != ps[i] {
			return false
		}
	}
	return true
}

// Valid reports whether k is a key or sequence that a binding can be on: one
// or more keys split by spaces, each a single character or a key's name,
// such as "enter" or "f5", after modifiers in the order ctrl, alt, shift,
// meta, hyper, super, as [tea.KeyPressMsg.String] writes them. Space is
// "space", and an uppercase letter is written as itself, "G", not
// "shift+g".
func Valid(k string) error {
	strokes := strings.Fields(k)
	if len(strokes) == 0 {
		return errors.New("key: no key")
	}
	for _, s := range strokes {
		if err := validStroke(s); err != nil {
			return fmt.Errorf("key %q: %w", k, err)
		}
	}
	return nil
}

func validStroke(s string) error {
	rest, last, shiftOnly := s, -1, false
	for {
		j := modifierOf(rest)
		if j < 0 {
			break
		}
		if j <= last {
			return fmt.Errorf("%q: modifiers go once each, in the order ctrl, alt, shift, meta, hyper, super", s)
		}
		shiftOnly = last < 0 && modifiers[j].mod == tea.ModShift
		last = j
		rest = rest[len(modifiers[j].prefix):]
	}
	if utf8.RuneCountInString(rest) == 1 {
		r, _ := utf8.DecodeRuneInString(rest)
		switch {
		case r == ' ':
			return fmt.Errorf("%q: write space as \"space\"", s)
		case !unicode.IsPrint(r):
			return fmt.Errorf("%q: unknown key %q", s, rest)
		case shiftOnly && last == modifierIndex(tea.ModShift) && unicode.IsLower(r):
			// Shift with a character types another, which is what's pressed.
			return fmt.Errorf("%q: write the character shift types, such as \"G\" for shift+g", s)
		}
		return nil
	}
	if rest == spaceKey || knownNames()[rest] {
		return nil
	}
	if last < 0 && isGrapheme(rest) {
		return nil
	}
	return fmt.Errorf("%q: unknown key %q", s, rest)
}

// isGrapheme reports whether s could be the text of one key press of more
// than one rune, such as an emoji with a skin tone, rather than a key's
// name: none of its runes are ASCII, spaces or controls.
func isGrapheme(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool {
		return r <= unicode.MaxASCII || unicode.IsSpace(r) || unicode.IsControl(r)
	})
}

// modifierOf returns the index in modifiers of the modifier s starts with,
// before a key, or -1.
func modifierOf(s string) int {
	for i, m := range modifiers {
		if len(s) > len(m.prefix) && strings.HasPrefix(s, m.prefix) {
			return i
		}
	}
	return -1
}

// modifierIndex returns the index in modifiers of mod.
func modifierIndex(mod tea.KeyMod) int {
	for i, m := range modifiers {
		if m.mod == mod {
			return i
		}
	}
	return -1
}

// spaceKey is how the space bar is written, as [tea.Key.Keystroke] writes
// it.
const spaceKey = "space"

// modifiers are the modifiers in the order [tea.Key.Keystroke] writes them,
// with the keys that are that modifier, which don't name it twice.
var modifiers = [...]struct {
	mod         tea.KeyMod
	prefix      string
	left, right rune
}{
	{tea.ModCtrl, "ctrl+", tea.KeyLeftCtrl, tea.KeyRightCtrl},
	{tea.ModAlt, "alt+", tea.KeyLeftAlt, tea.KeyRightAlt},
	{tea.ModShift, "shift+", tea.KeyLeftShift, tea.KeyRightShift},
	{tea.ModMeta, "meta+", tea.KeyLeftMeta, tea.KeyRightMeta},
	{tea.ModHyper, "hyper+", tea.KeyLeftHyper, tea.KeyRightHyper},
	{tea.ModSuper, "super+", tea.KeyLeftSuper, tea.KeyRightSuper},
}

// names are the keys [tea.Key.Keystroke] writes by name, such as "enter",
// taken from it once so they can't drift.
var names = sync.OnceValue(func() map[rune]string {
	out := map[rune]string{}
	add := func(c rune) {
		if s := (tea.Key{Code: c}).Keystroke(); s != string(c) && s != string(utf8.RuneError) {
			out[c] = s
		}
	}
	for c := range rune(unicode.MaxASCII + 1) {
		add(c)
	}
	for c := tea.KeyExtended + 1; c < tea.KeyExtended+1024; c++ {
		add(c)
	}
	return out
})

// knownNames are the names of [names], to check keys written by name.
var knownNames = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, n := range names() {
		out[n] = true
	}
	return out
})

// is reports whether msg.String() == s, without building the string, as
// matching runs for every binding a key press reaches.
func is(msg tea.KeyPressMsg, s string) bool {
	if msg.Text != "" && msg.Text != " " {
		return s == msg.Text
	}
	for _, m := range modifiers {
		if msg.Mod.Contains(m.mod) && msg.Code != m.left && msg.Code != m.right {
			if !strings.HasPrefix(s, m.prefix) {
				return false
			}
			s = s[len(m.prefix):]
		}
	}
	if name, ok := names()[msg.Code]; ok {
		return s == name
	}
	code := msg.Code
	if msg.BaseCode != 0 && (code > unicode.MaxASCII || !unicode.IsPrint(code)) {
		code = msg.BaseCode
	}
	switch code {
	case tea.KeySpace:
		return s == spaceKey
	case tea.KeyExtended:
		return s == msg.Text
	}
	if !utf8.ValidRune(code) {
		code = utf8.RuneError
	}
	r, n := utf8.DecodeRuneInString(s)
	return n == len(s) && r == code && (r != utf8.RuneError || n == 3)
}

// IsText reports whether msg types text, such as "a", "G" or a space,
// rather than a chord such as ctrl+a or a key such as enter. A node that
// captures text (see [CaptureText]) takes these before priority bindings.
func IsText(msg tea.KeyPressMsg) bool {
	return msg.Text != "" && msg.Mod&^(tea.ModShift|tea.ModCapsLock|tea.ModNumLock) == 0
}

// TypesText reports whether key k, as a binding has it, starts with a key
// that types text, such as "q", "G", "space" or "space f", which a node that
// captures text takes, so a sequence it starts never runs there. A widget
// that types, such as a filter, can leave such keys out of the bindings it
// shares the keys with.
func TypesText(k string) bool {
	strokes, err := Parse(k)
	if err != nil || len(strokes) == 0 {
		return false
	}
	s := strokes[0]
	return s.Mod&^tea.ModShift == 0 && (s.Key == spaceKey || utf8.RuneCountInString(s.Key) == 1)
}
