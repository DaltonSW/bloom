// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"image/color"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep/snapshot"
	"github.com/charmbracelet/x/ansi"
)

// themes returns a theme for each color depth that snapshots are drawn in.
// The true color theme defines its own 16 colors, so its colors can
// be mixed.
func themes() map[string]*style.Theme {
	var term [16]color.Color
	for i, hex := range []string{
		"#15161e", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6",
		"#414868", "#ff899d", "#9fe044", "#faba4a", "#8db0ff", "#c7a9ff", "#a4daff", "#c0caf5",
	} {
		term[i] = lipgloss.Color(hex)
	}
	return map[string]*style.Theme{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), ANSI: term, Paint: true,
		}, style.DepthTrue)),
		"16":      style.New(style.Derive(style.Colors{}, style.Depth16)),
		"nocolor": style.New(style.Derive(style.Colors{}, style.DepthNone)),
	}
}

// lightAt sets how far through its loop a started display's light is.
func (d *Display) lightAt(t float64) *Display {
	d.loop = anim.NewSequence(t, anim.Hold(time.Hour))
	d.loop.Play()
	return d
}

func TestDisplaySnapshots(t *testing.T) {
	t.Parallel()

	two := []style.Tone{style.Primary, style.Info}
	row := func(h int, cs ...bloom.Child) bloom.Child { return bloom.Fixed(h, bloom.Row(cs...).Gap(2)) }
	for name, theme := range themes() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Each subtest has a root of its own, because they run in parallel.
			// WithSpinners keeps the blocks, which the snapshot would otherwise
			// replace.
			check := func(t *testing.T, w, h int, rows ...bloom.Child) {
				t.Helper()
				s := bloom.New(bloom.WithTheme(theme)).Render(w, h, bloom.Column(rows...))
				snapshot.RequireEqual(t, s, snapshot.WithSpinners(true))
			}

			t.Run("looks", func(t *testing.T) {
				t.Parallel()
				var rows []bloom.Child
				for _, l := range Looks() {
					rows = append(rows, row(l.Fonts()[0].Info().Height+1,
						bloom.Fixed(64, NewDisplay("Up 12:48").Look(l)),
						bloom.Fixed(64, NewDisplay("99.98%").Look(l).Tone(two...))))
				}
				check(t, 130, 22, rows...)
			})
			t.Run("sizes", func(t *testing.T) {
				t.Parallel()
				var rows []bloom.Child
				for _, w := range []int{48, 24, 15, 10, 5, 3} {
					rows = append(rows, row(6, bloom.Fixed(w, NewDisplay("Bloom").Tone(two...).By(ByGlyph))))
				}
				check(t, 48, 36, rows...)
			})
			t.Run("lights", func(t *testing.T) {
				t.Parallel()
				var rows []bloom.Child
				for _, l := range []Light{Steady, Wave, Shine, Flicker} {
					var big, small []bloom.Child
					for _, at := range []float64{0.1, 0.23, 0.37} {
						d := func() *Display { return NewDisplay("Deploy").Tone(two...).Light(l).lightAt(at) }
						big = append(big, bloom.Fixed(34, d()))
						small = append(small, bloom.Fixed(34, d()))
					}
					rows = append(rows, row(6, big...), row(2, small...))
				}
				check(t, 106, 32, rows...)
			})
			t.Run("motion", func(t *testing.T) {
				t.Parallel()
				change, reveal := NewDisplay("12:59").Look(Segment), NewDisplay("12:59").Look(Segment)
				change.change.Set("13:00")
				change.change.v = anim.NewValue(0.5)
				reveal.reveal = anim.NewValue(0.5)
				check(t, 80, 5, row(5, bloom.Fixed(38, change), bloom.Fixed(38, reveal)))
			})
		})
	}
}

// TestDisplayFits checks which font each look steps down to as space
// runs short.
func TestDisplayFits(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		text string
		look Look
		w, h int
		want string // the font's name, or empty for the plain text cut off
	}{
		{"BLOOM", Block, 60, 5, "block-wide"},
		{"BLOOM", Block, 30, 5, "block-tall"},
		{"BLOOM", Block, 60, 4, "block-half"},
		{"BLOOM", Block, 15, 9, "block-quarter"},
		{"BLOOM", Block, 9, 9, "spaced"},
		{"BLOOM", Block, 60, 1, "spaced"},
		{"BLOOM", Block, 5, 9, "plain"},
		{"BLOOM", Block, 4, 9, ""},
		{"12:48", Segment, 40, 5, "segment-tall"},
		{"12:48", Segment, 40, 3, "segment"},
		{"12:48", Segment, 40, 2, "plain"},
		{"BLOOM", Outline, 80, 6, "outline-wide"},
		{"BLOOM", Outline, 50, 6, "outline"},
		{"BLOOM", Outline, 80, 5, "spaced"},
		{"BLOOM", SmallCaps, 9, 1, "small-caps-spaced"},
		{"BLOOM", SmallCaps, 8, 1, "small-caps"},
		// Characters that the larger fonts lack are never left out.
		{"5€", Block, 60, 9, "spaced"},
		{"花見", Block, 60, 9, ""},
		{"", Block, 60, 9, "block-wide"},
	} {
		d := NewDisplay(tt.text).Look(tt.look)
		st := d.styles.Get()
		var got string
		size := bloom.Size{W: tt.w, H: tt.h}
		if f, _, _ := d.node(&st).pick(size); f != nil {
			got = f.Name()
		}
		if got != tt.want {
			t.Errorf("%q in %v at %dx%d is in %q, want %q", tt.text, tt.look, tt.w, tt.h, got, tt.want)
		}
		if s := d.Measure(size); s.W > tt.w || s.H > tt.h {
			t.Errorf("%q in %v at %dx%d measures %v", tt.text, tt.look, tt.w, tt.h, s)
		}
	}
	if got := ansi.Strip(bloom.Render(4, 1, NewDisplay("花見月"))); got != "花…" && got != "花… " {
		t.Errorf("text in no font is drawn as %q", got)
	}
}

