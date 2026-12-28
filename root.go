// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"cmp"
	"image/color"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/internal/motion"
	"bloomfx.dev/bloom/internal/textsel"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Root renders a layout as a model's [tea.View], keeping what it can between
// frames. Keep one in the root model, by pointer, and hand it the model's
// Init, Update and View:
//
//	type model struct {
//		ui    *bloom.Root // bloom.New()
//		count int
//	}
//
//	func (m *model) Init() tea.Cmd { return m.ui.Init() }
//
//	func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
//		switch msg := msg.(type) {
//		case savedMsg: // the model's own messages, as ever
//			m.count = msg.count
//		}
//		return m, m.ui.Update(msg)
//	}
//
//	func (m *model) View() tea.View { return m.ui.View(m.layout()) }
//
// # Doing it yourself
//
// [Root.Update] and [Root.View] only put together what the Root has methods
// for: Update remembers the window's size and gives key presses to
// [Root.Key], and View fills that size with [Root.ViewSize], in the alternate
// screen. A model that wants to decide any of it, such as which keys bloom
// gets to see, or how much of the window it has, calls those itself, and
// needs nothing else in their place:
//
//	func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
//		switch msg := msg.(type) {
//		case tea.WindowSizeMsg:
//			m.width, m.height = msg.Width, msg.Height
//		case tea.KeyPressMsg:
//			if msg.String() == "ctrl+z" {
//				return m, tea.Suspend // bloom never sees this key
//			}
//			cmd, used := m.ui.Key(msg) // in place of Update, not as well as it
//			if !used && msg.String() == "q" {
//				return m, tea.Batch(cmd, tea.Quit) // nothing in the layout took it
//			}
//			return m, cmd
//		}
//		return m, m.ui.Update(msg) // the mouse, tooltips, and animations
//	}
//
//	func (m *model) View() tea.View {
//		v := m.ui.ViewSize(m.width, m.height-1, m.layout()) // all but the last row
//		v.SetContent(v.Content + "\n" + m.footer())
//		v.AltScreen = true
//		return v
//	}
//
// Of the messages left, a model can keep its own from Update too. bloom needs
// the mouse's, the terminal's (its focus and its colors), and those the
// commands of the Root send, which have no exported types, so leave out the
// messages you know rather than passing on the ones you know of. A layout
// animation that a message kept from Update sets off starts moving with the
// next one that isn't.
type Root struct {
	r         *renderer
	interval  time.Duration
	unfocused time.Duration // the interval while the terminal is blurred
	blurred   bool
	pending   bool
	now       func() time.Time
	mouse     mouse
	tip       tipState
	keys      keyState
	// drawSel is the selection of the frame on screen, which Selection
	// reports while the next is laid out.
	drawSel struct {
		text   string
		ok, on bool
	}

	// What text is selected with the mouse, and what was copied last,
	// while the band sweeping across it is drawn.
	sel        selection
	selSeq     int
	flash      selection
	flashAt    time.Time
	flashRange Range     // the range of the Editable flash is over, which ends it when it changes
	heldCmds   []tea.Cmd // the commands of ranges kept outside the Root set since Update returned
	copyFlash  bool
	clickDelay bool
	clipboard  func(text string) error

	size Size // the window's, as Update last had it

	// The colors of a cell without its own: those the model set with
	// SetColors, those the theme paints, and those the terminal reported,
	// for those neither did.
	fg, bg         color.Color
	termFg, termBg color.Color
	// after returns a command sending what fn returns after d, as tea.Tick
	// does; tests have it send at once.
	after func(d time.Duration, fn func(time.Time) tea.Msg) tea.Cmd
}

// layoutFrameMsg is the tick of a layout animation frame for root.
type layoutFrameMsg struct{ root *Root }

// Option configures a [Root].
type Option func(*config)

