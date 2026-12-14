package skin

import (
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Discern the five wards by their device as well as their color. Spell
// lists, floating markers, help and casting all refer to this same key.
var wardSlot = map[string]int{
	"life ward": 0, "sorcery ward": 1, "nature ward": 2, "death ward": 3,
	"chaos ward": 4, "nature's eye": 5, "inspirations": 6, "prosperity": 7,
	"consecration": 8, "evil presence": 9, "wall of fire": 10, "wall of darkness": 11,
}

var wards = sync.OnceValue(func() [12]*ebiten.Image {
	src := sheet("wardstones")
	var out [12]*ebiten.Image
	rows := [...]int{0, 362, 722, 1086}
	for i := range out {
		row, col := i/4, i%4
		cuts := [...]int{0, 362, 724, 1086, 1448}
		if row == 2 {
			cuts[2], cuts[3] = 698, 1072
		}
		r := image.Rect(cuts[col], rows[row], cuts[col+1], rows[row+1])
		out[i] = src.SubImage(r.Inset(1)).(*ebiten.Image)
	}
	return out
})
