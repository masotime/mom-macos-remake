package skin

import "github.com/hajimehoshi/ebiten/v2"

// NewsScene is the same illustration in the event panel, the map strip
// and the illustrated manual. Order within each group follows the sheet.
type NewsScene int

const (
	NewsNone NewsScene = iota
	NewsMine
	NewsDepleted
	NewsTreasure
	NewsEmpty

	NewsBadMoon
	NewsGoodMoon
	NewsBadMoonEnds
	NewsGoodMoonEnds

	NewsDisjunction
	NewsGift
	NewsDonation
	NewsPirates

	NewsPlague
	NewsBoom
	NewsPlagueEnds
	NewsBoomEnds

	NewsChaosEnds
	NewsNatureEnds
	NewsSorceryEnds
	NewsManaRestored

	NewsMarriage
	NewsMeteor
	NewsCourier
	NewsReport

	NewsChaos
	NewsNature
	NewsSorcery
	NewsShort
	NewsEarthquake
	NewsRebellion
)

var chronicles = [...]func() []*ebiten.Image{
	atlas("chronicle1", 2, 2, 6),
	atlas("chronicle2", 2, 2, 6),
	atlas("chronicle3", 2, 2, 6),
	atlas("chronicle4", 2, 2, 6),
	atlas("chronicle5", 2, 2, 6),
	atlas("chronicle6", 2, 2, 6),
}
var omens = atlas("omens", 3, 2, 6)

func NewsArt(scene NewsScene) *ebiten.Image {
	switch {
	case scene < NewsMine || scene > NewsRebellion:
		return nil
	case scene >= NewsChaos:
		return omens()[scene-NewsChaos]
	default:
		index := scene - NewsMine
		return chronicles[index/4]()[index%4]
	}
}
func TreasureChest() *ebiten.Image { return NewsArt(NewsTreasure) }
