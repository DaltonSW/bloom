// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"slices"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/styled"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Bar is a line of hints of the bindings in effect, for a footer, a status
// bar or a dialog's border, each a click away from running. It reads them
// from the [bloom.Root] as it's laid out, so it follows the focus and every
// binding's [key.Handler.When], and a key rebound in the app's keymap. Make
// one with [NewBar]; it's a [bloom.Child] of its own.
//
// A bar is as wide as its hints, up to the width it's given: in a slot
// sized by its content, such as [bloom.Auto] or a box's edge, it takes only
// what it needs. Where they don't all fit, those of the lowest
// [key.Binding.Weight] are left out first, those dimmed before the rest,
// and the last before the first.
//
// It shows the bindings of a [key.Binding.Group] as one hint, of each one's
// key, such as "↑↓ move", and leaves [key.Binding.Secondary] ones to the
// [Overlay]. It lists them by [key.Binding.Order], lowest first, and those
// of the same in the order keys reach them.
//
// A bar ends with the binding of ID [Bar.More], help's toggle by default,
// where the bindings have it, such as from an [Overlay], and Annotate
// doesn't make it [key.Binding.Secondary] or [key.Binding.Hidden]: it then
// reads "more" while hints are left out, and lists them in its tooltip.
// Without one, the bar ends with [BarStyles.MoreMark] in their place.
type Bar struct {
	id       bloom.ID
	root     *bloom.Root
	styles   styled.Styles[BarStyles]
	look     Look
	annotate func(*Hint)
	more     string
}

// NewBar returns a bar of the bindings of root, the program's, with the
// default styles.
func NewBar(root *bloom.Root) *Bar {
	m := &Bar{
		id:   bloom.NewID("hints"),
		root: root,
		more: DefaultKeyMap().Toggle.ID,
	}
	m.styles = styled.New(func(sc style.Scope) BarStyles { return BarStylesFor(sc, m.look) })
	return m
}

// ID returns the ID of the bar's node.
func (m *Bar) ID() bloom.ID { return m.id }

// SetID sets the ID of the bar's node, in place of the one [NewBar] made.
func (m *Bar) SetID(id bloom.ID) *Bar { m.id = id; return m }

// Look sets how the hints are set apart: [Dots] unless it's set.
func (m *Bar) Look(l Look) *Bar { m.look = l; m.styles.Reset(); return m }

// Styles sets how the bar looks, whatever the theme, in place of those of its
// [Bar.Look].
func (m *Bar) Styles(s BarStyles) *Bar { m.styles.Set(s); return m }

// StylesFunc sets fn to give the styles each time the bar is drawn, for the
// theme and the layer it's drawn on (see [bloom.Context.Theme]), in place of
// those of its [Bar.Look]. It runs each time, so styles that are slow to make
// are best kept until what they're made from changes.
func (m *Bar) StylesFunc(fn func(sc style.Scope) BarStyles) *Bar {
	m.styles.Func(fn)
	return m
}

func (m *Bar) st() BarStyles { return m.styles.Get() }

// Annotate sets fn to fill in each hint as it's listed, as the bindings
// don't say themselves, such as whether its action can run:
//
//	bar.Annotate(func(h *help.Hint) {
//		switch h.ID {
//		case "files.delete":
//			h.Status, h.Why = feedback.Denied, "needs write access"
//		case "files.rename":
//			h.Secondary = m.readOnly // in the overlay only, while read-only
//		}
//	})
//
// It can change what a hint shows, too: [key.Binding.Help], the key as
// shown, the label, and the [key.Binding.Group], Secondary, Order and
// Weight the keymap gave it. Setting [key.Binding.Hidden] leaves it out.
// It's called as the bar is laid out, so it should be quick. Give an
// [Overlay] the same, so the two agree.
func (m *Bar) Annotate(fn func(h *Hint)) *Bar { m.annotate = fn; return m }

// More sets the ID of the binding the bar ends with, help's toggle by
// default, such as an app's own binding that opens its help.
func (m *Bar) More(id string) *Bar { m.more = id; return m }

// Hints returns the hints the bar shows, from the bindings in effect,
// annotated, by [key.Binding.Order], then in the order keys reach them, but
// for the one it ends with, such as for a footer of the app's own.
func (m *Bar) Hints() []Hint {
	out, _, _ := m.hints()
	return out
}

// hints returns the hints the bar shows, and the binding it ends with, as
// the bindings have it, and whether they have it.
func (m *Bar) hints() (hints []Hint, more key.Binding, ok bool) {
	st := m.st()
	for _, s := range m.root.Bindings() {
		groups := map[string]int{} // the index in hints of each group's hint
		for _, b := range s.Bindings {
			if !b.Active {
				continue
			}
			h, listed := HintOf(b, s.ID, m.annotate)
			if !listed || h.Secondary {
				continue
			}
			if b.ID == m.more {
				if !ok {
					more, ok = h.Binding, true
				}
				continue
			}
			switch i, in := groups[h.Group]; {
			case h.Group == "":
				hints = append(hints, h)
			case in:
				hints[i].join(h, st.KeyJoin)
			default:
				groups[h.Group] = len(hints)
				g := h
				g.Label, g.Members = h.Group, nil
				g.join(h, st.KeyJoin)
				hints = append(hints, g)
			}
		}
	}
	byOrder(hints)
	return hints, more, ok
}