type config struct {
	theme        *style.Theme
	method       ansi.Method
	fg, bg       color.Color
	fps          int
	unfocusedFPS int
	now          func() time.Time
	focus        *Focus
	selStyle     lipgloss.Style
	selStyled    bool
	wordChars    *string
	clipboard    func(text string) error
	noFlash      bool
	noClickDelay bool
	tips         Tooltips
	tipsOn       bool
	keymap       key.Lookup
	keyTimeout   time.Duration
	focusKeys    *FocusKeyMap
	wheel        int
	seqKeys      *SequenceKeyMap
}

// WithWidthMethod sets how the width of graphemes is measured. It must match
// the terminal's, which Bubble Tea measures with [ansi.GraphemeWidth] when
// the terminal supports it. The default is [ansi.GraphemeWidth], as Lip
// Gloss uses.
func WithWidthMethod(method ansi.Method) Option {
	return func(c *config) { c.method = method }
}

// WithWheelStep sets how many rows, or columns sideways, a step of the mouse
// wheel scrolls: a viewport given [ViewportNode.OnScroll], and a component
// that reads [Context.WheelStep]. The default is [DefaultWheelStep], 3.
// Values below one use one. Many terminals send more than one step for a
// notch of the wheel.
func WithWheelStep(rows int) Option { return func(c *config) { c.wheel = max(rows, 1) } }

// WithColors sets the colors a cell without its own shows from the start, as
// [Root.SetColors] does.
func WithColors(fg, bg color.Color) Option {
	return func(c *config) { c.fg, c.bg = fg, bg }
}

// WithFPS sets the layout animation tick rate, defaulting to 60.
// Values below one use one frame per second.
func WithFPS(n int) Option { return func(c *config) { c.fps = max(n, 1) } }

// WithUnfocusedFPS sets the layout animation tick rate while the terminal is
// not focused, defaulting to 20, and never above [WithFPS]. Terminals report
// focus only while [tea.View] ReportFocus is set, as on the view from
// [Root.View]; until they do, the root counts the terminal as focused.
func WithUnfocusedFPS(n int) Option { return func(c *config) { c.unfocusedFPS = max(n, 1) } }

// WithClock sets the clock for layout animations and for telling double
// clicks apart, for tests. It must not be nil.
func WithClock(now func() time.Time) Option { return func(c *config) { c.now = now } }

// WithFocus lets clicks move the model's focus: a click focuses the
// innermost node under the pointer that f can focus, as [Focus.Next]
// would, before any handler for the click runs, so a handler can move the
// focus on from there. With tooltips on (see [WithTooltips]), a key press
// that moves the focus onto a node shows the node's tooltip. f also picks
// the terminal cursor: one given inside a focusable node f moves to is shown
// only while that node is focused (see [TextNode.Cursor]). f must stay where
// it is, as a field of a model used by pointer does.
func WithFocus(f *Focus) Option { return func(c *config) { c.focus = f } }

// WithTheme sets the theme components draw with, as [Root.SetTheme] does.
func WithTheme(t *style.Theme) Option { return func(c *config) { c.theme = t } }

// New returns a Root.
func New(opts ...Option) *Root {
	c := config{method: ansi.GraphemeWidth, fps: 60, unfocusedFPS: 20, now: time.Now, keyTimeout: time.Second}
	for _, opt := range opts {
		opt(&c)
	}
	r := &Root{
		r:         newRenderer(c.method),
		interval:  time.Second / time.Duration(c.fps),
		unfocused: time.Second / time.Duration(min(c.unfocusedFPS, c.fps)),
		now:       c.now,

		copyFlash:  !c.noFlash,
		clickDelay: !c.noClickDelay,
		clipboard:  c.clipboard,
		after:      tea.Tick,
		keys:       keyState{lookup: c.keymap, timeout: c.keyTimeout, focus: DefaultFocusKeyMap(), seqKeys: DefaultSequenceKeyMap(), hintDelay: -1},
	}
	if c.focusKeys != nil {
		r.keys.focus = *c.focusKeys
	}
	if c.seqKeys != nil {
		r.keys.seqKeys = *c.seqKeys
	}
	r.r.motion = motion.New(c.now)
	r.r.presence = newLayerPresences(c.now, c.method)
	r.r.screen = r.handlerFrame
	r.r.lastFrame = r.Frame
	r.r.wheel = c.wheel
	r.r.focus = c.focus
	r.r.selPaint.Style = textsel.NewStyle(cellStyle(c.selStyle), c.selStyled)
	r.r.rooted = true
	r.r.words.Chars = defaultWordChars
	if c.wordChars != nil {
		r.r.words.Chars = *c.wordChars
	}
	r.SetColors(c.fg, c.bg)
	r.SetTheme(c.theme)
	r.tip.configure(c.tips)
	if c.tipsOn {
		r.EnableTooltips(true)
	}
	return r
}

