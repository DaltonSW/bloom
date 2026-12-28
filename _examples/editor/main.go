// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command editor demonstrates a small text editor, built from a
// bloom.Viewport and the bloom.Buffer it shows. The model keeps the caret as
// a range, and gives it to the viewport. Bloom then draws the caret and
// handles the mouse. The editor adds only the keymap, the undo history, and
// the messages in its status line. However long the text is, a key costs a
// few microseconds of editing plus drawing the frame.
//
//	editor [-lines n] [file]
//
// It opens the named file, or a sample text if there is none. With -lines,
// generated lines follow the text until there are n. Try a million, to see
// that typing and jumping about stay instant.
//
//   - The caret moves by the rows that lines wrap to, and keeps its column
//     while moving up and down. The terminal cursor is drawn at the caret.
//     End takes the caret to the very end of a wrapped row, and it stays on
//     that row. Page up and page down keep the caret on the same row of the
//     screen while the text scrolls under it.
//   - The mouse puts the caret under the pointer. Shift+click extends the
//     selection to the pointer, a drag selects, a double click selects a
//     word, and a triple click a line. The wheel scrolls, and so does
//     dragging past the edge.
//   - Copying sweeps a band across the copied text. A paste from the
//     terminal, for example with ctrl+shift+v, inserts the text the terminal
//     sends.
//   - Undo and redo restore the caret as well as the text. Each step holds a
//     snapshot of the buffer, which takes the same short time to make and to
//     restore however long the text is. Consecutive typing is one step.
//
// Keys: arrows move the caret, by words with ctrl; home and end go to the
// ends of the row, pgup and pgdown move a page, and ctrl+home and ctrl+end go
// to the ends of the text; with shift, each of them selects. ctrl+a selects
// all; ctrl+c copies, or quits when nothing is selected; ctrl+x cuts, and
// ctrl+v pastes what was last copied or cut; ctrl+z undoes, and ctrl+y or
// ctrl+shift+z redoes; alt+z turns wrapping on and off; ctrl+s saves a file
// that was opened; esc clears the selection; ctrl+q quits; f1 lists every
// key.
//
// Each key is a bloom/key binding with an ID. The text's bindings are in
// textarea.go, on the text's node, which also captures what is typed. The
// app's are in keys.go. The help petal draws the keys on the last line, from
// those bindings. The styles are made from a bloom/style theme in styles.go.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/clip"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// paneText is the ID of the text's viewport.
const paneText = "text"

type model struct {
	ui    *bloom.Root
	st    styles
	keys  keys
	line  *nav.StatusBar // what happened last, and the caret's position
	hints *help.Bar      // the key hints, on the last line
	help  *help.Overlay  // lists every key, opened with f1

	text   textarea // the text, in its pane
	saving bool     // a save is under way, and another can't start until it ends
	clip   string   // the text last copied or cut, for ctrl+v to paste

	status string
}

// newModel returns an editor of the file at path, or of the sample text if
// path is empty. Generated lines follow the text until it has at least the
// given number of lines.
func newModel(path string, lines int) (*model, error) {
	m := &model{st: newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)), keys: defaultKeys()}
	m.status = "type away; " + m.keys.Quit.HelpKey() + " quits"
	m.ui = bloom.New(bloom.WithTheme(m.st.theme), bloom.WithClipboard(clip.Write))
	m.line = nav.NewStatusBar()
	m.text = newTextarea()
	m.text.setStyles(m.st)
	m.text.say = func(s string) { m.status = s }
	m.hints = help.NewBar(m.ui).Annotate(m.annotate).StylesFunc(func(sc style.Scope) help.BarStyles {
		st := help.DefaultBarStyles(sc)
		st.Bar = st.Bar.Padding(0, 1)
		return st
	})
	// ? types a character here, so f1 opens the list of keys instead.
	km := help.DefaultKeyMap()
	km.Toggle = km.Toggle.WithKeys("f1")
	m.help = help.NewOverlay(m.ui).KeyMap(km)
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		m.text.buf.SetContent(string(data))
		m.text.name, m.text.path = path, path
	} else {
		m.text.buf.SetContent(sample)
	}
	if more := lines - m.text.buf.Len(); more > 0 {
		start := time.Now()
		generated := make([]string, more)
		for i := range generated {
			generated[i] = generatedLine(m.text.buf.Len() + i)
		}
		m.text.buf.Append(generated...)
		m.status = fmt.Sprintf("generated %s lines in %s", count(more), time.Since(start).Round(time.Millisecond))
	}
	return m, nil
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

