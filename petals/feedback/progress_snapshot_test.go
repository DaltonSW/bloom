// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package feedback

import (
	"strconv"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep/snapshot"
)

// bars draws one bar of each kind, each in its own row after a label. The
// kinds are blocks with a rate and the time left, a gradient, the percent
// inside, segments, a thin line, a sweep while the total isn't known, a
// gradient across the whole bar, and colors by threshold.
func bars(sc style.Scope) bloom.Child {
	at := func(st ProgressStyles) *Progress {
		p, _ := clockedBar(st)
		return p
	}
	labeled := func(label string, p *Progress, v float64) bloom.Child {
		p.Set(v)
		return bloom.Row(bloom.Fixed(6, bloom.Text(label).Truncate()), bloom.Fill(p)).Gap(1)
	}

	download, tick := clockedBar(DefaultProgressStyles(sc))
	download.Total(30e6).Unit(Bytes).Readouts(Percent | Rate | ETA)
	download.Start()
	tick(time.Second)

	inside := DefaultProgressStyles(sc)
	inside.Inside = true
	sweep, swept := clockedBar(ProgressStylesFor(sc, BlockBar, style.Primary, style.Secondary))
	sweep.Total(0)
	sweep.Start()
	swept(sweep.st().Sweep * 2 / 3)
	across := DefaultProgressStyles(sc)
	across.Color = GradientAcross(sc.ToneText(style.Success).GetForeground(), sc.ToneText(style.Warning).GetForeground(),
		sc.ToneText(style.Danger).GetForeground())
	threshold := DefaultProgressStyles(sc)
	threshold.Color, threshold.TintPercent = Thresholds(sc, 0.7, 0.9), true

	return bloom.Column(
		labeled("fetch", download, 18.6e6),
		labeled("blend", at(ProgressStylesFor(sc, BlockBar, style.Primary, style.Secondary)), 0.43),
		labeled("build", at(inside), 0.62),
		labeled("deploy", at(ProgressStylesFor(sc, SegmentBar, style.Success)).Total(10).Readouts(Count), 7),
		labeled("line", at(ProgressStylesFor(sc, LineBar, style.Info)), 0.553),
		bloom.Row(bloom.Fixed(6, bloom.Text("sweep")), bloom.Fill(sweep)).Gap(1),
		labeled("heat", at(across), 0.6),
		labeled("/", at(threshold), 0.42),
		labeled("/home", at(threshold), 0.78),
		labeled("/var", at(threshold), 0.95),
	)
}

func TestProgressVariants(t *testing.T) {
	t.Parallel()

	for name, sc := range spinDepths() {
		for _, w := range []int{48, 24} {
			t.Run(name+"/"+strconv.Itoa(w), func(t *testing.T) {
				t.Parallel()
				// WithSpinners keeps the bars' glyphs, which the snapshot
				// would otherwise take for a spinner's.
				snapshot.RequireEqual(t, bloom.New().Render(w, 10, bars(sc)), snapshot.WithSpinners(true))
			})
		}
	}
}
