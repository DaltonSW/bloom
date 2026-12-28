// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
)

const heading = "Mission Control"

// headerFonts are the fonts the header can use, largest first.
var headerFonts = []*fig.Font{fonts.ANSICompact(), fonts.Doom(), fonts.Small(), fonts.Mini()}

// newHeader returns the heading, in the largest of headerFonts that fits, or
// in plain text when none does. Once it's started, a shine sweeps across its
// strokes now and then.
func newHeader() *fig.Display {
	return fig.NewDisplay(heading).
		Font(headerFonts...).
		Tone(style.Secondary, style.Primary, style.Info).
		By(fig.ByDiagonal).
		Light(fig.Shine)
}

// headerFont returns the name of the font the header uses in a window w
// cells wide.
func headerFont(w int) string {
	for _, f := range headerFonts {
		if fw, _ := f.Figure(heading, fig.Options{}).Size(); fw <= w {
			return f.Name()
		}
	}
	return "plain text"
}
