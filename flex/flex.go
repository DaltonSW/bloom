// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package flex shares a fixed number of terminal cells between tracks, which
// are the rows or columns of a container. It uses only integer arithmetic.
//
// [Split] decides sizes and [Place] decides positions. Neither allocates when
// given a destination slice with enough capacity, so both are safe to call on
// every frame.
//
// See the [documentation] for guides and examples. It is also available for
// LLMs and agents as [llms.txt].
//
// [documentation]: https://bloomfx.dev/
// [llms.txt]: https://bloomfx.dev/llms.txt
package flex

import (
	"slices"
	"strconv"
)

// Collapsed is the size [Split] reports for a track it dropped because the
// tracks did not fit the budget.
const Collapsed = -1

// Track describes how one child takes part in sharing the main axis.
type Track struct {
	// Basis is the size before growing or shrinking.
	Basis int
	// Min and Max clamp the final size. A Max of zero or less is unbounded.
	Min, Max int
	// Grow is this track's share of leftover space, relative to the Grow of
	// the other tracks.
	Grow int
	// Shrink is this track's share of any deficit, weighted by its basis. A
	// track with a Shrink of zero never goes below its basis.
	Shrink int
	// Collapse makes the track collapsible when it is above zero. When even
	// the minimum sizes do not fit, collapsible tracks are dropped. The one
	// with the lowest Collapse goes first, and when several are tied, the
	// last of them. With [ShrinkFromEnd], tracks are dropped earlier, when
	// the sizes before shrinking do not fit (see [Split]).
	Collapse int
}

// Fixed returns a track of exactly n cells.
func Fixed(n int) Track { return Track{Basis: n, Min: n, Max: n} }

// Fill returns a track that starts empty and takes a share of the leftover
// space in proportion to weight.
func Fill(weight int) Track { return Track{Grow: weight, Shrink: 1} }

// Auto returns a track that starts at its content size n and can shrink.
func Auto(n int) Track { return Track{Basis: n, Shrink: 1} }

// floor returns the smallest size the track can be given.
func (t Track) floor() int {
	if t.Shrink <= 0 {
		return t.clamp(t.Basis)
	}
	return max(t.Min, 0)
}

// least returns the size the track counts as when [Split] decides whether to
// collapse tracks. This is its floor, or with [ShrinkFromEnd], its basis.
func (t Track) least(shrink Shrinking) int {
	if shrink == ShrinkFromEnd {
		return t.clamp(t.Basis)
	}
	return t.floor()
}

// spaced reports whether a gap is counted for the track when [Split] decides
// whether to collapse tracks. The track must not be empty. With
// [ShrinkFromEnd], a gap is counted only if the track has cells at its
// basis, because a track left with no cells takes no gap (see [Place]).
func (t Track) spaced(shrink Shrinking) bool {
	return shrink != ShrinkFromEnd || t.least(shrink) > 0
}

// kept returns the size that shrinking by basis leaves the track for as long
// as it can. This is its floor, but at least one cell for a track that can
// shrink and has a cell at its basis.
func (t Track) kept() int {
	if t.Shrink <= 0 {
		return t.floor()
	}
	return max(t.floor(), min(t.clamp(t.Basis), 1))
}

// fit clamps n to the track's Min and Max. When shrinking, it also keeps n
// from going below the size the track keeps (see [Track.kept]).
func (t Track) fit(n int, growing bool) int {
	n = t.clamp(n)
	if !growing {
		n = max(n, t.kept())
	}
	return n
}

// Empty reports whether the track can never be given a cell, for example a
// fixed track of zero. Like a collapsed track, an empty track takes no gap.
func (t Track) Empty() bool { return t.Grow <= 0 && t.clamp(t.Basis) == 0 }

func (t Track) clamp(n int) int {
	if t.Max > 0 && n > t.Max {
		n = t.Max
	}
	return max(n, t.Min, 0)
}

// Shrinking is how [Split] takes a deficit from the tracks that can shrink.
type Shrinking uint8

