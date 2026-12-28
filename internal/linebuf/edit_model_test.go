// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package linebuf

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/clipperhouse/uax29/v2/graphemes"
)

// editParts are the parts that the edit model test makes lines and inserted
// text from. They are words, wide glyphs, combining marks, emoji, tabs,
// hyperlinks, and sequences that set and reset a style.
var editParts = []string{
	"word", "a", "longer", "日本", "\t", " ", "x-y", "é", "e\u0301", "👍🏽", "🇯🇵", "ok",
	"\x1b[31m", "\x1b[1;4m", "\x1b[m", "\x1b[0m", "\x1b[38;5;196m", "\x1b[48;2;1;2;3m",
	"\x1b[22m", "\x1b[39m", "\x1b]8;;https://x.dev\x1b\\", "\x1b]8;;\x1b\\",
}

// editPlain is how many of editParts hold no escape sequence.
const editPlain = 12

// randomText returns text of the given number of lines, made of editParts.
// The text is plain or styled. Some lines are empty, and now and then one is
// long enough to be kept as a long line.
func randomText(rng *rand.Rand, lines int) string {
	parts := editParts[:editPlain]
	if rng.IntN(3) == 0 {
		parts = editParts
	}
	var b strings.Builder
	long := false
	for l := range lines {
		if l > 0 {
			if rng.IntN(6) == 0 {
				b.WriteString("\r\n")
			} else {
				b.WriteByte('\n')
			}
		}
		n := rng.IntN(10)
		if !long && rng.IntN(150) == 0 {
			n, long = LongLineBytes/3+rng.IntN(100), true
		}
		for range n {
			b.WriteString(parts[rng.IntN(len(parts))])
			if rng.IntN(2) == 0 {
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}

// editBuf drives a store as a Buffer drives its own, for testing edits.
type editBuf struct{ Store }

func (b *editBuf) Replace(from, to Pos, text string) Change {
	c, _ := b.Store.Edit(TextEdit{From: from, To: to, Text: text})
	return c
}

func (b *editBuf) Insert(at Pos, text string) Change { return b.Replace(at, at, text) }

func (b *editBuf) Delete(from, to Pos) Change { return b.Replace(from, to, "") }

// Edit makes edits. It passes Store.Edit a copy, because Store.Edit sorts
// the edits in place.
func (b *editBuf) Edit(edits ...TextEdit) Change {
	c, _ := b.Store.Edit(slices.Clone(edits)...)
	return c
}

func (b *editBuf) Append(text string) { b.AppendLines(text) }

func (b *editBuf) SetContent(text string) {
	b.Clear()
	if text != "" {
		b.AppendText(text)
	}
}

func (b *editBuf) Offset(p Pos) int { return b.Store.Offset(b.Clamp(p)) }

// refBuf is the reference that the store is checked against. It holds the
// lines as they were given, in a slice, and computes everything else from
// them from scratch.
type refBuf struct {
	lines  []string
	memo   map[string]*refLine
	parser *ansi.Parser
}

// refLine is what the reference computes from a line. It depends on the line
// alone, so it is kept for each line asked for. It holds the line's text,
// the byte of the line that each byte of the text is at, and the places in
// the text that a position may be at.
type refLine struct {
	text   string
	at     []int
	bounds []int
}

// line returns what the reference computes from line s.
func (r *refBuf) line(s string) *refLine {
	if l, ok := r.memo[s]; ok {
		return l
	}
	if r.memo == nil {
		r.memo = map[string]*refLine{}
	}
	text, at := refTokens(s)
	l := &refLine{text: text, at: at}
	r.memo[s] = l
	return l
}

// lineBounds returns the bounds of the text of line s, as [refBounds] does.
func (r *refBuf) lineBounds(s string) []int {
	l := r.line(s)
	if l.bounds == nil {
		l.bounds = refBounds(l.text)
	}
	return l.bounds
}

// refSplit returns the lines of s, split as Append splits them.
func refSplit(s string) []string {
	out := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	for i := range out {
		out[i] = strings.TrimSuffix(out[i], "\r")
	}
	return out
}

// refTokens returns the text of line s without its escape sequences, and the
// byte of s that each byte of the text is at. s must be a line as the tests
// make them.
func refTokens(s string) (text string, at []int) {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == ansi.ESC {
			i += len(refSeq(s[i:]))
			continue
		}
		b.WriteByte(s[i])
		at = append(at, i)
		i++
	}
	return b.String(), at
}

// refSeq returns the escape sequence at the start of s. It must be a control
// sequence, or a hyperlink ended by ST or BEL.
func refSeq(s string) string {
	if strings.HasPrefix(s, "\x1b]") {
		for j := 2; j < len(s); j++ {
			switch {
			case s[j] == '\a':
				return s[:j+1]
			case s[j] == ansi.ESC && j+1 < len(s) && s[j+1] == '\\':
				return s[:j+2]
			}
		}
		return s
	}
	for j := 2; j < len(s); j++ {
		if s[j] >= 0x40 && s[j] <= 0x7e {
			return s[:j+1]
		}
	}
	return s
}

func refText(s string) string {
	t, _ := refTokens(s)
	return t
}

// refBounds returns the places in text that a position may be at. These are
// the starts of its grapheme clusters, and its end.
func refBounds(text string) []int {
	var out []int
	g := graphemes.FromString(text)
	for g.Next() {
		out = append(out, g.Start())
	}
	return append(out, len(text))
}

// raw converts byte col of the text of line s to a byte of s, just after the
// text before col. col must be one of the line's bounds.
func (r *refBuf) raw(s string, col int) int {
	if col == 0 {
		return 0
	}
	return r.line(s).at[col-1] + 1
}

func (r *refBuf) clamp(p Pos) Pos {
	switch {
	case len(r.lines) == 0 || p.Line < 0:
		return Pos{}
	case p.Line >= len(r.lines):
		last := len(r.lines) - 1
		return Pos{Line: last, Col: len(r.line(r.lines[last]).text)}
	}
	return Pos{Line: p.Line, Col: clampedCol(r.lineBounds(r.lines[p.Line]), max(p.Col, 0))}
}

// refPen is the style and hyperlink text is drawn in.
type refPen struct {
	style uv.Style
	link  uv.Link
}

func (p *refPen) same(q refPen) bool {
	a, b := p.style, q.style
	return a.Fg == b.Fg && a.Bg == b.Bg && a.UnderlineColor == b.UnderlineColor &&
		a.Underline == b.Underline && a.Attrs == b.Attrs && p.link == q.link
}

// read applies the escape sequences of s to p, reading them with parser.
func (p *refPen) read(s string, parser *ansi.Parser) {
	for i := 0; i < len(s); {
		j := strings.IndexByte(s[i:], ansi.ESC)
		if j < 0 {
			break
		}
		i += j
		seq := refSeq(s[i:])
		i += len(seq)
		switch {
		case strings.HasPrefix(seq, "\x1b["):
			parser.Reset()
			for j := range len(seq) {
				parser.Advance(seq[j])
			}
			if parser.Command() == 'm' {
				uv.ReadStyle(parser.Params(), &p.style)
			}
		case strings.HasPrefix(seq, "\x1b]8;"):
			uv.ReadLink([]byte(seq[2:len(seq)-len(refSeqEnd(seq))]), &p.link)
		}
	}
}

func refSeqEnd(seq string) string {
	if strings.HasSuffix(seq, "\a") {
		return "\a"
	}
	return "\x1b\\"
}

// ansiParser returns the parser that r reads escape sequences with. It is
// made only once, because its buffer is far bigger than any of the
// sequences.
func (r *refBuf) ansiParser() *ansi.Parser {
	if r.parser == nil {
		r.parser = ansi.NewParser()
	}
	return r.parser
}

// penAt returns the pen that text is drawn in at byte raw of line i.
func (r *refBuf) penAt(i, raw int) refPen {
	var p refPen
	for _, s := range r.lines[:i] {
		p.read(s, r.ansiParser())
	}
	p.read(r.lines[i][:raw], r.ansiParser())
	return p
}

// refStyleTo returns the sequences that change the style from from to to.
// They go after the text that an edit puts in.
func refStyleTo(from, to refPen) string {
	var s string
	f, t := from, to
	f.link, t.link = uv.Link{}, uv.Link{}
	if !f.same(t) {
		s = "\x1b[m"
		if !to.style.IsZero() {
			s += to.style.String()
		}
	}
	if from.link != to.link {
		if to.link.URL == "" {
			s += ansi.ResetHyperlink()
		} else {
			s += ansi.SetHyperlink(to.link.URL, to.link.Params)
		}
	}
	return s
}

// replace replaces the text from from to to with text, as the store does.
// from and to must be clamped and in order.
func (r *refBuf) replace(from, to Pos, text string) {
	if len(r.lines) == 0 {
		r.lines = []string{""}
	}
	first, last := r.lines[from.Line], r.lines[to.Line]
	ra, rb := r.raw(first, from.Col), r.raw(last, to.Col)
	pFrom, pTo := r.penAt(from.Line, ra), r.penAt(to.Line, rb)
	rest := last[rb:]
	var tail string
	if from != to && strings.Contains(rest, "\x1b") && !strings.Contains(text, "\x1b") && refText(rest) == "" {
		end := pTo
		end.read(rest, r.ansiParser())
		tail = refStyleTo(pFrom, end)
	} else {
		tail = refStyleTo(pFrom, pTo) + rest
	}
	segs := strings.Split(text, "\n")
	for i := range len(segs) - 1 {
		segs[i] = strings.TrimSuffix(segs[i], "\r")
	}
	segs[0] = first[:ra] + segs[0]
	segs[len(segs)-1] += tail
	r.lines = slices.Concat(r.lines[:from.Line], segs, r.lines[to.Line+1:])
}

// refEdit is an edit that the reference made. from and to are bytes of the
// text before the edit, with all lines joined by newlines. ins is the text
// put in.
type refEdit struct {
	from, to int
	ins      string
}

// edit makes edits as Store.Edit does, and returns them as refEdits, in
// order.
func (r *refBuf) edit(edits []TextEdit) []refEdit {
	if len(r.lines) == 0 {
		r.lines = []string{""}
	}
	type kept struct {
		from, to Pos
		text     string
		order    int
	}
	var ks []kept
	for i, e := range edits {
		from, to := r.clamp(e.From), r.clamp(e.To)
		if to.Before(from) {
			from, to = to, from
		}
		ok := true
		for _, k := range ks {
			if k.from.Before(to) && from.Before(k.to) {
				ok = false
			}
		}
		if ok {
			ks = append(ks, kept{from, to, e.Text, i})
		}
	}
	slices.SortStableFunc(ks, func(a, b kept) int {
		if c := a.from.Compare(b.from); c != 0 {
			return c
		}
		return a.to.Compare(b.to)
	})
	starts := lineStarts(r.texts())
	out := make([]refEdit, len(ks))
	for i, k := range ks {
		ins := strings.ReplaceAll(k.text, "\r\n", "\n")
		out[i] = refEdit{absOf(starts, k.from), absOf(starts, k.to), refText(ins)}
	}
	for _, k := range slices.Backward(ks) {
		if k.from != k.to || k.text != "" {
			r.replace(k.from, k.to, k.text)
		}
	}
	return out
}

func (r *refBuf) texts() []string {
	out := make([]string, len(r.lines))
	for i, s := range r.lines {
		out[i] = r.line(s).text
	}
	return out
}

// absOf returns the byte that p is at in the texts of all lines joined by
// newlines. starts is the byte that each text starts at.
func absOf(starts []int, p Pos) int { return starts[p.Line] + p.Col }

// lineStarts returns the byte that each of texts starts at when they are
// joined by newlines, followed by one past the end.
func lineStarts(texts []string) []int {
	out := make([]int, len(texts)+1)
	for i, t := range texts {
		out[i+1] = out[i] + len(t) + 1
	}
	return out
}

// posOfAbs is the inverse of absOf.
func posOfAbs(starts []int, off int) Pos {
	i, found := slices.BinarySearch(starts, off)
	if !found {
		i--
	}
	i = min(i, len(starts)-2)
	return Pos{Line: i, Col: off - starts[i]}
}

// refMap returns where byte p of the text is once edits are made.
func refMap(edits []refEdit, p int, after bool) int {
	delta := 0
	for _, e := range edits {
		switch {
		case p < e.from:
			return p + delta
		case p == e.from && (e.from < e.to || !after):
			return e.from + delta
		case p < e.to:
			return e.from + delta + len(e.ins)
		}
		delta += len(e.ins) - (e.to - e.from)
	}
	return p + delta
}

// snapRef is a snapshot taken in the model test, and what it held.
type snapRef struct {
	s     Snapshot
	lines []string
}

// TestEditModel makes long random runs of changes to a store and to the
// reference: edits, appends, setting, clearing, snapshots, and restores.
// After each change it checks that:
//
//   - The store holds the reference's lines.
//   - The widths, rows, positions, and offsets that the store computes match
//     those computed from scratch.
//   - The change maps positions as the reference does.
//   - The snapshots still hold what they did when they were taken.
func TestEditModel(t *testing.T) {
	t.Parallel()

	for seed := range uint64(3) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			runEditModel(t, rand.New(rand.NewPCG(seed, 7)), 100)
		})
	}
}

