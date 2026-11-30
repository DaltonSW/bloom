// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package key

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
)

// registry is the bindings given to [Register], by ID, and the IDs of each
// keymap given to it, which is one scope.
var registry struct {
	mu     sync.RWMutex
	byID   map[string]Binding
	scopes [][]string
}

// Register records the bindings of km by ID, as their defaults, so a [Map]
// knows them and help and docs can list them with [Registered], and returns
// km. km is a [Binding], a slice of them, or a struct of them and of structs
// of them, such as a widget's DefaultKeyMap(). Widgets register theirs as
// their package is set up, and an app registers its own:
//
//	var _ = key.Register(DefaultKeyMap())
//
// The bindings of one keymap are one scope, as a widget's are: a [Map] that
// binds a key twice in one reports it (see [Map.Conflicts]). Register each
// scope's keymap on its own. Bindings that share an ID mean the same thing;
// the first registered is kept. Register panics on a binding without an ID, or on a key that isn't
// [Valid], as those are mistakes in the program rather than in the user's
// config.
func Register[K any](km K) K {
	bs := All(km)
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if registry.byID == nil {
		registry.byID = map[string]Binding{}
	}
	var scope []string
	for _, b := range bs {
		if b.ID == "" {
			panic(fmt.Sprintf("key: registering a binding with no ID (label %q)", b.Label))
		}
		for _, k := range b.Keys {
			if err := Valid(k); err != nil {
				panic(fmt.Sprintf("key: registering %s: %v", b.ID, err))
			}
		}
		if _, ok := registry.byID[b.ID]; !ok {
			registry.byID[b.ID] = b
		}
		if !slices.Contains(scope, b.ID) {
			scope = append(scope, b.ID)
		}
	}
	if len(scope) > 1 {
		registry.scopes = append(registry.scopes, scope)
	}
	return km
}

// Registered returns every binding given to [Register], by ID, with its
// default keys, such as for docs or a settings screen.
func Registered() []Binding {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	ids := slices.Sorted(maps.Keys(registry.byID))
	out := make([]Binding, len(ids))
	for i, id := range ids {
		out[i] = registry.byID[id]
	}
	return out
}

// Default returns the binding registered with id, with its default keys,
// and whether there is one.
func Default(id string) (Binding, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	b, ok := registry.byID[id]
	return b, ok
}

// Lookup is how an app has bindings, such as with the user's keys, by ID.
// A [Map] is one. bloom's Root takes one to resolve every binding it
// routes, and a widget given one with [Keys] takes its keys from it, so a
// rebinding reaches widgets built before it.
type Lookup interface {
	// Resolve returns b as the app has it.
	Resolve(b Binding) Binding
	// Version changes whenever Resolve's answers might, so widgets look
	// their bindings up again only then, not on each key press.
	Version() uint64
}

// Map is the user's keys, by binding ID, over the defaults. It is a
// [Lookup]. Give it to bloom's Root with WithKeymap, and every binding
// with an ID it has is rebound, wherever it is used. Make one with
// [NewMap]; the zero value has no overrides and is ready to use. A Map is
// not safe to change from several goroutines at once, as a model isn't.
type Map struct {
	overrides map[string][]string
	version   uint64
}

// NewMap returns a keymap with overrides of the bindings registered (see
// [Register]), keyed by binding ID, such as from a config file:
//
//	km, err := key.NewMap(map[string][]string{
//		"listbox.down": {"down", "ctrl+n"},
//		"app.quit":     {"ctrl+q"},
//	})
//
// An empty list of keys turns a binding off. An unknown ID or a key that
// isn't [Valid] is an error, so typos are caught; the other overrides still
// apply. So is an override that binds a key another binding of its scope
// has (see [Map.Conflicts]), which applies too, as which of the two to move
// is the user's choice.
func NewMap(overrides map[string][]string) (*Map, error) {
	m := &Map{}
	err := m.Set(overrides)
	return m, err
}