const (
	// ShrinkByBasis takes the deficit from every shrinking track at once, in
	// proportion to its Shrink weight times its basis. Each track then keeps
	// some of its size for as long as it can. Use it, for example, for a row
	// that shares its width between texts that are cut short to fit.
	//
	// Each track keeps at least one cell while that is possible, so a small
	// track is not rounded away while the tracks after it keep cells. When
	// there are too few cells for that, each track is left with its Min, or
	// with one cell if its Min is zero. The last tracks then give up that
	// one cell first.
	ShrinkByBasis Shrinking = iota
	// ShrinkFromEnd takes the deficit from the last shrinking track first,
	// down to its Min, before the track before it gives up any. The first
	// tracks keep their size and the last are cut off. Use it, for example,
	// for a column too short for its rows, which then shows the first rows.
	// Shrink only says which tracks can shrink, and its weight has no
	// effect.
	//
	// Cutting a track short loses some of its content. Collapsible tracks
	// are therefore dropped as soon as the tracks do not fit at their basis,
	// and not only when their minimum sizes do not fit.
	ShrinkFromEnd
)

var shrinkingNames = [...]string{"by-basis", "from-end"}

// String returns the name of the way of shrinking, for example "by-basis".
func (s Shrinking) String() string {
	if int(s) < len(shrinkingNames) {
		return shrinkingNames[s]
	}
	return "shrinking(" + strconv.Itoa(int(s)) + ")"
}

// Split writes the size of each track into dst, reusing its storage, and
// returns it. Whenever the tracks allow it, the sizes add up to budget minus
// the gaps between tracks that are neither collapsed nor empty (see
// [Place]).
//
// Leftover space goes to growing tracks in proportion to their weights. A
// deficit is taken from shrinking tracks in the way shrink says. Shares are
// rounded to whole cells so that they still add up, which spreads any
// remainder across the tracks.
//
// If the minimum sizes do not fit, collapsible tracks are dropped and
// reported as [Collapsed]. With [ShrinkFromEnd], they are dropped when the
// sizes before shrinking do not fit. If the minimum sizes still do not fit
// after that, the sizes overflow the budget.
func Split(dst []int, budget, gap int, tracks []Track, shrink Shrinking) []int {
	n := len(tracks)
	dst = slices.Grow(dst[:0], n)[:n]
	clear(dst)

	// need is the least space that the tracks not collapsed take, with the
	// gaps between those that take a gap.
	visible, spaced, need := 0, 0, 0
	for _, t := range tracks {
		if !t.Empty() {
			visible++
			need += t.least(shrink)
			if t.spaced(shrink) {
				spaced++
			}
		}
	}
	need += gap * max(spaced-1, 0)
	// Collapsible tracks are dropped until the others fit. The lowest
	// priority goes first, and within one priority, the last track.
	for lowest := 0; need > budget; {
		next := 0
		for _, t := range tracks {
			if !t.Empty() && t.Collapse > lowest && (next == 0 || t.Collapse < next) {
				next = t.Collapse
			}
		}
		if next == 0 {
			break
		}
		lowest = next
		for i := n - 1; i >= 0 && need > budget; i-- {
			if t := tracks[i]; t.Collapse == lowest && !t.Empty() {
				dst[i] = Collapsed
				need -= t.least(shrink)
				if t.spaced(shrink) {
					if spaced > 1 {
						need -= gap
					}
					spaced--
				}
				visible--
			}
		}
	}

	avail := budget - gap*max(visible-1, 0)
	switch sum := bases(dst, tracks); {
	case sum == avail:
	case sum < avail:
		resolve(dst, tracks, avail, true)
	case shrink == ShrinkFromEnd:
		cutFromEnd(dst, tracks, budget, gap)
	default:
		shrinkByBasis(dst, tracks, sum, budget, gap)
	}
	return dst
}

// shrinkByBasis shrinks the tracks to fit budget with gap between them, for
// [ShrinkByBasis]. The tracks are at their [bases] in dst, which add up to
// sum.
//
// When there is room for what each track keeps (see [Track.kept]), the
// deficit is shared by basis. Otherwise each track starts from what it
// keeps, and the tracks are cut from the end. Sizes therefore do not jump as
// the budget grows from one case to the other.
func shrinkByBasis(dst []int, tracks []Track, sum, budget, gap int) {
	// A track that keeps nothing may shrink to no cells. It then takes no
	// gap, and the other tracks share that gap's cells.
	kept, shown := 0, 0
	for i, t := range tracks {
		if k := t.kept(); dst[i] != Collapsed && k > 0 {
			kept += k
			shown++
		}
	}
	room := budget - gap*max(shown-1, 0)
	switch {
	case sum <= room:
		return // they fit at their bases without the gaps of tracks that have no cells
	case kept <= room:
		resolve(dst, tracks, room, false)
		return
	}
	for i, t := range tracks {
		if dst[i] != Collapsed {
			dst[i] = t.kept()
		}
	}
	cutFromEnd(dst, tracks, budget, gap)
}