// Init asks the terminal for its default colors, which effects that blend
// colors use, unless they were set already, with [WithTheme] or [WithColors].
// Return it from the model's Init.
func (r *Root) Init() tea.Cmd {
	fg, bg := r.painted()
	if cmp.Or(r.fg, fg) != nil && cmp.Or(r.bg, bg) != nil {
		return nil
	}
	return tea.Batch(tea.RequestBackgroundColor, tea.RequestForegroundColor)
}

// Theme returns the theme components draw with, [style.Default] until one is
// set.
func (r *Root) Theme() *style.Theme { return r.r.theme.Theme() }

// SetTheme sets the theme components draw with, from the next frame on, as
// [Context.Theme] returns it to them. Every petal takes its styles from it,
// unless it's given others with its Styles or StylesFunc. Nil is
// [style.Default], the terminal's own 16 colors.
//
// A theme that paints its background sets the colors effects blend with,
// where [Root.SetColors] sets none, and those of the view from [Root.View].
func (r *Root) SetTheme(t *style.Theme) {
	if t == nil {
		t = style.Default()
	}
	r.r.theme = t.Scope
}

// painted returns the colors the theme paints the screen with, or nil for
// those it leaves to the terminal.
func (r *Root) painted() (fg, bg color.Color) {
	g := r.Theme().Palette().Background
	if !style.HasColor(g.Fill.Color) {
		return nil, nil
	}
	return g.Text.Color, g.Fill.Color
}

// Size returns the size of the window, as [Root.Update] last had it, or zero
// before then.
func (r *Root) Size() Size { return r.size }

// SetColors sets the colors a cell without its own shows, which effects that
// blend colors need for it: a dimmed backdrop, a fade, the mouse selection,
// and a tooltip's background. A theme that paints the screen gives them (see
// [Root.SetTheme]); a model that paints it in others, such as with the
// BackgroundColor and ForegroundColor of its [tea.View], sets them to the
// colors it paints, and again when they change.
//
// A nil color is the theme's, or where it has none, the terminal's own, as it
// reports it to [Root.Update]; until it does, or if it never does, light gray
// on black is used. A report never
// replaces a color set here, but it is kept, for when the color is set back
// to nil. While the screen is painted, the terminal reports the colors it is
// painted with, so a model that stops painting can ask it again, with
// [tea.RequestBackgroundColor] and [tea.RequestForegroundColor].
func (r *Root) SetColors(fg, bg color.Color) {
	r.fg, r.bg = fg, bg
}

// Update takes what the layout has to do with a message. Pass every message to
// it and return its command. To handle the window's size or the keys
// yourself, see [Root].
//
// It gives a key press to the key handlers of the layout, as [Root.Key] does,
// notes the window's size, for [Root.View], and what the terminal reports
// about itself: its default colors (see [Root.SetColors]) and focus. It
// schedules frames while layout animations run, fewer while the terminal is
// not focused (see [WithUnfocusedFPS]), and returns the commands of mouse
// handlers it runs. It runs them for mouse events that the OnMouse
// handler of [Root.View] did not see, such as when the view is built some
// other way, and runs [on.Hover] handlers as nodes move under the pointer or
// the window loses focus. It also ends the wait for the next key of a
// sequence (see [Root.Key]), and runs the bindings [Root.RunNext] asked
// for.
func (r *Root) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		cmd, _ := r.Key(msg)
		return cmd
	case tea.WindowSizeMsg:
		r.size = Size{W: msg.Width, H: msg.Height}
	case tea.BackgroundColorMsg:
		r.termBg = msg.Color
	case tea.ForegroundColorMsg:
		r.termFg = msg.Color
	case tea.FocusMsg:
		r.blurred = false
	case tea.BlurMsg:
		r.blurred = true
	}
	return r.update(msg)
}

