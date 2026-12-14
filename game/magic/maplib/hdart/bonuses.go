// Package hdart shares landscape cutouts with the help and survey screens.
package hdart

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The final cell carries the tree on corrupted land.
var minerals = plate{file: "resources", ys: [2]int{362, 724}}
var bonuses = sync.OnceValue(minerals.cut)

func Bonus(k data.BonusType) *ebiten.Image {
	if k < data.BonusWildGame || k > data.BonusCrysxCrystal {
		return nil
	}
	return bonuses()[k-data.BonusWildGame]
}

func Corruption() *ebiten.Image { return bonuses()[11] }
