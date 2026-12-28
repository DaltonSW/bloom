// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package table is a data grid: rows of the program's own values, in
// columns that each say how a value is read, drawn and compared, under a
// header that stays in sight, with sorting, a filter, a selection of one
// row or many, a cursor on a row or on a cell, columns that fit the width
// or scroll sideways, a footer of counts and totals, and cells edited in
// place, with groups that fold, details that rows open to show, and menus
// the program opens on what's right clicked. It is built on
// [bloomfx.dev/petals/collection], which moves its cursor, selects, filters,
// and lays out only the rows in sight, so a million rows cost what ten do.
//
//	services := table.New(
//		table.NewColumn("NAME", func(s *Service) string { return s.Name }).Sortable().Pin(),
//		table.NewColumn("STATUS", func(s *Service) string { return s.Status }).Tone(statusTone),
//		table.NewColumn("REGION", func(s *Service) string { return s.Region }).Collapse(1),
//		table.NewColumn("CPU", cpu).Align(lipgloss.Right).Sort(byCPU).Footer(totalCPU),
//	).Key(func(s *Service) string { return s.ID }).SetRows(rows).
//		Title("Services").Footer(true).FocusFrom(&m.focus)
//
// # Columns
//
// A [Column] has a title, and reads a row's value as text, which is what's
// drawn, filtered and, unless [Column.Sort] compares rows its own way,
// sorted. [Column.Tone] colors a cell by its row, [Column.Render] draws it
// the program's way from a [Cell], and [Column.Footer] puts a total, or
// any summary of the rows shown, under the column.
//
// A column is as wide as its widest value, of the first 2000 rows, or as
// many as [Model.Measure] says, every one of them included, unless
// [Column.Width] fixes it, within [Column.Min] and [Column.Max], and
// [Column.Grow] shares out the room left over. Where the columns don't fit,
// those that can [Column.Collapse] go first, the lowest priority first,
// before any other is cut. Where they still don't fit, the columns scroll
// sideways, those [Column.Pin] pins staying at the left edge, with marks
// that say there are more either side. Dragging the edge in a title's
// padding resizes its column, and a double click on the edge gives it back
// the width of its values.
//
// [Model.Footer] puts a line under the rows of how many there are, and
// each column's footer. It shows by itself when a column has one, unless
// it's turned off.
//
// Text that doesn't fit is cut with "…", and shows whole as its tooltip,
// with the Root's tooltips on.
//
// # Rows
//
// [Model.SetRows] sets the rows, any type, and [Model.Key] how each is
// known: the cursor and the selection follow keys as the rows change.
// [Model.Loading] draws the rows of a skeleton while there are none yet,
// and says so in the footer; with [Model.Shimmer], a shine
// sweeps across it, for the program that passes the table its messages.
//
// # Groups
//
// [Model.GroupBy] puts rows in groups under headings, in the order the
// groups first appear, each with an arrow and how many rows it has. The
// cursor stops on a heading: enter, z, or a click on it folds the group,
// hiding its rows, and again shows them; left folds it and right shows its
// rows, and Z folds every group, or shows them all. [Model.Fold] and
// [Model.FoldAll] do the same from the program. The filter shows the rows
// it matches in a folded group, and the footer counts every row. With a
// selection of many, space on a heading marks its rows, and a heading with
// some of its rows marked shows it.
//
// # Details
//
// [Model.Detail] lets rows open, each to show under it what the program
// draws: more of the row than the columns have room for. An arrow before
// the row, or o, opens it and closes it, and [Model.Open] does from the
// program. [Model.Openable] says which rows open, when some have nothing
// more to show. A program that reads the details once they're asked for
// does so in [Model.OnOpen], drawing that it's reading them until then. To
// open a row as it's activated, too:
//
//	services.OnActivate(func(e table.Event[*Service]) tea.Cmd { return services.ToggleOpen(e.Key) })
//
// # Scrolling
//
// The scrollbar is beside the rows: on the right border of a table in a
// box (see [Boxed]), or in a column of its own. [Model.HideScrollbar]
// leaves it out, for the program to place [Model.Scrollbar] where it
// likes, or draw one of its own from where [Model.Scrolled] says the rows
// are, scrolling them with [Model.ScrollTo].
//
// # Sorting
//
// A click on the title of a column that can be sorted by sorts by it, again
// reverses the order, and once more puts back the order the rows were
// given in; s and S do the same from the keys. [Model.SortBy] sorts as the
// program asks, and [Model.OnSort] hears of a sort made by the user.
//
// # Cursor
//
// [CursorRow] moves through rows, and left and right scroll the columns.
// [CursorCell] moves through cells: left and right move along the row, a
// click takes the cursor to a cell, and a double click activates the row,
// or edits a cell that can be edited. [Model.CursorColumn] says which
// column the cursor is on, and [Event] carries it.
//
// # Editing
//
// [Column.Editable] lets a column's cells be edited, with a check of what's
// typed. With a cell cursor, e edits the cell in place, enter commits it,
// and esc or a click elsewhere puts it back, or commits it if it's valid.
// The table doesn't change the row: [Model.OnEdit], or an [EditMsg], hands
// the value to the program, which stores it and calls [Model.Refresh].
//
// # Filtering
//
// / opens the filter, a line above the header that shows the rows any of
// whose values contain what's typed, the letters matched highlighted, and
// how many match, of how many there are. Enter applies it and esc clears
// it; [Model.Matcher] matches some other way.
//
// # Selection
//
// [SelectNone] only activates rows, [SelectSingle] selects the one
// activated, and [SelectMultiple] marks any number with a check before each
// row: space marks one, shift and a move or a click a range, and a drag
// every row dragged over.
//
// # Menus
//
// [Model.OnContext] hears of a right click on a row, a cell, a column's
// title, a group's heading, the footer, or the room under the rows, and
// of shift+f10 or the menu key, for what's under the cursor, as a
// [ContextMsg]: what it was on, and where on screen to open a menu, such as
// an [overlay.Float]. A right click on a row moves the cursor to it first.
// Without it, right clicks go on to what the table is in.
//
// # Keys
//
// The table's own bindings, in [DefaultKeyMap], by ID:
//
//	table.left          left, h          move a cell left, scroll the columns, or fold a group
//	table.right         right, l         move a cell right, scroll the columns, or show a group
//	table.sort          s                sort by the column, reverse it, or put back the order
//	table.reverse       S                reverse the order sorted in
//	table.narrow        -                make the cursor's column narrower
//	table.widen         +                make the cursor's column wider
//	table.fit           =                fit the cursor's column to its values
//	table.fold          z                fold the group under the cursor, or show its rows
//	table.fold-all      Z                fold every group, or show them all
//	table.open          o                show the details of the row under the cursor, or hide them
//	table.menu          shift+f10, menu  open the menu of what's under the cursor
//	table.edit          e, f2            edit the cell under the cursor
//	table.commit        enter            commit the cell's new value (while editing)
//	table.cancel        esc              put the cell back (while editing)
//	table.filter        /                open the filter
//	table.apply-filter  enter            apply the filter, back to the rows (while typing)
//	table.clear-filter  esc              clear the filter
//
// The rows take the collection's keys, by its IDs (see
// [collection.DefaultKeyMap] and [Model.RowKeyMap]): the arrows, j and k,
// ctrl+n and ctrl+p to move, the paging keys, enter to activate, space to
// select, shift with a move to mark a range, ctrl+a to mark all, and esc to
// clear the marks.
//
// The bindings are on the table's node, for [bloom.Root.Update] to route to it
// while it has focus: give it the model's focus with [Model.FocusFrom].
// [Model.Update] takes text pasted into a cell or the filter. A program that
// routes keys itself gives them to [Model.HandleKey], which handles them as
// [key.Run] does. [Model.Keys] adds the program's own bindings.
//
// # Styles
//
// The table has a rule under its header. [Model.Look] marks the row under
// the cursor, and [Model.Density] sets how far apart rows are. [Model.Zebra]
// shades every other row, where shades show, [Model.Ruled] draws lines
// between the columns, [Model.Borderless] draws no lines at all, and
// [Model.Boxed] puts the table in a box, with its title and count on the top
// border. [Model.Joined] joins the lines inside the box to it, where they
// meet its border. For anything else, give [Model.Styles] or
// [Model.StylesFunc] a [Styles], from [StylesFor] a look at a density over a
// [style.Scope].
//
// # Your own look
//
// The table's logic comes without its look, too. [Model.Parts] gives a layout
// of the program's own what [Model.Layout] draws from: the columns as they
// fit, each a [Header] with where it goes and how it's sorted; the rows in
// sight, each a [Row] with what's happening to it and a [Cell] for any
// column; and the handlers that sort, resize, select and edit when put on
// what's drawn. [Parts.Line] puts something in each column's place, for a
// grid. A row can as well be a card of several lines, with [Sizes] Stacked,
// or a line with its [Row.Detail] under it.
//
//	func (v view) Layout(ctx bloom.Context) bloom.Child {
//		p := v.table.Parts(ctx, table.Sizes{Gutter: 2, Gap: 1, Sort: 2})
//		titles := p.Line(nil, nil, func(h table.Header[*Service]) bloom.Child {
//			return bloom.Text(h.Title).On(h.Handlers()...)
//		})
//		return p.Box(v.frame, bloom.Column(bloom.Fixed(1, titles), bloom.Fill(p.Rows(v.card))))
//	}
//
// The program draws what it likes around them from the table's state, such as
// [Model.Matched], [Model.SelectedLen], [Model.IsLoading] and
// [Model.Scrolled], and what there is instead of rows, when there are none.
// Everything else, the keys, hooks and messages included, is as it is with
// the table's own look.
//
// [key.Run]: https://pkg.go.dev/bloomfx.dev/bloom/key#Run
// [overlay.Float]: https://pkg.go.dev/bloomfx.dev/petals/overlay#Float
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
package table
