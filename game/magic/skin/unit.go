package skin

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Only the art key belongs in the skin package. Importing the unit model
// here would also pull in the spell book, which draws its dialogs with skin.
type portraitUnit interface {
	GetLbxFile() string
	GetLbxIndex() int
}

func UnitPortrait(u portraitUnit) *ebiten.Image {
	if u == nil {
		return nil
	}
	return RosterPortrait(u.GetLbxFile(), u.GetLbxIndex())
}

// PortraitFor is also used for the illustrated help index where a missing
// key signals that the caller should try other artwork. A troop slot always
// gets a painted image. Uncatalogued mod units have the Armies emblem.
func RosterPortrait(file string, index int) *ebiten.Image {
	if p := PortraitFor(file, index); p != nil {
		return p
	}
	return Emblem(2)
}

var spirits = atlas("spirits", 2, 1, 2)
var grove = atlas("grove", 3, 2, 5)

// PortraitFor looks up troops by their original stable art ID. A pending
// recruitment has a unit type, but no overworld stack unit yet.
func PortraitFor(file string, index int) *ebiten.Image {
	switch strings.ToLower(file) {
	case "units1.lbx":
		if index >= 0 && index < len(catalogue.first) && catalogue.first[index].present() {
			return catalogue.first[index].portrait()
		}
		if index >= 0 && index < 35 {
			return companions[index/12]()[index%12]
		}
		if index >= 95 && index <= 100 {
			return elves()[index-95]
		}
		switch index {
		case 104:
			return Portrait(0)
		case 101:
			return Portrait(1)
		case 79:
			return Portrait(2)
		case 105:
			return Portrait(3)
		case 110, 111: // Engineers and Settlers
			return recruits()[index-110]
		case 106, 107, 108, 109: // Bowmen through Magicians
			return recruits()[index-106+2]
		}
	case "units2.lbx":
		if index >= 0 && index < len(catalogue.second) && catalogue.second[index].present() {
			return catalogue.second[index].portrait()
		}
		switch index {
		case 46:
			return denizens()[0] // Ghouls
		case 52:
			return denizens()[1] // Death Knights
		case 60, 61, 62:
			return grove()[index-60] // Sprites, Cockatrices, Basilisk
		case 56:
			return spirits()[1] // Guardian Spirit
		case 55:
			return grove()[4] // Unicorns
		case 57:
			return grove()[5] // Angel
		case 59:
			return denizens()[2] // War Bears
		case 34:
			return spirits()[0] // Magic Spirit
		case 45:
			return denizens()[4] // Skeletons
		case 50:
			return denizens()[5] // Wraiths
		case 18:
			return Portrait(4)
		case 0:
			return Portrait(5)
		}
	}
	return nil
}