// bases sets the size in dst of each track not collapsed to its basis,
// clamped to its Min and Max. It returns the sum of these sizes.
func bases(dst []int, tracks []Track) int {
	sum := 0
	for i, t := range tracks {
		if dst[i] != Collapsed {
			dst[i] = t.clamp(t.Basis)
			sum += dst[i]
		}
	}
	return sum
}

// Fit returns the least space in which [Split], with no gap, makes every
// track at least as big as its want. Use it to find how much room growing
// tracks need for each to fit its content. Each want is clamped to the
// track's Min and Max. dst is scratch storage, reused as by Split.
func Fit(dst []int, tracks []Track, wants []int) int {
	// The least size is found by binary search between two bounds.
	//
	// most is always enough. It shares space by weight alone: the largest
	// want per unit of weight, times the sum of all weights.
	//
	// least is the sum of the wants. Less than most can be enough, because
	// clamped tracks freeze at their size and leave more for the others.
	least, most := 0, 0
	need, per, weights := 0, 1, 0
	for i, t := range tracks {
		want := t.clamp(wants[i])
		least += want
		if t.Grow <= 0 {
			most += want
			continue
		}
		if want*per > need*t.Grow {
			need, per = want, t.Grow
		}
		weights += t.Grow
	}
	most += (need*weights + per - 1) / per

	fits := func(budget int) bool {
		dst = Split(dst, budget, 0, tracks, ShrinkByBasis)
		for i, t := range tracks {
			if dst[i] < t.clamp(wants[i]) {
				return false
			}
		}
		return true
	}
	for least < most {
		if mid := least + (most-least)/2; fits(mid) {
			most = mid
		} else {
			least = mid + 1
		}
	}
	return least
}

// resolve sizes the visible tracks to fill avail, starting from their
// [bases] in dst. It grows them when there is space left, and shrinks them
// when there is a deficit.
//
// It works the way CSS resolves flexible lengths. Free space or a deficit is
// shared by weight, starting from each track's basis. The sizes are then
// clamped to Min and Max, and when shrinking, to at least one cell for each
// track that has one. If clamping changed the total, the clamped tracks are
// frozen and the others share again.
func resolve(dst []int, tracks []Track, avail int, growing bool) {
	// weight is a track's share of the free space. A track with a weight of
	// zero keeps its clamped basis.
	weight := func(t Track) int {
		if growing {
			return t.Grow
		}
		return t.Shrink * t.Basis
	}

	// state is what each track is doing. It is sharing while it can still
	// change, and frozen once it keeps its size. raised and lowered are the
	// direction a clamp moved it in this round.
	const (
		sharing int8 = iota
		frozen
		raised
		lowered
	)
	var buf [64]int8
	state := buf[:0]
	if len(tracks) > len(buf) {
		state = make([]int8, 0, len(tracks))
	}
	for i, t := range tracks {
		if dst[i] == Collapsed || weight(t) <= 0 {
			state = append(state, frozen)
		} else {
			state = append(state, sharing)
		}
	}

	for range len(tracks) + 1 {
		free, weights := avail, 0
		for i, t := range tracks {
			switch {
			case dst[i] == Collapsed:
			case state[i] == frozen:
				free -= dst[i]
			default:
				free -= t.Basis
				weights += weight(t)
			}
		}
		if weights == 0 {
			return
		}

		// Shares are the differences between rounded cumulative edges, so
		// they add up to exactly free without a separate pass for the
		// remainder.
		sign := 1
		if free < 0 {
			sign, free = -1, -free
		}
		violation, cum, edge := 0, 0, 0
		for i, t := range tracks {
			if state[i] == frozen {
				continue
			}
			cum += weight(t)
			next := free * cum / weights
			target := t.Basis + sign*(next-edge)
			edge = next
			dst[i] = t.fit(target, growing)
			violation += dst[i] - target
			switch {
			case dst[i] > target:
				state[i] = raised
			case dst[i] < target:
				state[i] = lowered
			default:
				state[i] = sharing
			}
		}
		if violation == 0 {
			return
		}

		// Like CSS, freeze the tracks that were clamped in the direction of
		// the total violation, so that the others make up the difference.
		for i := range state {
			if (violation > 0 && state[i] == raised) || (violation < 0 && state[i] == lowered) {
				state[i] = frozen
			}
		}
	}
}

