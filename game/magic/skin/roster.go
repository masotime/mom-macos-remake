package skin

import "github.com/hajimehoshi/ebiten/v2"

// Each plate contains twelve close-ups. Keep the unit IDs close to the atlas
// order for easy art swaps. The two resource files have independent IDs.
type faceCell struct {
	sheet func() []*ebiten.Image
	slot  int
}

func (cell faceCell) portrait() *ebiten.Image {
	if cell.sheet == nil {
		return nil
	}
	return cell.sheet()[cell.slot]
}

func (cell faceCell) present() bool { return cell.sheet != nil }

type unitCatalogue struct {
	first  [120]faceCell
	second [78]faceCell
}

var catalogue = func() unitCatalogue {
	var roster unitCatalogue
	register := func(name string, first, second []int) {
		source := atlas(name, 4, 3, 5)
		for i, key := range first {
			roster.first[key] = faceCell{source, i}
		}
		for i, key := range second {
			roster.second[key] = faceCell{source, i + len(first)}
		}
	}
	register("vanguard", []int{112, 113, 102, 103, 35, 36, 38, 37, 76, 77, 78, 81}, nil)
	register("heath", []int{83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94}, nil)
	register("titans", nil, []int{48, 51, 53, 54, 58, 63, 64, 65, 66, 67, 68, 69})
	register("embers", nil, []int{35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 47, 49})
	register("tundra", []int{39, 40, 41, 42, 43, 44, 45, 80, 82}, []int{27, 28, 29})
	register("clans", []int{46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56}, []int{31})
	register("aerie", []int{66, 67, 68, 69, 70, 71, 73, 74, 75}, []int{5, 6})
	register("twilight", []int{57, 58, 59, 60, 61, 62, 63, 64, 65}, []int{30, 32, 33})
	register("chitin", []int{114, 115, 116, 117, 118, 119}, []int{1, 2, 3, 4, 75, 77})
	register("caravan", nil, []int{7, 8, 9, 10, 12, 13, 14, 15, 16, 70, 71, 72})
	register("thunder", nil, []int{17, 19, 20, 21, 22, 23, 24, 25, 26, 73, 74, 76})
	return roster
}()
