// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig_test

import (
	"fmt"
	"image/color"
	"os"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
	uv "github.com/charmbracelet/ultraviolet"
)

func BenchmarkParse(b *testing.B) {
	data, err := os.ReadFile("fonts/data/standard.flf.gz")
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, perr := fig.Parse(data); perr != nil {
			b.Fatal(perr)
		}
	}
}

// BenchmarkLayout lays out text that the font does not remember. It cycles
// through more texts than a font keeps figures for.
func BenchmarkLayout(b *testing.B) {
	f := fonts.Standard()
	texts := make([]string, 1000)
	for i := range texts {
		texts[i] = fmt.Sprintf("Hello, World! %03d", i)
	}
	i := 0
	for b.Loop() {
		f.Figure(texts[i%len(texts)], fig.Options{})
		i++
	}
}

func BenchmarkRenderCached(b *testing.B) {
	f := fonts.Standard().Figure("Hello, World!", fig.Options{})
	p := fig.Gradient(color.White, color.Black).By(fig.ByDiagonal)
	for b.Loop() {
		f.Render(p)
	}
}

// BenchmarkRenderPaintFunc renders a figure with a paint that cannot be
// cached, so the paint is called for every cell each time.
func BenchmarkRenderPaintFunc(b *testing.B) {
	f := fonts.Standard().Figure("Hello, World!", fig.Options{})
	p := fig.PaintFunc(func(_ *fig.Figure, c fig.Cell) uv.Style {
		return uv.Style{Fg: color.Gray{Y: uint8(c.X * 4)}}
	})
	for b.Loop() {
		f.Render(p)
	}
}

// BenchmarkEachFrame draws one frame of text that is revealed letter by
// letter. Each glyph is a layer with its own effects.
func BenchmarkEachFrame(b *testing.B) {
	r := bloom.New()
	p := fig.Gradient(color.White, color.Black)
	i := 0
	for b.Loop() {
		t := float64(i%100) / 100
		r.Render(120, 10, fig.Text("Hello, World!").Paint(p).Each(t, fx.Slide{From: bloom.Top}, fx.Fade{}))
		i++
	}
}
