// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strconv"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// openSearch opens the search dialog, with the last query.
func (m *model) openSearch() tea.Cmd {
	if m.results == nil {
		m.results = m.newResults()
		m.query = m.newQuery()
	}
	return m.search.Show()
}

// newQuery is the input the query is typed into, which filters the results
// as it changes, and shows how many there are after it. It captures text,
// so every letter types into it, while the app's priority ctrl+c still
// quits. Enter, and the keys that move through the results, are theirs, and
// esc is the dialog's.
func (m *model) newQuery() *input.Text {
	km := input.DefaultTextKeyMap()
	km.Submit = km.Submit.WithDisabled(true)
	km.Clear = m.keys.search.Clear
	st := input.StylesFor(m.st.theme.On(style.Raised), input.Inline)
	st.Prefix, st.Suffix = m.st.accent, m.st.muted
	// Clearing is ctrl+u's alone: a × beside the count would read as one.
	st.Clear = ""
	return input.NewText().KeyMap(km).Styles(st).Clearable(true).
		Prefix("/").Suffix(strconv.Itoa(m.results.Len())).
		OnChange(func(msg input.ChangeMsg) tea.Cmd {
			m.results.Filter(strings.TrimSpace(msg.Value))
			m.query.Suffix(strconv.Itoa(m.results.Len()))
			return nil
		})
}

// newResults is the functions search finds, as a collection that filters
// them as the query is typed, fuzzily, the best matches first, local
// functions before others that match as well. Its keys are search's, and
// enter, or a click, jumps to the function under the cursor.
func (m *model) newResults() *collection.Model {
	k := m.keys.search
	km := collection.DefaultKeyMap()
	km.Up, km.Down, km.Activate = k.Up, k.Down, k.Pick
	// Each is its name with its package's, as fmt.Println or main.main, and
	// where it is, which a query matches any of, keyed by where it is in
	// all, since two functions can share a name, as init functions do.
	items := make(collection.Items, len(m.prog.all))
	for i, f := range m.prog.all {
		items[i] = collection.Item{Key: strconv.Itoa(i), Text: f.qualified() + " " + f.pkgPath}
	}
	return collection.New(items).
		KeyMap(km).
		Empty("no matches").
		Styles(m.st.results).
		Render(m.resultRow).
		OnActivate(func(e collection.Event) tea.Cmd {
			m.swapFrom = bloom.Top
			return tea.Batch(m.search.Hide(), m.jump(m.prog.all[e.Index]), m.swap.Play(0, 1))
		})
}

// searchHandlers are the search dialog's bindings, on its layer. Typing is
// the query's, and moving and picking are the results'.
func (m *model) searchHandlers() []key.Handler {
	return []key.Handler{key.Do(m.keys.search.Close, m.search.Hide)}
}

// resultRow is a result's content: its icon, its name, and where it is,
// with the letters the query matched in each.
func (m *model) resultRow(r collection.Row) bloom.Child {
	f := m.prog.all[r.Index]
	icon, iconSt := m.st.icon(f)
	// The matches are into the package's name, which isn't shown, the
	// function's after its dot, then the path after a space.
	at, end := len(f.pkg)+1, len(f.pkg)+1+len(f.name)
	var name, path []int
	for _, p := range r.Matches {
		switch {
		case p >= at && p < end:
			name = append(name, p-at)
		case p > end:
			path = append(path, p-end-1)
		}
	}
	return bloom.Row(
		bloom.Text(icon+" ").Style(iconSt),
		bloom.Fill(bloom.Text(collection.Highlight(f.name, name, r.Ink.Text, r.Ink.Match)).Truncate()),
		bloom.Text(" "+collection.Highlight(f.pkgPath, path, r.Ink.Muted, r.Ink.Match)),
	)
}

// searchView is the search dialog: a query and the functions matching it.
func (m *model) searchView() bloom.Child {
	rows := min(max(m.results.Len(), 1), 12)
	w := min(72, m.ui.Size().W-4) // as the layer is
	return bloom.Box(m.st.dialog, bloom.Column(
		bloom.Fixed(1, m.query),
		// On a terminal narrower than the dialog's frame there is no room for
		// the rule, rather than a negative count, which would panic.
		bloom.Fixed(1, bloom.Text(strings.Repeat("─", max(w-m.st.dialog.GetHorizontalFrameSize(), 0))).Style(m.st.faint)),
		bloom.Fixed(rows, m.results),
	))
}
