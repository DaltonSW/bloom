// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"cmp"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/input"
	"bloomfx.dev/petals/internal/match"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Overlay is every key in effect, over the screen, in columns by scope,
// with a filter that finds a key by its label or by the key itself, and
// runs it. Make one with [NewOverlay], and put it over the app's layout
// with [Overlay.Attach]:
//
//	m.keys = help.NewOverlay(m.ui)
//	...
//	return m.keys.Attach(page) // ? opens it, wherever the focus is
//
// It reads the bindings from the [bloom.Root] as it opens, and lists them
// as they were then: it's modal, so the bindings under it don't reach keys
// while it's open. A row it runs, from a click or [KeyMap] Run, runs once
// it has closed, in the frame drawn without it, with [bloom.Root.RunNext].
type Overlay struct {
	id       bloom.ID
	root     *bloom.Root
	styles   styled.Styles[OverlayStyles]
	keys     key.Keys[KeyMap]
	annotate func(*Hint)
	name     func(bloom.KeyScope) string

	open   bool
	snap   []bloom.KeyScope // the bindings as the overlay opened
	filter *input.Text
	offset int // how far the overlay is scrolled
	wheel  int // rows a step of the wheel scrolls; 0 for the Root's
}

// NewOverlay returns an overlay of the bindings of root, the program's,
// closed, with the default styles and keys.
func NewOverlay(root *bloom.Root) *Overlay {
	m := &Overlay{
		id:   bloom.NewID("help"),
		root: root,
		keys: key.NewKeys(DefaultKeyMap()),
	}
	m.styles = styled.New(DefaultOverlayStyles)
	m.filter = input.NewText().SetID(m.id.Sub("filter")).Clearable(true).
		StylesFunc(func(style.Scope) input.Styles { return m.st().Filter }).
		OnChange(func(input.ChangeMsg) tea.Cmd { m.offset = 0; return nil })
	m.syncFilter()
	return m
}

// ID returns the ID of the overlay's layer.
func (m *Overlay) ID() bloom.ID { return m.id }

// SetID sets the ID of the overlay's layer, from which the IDs of its parts
// are made, in place of the one [NewOverlay] made.
func (m *Overlay) SetID(id bloom.ID) *Overlay {
	m.id = id
	m.filter.SetID(id.Sub("filter"))
	return m
}

// Styles sets how the overlay looks, whatever the theme, in place of
// [DefaultOverlayStyles].
func (m *Overlay) Styles(s OverlayStyles) *Overlay { m.styles.Set(s); return m }

// StylesFunc sets fn to give the styles each time the overlay is drawn, for
// the theme it's drawn with, in place of [DefaultOverlayStyles]. It runs each
// time, so styles that are slow to make are best kept until what they're made
// from changes.
func (m *Overlay) StylesFunc(fn func(sc style.Scope) OverlayStyles) *Overlay {
	m.styles.Func(fn)
	return m
}

func (m *Overlay) st() OverlayStyles { return m.styles.On(m.root.Theme().Scope) }

// KeyMap sets the overlay's keys.
func (m *Overlay) KeyMap(km KeyMap) *Overlay {
	m.keys.Set(km)
	m.syncFilter()
	return m
}

// Rebind has the overlay take its keys from lk, such as the user's keymap,
// by their IDs.
func (m *Overlay) Rebind(lk key.Lookup) *Overlay {
	m.keys.Use(lk)
	m.filter.Rebind(lk)
	m.syncFilter()
	return m
}

// km returns the overlay's keys in effect.
func (m *Overlay) km() *KeyMap {
	if m.keys.Sync() {
		m.syncFilter()
	}
	return m.keys.Get()
}