// update does for msg what doesn't depend on what the message is, once Update
// or Key did the rest.
func (r *Root) update(msg tea.Msg) tea.Cmd {
	r.checkHeld()
	r.keyHint(msg)
	return tea.Batch(
		r.input(msg), r.tick(msg),
		r.scrollSelection(msg), r.selectionDone(msg), r.runHeldClick(msg), r.flashFrame(msg),
		r.takeHeldCmds(),
		r.tipUpdate(msg),
		r.keyTimeout(msg),
		r.runNext(msg),
	)
}

// tick returns the command for the next layout animation frame, if one is
// due.
func (r *Root) tick(msg tea.Msg) tea.Cmd {
	if tick, ok := msg.(layoutFrameMsg); ok {
		if tick.root != r {
			return nil
		}
		r.pending = false
		if !r.r.motion.Running() && !r.r.presence.running {
			return nil
		}
	}
	// With motion off, boxes reach their targets as they are laid out. A
	// frame follows any other message while a box could animate, or a layer
	// enter or exit, as the frame drawn for it may start one.
	if r.pending || (r.r.motion.Len() == 0 && !r.r.presence.armed()) || !anim.Animates() {
		return nil
	}
	r.pending = true
	d := r.interval
	if r.blurred {
		d = r.unfocused
	}
	return tea.Tick(d, func(time.Time) tea.Msg { return layoutFrameMsg{root: r} })
}

// Render lays out and draws c in a w×h frame and returns it as a string. A
// height of zero or less is c's natural height, for programs that do not use
// the whole screen. Nothing is drawn while the width is zero or less, as it is
// before Bubble Tea reports the window's size.
//
// A layout that lists [Root.Bindings] as it is laid out, such as help, is
// drawn again when they changed with the frame, so it lists them as this
// frame has them, rather than as the frame before did.
func (r *Root) Render(w, h int, c Child) string {
	r.keys.drawing, r.keys.read, r.keys.readOK = true, nil, false
	defer func() { r.keys.drawing = false }()
	out := r.draw(w, h, c)
	if r.keys.readOK && !reflect.DeepEqual(r.keys.read, r.bindings()) {
		r.keys.readOK = false
		out = r.draw(w, h, c)
	}
	return out
}

// draw lays out and draws c, as [Root.Render] does.
func (r *Root) draw(w, h int, c Child) string {
	if w <= 0 {
		c = nil
	}
	// A range an Editable made since the last frame is the selection.
	r.checkHeld()
	// The text copied last is drawn as selected, with the band sweeping
	// across it, until the band has crossed it or motion is turned off, or
	// over the range of an Editable, until that changes.
	shown := &r.sel
	r.r.flashT, r.r.heldFlashT = -1, -1
	if r.flash.ok {
		t := float64(r.now().Sub(r.flashAt)) / float64(flashFor)
		switch {
		case t >= 1 || !anim.Animates():
			r.flash = selection{}
		case r.flash.held:
			if h := r.heldAt(r.flash.key); h != nil && h.get() == r.flashRange {
				r.r.heldFlash, r.r.heldFlashT = r.flash.key, t
			} else {
				r.flash = selection{}
			}
		case !r.sel.ok:
			shown, r.r.flashT = &r.flash, t
		}
	}
	r.r.sel, r.r.dragged, r.r.selLost = *shown, r.mouse.drag, false
	fg, bg := r.painted()
	r.r.env.Fg = cmp.Or(r.fg, fg, r.termFg, canvas.DefaultEnv.Fg)
	r.r.env.Bg = cmp.Or(r.bg, bg, r.termBg, canvas.DefaultEnv.Bg)
	r.noteFocus()
	// A layer can start entering or exiting only on a frame another follows.
	r.r.presence.follow = r.pending
	// The frame is laid out from scratch, which forgets where the selection
	// is until it's painted: while it is, [Root.Selection] reports the
	// frame on screen's, as a [key.Handler.When] read from Layout asks.
	r.drawSel.text, r.drawSel.ok = r.shownSelection()
	r.drawSel.on = true
	out := r.r.render(w, h, c)
	r.drawSel.on = false
	// Where the selection starts and ends is found in the frame, and
	// followed from frame to frame by the text it is in, unless the text it
	// was in was set again.
	if r.r.selLost {
		*shown = selection{}
	} else {
		shown.anchor, shown.head, shown.headFirst = r.r.sel.anchor, r.r.sel.head, r.r.sel.headFirst
	}
	r.r.updateFrame()
	if testing.Testing() {
		checkIDs(r.r.entries)
		checkKeys(r.r.entries, r.r.keys)
	}
	return out
}