func runEditModel(t *testing.T, rng *rand.Rand, steps int) {
	t.Helper()
	var b editBuf
	r := &refBuf{}
	var snaps []snapRef
	seen, m := map[string]bool{}, newModel()
	// The checks choose what to read with a random source of their own. The
	// edits made are then the same however they are checked.
	check := rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64()))
	randPos := func() Pos {
		n := len(r.lines)
		line := rng.IntN(n+2) - 1
		if line >= 0 && line < n && rng.IntN(3) > 0 {
			return Pos{Line: line, Col: rng.IntN(len(r.line(r.lines[line]).text)+4) - 1}
		}
		return Pos{Line: line, Col: rng.IntN(40) - 2}
	}
	near := func(p Pos) Pos {
		q := Pos{Line: p.Line + rng.IntN(3), Col: rng.IntN(30)}
		if rng.IntN(3) == 0 {
			q.Line = p.Line
			q.Col = p.Col + rng.IntN(10)
		}
		return q
	}
	for i := range steps {
		var step string
		var edits []TextEdit
		before := r.texts()
		var change Change
		switch op := rng.IntN(30); {
		case op < 8:
			step = "replace"
			from := randPos()
			to := near(from)
			if rng.IntN(10) == 0 {
				to = randPos()
			}
			text := randomText(rng, 1+rng.IntN(2)*rng.IntN(4))
			if rng.IntN(4) == 0 {
				text = ""
			}
			edits = []TextEdit{{from, to, text}}
			switch rng.IntN(3) {
			case 0:
				change = b.Replace(from, to, text)
			case 1:
				if text == "" {
					change = b.Delete(from, to)
				} else {
					edits[0].To = from
					change = b.Insert(from, text)
				}
			default:
				change = b.Edit(edits...)
			}
		case op < 11:
			step = "type"
			at := randPos()
			for k := range 1 + rng.IntN(6) {
				text := editParts[rng.IntN(editPlain)]
				if k%3 == 2 {
					text = "\n"
				}
				before = r.texts()
				ref := r.edit([]TextEdit{{at, at, text}})
				c := b.Insert(at, text)
				checkChange(t, fmt.Sprintf("step %d, type %q", i, text), c, ref, before, r.texts())
				at = c.End()
			}
		case op < 14:
			step = "edit at once"
			for range 2 + rng.IntN(4) {
				from := randPos()
				edits = append(edits, TextEdit{from, near(from), randomText(rng, 1+rng.IntN(2))})
				if rng.IntN(3) == 0 {
					edits[len(edits)-1].To = from
				}
			}
			change = b.Edit(edits...)
		case op < 18:
			step = "append"
			text := randomText(rng, 1+rng.IntN(3))
			if rng.IntN(8) == 0 {
				text = randomText(rng, 200+rng.IntN(800))
			}
			b.Append(text)
			r.lines = append(r.lines, refSplit(text)...)
		case op < 19:
			step = "set content"
			text := randomText(rng, rng.IntN(300))
			b.SetContent(text)
			r.lines = nil
			if text != "" {
				r.lines = refSplit(text)
			}
		case op < 20:
			step = "clear"
			b.Clear()
			r.lines = nil
		case op < 24:
			step = "snapshot"
			snaps = append(snaps, snapRef{b.Snapshot(), slices.Clone(r.lines)})
		case op < 27 && len(snaps) > 0:
			step = "restore"
			sn := snaps[rng.IntN(len(snaps))]
			b.Restore(sn.s)
			r.lines = slices.Clone(sn.lines)
		default:
			step = "delete lines"
			if len(r.lines) == 0 {
				continue
			}
			a := rng.IntN(len(r.lines))
			e := a + rng.IntN(len(r.lines)-a+1)
			edits = []TextEdit{{Pos{Line: a}, Pos{Line: e}, ""}}
			change = b.Delete(Pos{Line: a}, Pos{Line: e})
		}
		label := fmt.Sprintf("step %d, %s", i, step)
		if edits != nil {
			ref := r.edit(edits)
			checkChange(t, label, change, ref, before, r.texts())
		}
		checkStoreEdits(t, label, &b, r, check, seen, m)
		for k, sn := range snaps {
			if sn.s.Len() != len(sn.lines) || sn.s.String() != strings.Join(sn.lines, "\n") {
				t.Fatalf("%s: snapshot %d changed", label, k)
			}
		}
	}
}

