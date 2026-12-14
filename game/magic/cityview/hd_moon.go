package cityview

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Keep the second landscape out of memory until a Myrran city is visited.
var moonlitLandscape = sync.OnceValue(func() *ebiten.Image {
	if pic := readPainting("myrror"); pic != nil {
		return ebiten.NewImageFromImage(pic)
	}
	return cityArt().meadow
})
