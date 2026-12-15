package spellbook

import (
	"image"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Strokes connect points on a three by five lattice. Render the penwork
// only once, even when many spells on a spread are still undeciphered.
var script = sync.OnceValue(func() []*ebiten.Image {
	strokes := []string{
		"0246c", "1d 0342", "c60628", "1d 062", "0286c 48", "1d a6a8",
		"02864a", "06c 682", "c6208e", "2d0 68", "d1628", "08e 4ac",
		"0d2 6a8", "c0642 68e", "d168a6", "0c 062 8e", "13751 7d",
		"c06a82", "d10 082", "2486c 68e", "1d 6a82", "06a42e", "c620e 68",
		"028c 6a8", "d6027", "17c 72 8e", "0c 8628e", "1d 68 0a2",
	}
	const w, h = 32, 48
	page := ebiten.NewImage(len(strokes)*w, h)
	var glyphs []*ebiten.Image
	for i, rune := range strokes {
		var lastX, lastY float32
		start := true
		for _, point := range rune {
			if point == ' ' {
				start = true
				continue
			}
			n := int(point - '0')
			if point >= 'a' {
				n = int(point-'a') + 10
			}
			x, y := float32(i*w+6+n%3*10), float32(5+n/3*9)
			if !start {
				vector.StrokeLine(page, lastX, lastY, x, y, 3.15, color.White, true)
			}
			lastX, lastY, start = x, y, false
		}
		glyphs = append(glyphs, page.SubImage(image.Rect(i*w, 0, (i+1)*w, h)).(*ebiten.Image))
	}
	return glyphs
})

func drawRunes(dst *ebiten.Image, box image.Rectangle, seed int, c color.NRGBA, alpha float32) {
	letters := script()
	v := uint32(seed + 117)
	next := func(n int) int { v = v*1664525 + 1013904223; return int(v>>8) % n }
	for line := range 4 {
		size, y := 4.85, float64(box.Min.Y+11+7*(line-1))
		length := 110 + next(16)
		if line == 0 {
			size = 8
			y = float64(box.Min.Y) + 1
			length = 52 + next(44)
		}
		if line == 3 {
			length = 49 + next(58)
		}
		gap := 2 + next(6)
		for x := 3.; x < float64(length); x += size * .68 {
			letter := letters[next(len(letters))]
			op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(size/48, size/48)
			op.GeoM.Translate(float64(box.Min.X)+x, y)
			op.GeoM = scale.ScaleGeom(op.GeoM)
			op.ColorScale.ScaleWithColor(c)
			op.ColorScale.ScaleAlpha(alpha)
			dst.DrawImage(letter, &op)
			gap--
			if gap == 0 {
				x += size * .5
				gap = 2 + next(7)
			}
		}
	}
}