// checkChange fails t unless change c maps positions of the text before as
// the reference's edits do, and ends where the last edit ends. It checks
// every position of the lines that edits are on and of the lines next to
// those. The edits only move the other lines, so for those it checks
// positions at the ends and in the middle.
func checkChange(t *testing.T, step string, c Change, edits []refEdit, before, after []string) {
	t.Helper()
	if len(before) == 0 {
		before = []string{""}
	}
	bs, as := lineStarts(before), lineStarts(after)
	near := make([]bool, len(before))
	for _, e := range edits {
		from, to := posOfAbs(bs, e.from).Line, posOfAbs(bs, e.to).Line
		for line := max(from-1, 0); line <= min(to+1, len(before)-1); line++ {
			near[line] = true
		}
	}
	check := func(p Pos) {
		abs := absOf(bs, p)
		for _, after := range []bool{false, true} {
			want := posOfAbs(as, refMap(edits, abs, after))
			if got := c.Map(p, after); got != want {
				t.Fatalf("%s: %v maps to %v (after %v), want %v; edits %+v", step, p, got, after, want, edits)
			}
		}
	}
	for line, text := range before {
		if near[line] || len(text) <= 8 {
			for col := 0; col <= len(text); col++ {
				check(Pos{Line: line, Col: col})
			}
			continue
		}
		for _, col := range []int{0, 1, len(text) / 2, len(text) - 1, len(text)} {
			check(Pos{Line: line, Col: col})
		}
	}
	if len(edits) > 0 {
		last := edits[len(edits)-1]
		delta := 0
		for _, e := range edits[:len(edits)-1] {
			delta += len(e.ins) - (e.to - e.from)
		}
		if want := posOfAbs(as, last.from+delta+len(last.ins)); c.End() != want {
			t.Fatalf("%s: change ends at %v, want %v", step, c.End(), want)
		}
	}
}

