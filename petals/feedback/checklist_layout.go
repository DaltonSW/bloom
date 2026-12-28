// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"bloomfx.dev/petals/internal/drawfocus"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// drawing is what each row of a checklist is drawn with, as it's laid out.
type drawing struct {
	st      ChecklistStyles
	level   anim.MotionLevel
	now     time.Time
	markW   int // the widest of the marks and the spin
	indentW int
	focused bool
	cur     int
	lasts   time.Duration // until what's drawn changes, or 0 for not on its own
}

// changesIn notes that what's drawn changes in d.
func (d *drawing) changesIn(lasts time.Duration) {
	if lasts > 0 && (d.lasts == 0 || lasts < d.lasts) {
		d.lasts = lasts
	}
}

// Layout implements [bloom.Child]: the title, if it has one, and where the
// whole of it stands, then a row for each step that shows, under it what it
// printed, and its sub-steps, each a line cut with "…" where it doesn't
// fit, its whole text in its tooltip; in a box, for one with a box's
// styles. It's as tall as its rows, and as wide as it's given. It changes
// no step; the handlers it makes do, when they run.
func (c *Checklist) Layout(ctx bloom.Context) bloom.Child {
	st := c.styles.In(ctx)
	d := drawing{
		st:      st,
		level:   motion(st.Spinner.Motion),
		now:     c.now(),
		indentW: ansi.StringWidth(st.Indent),
		focused: drawfocus.Shown(ctx, c.Focused(), c.focus),
		cur:     -1,
	}
	d.markW = max(st.Spinner.Spin.Width(), ansi.StringWidth(st.Spinner.Still), ansi.StringWidth(st.Pending.Glyph),
		ansi.StringWidth(st.Done.Glyph), ansi.StringWidth(st.Warned.Glyph), ansi.StringWidth(st.Failed.Glyph),
		ansi.StringWidth(st.Skipped.Glyph))
	if d.focused {
		d.cur = c.cur()
	}
	// For the keys that scroll what a step printed, from where it shows.
	c.frame = ctx.Frame

	rows := make([]bloom.Child, 0, len(c.steps)+2)
	if c.title != "" && !st.boxed() {
		rows = append(rows, bloom.Fixed(1, bloom.Row(
			bloom.Fill(bloom.Text(st.Title.Render(c.title)).Truncate()),
			bloom.Auto(c.summary(&st)),
		).Gap(st.Gap)))
	}
	for i := 0; i < len(c.steps); {
		rows = append(rows, c.row(&d, i))
		if !c.opened(i) {
			i = c.steps[i].end
			continue
		}
		rows = c.output(&d, i, rows)
		i++
	}
	c.metronome().laidOut(d.lasts)

	var body bloom.Child = bloom.Column(rows...)
	if st.boxed() {
		box := pick(d.focused, st.BoxFocused, st.Box)
		b := bloom.Box(box, body)
		if c.title != "" {
			b = b.Edge(bloom.Top, bloom.Start, bloom.Text(" "+st.Title.Render(c.title)+" ").Truncate())
		}
		body = b.Edge(bloom.Top, bloom.End, bloom.Row(bloom.Text(" "), c.summary(&st), bloom.Text(" ")))
	}
	node := bloom.Box(lipgloss.NewStyle(), body).ID(c.id)
	if c.focus != nil || c.focused {
		node = node.Keys(c.handlers()...)
	}
	if c.focus != nil {
		node = node.Focusable()
	}
	// As tall as its rows, however much room it's given.
	return bloom.Column(bloom.Auto(node))
}

// summary is where the whole checklist stands, such as "running".
func (c *Checklist) summary(st *ChecklistStyles) bloom.TextNode {
	s := c.Status()
	return bloom.Text(st.summary(s).Render(s.String())).NoWrap()
}

// guideParts returns the lines in the indent of the step at i, a part for
// each level of its depth, each as wide as the indent: those of the steps
// it's under, which go on past it where they have more sub-steps after it,
// and its own, a tee or an elbow. For under, they're the lines under its
// row instead, where its own goes on only where it has sub-steps after it.
func (c *Checklist) guideParts(d *drawing, i int, under bool) []string {
	s := &c.steps[i]
	if s.depth == 0 {
		return nil
	}
	parts := make([]string, s.depth)
	g := d.st.Guide
	own := pick(s.last, g.Elbow, g.Tee)
	if under {
		own = pick(s.last, "", g.Pipe)
	}
	parts[s.depth-1] = own
	for p, k := s.parent, s.depth-2; p >= 0 && k >= 0; p, k = c.steps[p].parent, k-1 {
		parts[k] = pick(c.steps[p].last, "", g.Pipe)
	}
	for k, part := range parts {
		var sb strings.Builder
		sb.WriteString(part)
		padRight(&sb, d.indentW-ansi.StringWidth(part))
		parts[k] = sb.String()
	}
	return parts
}

