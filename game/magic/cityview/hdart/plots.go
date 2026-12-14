// Package hdart provides the same paintings to the city, production,
// battle and help screens without making the UI depend on city controls.
package hdart

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
	"log"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

//go:embed *.png
var paintings embed.FS

// Source rectangles are in artist pixels. The destination footprint is in
// original city coordinates, anchored at the bottom left of a building slot.
// Changing sheets must never resize a plot or shift a road.
type Plot struct {
	Art    *ebiten.Image
	Mask   *image.Alpha
	Size   image.Point
	Forge  bool
	Ritual bool
}

func Read(name string) image.Image {
	buf, err := paintings.ReadFile(name + ".png")
	if err == nil {
		var im image.Image
		im, err = png.Decode(bytes.NewReader(buf))
		if err == nil {
			return im
		}
	}
	log.Printf("Cannot decode city art %q: %v", name, err)
	return nil
}

// Scene resolves a CITYSCAP index to its HD art and hit geometry.
func Scene(index int) *Plot { return scenery()[index] }

var scenery = sync.OnceValue(func() map[int]*Plot {
	plots := map[int]*Plot{}
	loadSheet := func(name string) func(int, image.Rectangle, int, int) {
		sheet := Read(name)
		return func(index int, rect image.Rectangle, w, h int) {
			if sheet == nil || !rect.In(sheet.Bounds()) {
				return
			}
			clip := sheet.(interface {
				SubImage(image.Rectangle) image.Image
			}).SubImage(rect)
			mask := image.NewAlpha(image.Rect(0, 0, rect.Dx(), rect.Dy()))
			draw.Draw(mask, mask.Bounds(), clip, rect.Min, draw.Src)
			plots[index] = &Plot{Art: ebiten.NewImageFromImage(clip), Mask: mask, Size: image.Pt(w, h), Forge: index == building.BuildingSmithy.Index()}
		}
	}

	// The production miniature (index 114) and the panoramic wall (76)
	// have different footprints. Extend both wings by two tower bays
	// each, so the towers keep their proportions across the entire city.
	if art := Read("battlements"); art != nil {
		const extra, middle = 386, 1522
		strip := image.NewRGBA(image.Rect(0, 0, extra*2+middle, 198))
		draw.Draw(strip, image.Rect(0, 0, extra, 198), art, image.Pt(7, 421), draw.Src)
		draw.Draw(strip, image.Rect(extra, 0, extra+middle, 198), art, image.Pt(7, 421), draw.Src)
		draw.Draw(strip, image.Rect(extra+middle, 0, extra*2+middle, 198), art, image.Pt(1529-extra, 421), draw.Src)
		mask := image.NewAlpha(strip.Bounds())
		draw.Draw(mask, mask.Bounds(), strip, image.Point{}, draw.Src)
		plots[building.BuildingCityWalls.Index()] = &Plot{Art: ebiten.NewImageFromImage(strip), Mask: mask, Size: image.Pt(206, 17)}
	}

	add := loadSheet("buildings")
	add(building.BuildingSmithy.Index(), image.Rect(26, 12, 590, 583), 24, 22)
	add(building.BuildingBarracks.Index(), image.Rect(644, 118, 1251, 562), 31, 24)
	add(building.BuildingLibrary.Index(), image.Rect(8, 701, 631, 1220), 34, 25)
	add(building.BuildingFortress.Index(), image.Rect(710, 579, 1171, 1242), 30, 44)

	add = loadSheet("town")
	add(25, image.Rect(34, 42, 402, 393), 11, 10)
	add(26, image.Rect(439, 35, 814, 398), 11, 11)
	add(27, image.Rect(850, 13, 1240, 402), 12, 13)
	plots[42] = plots[26]
	add(19, image.Rect(0, 415, 447, 815), 9, 8)
	add(20, image.Rect(456, 413, 815, 819), 8, 10)
	add(21, image.Rect(845, 426, 1252, 815), 8, 8)
	add(building.BuildingBuildersHall.Index(), image.Rect(8, 831, 409, 1237), 24, 23)
	add(building.BuildingSummoningCircle.Index(), image.Rect(411, 875, 846, 1198), 29, 17)
	add(35, image.Rect(856, 851, 1241, 1215), 11, 10)
	plots[44] = plots[35]

	// The walls sheet is the compact production preview. The city-wide
	// wall follows the contour of the ground and uses a different index.
	add = loadSheet("district")
	add(building.BuildingArmory.Index(), image.Rect(13, 19, 413, 367), 30, 26)
	add(building.BuildingStables.Index(), image.Rect(416, 59, 833, 358), 32, 23)
	add(building.BuildingSawmill.Index(), image.Rect(834, 12, 1239, 379), 27, 24)
	add(building.BuildingSagesGuild.Index(), image.Rect(26, 385, 405, 818), 26, 30)
	add(building.BuildingShrine.Index(), image.Rect(450, 417, 805, 800), 22, 24)
	add(building.BuildingMarketplace.Index(), image.Rect(832, 484, 1243, 789), 30, 22)
	add(building.BuildingGranary.Index(), image.Rect(49, 832, 347, 1227), 20, 26)
	add(114, image.Rect(383, 938, 838, 1195), 38, 21)
	add(building.BuildingMinersGuild.Index(), image.Rect(841, 852, 1245, 1229), 29, 27)

	add = loadSheet("guilds")
	add(building.BuildingFightersGuild.Index(), image.Rect(20, 15, 373, 336), 29, 26)
	add(building.BuildingArmorersGuild.Index(), image.Rect(380, 0, 741, 336), 27, 25)
	add(building.BuildingWarCollege.Index(), image.Rect(743, 0, 1098, 340), 34, 32)
	add(building.BuildingMechaniciansGuild.Index(), image.Rect(1100, 10, 1442, 338), 29, 27)
	add(building.BuildingAnimistsGuild.Index(), image.Rect(0, 353, 371, 679), 28, 24)
	add(building.BuildingFantasticStable.Index(), image.Rect(372, 354, 738, 675), 32, 28)
	add(building.BuildingFarmersMarket.Index(), image.Rect(741, 372, 1087, 668), 26, 22)
	add(building.BuildingForestersGuild.Index(), image.Rect(1088, 359, 1448, 673), 27, 23)
	add(building.BuildingShipwrightsGuild.Index(), image.Rect(0, 693, 370, 1060), 28, 27)
	add(building.BuildingShipYard.Index(), image.Rect(371, 761, 739, 1050), 32, 24)
	add(building.BuildingMaritimeGuild.Index(), image.Rect(740, 694, 1092, 1057), 31, 32)
	add = loadSheet("woodland")
	for i := range 3 {
		x := 418 * i
		add(30+i, image.Rect(x+1, 418, x+417, 832), 12, 12)
		// Internal negative keys keep tactical houses separate from cityscape IDs.
		add(-10-i, image.Rect(x+1, 837, x+417, 1253), 14, 14)
	}
	plots[43] = plots[31]

	add = loadSheet("civic")
	add(building.BuildingOracle.Index(), image.Rect(36, 3, 380, 381), 24, 27)
	add(building.BuildingAlchemistsGuild.Index(), image.Rect(433, 21, 803, 377), 26, 25)
	add(building.BuildingUniversity.Index(), image.Rect(838, 24, 1250, 372), 32, 27)
	add(building.BuildingWizardsGuild.Index(), image.Rect(26, 382, 396, 807), 26, 30)
	add(building.BuildingTemple.Index(), image.Rect(432, 395, 818, 803), 26, 28)
	add(building.BuildingParthenon.Index(), image.Rect(831, 468, 1251, 787), 31, 24)
	add(building.BuildingCathedral.Index(), image.Rect(27, 822, 399, 1242), 32, 36)
	add(building.BuildingBank.Index(), image.Rect(422, 864, 822, 1232), 26, 24)
	add(building.BuildingMerchantsGuild.Index(), image.Rect(845, 824, 1242, 1232), 29, 30)

	// Magical structures occupy the same slots as other city buildings.
	addLandmark := func(index int, v skin.Wonder, w, h int) {
		plots[index] = &Plot{Art: skin.Landmark(v), Mask: skin.LandmarkMask(v), Size: image.Pt(w, h), Ritual: v == skin.Rituals}
	}
	addLandmark(81, skin.Rituals, 25, 19)
	addLandmark(83, skin.EarthGate, 23, 23)
	addLandmark(85, skin.AstralGate, 21, 23)
	addLandmark(12, skin.Altar, 22, 25)
	addLandmark(84, skin.Spring, 22, 23)
	addLandmark(36, skin.Hamlets, 15, 13)
	addLandmark(105, skin.BrokenHouse, 19, 18)
	addLandmark(106, skin.Rubble, 22, 15)
	addLandmark(107, skin.BrokenTower, 19, 19)

	add = loadSheet("neighborhood")
	add(28, image.Rect(1, 1, 417, 414), 11, 11)
	add(29, image.Rect(419, 1, 835, 414), 10, 13)
	add(41, image.Rect(837, 1, 1253, 414), 30, 27)
	add(33, image.Rect(1, 416, 417, 835), 12, 13)
	add(34, image.Rect(419, 416, 835, 835), 12, 13)
	add(108, image.Rect(837, 416, 1253, 835), 19, 16)
	for i := range 3 {
		add(37+i, image.Rect(i*418+1, 837, i*418+417, 1253), 11, 11)
	}
	return plots
})
