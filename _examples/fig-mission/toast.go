// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
	tea "charm.land/bubbletea/v2"
)

// toastKeys are the toast's bindings. The toast is hidden most of the time,
// and its layer isn't in the frame then. The model therefore puts these
// bindings on the outermost node, from toast.handlers.
type toastKeys struct {
	Transparency key.Binding
}

func defaultToastKeys() toastKeys {
	return toastKeys{Transparency: key.New("toast.transparency", "transparency", "t").WithWeight(-1)}
}

var _ = key.Register(defaultToastKeys())

// toast is a FIGlet toast that slides in over the panels from the top, and
// stays for a while after a deploy. Its layer is transparent, so that the
// panels show through between its strokes, or opaque.
type toast struct {
	st       styles
	keys     toastKeys
	presence anim.Presence
	opaque   bool
}

// newToast returns the toast, hidden.
func newToast() toast {
	return toast{keys: defaultToastKeys(), presence: anim.NewPresence(anim.Duration(450*time.Millisecond), anim.Ease(anim.OutCubic), anim.FPS(60))}
}

// setStyles sets the styles the toast is drawn with. The toast keeps a copy.
func (t *toast) setStyles(st styles) *toast {
	t.st = st
	return t
}

// show shows the toast for 2.2 seconds.
func (t *toast) show() tea.Cmd { return t.presence.ShowFor(2200 * time.Millisecond) }

// handlers returns the handlers of the toast's bindings. They must go on a
// node that is there while the toast is hidden.
func (t *toast) handlers() []key.Handler {
	return []key.Handler{
		key.Do(t.keys.Transparency, func() tea.Cmd { t.opaque = !t.opaque; return nil }),
	}
}

// Layer returns the toast's layer, which goes over the whole screen.
func (t *toast) Layer() bloom.LayerNode {
	// The toast dims the screen beneath it. Unless the toast is opaque, the
	// screen shows through the blanks between its strokes.
	text := fig.Text("Deployed!").Font(fonts.Doom(), fonts.Small(), fonts.Mini()).Paint(t.st.toastPaint)
	layer := bloom.Layer(text).
		Anchor(bloom.Center, bloom.Center).
		Backdrop(fx.Dim{Amount: 0.7}).
		Presence(t.presence, fx.Slide{From: fx.Top})
	if !t.opaque {
		layer = layer.Transparent()
	}
	return layer
}

// kind returns "opaque" or "transparent", for the footer.
func (t *toast) kind() string {
	if t.opaque {
		return "opaque"
	}
	return "transparent"
}
