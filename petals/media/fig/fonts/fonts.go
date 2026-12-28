// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package fonts holds FIGlet and TOIlet fonts for package fig. It has
// figlet's standard fonts, TOIlet's fonts, and the most popular others,
// judged by how often public code on GitHub asks for them.
//
// Each font is a function, such as [Standard] or [Doom]. A program only
// carries the fonts whose functions it calls, because the linker drops the
// embedded data of a font whose function is not used. [ByName] and [All] use
// every function, so a program that calls either one carries every font.
//
// Fonts whose license is known have an SPDX-License-Identifier line in their
// header comments, which [fig.Font.Info] returns. They are listed with their
// licenses in LICENSES.md. The other fonts state no license. The
// documentation of each font's function says where the font came from.
package fonts

//go:generate go run ./internal/gen

import (
	"sync"

	"bloomfx.dev/petals/media/fig"
)

// lazy is a font that is created on first use. Each font's data is referred
// to only from that font's function, so the linker keeps only the fonts a
// program uses.
type lazy struct {
	once sync.Once
	font *fig.Font
}

func (l *lazy) get(name, data string) *fig.Font {
	l.once.Do(func() { l.font = fig.Lazy(name, data) })
	return l.font
}