// cutFromEnd shrinks the tracks that can shrink, for [ShrinkFromEnd],
// starting from their sizes in dst. It goes from the last track back, and
// cuts each down to its floor, until the tracks and the gaps between them
// fit budget. A track cut to nothing also gives back its gap, because
// [Place] gives it none. The tracks before it then keep that much more.
func cutFromEnd(dst []int, tracks []Track, budget, gap int) {
	shown, used := occupied(dst, gap)
	for i := len(tracks) - 1; i >= 0 && used > budget; i-- {
		if dst[i] <= 0 || tracks[i].Shrink <= 0 {
			continue
		}
		give := min(used-budget, dst[i]-tracks[i].floor())
		dst[i] -= give
		used -= give
		if dst[i] == 0 && shown > 1 {
			used -= gap
			shown--
		}
	}
}

// occupied returns how many of sizes have cells, and how many cells they
// take with the gaps between them, in the way [Place] places them.
func occupied(sizes []int, gap int) (shown, used int) {
	for _, s := range sizes {
		if s > 0 {
			shown++
			used += s
		}
	}
	return shown, used + gap*max(shown-1, 0)
}

// Justify is where tracks go on the main axis when they do not fill it.
type Justify uint8

const (
	// Start packs tracks at the start.
	Start Justify = iota
	// Center packs tracks in the middle.
	Center
	// End packs tracks at the end.
	End
	// SpaceBetween puts the free space between tracks, and none at the
	// edges.
	SpaceBetween
	// SpaceAround puts equal space around each track, so each edge gets half
	// as much as there is between two tracks.
	SpaceAround
	// SpaceEvenly puts equal space between tracks and at both edges.
	SpaceEvenly
)

var justifyNames = [...]string{"start", "center", "end", "space-between", "space-around", "space-evenly"}

// String returns the justification's name, for example "space-between".
func (j Justify) String() string {
	if int(j) < len(justifyNames) {
		return justifyNames[j]
	}
	return "justify(" + strconv.Itoa(int(j)) + ")"
}

// Place writes the offset of each track into dst, reusing its storage, and
// returns it. sizes is the result of [Split].
//
// A track that is collapsed or has no cells gets the offset of the track
// after it and takes no gap. A track that animates to zero therefore leaves
// no gap behind.
func Place(dst, sizes []int, budget, gap int, justify Justify) []int {
	n := len(sizes)
	dst = slices.Grow(dst[:0], n)[:n]

	visible, used := occupied(sizes, gap)
	if visible == 0 {
		clear(dst)
		return dst
	}
	free := max(budget-used, 0)

	// lead is the space before the first track. between is the free space
	// between tracks, on top of gap. It is shared over the spaces between
	// tracks by cumulative edges.
	lead, spaces, between := 0, 0, 0
	switch justify {
	case Start:
	case Center:
		lead = free / 2
	case End:
		lead = free
	case SpaceBetween:
		spaces, between = visible-1, free
	case SpaceAround:
		lead = free / (2 * visible)
		spaces, between = visible-1, free-2*lead
	case SpaceEvenly:
		lead = free / (visible + 1)
		spaces, between = visible-1, free-2*lead
	}

	pos, seen, edge := lead, 0, 0
	for i, s := range sizes {
		dst[i] = pos
		if s <= 0 {
			continue
		}
		seen++
		pos += s
		if seen < visible {
			pos += gap
			if spaces > 0 {
				next := between * seen / spaces
				pos += next - edge
				edge = next
			}
		}
	}
	return dst
}
