package skin

import (
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Follow the advisor order in the Info menu. The atlas has uneven gutters
// between the hourglass and coin purse and above the vizier's plume.
var advisors = sync.OnceValue(func() [9]*ebiten.Image {
	src := sheet("advisors")
	rows := [...]int{0, 413, 821, 1254}
	var icons [9]*ebiten.Image
	for i := range icons {
		x, y := (i%3)*418, i/3
		icons[i] = src.SubImage(image.Rect(x+2, rows[y]+1, x+416, rows[y+1]-1)).(*ebiten.Image)
	}
	return icons
})

func Advisor(index int) *ebiten.Image { return advisors()[index] }
