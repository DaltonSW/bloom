// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"strings"

	"bloomfx.dev/petals/collection/list"
	"bloomfx.dev/petals/internal/match"

	"bloomfx.dev/bloom"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// widths is how wide the options' texts are, the widest of each, for
// sizing a field and its menu, and lining the details up in a column.
type widths struct {
	label, detail, why, group int
	hints                     bool // whether any option has a hint
}

// add widens w to fit o.
func (w *widths) add(label, detail, why, group string, disabled, hint bool) {
	w.label = max(w.label, ansi.StringWidth(label))
	w.group = max(w.group, ansi.StringWidth(group))
	w.hints = w.hints || hint
	if disabled && why != "" {
		// Why it can't be picked shows in place of its detail.
		w.why = max(w.why, ansi.StringWidth(why))
	} else {
		w.detail = max(w.detail, ansi.StringWidth(detail))
	}
}

// columns returns how wide the options' labels and details are, the
// widest of each, for lining the details up in a column, with locked
// before why an option can't be picked.
func (w *widths) columns(locked string) (label, detail int) {
	detail = w.detail
	if w.why > 0 {
		detail = max(detail, ansi.StringWidth(locked)+w.why)
	}
	return w.label, detail
}

// rowWidth is how wide a row of the options is, as rs draws it: its label
// and its detail, a column apart, with the row's marks and padding, or its
// group's heading, whichever is wider.
func (w *widths) rowWidth(rs *list.Styles) int {
	label, detail := w.columns(rs.Rows.Locked)
	n := label
	if detail > 0 {
		n += 2 + detail
	}
	chosen := 0
	if cw := ansi.StringWidth(rs.Rows.Chosen); cw > 0 {
		chosen = cw + 1
	}
	n += ansi.StringWidth(rs.Rows.Lead) + 2*rs.Rows.Pad + chosen
	if w.group > 0 {
		n = max(n, ansi.StringWidth(rs.Rows.Lead)+rs.Rows.Pad+w.group)
	}
	return n
}

// optionRow is an option's row in a menu: its label, the letters at pos
// lit up, and its detail, or why it can't be picked, in a column beside
// it, lined up across the options as w has them.
func optionRow[T comparable](o *Option[T], r list.Row, pos []int, w *widths, locked string) bloom.Child {
	base := r.TextStyle()
	if o.Disabled {
		base = base.Strikethrough(true)
	}
	detail, ds := o.Detail, r.Ink.Muted
	if o.Disabled {
		ds = r.Ink.Disabled
		if o.Why != "" {
			detail = locked + o.Why
		}
	}
	label := o.Label
	if len(pos) > 0 {
		label = match.Highlight(o.Label, pos, base, r.Ink.Match)
	}
	title := bloom.Text(label).Style(base).Truncate()
	if detail == "" {
		return title
	}
	labelW, detailW := w.columns(locked)
	return bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		// The labels keep their column while there's room for the details
		// beside it, and give way to them as there isn't.
		cw := min(labelW, max(ctx.Width()-2-detailW, ctx.Width()/2))
		return bloom.Row(
			bloom.Fixed(cw, title),
			bloom.Fill(bloom.Text("  "+detail).Style(ds).Truncate()),
		)
	})
}

// hintLine is text, the hint of the option under a menu's cursor, in line
// with the options' labels as rs draws them, wrapped at words to n lines,
// the last cut with "…" when it doesn't fit, and then shown whole as its
// tooltip.
func hintLine(text string, rs *list.Styles, hs lipgloss.Style, n int) bloom.Child {
	if text == "" {
		return nil
	}
	pad := ansi.StringWidth(rs.Rows.Lead) + rs.Rows.Pad
	return bloom.Row(bloom.Fixed(pad, nil), bloom.Fill(bloom.LayoutFunc(func(ctx bloom.Context) bloom.Child {
		w := max(ctx.Width()-rs.Rows.Pad, 1)
		lines := strings.Split(ansi.Wrap(text, w, ""), "\n")
		if len(lines) <= n {
			return bloom.Text(strings.Join(lines, "\n")).Style(hs).NoWrap()
		}
		lines[n-1] = ansi.Truncate(strings.Join(lines[n-1:], " "), w, "…")
		return bloom.Text(strings.Join(lines[:n], "\n")).Style(hs).NoWrap().Tooltip(text)
	})))
}

// menuScrollbar puts the scrollbar of l on the menu box's right border, in
// st, its thumb taking the border's color where it has none of its own.
func menuScrollbar(node bloom.BoxNode, ctx bloom.Context, l *list.Model, st *MenuStyles) bloom.BoxNode {
	bars := st.List.Rows.Scrollbar
	if _, unset := bars.ThumbStyle.GetForeground().(lipgloss.NoColor); unset {
		bars.ThumbStyle = bars.ThumbStyle.Foreground(st.Menu.GetBorderRightForeground())
	}
	return node.Edge(bloom.Right, bloom.Stretch, l.Scrollbar(ctx).Style(bars))
}

// hintLines is how many lines the hint of the option under the cursor
// has, in a menu of st: its HintLines, while any option has a hint.
func (w *widths) hintLines(st *MenuStyles) int {
	if st.HintLines > 0 && w.hints {
		return st.HintLines
	}
	return 0
}

// rowsTall is how tall n rows are, with gap lines between them.
func rowsTall(n, gap int) int {
	if n <= 0 {
		return 0
	}
	return n + (n-1)*gap
}

// barBeside reports whether the scrollbar goes in a column beside the n
// rows of a menu of st, h rows tall, with foot lines under the rows: one
// without a right border, whose rows don't all fit.
func barBeside(st *MenuStyles, n, h, foot int) bool {
	if st.Menu.GetBorderRightSize() > 0 {
		return false
	}
	return rowsTall(n, st.List.Rows.Gap) > h-st.Menu.GetVerticalFrameSize()-foot
}