// syncFilter gives the filter the keys it takes from the overlay: enter
// runs the first match, in place of submitting it, and the toggle closes
// the overlay while it's empty. Its editing keys go without saying, so a
// [Bar] leaves them out.
func (m *Overlay) syncFilter() {
	km := m.keys.Get()
	fk := input.DefaultTextKeyMap()
	fk.Submit = fk.Submit.WithDisabled(true)
	keep := fk.Clear.ID
	key.Each(&fk, func(b *key.Binding) {
		if b.ID != keep {
			*b = b.WithHidden()
		}
	})
	empty := func() bool { return strings.TrimSpace(m.filter.Value()) == "" }
	m.filter.KeyMap(fk).
		Intercept(key.Do(km.Toggle, m.Close).When(empty)).
		Keys(key.Do(km.Run, m.runFirst).When(func() bool { return !empty() }))
}

// Annotate sets fn to fill in each hint as it's listed, as the bindings
// don't say themselves, such as whether its action can run (see
// [Bar.Annotate]). Give a [Bar] the same, so the two agree. The overlay
// shows every hint, [key.Binding.Secondary] or not.
func (m *Overlay) Annotate(fn func(h *Hint)) *Overlay { m.annotate = fn; return m }

// WheelStep sets how many rows a step of the mouse wheel scrolls the
// overlay, while its keys don't fit. Zero or less, the default, uses the
// Root's [bloom.WithWheelStep], 3 unless set.
func (m *Overlay) WheelStep(rows int) *Overlay { m.wheel = max(rows, 0); return m }

// ScopeName sets fn to name each scope of the overlay, above its keys,
// given its bindings but for the overlay's own. By default, and where fn
// returns "", a scope is named for its first binding's ID, up to its first
// dot, such as "Files" for "files.up".
func (m *Overlay) ScopeName(fn func(s bloom.KeyScope) string) *Overlay { m.name = fn; return m }

// scopeName returns what the overlay calls s.
func (m *Overlay) scopeName(s bloom.KeyScope) string {
	if m.name != nil {
		if name := m.name(s); name != "" {
			return name
		}
	}
	return scopeName(s)
}

// group is a scope's hints, as the overlay lists them.
type group struct {
	name  string
	hints []Hint
}

// groups returns the overlay's hints of scopes, by scope. The overlay's own
// keys, such as its toggle on the node Attach wraps, join the scope before
// theirs, the innermost, as the app's own help.
func (m *Overlay) groups(scopes []bloom.KeyScope) []group {
	own := map[string]bool{}
	for _, b := range key.All(m.km()) {
		own[b.ID] = true
	}
	var out []group
	var carry []Hint // own keys with no scope before theirs yet
	for _, s := range scopes {
		var hs, mine []Hint
		rest := make([]bloom.KeyBinding, 0, len(s.Bindings))
		for _, b := range s.Bindings {
			h, ok := HintOf(b, s.ID, m.annotate)
			switch {
			case !ok:
			case own[b.ID]:
				mine = append(mine, h)
			default:
				hs = append(hs, h)
				rest = append(rest, b)
			}
		}
		if n := len(out); n > 0 {
			out[n-1].hints = append(out[n-1].hints, mine...)
		} else {
			carry = append(carry, mine...)
		}
		if len(hs) > 0 {
			s.Bindings = rest
			out = append(out, group{name: m.scopeName(s), hints: append(hs, carry...)})
			carry = nil
		}
	}
	if len(carry) > 0 {
		out = append(out, group{name: m.scopeName(bloom.KeyScope{Bindings: []bloom.KeyBinding{carry[0].KeyBinding}}), hints: carry})
	}
	for i := range out {
		byOrder(out[i].hints)
	}
	return out
}

// IsOpen reports whether the overlay is open.
func (m *Overlay) IsOpen() bool { return m.open }

// Open opens the overlay, listing the bindings in effect in the frame on
// screen, as they are as it opens, with the filter empty. It does nothing
// to an overlay already open.
func (m *Overlay) Open() tea.Cmd {
	if m.open {
		return nil
	}
	m.open, m.offset = true, 0
	m.snap = m.root.Bindings()
	m.filter.SetValue("").Placeholder(m.st().Placeholder)
	return m.filter.Focus()
}