// TestDisplayFont checks that a display steps down through the fonts it's
// given, then to the plain text, which is painted as the others are.
func TestDisplayFont(t *testing.T) {
	t.Parallel()

	d := NewDisplay("Hi").Font(Standard()).Tone(style.Primary, style.Info)
	st := d.styles.Get()
	for w, want := range map[int]string{20: "standard", 5: "plain"} {
		if f, _, _ := d.node(&st).pick(bloom.Size{W: w, H: 9}); f == nil || f.Name() != want {
			t.Errorf("in %d cells it uses %v, want %s", w, f, want)
		}
	}
	d.Font()
	if len(d.styles.Get().Fonts) != len(Block.Fonts()) {
		t.Error("with no fonts, it doesn't use the look's")
	}
}

// TestLookFonts checks that the fonts of the looks can be read, and that a
// number is as wide whatever its digits, so that a counter doesn't jitter.
func TestLookFonts(t *testing.T) {
	t.Parallel()

	for _, l := range append(Looks(), Look(99)) {
		for _, f := range l.Fonts() {
			if err := f.Err(); err != nil {
				t.Errorf("%s: %v", f.Name(), err)
			}
			want, _ := f.Figure("8:88.8", Options{}).Size()
			for _, s := range []string{"1:11.1", "4:07.2", "9:35.6"} {
				if got, _ := f.Figure(s, Options{}).Size(); got != want {
					t.Errorf("%s: %q is %d wide, want %d", f.Name(), s, got, want)
				}
			}
			for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789.,:;!?%+-/'\"()#&" {
				if !f.Has(r) {
					t.Errorf("%s has no %q", f.Name(), r)
				}
			}
		}
	}
}

// play runs cmd, and the commands that d returns from it, until d is still.
func play(t *testing.T, d *Display, cmd tea.Cmd) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); cmd != nil; {
		if time.Now().After(end) {
			t.Fatal("it never ended")
		}
		cmd, _ = d.Update(cmd())
	}
	if d.animating() {
		t.Fatal("it's still moving with no command to move it")
	}
}

func TestDisplayTo(t *testing.T) {
	t.Parallel()

	st := StylesFor(style.Default().Scope, Segment)
	st.ChangeTime, st.RevealTime = 60*time.Millisecond, 60*time.Millisecond
	draw := func(d *Display) string { return ansi.Strip(bloom.Render(30, 5, d)) }
	want := draw(NewDisplay("13:00").Styles(st))

	d := NewDisplay("12:59").Styles(st)
	before := draw(d)
	if d.To("12:59") != nil {
		t.Error("changing to the same text moves something")
	}
	cmd := d.To("13:00")
	if d.Text() != "13:00" {
		t.Errorf("Text is %q before the change ends", d.Text())
	}
	if got := draw(d); got != before {
		t.Errorf("the change starts at\n%s\nwant\n%s", got, before)
	}
	play(t, d, cmd)
	if got := draw(d); got != want {
		t.Errorf("the change ends at\n%s\nwant\n%s", got, want)
	}

	cmd = d.Reveal()
	if got := draw(d); got == want {
		t.Error("all the letters show at the start of a reveal")
	}
	play(t, d, cmd)
	if got := draw(d); got != want {
		t.Errorf("the reveal ends at\n%s\nwant\n%s", got, want)
	}

	if got := draw(d.Set("12:59")); got != before {
		t.Errorf("Set draws\n%s\nwant\n%s", got, before)
	}
	if again, used := d.Update("another message"); again != nil || used {
		t.Error("it used a message that isn't its own")
	}
}

