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
	"sync"
)

// registry is the bindings given to [Register], by ID.
var registry struct {
	mu   sync.RWMutex
	byID map[string]Binding
}

// Register records the bindings of km by ID, as their defaults, so a [Map]
// knows them and help and docs can list them with [Registered], and returns
// km. km is a [Binding], a slice of them, or a struct of them and of structs
// of them, such as a widget's DefaultKeyMap(). Widgets register theirs as
// their package is set up, and an app registers its own:
//
//	var _ = key.Register(DefaultKeyMap())
//
// Bindings that share an ID mean the same thing; the first registered is
// kept. Register panics on a binding without an ID, or on a key that isn't
// [Valid], as those are mistakes in the program rather than in the user's
// config.
func Register[K any](km K) K {
	bs := All(km)
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if registry.byID == nil {
		registry.byID = map[string]Binding{}
	}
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
// apply.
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
	return errors.Join(errs...)
}

// Bind sets the keys of the binding with id, such as from a rebinding
// screen. No keys turns it off.
func (m *Map) Bind(id string, keys ...string) error {
	if err := check(id, keys); err != nil {
		return err
	}
	if m.overrides == nil {
		m.overrides = map[string][]string{}
	}
	m.overrides[id] = slices.Clone(keys)
	m.version++
	return nil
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
		each(reflect.ValueOf(&k.cur).Elem(), func(b *Binding) { *b = k.lk.Resolve(*b) })
	}
}

// All returns the bindings of keymap km, in field order: a [Binding], a
// slice of them, or a struct of them and of structs of them, or a pointer
// to one of those.
func All(km any) []Binding {
	switch km := km.(type) {
	case Binding:
		return []Binding{km}
	case *Binding:
		return []Binding{*km}
	case []Binding:
		return slices.Clone(km)
	}
	v := reflect.ValueOf(km)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		panic(fmt.Sprintf("key: %T is not a keymap", km))
	}
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	var out []Binding
	each(c, func(b *Binding) { out = append(out, *b) })
	return out
}

var bindingType = reflect.TypeFor[Binding]()

// each calls fn with each binding in v, an addressable keymap.
func each(v reflect.Value, fn func(*Binding)) {
	for i := range v.NumField() {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		switch f := v.Field(i); {
		case f.Type() == bindingType:
			fn(f.Addr().Interface().(*Binding)) //nolint:errcheck // f is a Binding
		case f.Kind() == reflect.Struct:
			each(f, fn)
		}
	}
}