// Close closes the overlay.
func (m *Overlay) Close() tea.Cmd {
	m.open, m.snap = false, nil
	return nil
}

// Toggle opens the overlay, or closes it if it's open.
func (m *Overlay) Toggle() tea.Cmd {
	if m.open {
		return m.Close()
	}
	return m.Open()
}

// Handlers returns the overlay's [KeyMap] Toggle, which opens it, for a
// node of the app's, where [Overlay.Attach] doesn't fit: the app's
// outermost, so it works wherever the focus is.
func (m *Overlay) Handlers() []key.Handler {
	return []key.Handler{key.Do(m.km().Toggle, m.Toggle)}
}

// Attach returns page with the overlay over it while it's open, and its
// [KeyMap] Toggle, which opens it from anywhere in page. Wrap the app's
// whole layout, its own layers too, so the overlay goes over them:
//
//	return m.keys.Attach(bloom.Overlay(page, dialogs...))
func (m *Overlay) Attach(page bloom.Child) bloom.Child {
	return bloom.LayoutFunc(func(bloom.Context) bloom.Child {
		var layers []bloom.LayerNode
		if m.open {
			layers = append(layers, m.Layer())
		}
		return bloom.Overlay(page, layers...).Keys(m.Handlers()...)
	})
}

// Update gives the overlay's filter text the terminal pastes, given f, the
// frame on screen, while it's open, and reports whether it used msg. Pass
// it every message for pasting to work; nothing else needs it.
func (m *Overlay) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	if m.open {
		return m.filter.Update(msg, f)
	}
	return nil, false
}

// runLater closes the overlay and runs the binding with id from the frame
// drawn without it.
func (m *Overlay) runLater(id string) tea.Cmd {
	m.Close()
	return m.root.RunNext(id)
}

// runFirst runs the hint the filter's text picks out (see [Overlay.first]).
func (m *Overlay) runFirst() tea.Cmd {
	if !m.open {
		return on.Pass
	}
	if id := m.first(m.groups(m.snap), strings.TrimSpace(m.filter.Value())); id != "" {
		return m.runLater(id)
	}
	return nil
}

// first returns the ID of the hint of groups that [KeyMap] Run runs for
// the query q: the first whose key is q, or else the first whose label
// matches it, of those that work now. It's "" for none, or for no query.
func (m *Overlay) first(groups []group, q string) string {
	if q == "" {
		return ""
	}
	var byLabel string
	for _, g := range groups {
		for _, h := range g.hints {
			if !h.Active {
				continue
			}
			if keyIs(h, q) {
				return h.ID
			}
			if _, _, ok := match.Contains(q)(h.Label, nil); ok && byLabel == "" {
				byLabel = h.ID
			}
		}
	}
	return byLabel
}

// keyIs reports whether one of h's keys is q, as written or as help shows
// it.
func keyIs(h Hint, q string) bool {
	for _, k := range h.Keys {
		if k == q || key.Format(k) == q {
			return true
		}
	}
	return h.Help != "" && h.Help == q
}

// matches reports whether h matches the query q, by its label, appending
// where in its label to pos, or by one of its keys.
func matches(h Hint, q string, pos []int) ([]int, bool) {
	if q == "" {
		return pos, true
	}
	if _, out, ok := match.Contains(q)(h.Label, pos); ok {
		return out, true
	}
	return pos, keyIs(h, q)
}