// byOrder sorts hints by their [key.Binding.Order], lowest first, keeping
// the order keys reach those of the same.
func byOrder(hints []Hint) {
	slices.SortStableFunc(hints, func(a, b Hint) int { return a.Order - b.Order })
}

// join adds m to g, the hint of its group: g takes the keys of each of its
// members, split by sep but where each is an arrow, as in "↑↓", the highest
// weight of them, and the lowest order.
func (g *Hint) join(m Hint, sep string) {
	m.Members = nil
	g.Members = append(g.Members, m)
	g.Weight = max(g.Weight, m.Weight)
	if len(g.Members) > 1 {
		g.Order = min(g.Order, m.Order)
	}
	keys, sep := groupKeys(g.Members, sep)
	g.Help = strings.Join(keys, sep)
}

// groupKeys returns how a hint of a group shows the keys of its members,
// and what goes between them: sep, but where each is an arrow, as in "↑↓",
// which read apart without one.
func groupKeys(members []Hint, sep string) (keys []string, between string) {
	keys = make([]string, len(members))
	arrows := true
	for i := range members {
		keys[i] = memberKey(members[i].Binding)
		switch keys[i] {
		case "←", "↑", "→", "↓":
		default:
			arrows = false
		}
	}
	if arrows {
		return keys, ""
	}
	return keys, sep
}

// memberKey is how a hint of a group shows b's key: as help shows it alone,
// but the first of the keys its [key.Binding.Help] names, such as "↑" of
// "↑/k", as the others would read as more of the group.
func memberKey(b key.Binding) string {
	if b.Help == "" {
		return b.Glyph()
	}
	if first, rest, ok := strings.Cut(b.Help, "/"); ok && first != "" && rest != "" {
		return first
	}
	return b.Help
}

// run returns a function that runs the binding with id, for a hint's
// click.
func (m *Bar) run(id string) func() tea.Cmd {
	return func() tea.Cmd {
		cmd, _ := m.root.Run(id)
		return cmd
	}
}

// barItem is a hint as the bar draws it.
type barItem struct {
	h    Hint
	text string // its key and label, drawn
	w    int    // its width, as a segment where it is one
	// keys are the parts of text of a group's hint, its members' keys each
	// a part of its own, which a click runs, with run the ID of the binding
	// it runs, or "".
	keys []itemPart
}

// itemPart is a part of a hint of a group.
type itemPart struct {
	text, run string
}

// Layout implements [bloom.Child].
func (m *Bar) Layout(ctx bloom.Context) bloom.Child {
	st := m.styles.In(ctx)
	hints, end, ok := m.hints()

	items := make([]barItem, len(hints))
	for i, h := range hints {
		items[i] = st.item(h)
	}
	var more barItem
	if ok {
		more = st.item(Hint{Binding: end, Active: true})
	}
	var dropped []Hint
	if width := ctx.Width() - st.Bar.GetHorizontalFrameSize(); st.total(items, more) > width {
		more = st.moreItem(end, ok)
		items, dropped = st.drop(items, more, width)
	}

	parts := make([]bloom.Child, 0, 2*len(items)+1)
	for i, it := range items {
		if i > 0 && st.Sep != "" {
			parts = append(parts, bloom.Text(st.SepStyle.Render(st.Sep)))
		}
		parts = append(parts, st.node(it, m.run(it.h.ID), m.run))
	}
	if more.w > 0 {
		if len(items) > 0 && st.Sep != "" {
			parts = append(parts, bloom.Text(st.SepStyle.Render(st.Sep)))
		}
		var click func() tea.Cmd
		if ok {
			click = m.run(end.ID)
		}
		node := st.node(more, click, m.run)
		if len(dropped) > 0 {
			node = node.Tooltip(moreTip(dropped, end, ok))
		}
		parts = append(parts, node)
	}
	return bloom.Box(st.Bar, bloom.Row(parts...)).ID(m.id)
}

// total is how wide items are, split by the separator, with more after
// them, unless it's empty.
func (st *BarStyles) total(items []barItem, more barItem) int {
	sep := ansi.StringWidth(st.Sep)
	w := 0
	for _, it := range items {
		w += it.w + sep
	}
	if more.w == 0 {
		return max(w-sep, 0)
	}
	return w + more.w
}