// Set replaces every override, as [NewMap] takes them. Everything holding m
// sees the change, so settings can change while the app runs.
func (m *Map) Set(overrides map[string][]string) error {
	next := make(map[string][]string, len(overrides))
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(overrides)) {
		keys := overrides[id]
		if err := check(id, keys); err != nil {
			errs = append(errs, err)
			continue
		}
		next[id] = slices.Clone(keys)
	}
	m.overrides = next
	m.version++
	errs = append(errs, conflictErr(m.conflicts(func(id string) bool { _, ok := next[id]; return ok })))
	return errors.Join(errs...)
}

// Bind sets the keys of the binding with id, such as from a rebinding
// screen. No keys turns it off. Keys another binding of its scope has are
// set too, and reported as an error.
func (m *Map) Bind(id string, keys ...string) error {
	if err := check(id, keys); err != nil {
		return err
	}
	if m.overrides == nil {
		m.overrides = map[string][]string{}
	}
	m.overrides[id] = slices.Clone(keys)
	m.version++
	return conflictErr(m.conflicts(func(other string) bool { return other == id }))
}

// Conflicts returns the keys that more than one binding of a scope is on,
// as m has them: the bindings of a keymap given to [Register] together. A
// rebinding screen warns of them. A sequence and a binding on its start, as
// "g g" and "g", both work, so they aren't listed here; see [Conflicts].
func (m *Map) Conflicts() []Conflict { return m.conflicts(nil) }