// Layer returns the overlay's layer, for an app that places it itself,
// where [Overlay.Attach] doesn't fit, while it's open, with its toggle from
// [Overlay.Handlers]. Each row is a click away from running, as is the
// first match from [KeyMap] Run. It's modal, so keys and clicks stop at it,
// but for [key.Binding.Priority] bindings, and a click outside it closes
// it.
//
//	var layers []bloom.LayerNode
//	if m.keys.IsOpen() {
//		layers = append(layers, m.keys.Layer())
//	}
//	return bloom.Overlay(page, layers...).Keys(m.keys.Handlers()...)
func (m *Overlay) Layer() bloom.LayerNode {
	st := m.st()
	km := m.km()
	// The toggle closes it too, for a key the filter doesn't type, such as
	// f1; it types ?.
	l := bloom.Layer(bloom.LayoutFunc(m.overlay)).ID(m.id).Modal().Margin(2).
		On(on.ClickOutside(m.Close)).
		Keys(key.Do(km.Close, m.Close), key.Do(km.Toggle, m.Close))
	if len(st.Backdrop) > 0 {
		l = l.Backdrop(st.Backdrop...)
	}
	if st.Open.Enabled() {
		l = l.Enter(st.Open.Options(), fx.Fade{})
	}
	if st.Close.Enabled() {
		l = l.Exit(st.Close.Options(), fx.Fade{})
	}
	return l
}

// overlayCol is a scope's column of the overlay.
type overlayCol struct {
	node bloom.Child
	w, h int
}

// colGap is the cells between the overlay's columns, and the rows between
// its bands of them.
const colGap = 3

// overlay lays out the overlay's box in the space ctx gives it.
func (m *Overlay) overlay(ctx bloom.Context) bloom.Child {
	all := m.st()
	st := &all
	km := m.km()
	q := strings.TrimSpace(m.filter.Value())

	box := st.Box
	inner := max(ctx.Width()-box.GetHorizontalFrameSize(), 1)

	groups := m.groups(m.snap)
	target := m.first(groups, q)
	columns := func(q string) []overlayCol {
		var cols []overlayCol
		for _, g := range groups {
			if c, ok := m.column(st, g, q, target, inner); ok {
				cols = append(cols, c)
			}
		}
		return cols
	}
	cols := columns(q)
	bands, w, total := pack(cols, inner)
	if len(cols) == 0 {
		bands = append(bands, bloom.Fixed(1, bloom.Text("No keys match").Style(st.Empty)))
		w, total = ansi.StringWidth("No keys match"), 1
	}
	// The box keeps the size of every key listed, so it holds still as the
	// filter narrows them.
	if q != "" {
		_, aw, atotal := pack(columns(""), inner)
		w, total = max(w, aw), max(total, atotal)
	}
	w = min(w, inner)

	view := min(total, max(ctx.Height()-box.GetVerticalFrameSize(), 1))
	maxOff := max(total-view, 0)
	off := min(m.offset, maxOff)
	scroll := func(by int) func() tea.Cmd {
		return func() tea.Cmd {
			m.offset = max(min(off+by, maxOff), 0)
			return nil
		}
	}
	page := max(view-1, 1)
	step := cmp.Or(m.wheel, ctx.WheelStep())

	edge := lipgloss.NewStyle()
	if bg := box.GetBorderTopBackground(); style.HasColor(bg) {
		edge = edge.Background(bg)
	}
	title := bloom.Text(" " + st.Title + " ").Style(st.TitleStyle.Inherit(edge)).NoWrap()
	filter := bloom.Row(bloom.Text(" ").Style(edge), bloom.Fixed(min(24, max(w/2, 8)), m.filter), bloom.Text(" ").Style(edge))
	scrollID := m.id.Sub("scroll")

	content := bloom.Column(bloom.Fixed(view, bloom.Row(bloom.Fixed(w, bloom.Scroll(bloom.Column(bands...), off).ID(scrollID)))))
	return bloom.Box(box, content).
		Edge(bloom.Top, bloom.Start, title).
		Edge(bloom.Top, bloom.End, filter).
		Edge(bloom.Right, bloom.Stretch, bloom.ScrollbarOf(scrollID).Style(st.Scrollbar).HoverStyle(st.ScrollbarHover).OnScroll(func(o int) tea.Cmd {
			m.offset = max(min(o, maxOff), 0)
			return nil
		})).
		On(on.Scroll(func(_, dy int) tea.Cmd { return scroll(dy * step)() })).
		Keys(
			// Scrolling goes without saying, so a bar leaves it out.
			key.Do(km.Up.WithHidden(), scroll(-1)),
			key.Do(km.Down.WithHidden(), scroll(1)),
			key.Do(km.PageUp.WithHidden(), scroll(-page)),
			key.Do(km.PageDown.WithHidden(), scroll(page)),
		)
}

