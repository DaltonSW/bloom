// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig_test

import (
	"fmt"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/media/fig"
	"bloomfx.dev/petals/media/fig/fonts"
)

// A metric in the digits of a segment display. The unit is shown plainly.
func ExampleDisplay() {
	uptime := fig.NewDisplay("99.98%").Look(fig.Segment).Tone(style.Success)
	fmt.Println(plain(uptime, 24, 3))
	// Output:
	// ┌─┐ ┌─┐   ┌─┐ ┌─┐
	// └─┤ └─┤   └─┤ ├─┤
	// ╶─┘ ╶─┘ . ╶─┘ └─┘ %
}

// The same title in less and less space. It steps down to smaller letters,
// and to the plain text once there's no room for those.
func ExampleDisplay_Look() {
	title := fig.NewDisplay("Bloom").Look(fig.Block)
	for _, width := range []int{30, 15, 9, 5} {
		fmt.Printf("%d cells:\n%s\n", width, plain(title, width, 5))
	}
	// Output:
	// 30 cells:
	// ███  █     ██   ██  █   █
	// █  █ █    █  █ █  █ ██ ██
	// ███  █    █  █ █  █ █ █ █
	// █  █ █    █  █ █  █ █   █
	// ███  ████  ██   ██  █   █
	// 15 cells:
	// ▛▚ ▌  ▞▚ ▞▚ ▙▗▌
	// ▛▚ ▌  ▌▐ ▌▐ ▌▘▌
	// ▀▘ ▀▀ ▝▘ ▝▘ ▘ ▘
	// 9 cells:
	// B L O O M
	// 5 cells:
	// Bloom
}

// A bundled FIGlet font, laid out as a plain string for a program that
// isn't built with bloom.
func ExampleFont_Figure() {
	fmt.Println(fonts.Small().Figure("Hi!", fig.Options{}))
	// Output:
	// _  _ _ _
	// | || (_) |
	// | __ | |_|
	// |_||_|_(_)
}
