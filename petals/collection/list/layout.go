// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"strings"

	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/collection/internal/shell"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layout implements [bloom.Child]: the filter's line while it shows, the
// rows in sight, or what to do when there are none, the title and the count
// of what's selected, and the scrollbar, in the list's frame.
func (m *Model) Layout(ctx bloom.Context) bloom.Child {
	// The rows draw with the styles of this layout, built once for it.
	m.drawn = m.styles.In(ctx)
	st, k := m.drawn.shell(), m.keys.Get().shell()
	return m.sh.Layout(ctx, &st, &k, m.handlers(), shell.Around{})
}

// Row is a row of a list as it's drawn, for [Model.Render]: its item, and
// the collection's row, with where it is, what's happening to it, where the
// filter matched its title (Matches, for [collection.Highlight]), and the
// styles its text is drawn in (Ink).
type Row struct {
	collection.Row

	// Item is the row's item, as the list's source has it.
	Item Item
}

// content is the content of a row of the collection: the program's, or
// the list's own.
func (m *Model) content(cr collection.Row) bloom.Child {
	r := Row{Row: cr, Item: m.src.Item(cr.Index)}
	if m.render != nil {
		return m.render(r)
	}
	return m.Content(r)
}

// Content is the content the list draws in row r without [Model.Render]:
// the item's title, the letters the filter matched highlighted, its badge,
// its detail, or why it's disabled, beside the title or under it (see
// [Model.DetailLines]), and its hint at the right edge. A row of the
// program's own can draw it with more around it, such as an icon before
// it.
func (m *Model) Content(r Row) bloom.Child {
	it := r.Item
	st := &m.drawn
	base := r.TextStyle()
	title := bloom.Text(collection.Highlight(it.Title, r.Matches, base, r.Ink.Match)).Style(base).Truncate()

	detail, ds := it.Detail, r.Ink.Muted
	if it.Disabled {
		ds = r.Ink.Disabled
		if it.Reason != "" {
			detail = st.Rows.Locked + it.Reason
		}
	}

	// The title keeps some of its room as the rest gives way.
	line := make([]bloom.Child, 0, 5)
	line = append(line, bloom.Auto(title).Min(min(ansi.StringWidth(it.Title), 12)))
	if it.Badge != "" {
		bs := st.Badge
		if r.Cursor && r.Focused {
			bs = st.CursorBadge
		}
		badge := lipgloss.NewStyle()
		if bs != nil {
			badge = bs(it.Tone)
		}
		// On the row's fill, which its text carries.
		fill := lipgloss.NewStyle().Background(r.Ink.Text.GetBackground()).Reverse(r.Ink.Text.GetReverse())
		b := " " + it.Badge
		line = append(line, bloom.Fixed(ansi.StringWidth(b), bloom.Text(b).Style(style.Onto(badge, fill))))
	}
	if detail != "" && m.detailLines == 0 {
		line = append(line, bloom.Auto(bloom.Text("  "+detail).Style(ds).Truncate()))
	}
	line = append(line, bloom.Space())
	if it.Hint != "" {
		h := "  " + it.Hint
		line = append(line, bloom.Fixed(ansi.StringWidth(h), bloom.Text(h).Style(ds)))
	}
	row := bloom.Row(line...)
	if m.detailLines == 0 || detail == "" {
		return row
	}
	return bloom.Column(bloom.Fixed(1, row), bloom.Auto(m.under(detail, ds)))
}

// under is text under a row's title, in ts, wrapped at words to as many
// lines as [Model.DetailLines] lets it have, the last cut with "…" when it
// doesn't fit, and then shown whole as its tooltip.
func (m *Model) under(text string, ts lipgloss.Style) bloom.Child {
	n := m.detailLines
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := max(ctx.Width(), 1)
		lines := strings.Split(ansi.Wrap(text, w, ""), "\n")
		if len(lines) <= n {
			return bloom.Text(strings.Join(lines, "\n")).Style(ts).NoWrap()
		}
		lines[n-1] = ansi.Truncate(strings.Join(lines[n-1:], " "), w, "…")
		return bloom.Text(strings.Join(lines[:n], "\n")).Style(ts).NoWrap().Tooltip(text)
	})
}
