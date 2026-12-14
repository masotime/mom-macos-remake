package skin

import (
	"fmt"
	"image"
	"image/draw"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// The editor and save files reference the 116 appearances in the same order.
// Keep lazy pages so hovering over the first design only loads one sheet.
var relicPages = [...]func() [20]*ebiten.Image{
	relicPage(0), relicPage(1), relicPage(2), relicPage(3), relicPage(4), relicPage(5),
}

func relicPage(n int) func() [20]*ebiten.Image {
	return sync.OnceValue(func() [20]*ebiten.Image {
		src := painting(fmt.Sprintf("relics%d", n+1))
		atlas := image.NewNRGBA(src.Bounds())
		draw.Draw(atlas, atlas.Bounds(), src, image.Point{}, draw.Src)
		// Ignore faint matte haze without discarding antialiased edges.
		for j := 3; j < len(atlas.Pix); j += 4 {
			a := int(atlas.Pix[j])
			atlas.Pix[j] = uint8(max(0, min(255, (a-92)*255/163)))
		}
		page := ebiten.NewImageFromImage(atlas)
		var cells [20]*ebiten.Image
		for i := range cells {
			cells[i] = page.SubImage(relicCell(n, i)).(*ebiten.Image)
		}
		return cells
	})
}

// Irregular cuts are measured in each source painting's 1402 x 1122 px space.
// Hand-painted designs need a little more clearance than an equal grid.
func relicCell(n, i int) image.Rectangle {
	ys := [6][5]int{{0, 275, 558, 828, 1122}, {0, 275, 547, 829, 1122}, {0, 276, 557, 833, 1122}, {0, 282, 558, 835, 1122}, {0, 277, 561, 836, 1122}, {0, 285, 552, 817, 1122}}[n]
	xs := [6]int{0, 280, 560, 840, 1120, 1402}
	row, col := i/5, i%5
	switch n {
	case 0:
		if row < 2 {
			xs = [6]int{0, 293, 566, 842, 1121, 1402}
		}
	case 1:
		xs = [6]int{0, 300, 571, 844, 1121, 1402}
	case 2:
		if row < 2 {
			xs = [6]int{0, 305, 578, 854, 1126, 1402}
		}
		if row == 2 {
			xs[4] = 1103
		}
		if row == 3 {
			xs[2], xs[3] = 555, 831
		}
	case 3:
		if row == 0 {
			xs[1], xs[2] = 295, 573
		}
		if row == 1 {
			xs[4] = 1091
		}
		if row == 2 {
			xs[1] = 253
		}
	case 4:
		if row >= 1 {
			xs[3], xs[4] = 836, 1111
		}
	case 5:
		xs[1] = 293
	}
	return image.Rect(xs[col], ys[row], xs[col+1], ys[row+1]).Inset(1)
}

func Relic(index int) *ebiten.Image {
	if index < 0 || index >= 116 {
		return nil
	}
	return relicPages[index/20]()[index%20]
}