// editKeys are the widths and modes that the edit model test checks rows at.
// Each time, it checks editCheckKeys of them, in a random order. That is as
// many as a node caches rows for. Some checks therefore read rows that were
// kept through an edit, and some read rows that were computed again.
var editKeys = []rowKey{
	{ansi.GraphemeWidth, Words, 9},
	{ansi.GraphemeWidth, Chars, 31},
	{ansi.WcWidth, Words, 17},
}

const editCheckKeys = 2

// longProbes is about how many places checkStoreEdits checks in a line of
// more than 2000 bytes. It is limited because Offset and PosOf scan such a
// line from its start.
const longProbes = 24

// checkStoreEdits fails t unless b holds r's lines, and computes from them
// what m computes from scratch.
//
// seen holds the lines checked before. The places within a line depend on
// the line alone, so for a line in seen they are not checked again. Only its
// text, and where it starts and ends, are checked again, and only when
// probeOrder picks it.
//
// Clamping a long line is checked each time, because it starts from
// checkpoints that the store keeps for the line.
func checkStoreEdits(t *testing.T, step string, b *editBuf, r *refBuf, rng *rand.Rand, seen map[string]bool, m *model) {
	t.Helper()
	n := len(r.lines)
	if b.Len() != n {
		t.Fatalf("%s: %d lines, want %d", step, b.Len(), n)
	}
	if got, want := b.String(), strings.Join(r.lines, "\n"); got != want {
		for i := range min(n, b.Len()) {
			if b.Line(i) != r.lines[i] {
				t.Fatalf("%s: line %d is %q, want %q", step, i, b.Line(i), r.lines[i])
			}
		}
		t.Fatalf("%s: String differs", step)
	}
	order := probeOrder(n, rng)
	probed := make([]bool, n)
	for _, i := range order {
		probed[i] = true
	}
	off := 0
	for i, s := range r.lines {
		if b.Line(i) != s {
			t.Fatalf("%s: line %d is %q, want %q", step, i, b.Line(i), s)
		}
		again := seen[s]
		seen[s] = true
		if again && !probed[i] && len(s) < LongLineBytes {
			off += len(s) + 1
			continue
		}
		l := r.line(s)
		text, at, bounds := l.text, l.at, r.lineBounds(s)
		if b.Text(i) != text {
			t.Fatalf("%s: line %d's text is %q, want %q", step, i, b.Text(i), text)
		}
		every, everyBound := 1, 1
		if len(s) > 2000 {
			every, everyBound = max(len(text)/longProbes, 1), max(len(bounds)/longProbes, 1)
		}
		bound := 0 // the bound at or before col
		for col := -1; (!again || len(s) >= LongLineBytes) && col <= len(text)+1; col++ {
			for bound+1 < len(bounds) && bounds[bound+1] <= col {
				bound++
			}
			if col%every != 0 && col < len(text) {
				continue
			}
			p, want := Pos{Line: i, Col: col}, Pos{Line: i, Col: bounds[bound]}
			if col < 0 {
				want.Col = 0
			}
			if got := b.Clamp(p); got != want {
				t.Fatalf("%s: %v clamps to %v, want %v", step, p, got, want)
			}
		}
		for k, col := range bounds {
			if (again || k%everyBound != 0) && k != 0 && k != len(bounds)-1 {
				continue
			}
			p := Pos{Line: i, Col: col}
			o := b.Offset(p)
			if want := off + r.raw(s, col); o != want {
				t.Fatalf("%s: %v is at byte %d, want %d", step, p, o, want)
			}
			if got := b.PosOf(o); got != p {
				t.Fatalf("%s: byte %d is at %v, want %v", step, o, got, p)
			}
		}
		// Each byte of the line is at the last bound at or before the text
		// that comes before the byte.
		if !again && len(s) < 2000 {
			col := 0
			bound = 0
			for r := 0; r <= len(s); r++ {
				for col < len(at) && at[col] < r {
					col++
				}
				for bound+1 < len(bounds) && bounds[bound+1] <= col {
					bound++
				}
				want := Pos{Line: i, Col: bounds[bound]}
				if got := b.PosOf(off + r); got != want {
					t.Fatalf("%s: byte %d of line %d is at %v, want %v", step, r, i, got, want)
				}
			}
		}
		off += len(s) + 1
	}
	if got, want := b.End(), r.clamp(Pos{Line: n}); got != want {
		t.Fatalf("%s: ends at %v, want %v", step, got, want)
	}
	if n == 0 {
		return
	}
	for _, method := range modelMethods {
		got := b.Measure(method)
		widest := 0
		for _, s := range r.lines {
			widest = max(widest, int(m.width(s, method)&widthMask))
		}
		if got.Widest != widest {
			t.Fatalf("%s: widest %d, want %d", step, got.Widest, widest)
		}
		for _, i := range order {
			if want := int(m.width(r.lines[i], method) & widthMask); got.Width(i) != want {
				t.Fatalf("%s: line %d is %d wide, want %d", step, i, got.Width(i), want)
			}
		}
	}
	keys := slices.Clone(editKeys)
	rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for _, k := range keys[:editCheckKeys] {
		got := b.Index(k.method, k.mode, k.width)
		before := make([]int, n+1)
		for i, s := range r.lines {
			before[i+1] = before[i] + m.rowsOf(s, k)
		}
		if got.Total() != before[n] {
			t.Fatalf("%s %+v: %d rows, want %d", step, k, got.Total(), before[n])
		}
		for _, i := range order {
			if want := before[i+1] - before[i]; got.RowsOf(i) != want || got.RowsBefore(i) != before[i] {
				t.Fatalf("%s %+v: line %d takes rows %d after %d, want %d after %d",
					step, k, i, got.RowsOf(i), got.RowsBefore(i), want, before[i])
			}
		}
	}
}