// View lays out and draws c to fill the window, whose size [Root.Update]
// noted, in the alternate screen, painted in the theme's colors, where it has
// some (see [Root.SetTheme]). It's short for this, for a model that wants
// another size, or less of it:
//
//	size := m.ui.Size()
//	v := m.ui.ViewSize(size.W, size.H, m.layout())
//	v.AltScreen = true
//	v.ForegroundColor, v.BackgroundColor = colors // the theme's
//	return v
//
// As with any view, set a field of the one returned to have it another way:
//
//	v := m.ui.View(m.layout())
//	v.AltScreen = false
//	v.WindowTitle = "inbox"
//	return v
func (r *Root) View(c Child) tea.View {
	v := r.ViewSize(r.size.W, r.size.H, c)
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = r.painted()
	return v
}

// ViewSize lays out and draws c in a w×h frame, and returns a view showing it,
// with the cursor of the [TextNode] that placed one, and an OnMouse handler
// that runs the mouse handlers of the nodes under the pointer in this
// frame, which is the one on screen when Bubble Tea calls it, or in the
// latest frame if that draws the same. It runs them on the event loop,
// before Update gets the event, so they can change the model, and returns
// their commands to run in the background.
//
// The view's MouseMode is the least the frame needs: all motion while a
// node follows the pointer with a hover style or [on.Hover], or has a
// tooltip that the pointer can open, and otherwise cell motion while a
// node takes clicks, the wheel, or drags, is selectable, or can be focused
// with a click (see [WithFocus]). Tooltips pinned open need nothing. Set the
// field on the view returned to ask for something else.
func (r *Root) ViewSize(w, h int, c Child) tea.View {
	content := r.Render(w, h, c)
	f := r.r.frame
	v := tea.NewView(content)
	v.OnMouse = func(msg tea.MouseMsg) tea.Cmd {
		// Bubble Tea routes the mouse with the last view it painted, and
		// may keep it over a newer one with the same content, whose
		// handlers and tooltips would then never be routed with. A frame
		// drawing something else may not be on screen yet.
		if content == r.r.out {
			return r.mouseEvent(r.r.frame, msg)
		}
		return r.mouseEvent(f, msg)
	}
	v.Cursor = f.cursor
	v.MouseMode = f.mouseMode(r.r.focus != nil)
	return v
}

// Frame returns the geometry of the last frame rendered, for moving focus
// with [Focus] and for finding where nodes are on screen.
func (r *Root) Frame() *Frame {
	return r.r.frame
}

// handlerFrame returns the frame whose handlers are running, or the last one
// drawn, for [Context.Frame].
func (r *Root) handlerFrame() *Frame {
	if r.mouse.routing != nil {
		return r.mouse.routing
	}
	return r.r.frame
}

