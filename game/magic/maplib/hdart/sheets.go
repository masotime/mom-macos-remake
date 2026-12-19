package hdart

import (
	"image"
	"image/draw"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/internal/hdresources"
)

// Cut through the transparent gutters. Some sheets have an uneven skyline.
// Each row owns its horizontal cuts in case two adjacent sprites lean.
type plate struct {
	file  string
	three bool // older square plates have three cells per row
	ys    [2]int
	xs    [3][3]int
}

func (p plate) columns() int {
	if p.three {
		return 3
	}
	return 4
}

func (p plate) box(n int, b image.Rectangle) image.Rectangle {
	cols := p.columns()
	row, col := n/cols, n%cols
	ys := [4]int{0, p.ys[0], p.ys[1], b.Dy()}
	cuts := p.xs[row]
	if cuts == [3]int{} {
		for i := range cols - 1 {
			cuts[i] = b.Dx() * (i + 1) / cols
		}
	}
	xs := [5]int{0, cuts[0], cuts[1], cuts[2], b.Dx()}
	xs[cols] = b.Dx()
	return image.Rect(xs[col], ys[row], xs[col+1], ys[row+1]).Inset(1)
}

func BaseTexture(name string) (image.Image, error) {
	return hdresources.Image(plates, name+".png")
}

func (p plate) read() image.Image {
	im, err := BaseTexture(p.file)
	if err != nil {
		panic(err)
	}
	return im
}

func (p plate) pixels() *image.NRGBA {
	im := p.read()
	if pixels, ok := im.(*image.NRGBA); ok {
		return pixels
	}
	pixels := image.NewNRGBA(im.Bounds())
	draw.Draw(pixels, pixels.Bounds(), im, im.Bounds().Min, draw.Src)
	return pixels
}

// One upload path lets the graphics probe trace derived images back to their sheet.
func (p plate) upload(im image.Image) *ebiten.Image {
	return ebiten.NewImageFromImage(im)
}

func (p plate) cut() [12]*ebiten.Image { return p.cutFrom(p.read()) }

func (p plate) cutFrom(im image.Image) [12]*ebiten.Image {
	src := p.upload(im)
	var out [12]*ebiten.Image
	for i := range 3 * p.columns() {
		out[i] = src.SubImage(p.box(i, im.Bounds())).(*ebiten.Image)
	}
	return out
}

var settlements = [...]plate{
	data.HouseTypeNormal: {file: "boroughs", ys: [2]int{362, 712}},
	data.HouseTypeTree:   {file: "arbours", ys: [2]int{360, 720}},
	data.HouseTypeHut:    {file: "stockades", ys: [2]int{362, 720}},
}
var homes = [...]func() [12]*ebiten.Image{
	data.HouseTypeNormal: sync.OnceValue(settlements[data.HouseTypeNormal].cut),
	data.HouseTypeTree:   sync.OnceValue(settlements[data.HouseTypeTree].cut),
	data.HouseTypeHut:    sync.OnceValue(settlements[data.HouseTypeHut].cut),
}

// Outpost, five population stages without walls, five stages inside a
// curtain wall or stockade, and a floating island for Flying Fortress.
func Settlement(race data.Race, size int, camp, walled, airborne bool) (town, island *ebiten.Image) {
	sheet := homes[race.HouseType()]()
	if camp {
		return sheet[0], nil
	}
	i := 1 + max(0, min(4, size))
	if walled {
		i += 5
	}
	if airborne {
		island = sheet[11]
	}
	return sheet[i], island
}