// underParts returns what goes before each line under the label of the step
// at i, a part for each level of its indent, then one as wide as its mark
// and the gap after it, under which the line to its sub-steps goes on, if
// it has any: the lines of [Checklist.guideParts] under its row.
func (c *Checklist) underParts(d *drawing, i int) []string {
	parts := c.guideParts(d, i, true)
	var sb strings.Builder
	if c.steps[i].group(i) {
		sb.WriteString(d.st.Guide.Pipe)
	}
	padRight(&sb, d.markW+d.st.Gap-ansi.StringWidth(sb.String()))
	return append(parts, sb.String())
}

// fill returns the fill of the step at i: the cursor's, while the
// checklist has focus, or the pointer's.
func (c *Checklist) fill(d *drawing, i int) lipgloss.Style {
	switch i {
	case d.cur:
		return pick(i == c.hovered, d.st.CursorHover, d.st.Cursor)
	case c.hovered:
		return d.st.Hover
	}
	return lipgloss.NewStyle()
}

// row is the step at i: its guides, its mark, its label, and its time.
// Each of its cells is drawn on its fill, as a fill of reverse video, with
// no colors, as with 16, can't paint the cells under it that are blank.
func (c *Checklist) row(d *drawing, i int) bloom.Child {
	s := &c.steps[i]
	st := &d.st
	state := c.stateOf(i)
	fill := c.fill(d, i)
	onFill := func(ls lipgloss.Style) lipgloss.Style { return style.Onto(ls, fill) }
	blank := func(n int) string { return onFill(lipgloss.NewStyle()).Render(strings.Repeat(" ", max(n, 0))) }

	label := st.label(state)
	if i == d.cur {
		label = st.CursorText.Bold(label.GetBold())
	}
	lead := c.mark(d, state, onFill) + blank(st.Gap)
	if g := strings.Join(c.guideParts(d, i, false), ""); g != "" {
		lead = onFill(st.GuideStyle).Render(g) + lead
	}
	text, w := onFill(label).Render(s.label), ansi.StringWidth(s.label)
	parts := make([]bloom.Child, 0, 3)
	parts = append(parts,
		bloom.Text(lead).NoWrap(),
		bloom.Fill(bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
			if n := ctx.Width() - w; n > 0 {
				return bloom.Text(text + blank(n)).NoWrap()
			}
			return bloom.Text(text).Truncate()
		})),
	)
	if el, ok := c.elapsed(i); ok {
		at := stepTime(el, state == StepRunning)
		parts = append(parts, bloom.Auto(bloom.Text(blank(st.Gap)+onFill(st.Time).Render(at)).NoWrap()).Min(len(at)+st.Gap))
		if state == StepRunning {
			d.changesIn(time.Second - el%time.Second)
		}
	}
	return bloom.Fixed(1, bloom.Row(parts...).ID(c.id.Sub(i)).On(c.events(i)...))
}

// mark is the mark of a step in state, padded to the widest of them, each
// drawn on its fill by on: a spinner, while it's running.
func (c *Checklist) mark(d *drawing, state StepState, onFill func(lipgloss.Style) lipgloss.Style) string {
	st := &d.st
	pad := func(g string) string {
		if n := d.markW - ansi.StringWidth(g); n > 0 {
			return g + onFill(lipgloss.NewStyle()).Render(strings.Repeat(" ", n))
		}
		return g
	}
	if state != StepRunning {
		m := st.mark(state)
		return pad(onFill(m.Style).Render(m.Glyph))
	}
	// Its frames turn on the clock, rather than from when the step
	// started, so the spinners of all the steps running turn together, a
	// step and its sub-step alike.
	el := time.Duration(d.now.UnixNano())
	if p := spinPace(&st.Spinner, d.level); p > 0 {
		into := el % p
		el -= into
		d.changesIn(p - into)
	}
	sp := st.Spinner
	sp.Glyph, sp.Dim = onFill(sp.Glyph), onFill(sp.Dim)
	return pad(spinGlyph(&sp, Running, true, d.level, el, sp.Spin.Width(), nil))
}

// spinPace is how often a spinner's glyph changes, without a label: with
// each frame of its spin, while it turns, or 15 times a second, while only
// its gradient flows, or while it breathes, with motion reduced. It's 0
// where it holds still.
func spinPace(st *SpinnerStyles, level anim.MotionLevel) time.Duration {
	switch {
	case level == anim.Full && st.Spin.Len() > 1 && st.Spin.Every > 0:
		return st.Spin.Every
	case level == anim.Full && len(st.Gradient) > 1 && st.Flow > 0, level == anim.Reduced && st.Blend:
		return time.Second / 15
	}
	return 0
}

// stepTime writes how long a step took, el: to a tenth of a second below
// ten, once it's finished, such as "0.6s", and as the time spent is written
// otherwise, such as "14s" or "1m04s". A running step's counts whole
// seconds, so it changes once a second.
func stepTime(el time.Duration, running bool) string {
	if running || el >= 10*time.Second {
		return formatElapsed(el)
	}
	tenths := int((el + 50*time.Millisecond) / (100 * time.Millisecond))
	return strconv.Itoa(tenths/10) + "." + strconv.Itoa(tenths%10) + "s"
}