// drop leaves items out until the rest fit in width, with more after them:
// the lowest weight first, the dimmed of those first, and of those the
// last first. It returns those kept, in order, and the hints left out.
func (st *BarStyles) drop(items []barItem, more barItem, width int) (kept []barItem, dropped []Hint) {
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		ha, hb := &items[a].h, &items[b].h
		if ha.Weight != hb.Weight {
			return ha.Weight - hb.Weight
		}
		if da, db := st.Hints.Mark(ha.Status).Dim, st.Hints.Mark(hb.Status).Dim; da != db {
			if da {
				return -1
			}
			return 1
		}
		return b - a
	})
	sep := ansi.StringWidth(st.Sep)
	total := st.total(items, more)
	gone := make([]bool, len(items))
	for _, i := range order {
		if total <= width {
			break
		}
		gone[i] = true
		total -= items[i].w + sep
	}
	kept = make([]barItem, 0, len(items))
	for i, it := range items {
		if gone[i] {
			dropped = append(dropped, it.h)
		} else {
			kept = append(kept, it)
		}
	}
	return kept, dropped
}

// item returns h drawn as a hint of the bar.
func (st *BarStyles) item(h Hint) barItem {
	fs := &st.Hints
	mk := fs.Mark(h.Status)
	it := barItem{h: h}
	add := func(text, run string) {
		it.text += text
		if len(h.Members) > 1 && text != "" {
			it.keys = append(it.keys, itemPart{text: text, run: run})
		}
	}
	if mk.Prefix != "" {
		add(mk.PrefixStyle.Render(mk.Prefix), "")
	}
	keyed := false
	if len(h.Members) > 1 {
		keys, sep := groupKeys(h.Members, st.KeyJoin)
		for i, m := range h.Members {
			if i > 0 && sep != "" {
				add(st.SepStyle.Render(sep), "")
			}
			b := m.Binding
			b.Help = keys[i]
			add(fs.Key(b, m.Status), m.ID)
		}
		keyed = true
	} else if k := fs.Key(h.Binding, h.Status); k != "" {
		add(k, "")
		keyed = true
	}
	if keyed && h.Label != "" {
		add(fs.Gap, "")
	}
	label := fs.Label
	if mk.Dim {
		label = fs.LabelDim
	}
	add(label.Render(h.Label), "")
	it.w = ansi.StringWidth(it.text)
	if st.segmented() {
		it.w += st.Segment.GetHorizontalFrameSize() + 2 + ansi.StringWidth(st.Arrow)
	}
	return it
}

// moreItem returns the hint of end, the binding the bar ends with, while
// some hints are left out, or, without it, the mark that says so.
func (st *BarStyles) moreItem(end key.Binding, ok bool) barItem {
	if !ok {
		return barItem{text: st.SepStyle.Render(st.MoreMark), w: ansi.StringWidth(st.MoreMark)}
	}
	end.Label = st.More
	return st.item(Hint{Binding: end, Active: true})
}

// segmented reports whether hints are drawn as segments.
func (st *BarStyles) segmented() bool { return style.HasColor(st.Segment.GetBackground()) }

// node returns it as a node of the bar, which click runs, if it isn't nil,
// with a tooltip saying why it can't run, or may not. Of a group's hint,
// each key runs its own binding instead.
func (st *BarStyles) node(it barItem, click func() tea.Cmd, run func(id string) func() tea.Cmd) bloom.BoxNode {
	var text bloom.Child = bloom.Text(it.text).NoWrap()
	if len(it.keys) > 0 {
		parts := make([]bloom.Child, len(it.keys))
		for i, p := range it.keys {
			part := bloom.Text(p.text).NoWrap()
			if p.run == "" {
				parts[i] = part
				continue
			}
			parts[i] = clickable(bloom.Box(lipgloss.NewStyle(), part).HoverStyle(st.Hover), run(p.run))
		}
		text, click = bloom.Row(parts...), nil
	}
	if st.segmented() {
		seg := bloom.Box(st.Segment.Padding(0, 1), text)
		if click != nil {
			seg = seg.HoverStyle(st.Hover.Padding(0, 1))
		}
		arrow := lipgloss.NewStyle().Foreground(st.Segment.GetBackground())
		node := bloom.Box(lipgloss.NewStyle(), bloom.Row(seg, bloom.Text(arrow.Render(st.Arrow))))
		return clickable(node.Tooltip(feedback.Tip(it.h.Status, it.h.Why)), click)
	}
	node := bloom.Box(lipgloss.NewStyle(), text).Tooltip(feedback.Tip(it.h.Status, it.h.Why))
	if click != nil {
		// The fill under the pointer is the box's, which the hint's own
		// styles draw over.
		node = node.HoverStyle(st.Hover)
	}
	return clickable(node, click)
}

// clickable returns node running click when clicked, if it isn't nil.
func clickable(node bloom.BoxNode, click func() tea.Cmd) bloom.BoxNode {
	if click == nil {
		return node
	}
	return node.On(on.Click(click))
}

// moreTip is the tooltip of the bar's last hint, listing the hints left
// out.
func moreTip(dropped []Hint, end key.Binding, ok bool) string {
	var sb strings.Builder
	sb.WriteString("Also ")
	for i, h := range dropped {
		if i > 0 {
			sb.WriteString(", ")
		}
		if k := h.Glyph(); k != "" {
			sb.WriteString(k + " ")
		}
		sb.WriteString(h.Label)
	}
	if ok {
		sb.WriteString(". " + end.Glyph() + " " + end.Label)
	}
	return sb.String()
}