// TestSnapshotsWhileEditing reads snapshots in other goroutines while the
// store they were taken of is changed. The store is edited, appended to,
// measured, and wrapped at changing widths. The race detector then finds any
// write to what the snapshots read.
func TestSnapshotsWhileEditing(t *testing.T) {
	t.Parallel()

	type taken struct {
		s     Snapshot
		lines []string
	}
	rng := rand.New(rand.NewPCG(5, 6))
	var b editBuf
	b.SetContent(randomText(rng, 2000))
	snaps := make(chan taken)
	// Readers report with t.Errorf and keep draining, so a failure can't
	// leave the writer blocked on a send.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for sn := range snaps {
				if sn.s.Len() != len(sn.lines) {
					t.Errorf("a snapshot of %d lines has %d", len(sn.lines), sn.s.Len())
					continue
				}
				for i, line := range sn.s.Lines(0) {
					if line != sn.lines[i] || sn.s.Line(i) != line || PlainText(sn.s.Line(i), ansi.GraphemeWidth) != refText(line) {
						t.Errorf("line %d of a snapshot differs", i)
						break
					}
				}
				if sn.s.String() != strings.Join(sn.lines, "\n") {
					t.Error("a snapshot's text differs")
				}
			}
		})
	}
	for i := range 400 {
		switch rng.IntN(4) {
		case 0:
			b.Append(randomText(rng, 1))
		default:
			from := Pos{Line: rng.IntN(b.Len()), Col: rng.IntN(20)}
			to := Pos{Line: from.Line + rng.IntN(3), Col: rng.IntN(20)}
			b.Replace(from, to, randomText(rng, 1+rng.IntN(2)))
		}
		// Each width is used for a few edits, and then changed. This covers
		// rows kept through edits, and rows computed again for the whole
		// store.
		b.Index(ansi.GraphemeWidth, Words, 20+i/5%40)
		b.Measure(ansi.WcWidth)
		if i%10 == 0 {
			lines := make([]string, b.Len())
			for k := range lines {
				lines[k] = b.Line(k)
			}
			snaps <- taken{b.Snapshot(), lines}
		}
	}
	close(snaps)
	wg.Wait()
}