// conflicts returns the conflicts of m, those of a binding only reports
// when it isn't nil.
func (m *Map) conflicts(of func(id string) bool) []Conflict {
	registry.mu.RLock()
	scopes := make([][]Binding, len(registry.scopes))
	for i, ids := range registry.scopes {
		for _, id := range ids {
			scopes[i] = append(scopes[i], registry.byID[id])
		}
	}
	registry.mu.RUnlock()

	var out []Conflict
	seen := map[string]bool{}
	for _, bs := range scopes {
		for i := range bs {
			bs[i] = m.Resolve(bs[i])
		}
		for _, c := range Conflicts(bs...) {
			if c.Prefix || (of != nil && !slices.ContainsFunc(c.Bindings, func(b Binding) bool { return of(b.ID) })) {
				continue
			}
			k := c.Key + "\x00" + strings.Join(conflictIDs(c), " ")
			if !seen[k] {
				seen[k] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// conflictErr is an error listing cs, or nil when there are none.
func conflictErr(cs []Conflict) error {
	errs := make([]error, 0, len(cs))
	for _, c := range cs {
		errs = append(errs, fmt.Errorf("key: %q is bound to more than one of a scope: %s", c.Key, strings.Join(conflictIDs(c), ", ")))
	}
	return errors.Join(errs...)
}

// conflictIDs returns the IDs of the bindings of c.
func conflictIDs(c Conflict) []string {
	ids := make([]string, len(c.Bindings))
	for i, b := range c.Bindings {
		ids[i] = b.ID
	}
	return ids
}

// Reset takes the override of the binding with id away, back to its
// default keys.
func (m *Map) Reset(id string) {
	if _, ok := m.overrides[id]; ok {
		delete(m.overrides, id)
		m.version++
	}
}

// Overrides returns the overrides, keyed by binding ID, such as to save
// them to a config file.
func (m *Map) Overrides() map[string][]string {
	out := make(map[string][]string, len(m.overrides))
	for id, keys := range m.overrides {
		out[id] = slices.Clone(keys)
	}
	return out
}

// Resolve returns b with the user's keys, if they rebound it. Help then
// shows the first of those, as [Binding.Help] chosen for the defaults may
// not fit them. A binding that was turned off stays off.
func (m *Map) Resolve(b Binding) Binding {
	if m != nil {
		if k, ok := m.overrides[b.ID]; ok {
			b.Keys, b.Help = k, ""
		}
	}
	return b
}

// Version changes with each change to m.
func (m *Map) Version() uint64 {
	if m == nil {
		return 0
	}
	return m.version
}

// check reports whether keys can be the keys of the binding with id.
func check(id string, keys []string) error {
	if _, ok := Default(id); !ok {
		return fmt.Errorf("key: unknown binding %q", id)
	}
	var errs []error
	for _, k := range keys {
		if err := Valid(k); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

// Keys is a widget's keymap K, a struct of bindings and of structs of them,
// with an app's [Lookup] over it, for a widget that matches its keys in its
// Update rather than with [Handler]s on its nodes.
//
// A widget's binding is settled in this order: the widget's default; the
// changes of the site that built it, such as other keys or Disabled; the
// app's Lookup, which replaces its keys by ID, so the user's keys win over
// the site's; and what the widget does to it as it runs. Disabled holds
// through every step: rebinding a binding a site turned off doesn't turn it
// on.
type Keys[K any] struct {
	own, cur K
	lk       Lookup
	ver      uint64
}

// NewKeys returns keys of own, with no lookup over it yet.
func NewKeys[K any](own K) Keys[K] { return Keys[K]{own: own, cur: own} }

// Set sets the widget's own keymap: its defaults with the site's changes.
func (k *Keys[K]) Set(own K) {
	k.own = own
	k.resolve()
}

// Use has k follow lk, or only its own keymap when lk is nil.
func (k *Keys[K]) Use(lk Lookup) {
	k.lk = lk
	k.resolve()
}

// Sync looks k's bindings up again if the lookup changed since, and reports
// whether it did, for a widget that hands parts of its keymap on, as to a
// list of its own.
func (k *Keys[K]) Sync() bool {
	if k.lk == nil || k.lk.Version() == k.ver {
		return false
	}
	k.resolve()
	return true
}

// Get returns the keymap in effect.
func (k *Keys[K]) Get() *K {
	k.Sync()
	return &k.cur
}

func (k *Keys[K]) resolve() {
	k.cur = k.own
	if k.lk != nil {
		k.ver = k.lk.Version()
		each(reflect.ValueOf(&k.cur).Elem(), true, func(b *Binding) { *b = k.lk.Resolve(*b) })
	}
}

// All returns the bindings of keymap km, in field order: a [Binding], a
// slice or array of them, or a struct of them, of structs of them, and of
// slices and arrays of either, or a pointer to one of those.
func All(km any) []Binding {
	v := reflect.ValueOf(km)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if !isKeymap(v.Type()) {
		panic(fmt.Sprintf("key: %T is not a keymap", km))
	}
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	var out []Binding
	each(c, false, func(b *Binding) { out = append(out, *b) })
	return out
}

// Each calls fn with each binding of the keymap km points to, as [All]
// walks them, for fn to change it in place, such as to hide every binding
// of a widget's keymap from help:
//
//	key.Each(&km.Edit, func(b *key.Binding) { *b = b.WithHidden() })
//
// Slices of bindings are copied first, so a keymap km was copied from
// keeps its own.
func Each(km any, fn func(*Binding)) {
	v := reflect.ValueOf(km)
	if v.Kind() != reflect.Pointer || v.IsNil() || !isKeymap(v.Elem().Type()) {
		panic(fmt.Sprintf("key: %T is not a pointer to a keymap", km))
	}
	each(v.Elem(), true, fn)
}

var bindingType = reflect.TypeFor[Binding]()

// isKeymap reports whether t holds bindings, as [All] walks them.
func isKeymap(t reflect.Type) bool {
	switch t.Kind() { //nolint:exhaustive // nothing else holds bindings.
	case reflect.Struct:
		return true
	case reflect.Slice, reflect.Array:
		return t.Elem() == bindingType || t.Elem().Kind() == reflect.Struct
	}
	return false
}

// each calls fn with each binding in v, an addressable keymap. With own, it
// copies each slice before fn can change it, so the keymap v was copied from
// keeps its bindings.
func each(v reflect.Value, own bool, fn func(*Binding)) {
	switch v.Kind() { //nolint:exhaustive // nothing else holds bindings.
	case reflect.Struct:
		if v.Type() == bindingType {
			fn(v.Addr().Interface().(*Binding)) //nolint:errcheck // v is a Binding
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				each(v.Field(i), own, fn)
			}
		}
	case reflect.Slice:
		if own && !v.IsNil() {
			c := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			reflect.Copy(c, v)
			v.Set(c)
		}
		fallthrough
	case reflect.Array:
		for i := range v.Len() {
			each(v.Index(i), own, fn)
		}
	}
}