// updateFrame makes the Frame for the frame just drawn, keeping the last one
// when nothing about it changed. Handlers are closures made by the latest
// View, so a frame with any is made again, sharing what did not change.
func (r *renderer) updateFrame() {
	f := r.frame
	same := f != nil && slices.Equal(f.entries, r.entries) && sameCursor(f.cursor, r.cursor) && sameTips(f.tips, r.tips)
	keyed := keyedOf(r.keys)
	if same && !hasHandlers(f.handlers) && !hasHandlers(r.handlers) && len(f.keyed) == 0 && len(keyed) == 0 {
		return
	}
	entries, tips, cursor := r.entries, r.tips, r.cursor
	if same {
		entries, tips, cursor = f.entries, f.tips, f.cursor
	} else {
		entries, tips = slices.Clone(entries), slices.Clone(tips)
	}
	handlers := slices.Clone(r.handlers)
	r.frame = &Frame{
		entries: entries, handlers: handlers, keys: slices.Clone(r.keys), keyed: keyed, tips: tips, cursor: cursor,
		needs: needsOf(entries, handlers, tips),
	}
}

func hasHandlers(handlers [][]on.Handler) bool {
	for _, h := range handlers {
		if len(h) > 0 {
			return true
		}
	}
	return false
}

func sameCursor(a, b *tea.Cursor) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

var renderers = sync.Pool{New: func() any { return newRenderer(ansi.GraphemeWidth) }}

// layouts are for [Solve] and [Debug], which end frames of their renderers'
// caches without drawing them. Apart from renderers, the frame a renderer
// drew last, which names canvases of its cache, outlives none of the frames
// its cache keeps them for, so the next frame is not taken for it.
var layouts = sync.Pool{New: func() any { return newRenderer(ansi.GraphemeWidth) }}

// Render lays out and draws c in a w×h frame and returns it as a string,
// for using a layout where a string is wanted. A w or h of zero or less is
// c's natural size on that axis. A model's View should use [Root] instead,
// which keeps more between frames. Render is stateless and draws animation
// targets immediately.
func Render(w, h int, c Child) string {
	r, _ := renderers.Get().(*renderer)
	defer renderers.Put(r)
	return r.render(w, h, c)
}

// Measure returns the size c takes in a w×h space: its natural size, cut
// to w×h, as a slot that sizes it to its content would give it. A w or h of
// zero or less is unbounded on that axis. A [Measurer] that falls back to
// another child can return its size, and a component can size children it
// is given. Like [Render], Measure is stateless.
func Measure(w, h int, c Child) Size {
	e, _ := engines.Get().(*engine)
	defer engines.Put(e)
	defer e.frameMemos.Retire()
	defer e.textMemos.Retire()
	s := e.measure(e.tree(c), space(w, h))
	e.cache.EndFrame(0) // it holds sizes, not cells: no frame to size it by
	return s
}

// engines are for [Measure], apart from renderers, so that measuring
// doesn't drop what a renderer keeps for its next frame.
var engines = sync.Pool{New: func() any {
	return &engine{method: ansi.GraphemeWidth, cache: canvas.NewCache(ansi.GraphemeWidth)}
}}

// Solve lays out c in a w×h frame without drawing it, and returns its
// geometry at animation targets. Solve is stateless; retained layout
// animations may draw intermediate rectangles. Components that need their
// target size in Update can use Solve there. Effects are not run, so a node a
// transition is moving, such as with [fx.Slide], is where it was laid out:
//
//	case tea.WindowSizeMsg:
//		m.width, m.height = msg.Width, msg.Height
//		if r, ok := bloom.Solve(m.width, m.height, m.layout()).Rect(paneReader); ok {
//			m.reader.SetWidth(r.Dx())
//			m.reader.SetHeight(r.Dy())
//		}
func Solve(w, h int, c Child) *Frame {
	r, _ := layouts.Get().(*renderer)
	defer layouts.Put(r)
	r.parse = false
	defer func() { r.parse = true }()
	r.paintTree(w, h, c)
	r.placeEntries()
	r.cache.EndFrame(w * h)
	return &Frame{
		entries: slices.Clone(r.entries), handlers: slices.Clone(r.handlers), keys: slices.Clone(r.keys), keyed: keyedOf(r.keys),
		cursor: r.cursor,
	}
}