// TestDisplayRevealAndTo checks a change during a reveal, and a reveal during
// a change. Either way, the letters come in with the new text.
func TestDisplayRevealAndTo(t *testing.T) {
	t.Parallel()

	draw := func(d *Display) string { return ansi.Strip(bloom.Render(30, 5, d)) }
	blank := draw(NewDisplay(""))
	for name, start := range map[string]func(d *Display) tea.Cmd{
		"to during a reveal": func(d *Display) tea.Cmd {
			cmd := d.Reveal()
			if d.To("13:00") != nil {
				t.Error("To moves the text during a reveal")
			}
			return cmd
		},
		"reveal during a change": func(d *Display) tea.Cmd {
			d.To("13:00")
			return d.Reveal()
		},
	} {
		st := StylesFor(style.Default().Scope, Segment)
		st.RevealTime = 60 * time.Millisecond
		d := NewDisplay("12:59").Styles(st)
		cmd := start(d)
		if got := draw(d); got != blank {
			t.Errorf("%s: it starts at\n%s\nwant no letters", name, got)
		}
		play(t, d, cmd)
		if got, want := draw(d), draw(NewDisplay("13:00").Styles(st)); got != want {
			t.Errorf("%s: it ends at\n%s\nwant\n%s", name, got, want)
		}
	}
}

// TestLightStopsWithMotion checks that a started light stops at the next
// message once the display is drawn with a theme that allows less motion.
func TestLightStopsWithMotion(t *testing.T) {
	t.Parallel()

	for _, level := range []anim.MotionLevel{anim.Reduced, anim.Off} {
		theme := style.New(style.Derive(style.Colors{}, style.DepthTrue), style.WithMotion(level))
		d := NewDisplay("1").Light(Wave)
		cmd := d.Start() // before it's drawn, so it doesn't know the theme
		bloom.New(bloom.WithTheme(theme)).Render(9, 5, d)
		if _, used := d.Update("another message"); used {
			t.Errorf("at %v, stopping used a message that isn't its own", level)
		}
		play(t, d, cmd)
		if d.Started() {
			t.Errorf("at %v, it's still started", level)
		}
	}
}

// TestDisplayMotion checks what moves at each level of motion.
func TestDisplayMotion(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		level              anim.MotionLevel
		to, reveal, lights bool
	}{
		{anim.Full, true, true, true},
		{anim.Reduced, true, true, false},
		{anim.Off, false, false, false},
	} {
		theme := style.New(style.Derive(style.Colors{}, style.DepthTrue), style.WithMotion(tt.level))
		root := bloom.New(bloom.WithTheme(theme))
		d := NewDisplay("1").Light(Wave)
		root.Render(9, 5, d)
		if got := d.To("2") != nil; got != tt.to {
			t.Errorf("at %v, To moves: %v", tt.level, got)
		}
		if got := d.Reveal() != nil; got != tt.reveal {
			t.Errorf("at %v, Reveal moves: %v", tt.level, got)
		}
		if got := d.Start() != nil; got != tt.lights || d.Started() != tt.lights {
			t.Errorf("at %v, Start moves: %v, and Started is %v", tt.level, got, d.Started())
		}
		d.Stop()
		if d.Started() {
			t.Error("it's started after Stop")
		}
		if d.Text() != "2" {
			t.Errorf("at %v, the text is %q", tt.level, d.Text())
		}
		for _, e := range allowed(tt.level, []fx.Effect{fx.Slide{From: fx.Top}}) {
			if fx.Moves(e) && tt.level != anim.Full {
				t.Errorf("at %v, %T moves cells", tt.level, e)
			}
		}
	}
	if NewDisplay("1").Start() != nil {
		t.Error("a steady display moves")
	}
}

// TestLightIsRenderedOnce checks that a figure keeps every frame of a loop
// of light, so that going around again renders nothing.
func TestLightIsRenderedOnce(t *testing.T) {
	t.Parallel()

	const text = "RENDERED ONCE" // which no other test draws
	loop := func() {
		for i := range lightSteps {
			d := NewDisplay(text).Light(Wave).lightAt((float64(i) + 0.5) / lightSteps)
			bloom.Render(140, 5, d)
		}
	}
	loop()
	f := blockWideFont.Figure(text, Options{})
	n := len(f.renders)
	if n != lightSteps {
		t.Fatalf("a loop has %d frames, want %d", n, lightSteps)
	}
	loop()
	if len(f.renders) != n {
		t.Errorf("a second loop rendered %d more", len(f.renders)-n)
	}
}

// TestFlickerFails checks that a letter fails at some point of the loop, and
// that the text is whole for most of it.
func TestFlickerFails(t *testing.T) {
	t.Parallel()

	for n := 1; n < 12; n++ {
		failed := 0
		for step := range lightSteps {
			for i := range n {
				if flicker(step, i, n) < -0.5 {
					failed++
					break
				}
			}
		}
		if failed == 0 || failed > lightSteps/2 {
			t.Errorf("%d letters: some fail in %d of %d steps", n, failed, lightSteps)
		}
	}
}

func BenchmarkDisplayLight(b *testing.B) {
	root := bloom.New(bloom.WithTheme(themes()["truecolor"]))
	d := NewDisplay("DEPLOYING").Tone(style.Primary, style.Info).Light(Wave)
	i := 0
	for b.Loop() {
		root.Render(100, 5, d.lightAt(float64(i%lightSteps)/lightSteps))
		i++
	}
}
