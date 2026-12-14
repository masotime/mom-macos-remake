package main

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestEnlargedSprite(t *testing.T) {
	// The artwork does not necessarily start on a multiple of seven.
	for phase := range 7 {
		inside := image.Rect(31+phase, 43-phase, 31+phase+84, 43-phase+84)
		im := image.NewRGBA(image.Rect(0, 0, 160, 160))
		draw.Draw(im, im.Bounds(), image.White, image.Point{}, draw.Src)
		for y := range 12 {
			for x := range 12 {
				if (x+y)%2 == 0 {
					r := image.Rect(0, 0, 7, 7).Add(inside.Min.Add(image.Pt(7*x, 7*y)))
					draw.Draw(im, r, image.Black, image.Point{}, draw.Src)
				}
			}
		}
		got := inspect(im)
		if got.score < 64 || !image.Pt(got.x, got.y).In(inside) {
			t.Errorf("phase %d: enlarged checkerboard missed: %+v", phase, got)
		}
	}
}

func TestSparseCornersAndGradients(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 192, 192))
	draw.Draw(im, im.Bounds(), image.White, image.Point{}, draw.Src)
	if got := inspect(im); got.score != 0 {
		t.Error(got)
	}
	// Thin strokes and widely spaced panel corners are not bitmap clusters.
	for _, r := range []image.Rectangle{image.Rect(19, 24, 21, 145), image.Rect(20, 24, 158, 26), image.Rect(114, 91, 161, 142)} {
		draw.Draw(im, r, image.Black, image.Point{}, draw.Src)
	}
	if got := inspect(im); got.score >= 5 {
		t.Error(got)
	}
	for y := range im.Bounds().Dy() {
		for x := range im.Bounds().Dx() {
			im.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 0, 255})
		}
	}
	if got := inspect(im); got.score != 0 {
		t.Error(got)
	}
}

func TestChannelThreshold(t *testing.T) {
	if distinct(0xff0c0c0c, 0xff000000) || distinct(0xff112233, 0x80112233) {
		t.Error("flagged gentle or alpha variation")
	}
	for _, c := range []uint32{13, 13 << 8, 13 << 16} {
		if !distinct(c, 0) || !distinct(0, c) {
			t.Errorf("missed channel %x", c)
		}
	}
}

func TestCompareScales(t *testing.T) {
	sizes := []int{7, 3, 5, 10}
	for index, scale := range sizes {
		side := 12 * scale
		src := image.NewRGBA(image.Rect(0, 0, side+1, side+2))
		for y := range 12 {
			for x := range 12 {
				c := image.White
				if (x+y)%2 == 0 {
					c = image.Black
				}
				r := image.Rect(0, 0, scale, scale).Add(image.Pt(1+x*scale, 2+y*scale))
				draw.Draw(src, r, c, image.Point{}, draw.Src)
			}
		}
		hits := multi(src, sizes)
		if hits[index].score < 121 || hits[0] != inspect(src) {
			t.Errorf("missed checkerboard at %dx: %v", scale, hits)
		}
		for j, other := range sizes {
			if other > scale && hits[j].score > 0 {
				t.Errorf("reported %dx corners at %dx: %v", other, scale, hits)
			}
		}
	}
}