// TestRestoreKeepsMeasures checks that a store restored to a snapshot keeps
// what was computed about its lines, rather than measure them again. It also
// checks that a snapshot can be restored into another store.
func TestRestoreKeepsMeasures(t *testing.T) {
	t.Parallel()

	b := logLikeStore(5000)
	b.Index(ansi.GraphemeWidth, Words, 30)
	before := b.Snapshot()
	b.Replace(Pos{2500, 3}, Pos{2600, 1}, "edit")
	b.Index(ansi.GraphemeWidth, Words, 30)
	b.Restore(before)
	if !b.Kept(ansi.GraphemeWidth, Words, 30) {
		t.Fatal("a restored store measures its lines again")
	}
	var other editBuf
	other.Restore(before)
	if other.String() != before.String() || other.Len() != 5000 {
		t.Fatal("another store restored a snapshot wrong")
	}
	other.Insert(Pos{}, "x")
	if before.Line(0) == other.Line(0) || b.Line(0) != before.Line(0) {
		t.Fatal("editing a store restored from another changed the snapshot")
	}
}

// logLikeStore returns a store of n lines like those of a log.
func logLikeStore(n int) *editBuf {
	var b editBuf
	for i := range n {
		b.AppendLines(fmt.Sprintf("\x1b[2m%07d\x1b[m GET /api/v1/items/%d served in %dms by worker-%02d %s",
			i, i*7, i%97, i%32, strings.Repeat("lorem ipsum ", 3+i%24)))
	}
	return &b
}