// output appends to rows what's under the label of the step at i, each
// line after the gutter: the last lines it printed, as many as show for
// where it stands, or, expanded, all of it, in a viewport, or what
// [Checklist.Detail] shows in its place; then why it failed, or what it
// warned of.
func (c *Checklist) output(d *drawing, i int, rows []bloom.Child) []bloom.Child {
	s := &c.steps[i]
	st := &d.st
	state := c.stateOf(i)
	failed := state == StepFailed
	pre := st.GuideStyle.Render(strings.Join(c.underParts(d, i), ""))
	gutter := pick(failed, st.ErrorGutter, st.GutterStyle).Render(st.Gutter)
	text := pick(failed, st.Error, st.Output)

	if s.open == openShown {
		if v := c.expanded(d, i, pre+gutter, text); v != nil {
			rows = append(rows, bloom.Auto(v))
		}
	} else {
		n := 0
		switch state {
		case StepFailed:
			n = st.FailTail
		case StepRunning:
			n = st.Tail
		case StepPending, StepDone, StepWarned, StepSkipped:
		}
		for _, line := range s.tail(max(n, 0)) {
			rows = append(rows, bloom.Fixed(1, bloom.Text(pre+gutter+text.Render(line)).Truncate()))
		}
	}

	note, noteGutter, noteStyle := s.err, st.ErrorGutter, st.Error
	if !failed {
		note, noteGutter, noteStyle = s.warning, st.WarnGutter, st.Warning
	}
	if note != "" {
		rows = append(rows, bloom.Fixed(1, bloom.Text(pre+noteGutter.Render(st.Gutter)+noteStyle.Render(note)).
			Truncate()))
	}
	return rows
}

// outID is the ID of the viewport of what the step at i printed.
func (c *Checklist) outID(i int) bloom.ID { return c.id.Sub(i).Sub("out") }

// expanded is what shows under the step at i, expanded: what
// [Checklist.Detail] makes, beside the guides, or else what it printed, in
// a viewport after lead, the guides and the gutter, drawn in text, or nil
// for nothing.
func (c *Checklist) expanded(d *drawing, i int, lead string, text lipgloss.Style) bloom.Child {
	s := &c.steps[i]
	st := &d.st
	if c.detail != nil {
		if v := c.detail(s.key, s.out); v != nil {
			for _, part := range slices.Backward(c.underParts(d, i)) {
				v = besideGuide(part, st.GuideStyle, v)
			}
			return v
		}
	}
	if s.out.Len() == 0 {
		return nil
	}
	id, k := c.outID(i), s.key
	v := bloom.Viewport(s.out).ID(id).At(s.at).Follow().Wrap(bloom.WrapChars).Selectable().Style(text).
		Gutter(ansi.StringWidth(lead), func(bloom.GutterRow) string { return lead }).
		OnScroll(func(p bloom.ViewportPos) tea.Cmd {
			if j, ok := c.lookup(k); ok {
				c.steps[j].at = p
			}
			return nil
		})
	// As tall as its lines, wrapped, up to Open rows, its scrollbar drawn
	// while there's more than shows.
	slot := bloom.Auto(bloom.Row(bloom.Fill(v),
		bloom.Fixed(1, bloom.ScrollbarOf(id).Style(st.Scrollbar).HoverStyle(st.ScrollbarHover))))
	if n := cmp.Or(c.outRows, st.Open); n > 0 {
		slot = slot.Max(n)
	}
	return bloom.Column(slot)
}

// besideGuide draws part of the guides beside child, the whole of its
// height: its line, a character drawn down its left side in guide's
// foreground, after the blanks before it, or blanks, as wide as part.
func besideGuide(part string, guide lipgloss.Style, child bloom.Child) bloom.Child {
	w := ansi.StringWidth(part)
	line := strings.TrimLeft(part, " ")
	before := w - ansi.StringWidth(line)
	r, size := utf8.DecodeRuneInString(line)
	if line == "" || strings.TrimSpace(line[size:]) != "" {
		return bloom.Box(lipgloss.NewStyle().PaddingLeft(w), child)
	}
	edge := lipgloss.NewStyle().MarginLeft(before).PaddingLeft(w-before-ansi.StringWidth(string(r))).
		Border(lipgloss.Border{Left: string(r)}, false, false, false, true).
		BorderForeground(guide.GetForeground())
	return bloom.Box(edge, child)
}

// events gives the step at i's row its click, which puts the cursor on it,
// and shows or hides what's under it, and its pointer.
func (c *Checklist) events(i int) []on.Handler {
	return []on.Handler{
		on.Click(func() tea.Cmd {
			c.cursor = i
			c.toggle(i)
			return nil
		}),
		on.Hover(func(over bool) tea.Cmd {
			switch {
			case over:
				c.hovered = i
			case c.hovered == i:
				c.hovered = -1
			}
			return nil
		}),
	}
}