// pack places cols side by side while they fit in width, in bands, a band
// under another, returning the bands, and how wide and tall they are.
func pack(cols []overlayCol, width int) (bands []bloom.Child, w, total int) {
	for i := 0; i < len(cols); {
		j, bw, h := i, 0, 0
		for j < len(cols) && (j == i || bw+colGap+cols[j].w <= width) {
			if j > i {
				bw += colGap
			}
			bw += cols[j].w
			h = max(h, cols[j].h)
			j++
		}
		row := make([]bloom.Child, 0, j-i)
		for _, c := range cols[i:j] {
			row = append(row, bloom.Fixed(min(c.w, width), c.node))
		}
		if len(bands) > 0 {
			bands = append(bands, bloom.Fixed(1, nil))
			total++
		}
		bands = append(bands, bloom.Fixed(h, bloom.Row(row...).Gap(colGap)))
		total += h
		w = max(w, min(bw, width))
		i = j
	}
	return bands, w, total
}

// column returns g's column of the overlay, its hints those that match q,
// with that of ID target marked as what [KeyMap] Run runs, at most width
// cells wide, and whether any did.
func (m *Overlay) column(st *OverlayStyles, g group, q, target string, width int) (overlayCol, bool) {
	fs := &st.Hints
	type row struct {
		h        Hint
		key      string
		pos      []int
		keyW, lw int
	}
	rows := make([]row, 0, len(g.hints))
	keyW, labelW := 0, ansi.StringWidth(g.name)
	for _, h := range g.hints {
		pos, ok := matches(h, q, nil)
		if !ok {
			continue
		}
		r := row{h: h, pos: pos}
		mk := fs.Mark(h.Status)
		if mk.Prefix != "" {
			r.key = mk.PrefixStyle.Render(mk.Prefix)
		}
		r.key += fs.Key(h.Binding, h.Status)
		r.keyW, r.lw = ansi.StringWidth(r.key), ansi.StringWidth(h.Label)
		keyW, labelW = max(keyW, r.keyW), max(labelW, r.lw)
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return overlayCol{}, false
	}

	const gap = 2
	w := min(max(keyW+gap+labelW, ansi.StringWidth(g.name)), width)
	nodes := make([]bloom.Child, 0, len(rows)+1)
	nodes = append(nodes, bloom.Fixed(1, bloom.Text(g.name).Style(st.Header).Truncate()))
	for _, r := range rows {
		label := fs.Label
		if fs.Mark(r.h.Status).Dim {
			label = fs.LabelDim
		}
		text := match.Highlight(r.h.Label, r.pos, label, label.Inherit(st.Match))
		line := bloom.Row(
			bloom.Fixed(keyW+gap, bloom.Text(r.key).NoWrap()),
			bloom.Fill(bloom.Text(text).Truncate()),
		)
		box := lipgloss.NewStyle()
		if r.h.ID == target {
			box = st.Target
		}
		node := bloom.Box(box, line).Tooltip(feedback.Tip(r.h.Status, r.h.Why))
		if r.h.Active {
			node = node.HoverStyle(st.Hover).On(on.Click(func() tea.Cmd { return m.runLater(r.h.ID) }))
		}
		nodes = append(nodes, bloom.Fixed(1, node))
	}
	return overlayCol{node: bloom.Column(nodes...), w: w, h: len(nodes)}, true
}
