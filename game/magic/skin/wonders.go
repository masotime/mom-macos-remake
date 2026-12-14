package skin

import (
	"image"
	"image/draw"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Cityscape scenes and help headings refer to the very same miniature.
type Wonder int

const (
	Rituals Wonder = iota
	EarthGate
	AstralGate
	Spring
	Altar
	Hamlets
	BrokenHouse
	Rubble
	BrokenTower
)

var wonderCrop = [...]image.Rectangle{
	image.Rect(5, 74, 430, 392), image.Rect(431, 5, 825, 392), image.Rect(874, 6, 1246, 404),
	image.Rect(20, 404, 405, 817), image.Rect(461, 400, 828, 820), image.Rect(854, 442, 1247, 795),
	image.Rect(9, 832, 423, 1238), image.Rect(442, 943, 822, 1218), image.Rect(839, 826, 1249, 1239),
}

type miniature struct {
	art  *ebiten.Image
	mask *image.Alpha
}

var monuments = sync.OnceValue(func() [len(wonderCrop)]miniature {
	var cells [len(wonderCrop)]miniature
	src := painting("wonders")
	img := ebiten.NewImageFromImage(src)
	for i, r := range wonderCrop {
		cells[i].art = img.SubImage(r).(*ebiten.Image)
		cells[i].mask = image.NewAlpha(image.Rectangle{Max: r.Size()})
		draw.Draw(cells[i].mask, cells[i].mask.Bounds(), src, r.Min, draw.Src)
	}
	return cells
})

// The city draws in logical coordinates but hit-tests opaque source pixels.
func Landmark(i Wonder) *ebiten.Image    { return monuments()[i].art }
func LandmarkMask(i Wonder) *image.Alpha { return monuments()[i].mask }