// savedMsg reports the end of a save. rev is the revision of the buffer that
// was written, and err says why the save failed, if it did.
type savedMsg struct {
	rev uint64
	err error
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.PasteMsg:
		// The terminal sends this for its own paste, for example
		// ctrl+shift+v.
		m.text.replace(m.text.sel.From(), m.text.sel.To(), msg.Content, joinNone)
		m.text.show(m.ui.Frame())
		m.status = fmt.Sprintf("pasted %q", preview(msg.Content))
	case bloom.SelectionMsg:
		m.status = fmt.Sprintf("selected %q", preview(msg.Text))
	case bloom.CopyMsg:
		if msg.Err != nil {
			m.status = "the clipboard did not take it: " + msg.Err.Error()
		}
	case savedMsg:
		m.saving = false
		if msg.err != nil {
			m.status = "not saved: " + msg.err.Error()
			break
		}
		// Text typed during the save is not in the file, so compare revisions
		// to tell whether there are unsaved changes.
		m.text.changed, m.status = m.text.buf.Rev() != msg.rev, "saved "+m.text.path
	}
	return m, cmd
}

func (m *model) View() tea.View {
	// Show the text, with the status line and the keys under it.
	return m.ui.View(m.help.Attach(bloom.Column(
		bloom.Fill(&m.text),
		m.statusLine(),
		m.hints,
	).Keys(m.handlers()...)))
}

// handlers returns the app's bindings, for the outermost node: the clipboard,
// saving and quitting. Copying goes through the Root, which flashes the
// copied text.
func (m *model) handlers() []key.Handler {
	t := &m.text
	selected := func() bool { return !t.sel.Empty() }
	return []key.Handler{
		key.Do(m.keys.SelectAll, func() tea.Cmd {
			m.ui.SelectAll(paneText)
			m.status = fmt.Sprintf("selected all %s lines", count(t.buf.Len()))
			return nil
		}),
		// Copy and cut work only while something is selected. Otherwise
		// ctrl+c goes on to quit.
		key.Do(m.keys.Copy, func() tea.Cmd {
			text, _ := m.ui.Selection()
			copied := m.ui.CopySelection()
			if copied == nil {
				return tea.Quit
			}
			m.clip, m.status = text, fmt.Sprintf("copied %q", preview(text))
			return copied
		}).When(selected),
		key.Do(m.keys.Cut, func() tea.Cmd {
			text, _ := m.ui.Selection()
			copied := m.ui.CopySelection()
			if copied == nil {
				return nil
			}
			m.clip, m.status = text, fmt.Sprintf("cut %q", preview(text))
			t.edit(m.ui.Frame(), "", joinNone)
			return copied
		}).When(selected),
		key.Do(m.keys.Paste, func() tea.Cmd { t.edit(m.ui.Frame(), m.clip, joinNone); return nil }),
		key.Do(m.keys.Clear, func() tea.Cmd { m.ui.ClearSelection(); return nil }),
		key.Do(m.keys.Save, m.save),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// annotate shows the selecting keys as one hint, "shift selects". Those keys
// are secondary, so none of them would show otherwise. The hint has the same
// weight as the arrows, so a narrow bar keeps both equally long.
func (m *model) annotate(h *help.Hint) {
	tk := &m.text.keys
	switch h.ID {
	case tk.Select.Up.ID:
		h.Help, h.Label, h.Weight, h.Secondary = "shift", "selects", 2, false
	}
}

// save writes the text to the file it was opened from. It writes from a
// snapshot, which is safe to read in the command's goroutine while the buffer
// changes.
func (m *model) save() tea.Cmd {
	if m.text.path == "" {
		m.status = "nothing to save to: name a file to edit"
		return nil
	}
	if m.saving {
		// Allow one write at a time, so that an older one can't finish last.
		m.status = "still saving: try again in a moment"
		return nil
	}
	m.saving = true
	text, rev, path := m.text.buf.Snapshot(), m.text.buf.Rev(), m.text.path
	return func() tea.Msg {
		return savedMsg{rev: rev, err: os.WriteFile(path, []byte(text.String()+"\n"), 0o600)}
	}
}

// count returns n with its thousands separated by commas.
func count(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// preview returns s on one line, cut short enough for the status line.
func preview(s string) string {
	s = strings.ReplaceAll(s, "\n", "⏎")
	if r := []rune(s); len(r) > 32 {
		return string(r[:31]) + "…"
	}
	return s
}

func main() {
	lines := flag.Int("lines", 0, "follow the text with generated lines until there are `n`, such as 1000000")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: editor [-lines n] [file]")
		flag.PrintDefaults()
	}
	flag.Parse()
	m, err := newModel(flag.Arg(0), *lines)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
