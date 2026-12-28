// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package styled keeps a petal's styles: its own, made from the theme it's
// drawn with, or those the program gives it.
package styled

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
)

// Styles is a petal's styles S. Make one with [New].
type Styles[S any] struct {
	own    func(style.Scope) S    // the petal's, from the options it's set to
	custom func(style.Scope) S    // the program's, from Func, in place of them, or nil
	finish func(S, style.Scope) S // the options that change either, or nil

	sc     style.Scope      // what the petal was last drawn on
	s      S                // the program's, while fixed is set, or the petal's own, while ok is
	fixed  bool             // s is what Set was given, before finish
	ok     bool             // s is the petal's own, for sc and motion
	motion anim.MotionLevel // the program's, which the theme's transitions follow
}

// New returns the styles own makes, which are kept until the theme, the
// layer the petal is drawn on, or [anim.Motion] changes, or [Styles.Reset].
func New[S any](own func(style.Scope) S) Styles[S] { return Styles[S]{own: own} }

// Finish sets fn to change the styles, the petal's own or the program's, for
// the options that go for both, such as a box around it.
func (s Styles[S]) Finish(fn func(S, style.Scope) S) Styles[S] { s.finish = fn; return s }

// Set has the petal drawn in s, whatever the theme.
func (s *Styles[S]) Set(st S) { s.s, s.fixed, s.ok, s.custom = st, true, false, nil }

// Func has the petal drawn in what fn returns, called each time it's drawn, as
// what it returns may change with more than the theme.
func (s *Styles[S]) Func(fn func(style.Scope) S) { s.custom, s.fixed, s.ok = fn, false, false }

// Reset makes the petal's own styles again, as an option they're made from
// changed, in place of the program's, if it had set some.
func (s *Styles[S]) Reset() { s.custom, s.fixed, s.ok = nil, false, false }

// Refresh makes the petal's own styles again, as an option [Styles.Finish]
// reads changed, leaving the program's be.
func (s *Styles[S]) Refresh() { s.ok = false }

// In returns the styles for drawing in ctx.
func (s *Styles[S]) In(ctx bloom.Context) S { return s.On(ctx.Theme()) }

// Beside returns the styles for a part of the petal placed apart from the rest
// of it, such as its scrollbar on the border of a box around it, by the layout
// of ctx: with ctx's theme, for the layer the petal was last drawn on.
func (s *Styles[S]) Beside(ctx bloom.Context) S {
	sc := ctx.Theme()
	if s.sc.Theme() != nil {
		sc = sc.Theme().On(s.sc.Layer())
	}
	return s.On(sc)
}

// On returns the styles for drawing on sc.
func (s *Styles[S]) On(sc style.Scope) S {
	s.ok = s.ok && sc == s.sc
	s.sc = sc
	return s.Get()
}

// Get returns the styles for what the petal was last drawn on, or on the
// [style.Default] theme's background before then.
func (s *Styles[S]) Get() S {
	if s.sc.Theme() == nil {
		s.sc = style.Default().Scope
	}
	switch {
	case s.fixed:
		return s.finished(s.s)
	case s.custom != nil:
		return s.finished(s.custom(s.sc))
	}
	if m := anim.Motion(); !s.ok || s.motion != m {
		s.s, s.ok, s.motion = s.finished(s.own(s.sc)), true, m
	}
	return s.s
}

func (s *Styles[S]) finished(st S) S {
	if s.finish == nil {
		return st
	}
	return s.finish(st, s.sc)
}