// FuzzStoreReplace checks a replace against the reference, on lines made of
// the same parts as in the model test.
func FuzzStoreReplace(f *testing.F) {
	f.Add([]byte{1, 2, 3, 0xff, 4, 5}, []byte{0xff, 7}, 0, 1, 1, 0)
	f.Add([]byte{12, 13, 1, 0xff, 14, 2, 0xff, 20}, []byte{3}, 1, 0, 2, 4)
	f.Fuzz(func(t *testing.T, content, text []byte, fl, fc, tl, tc int) {
		build := func(bs []byte) string {
			var s strings.Builder
			for _, c := range bs {
				if c == 0xff {
					s.WriteByte('\n')
					continue
				}
				s.WriteString(editParts[int(c)%len(editParts)])
			}
			return s.String()
		}
		in, ins := build(content), build(text)
		var b editBuf
		b.SetContent(in)
		r := &refBuf{}
		if in != "" {
			r.lines = refSplit(in)
		}
		edit := TextEdit{Pos{fl % 8, fc % 64}, Pos{tl % 8, tc % 64}, ins}
		before := r.texts()
		c := b.Edit(edit)
		checkChange(t, "replace", c, r.edit([]TextEdit{edit}), before, r.texts())
		if got, want := b.String(), strings.Join(r.lines, "\n"); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}
