package hdart

import (
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// A sheet covers two communities. Cut on the measured transparent gaps.
// Keep each role's ground line stable when its population count changes.
type settlement struct {
	name   string
	people [2]data.Race
	divide int
	cuts   [2][2]int
}

var populationSheets = []settlement{
	{"fenfolk", [2]data.Race{data.RaceLizard, data.RaceKlackon}, 619, [2][2]int{{418, 836}, {418, 836}}},
	{"starfolk", [2]data.Race{data.RaceHighElf, data.RaceDarkElf}, 619, [2][2]int{{418, 836}, {418, 836}}},
	{"stonefolk", [2]data.Race{data.RaceDwarf, data.RaceHalfling}, 608, [2][2]int{{419, 837}, {418, 841}}},
	{"moorfolk", [2]data.Race{data.RaceOrc, data.RaceTroll}, 621, [2][2]int{{418, 827}, {422, 829}}},
	{"dunefolk", [2]data.Race{data.RaceNomad, data.RaceBarbarian}, 623, [2][2]int{{418, 819}, {418, 810}}},
	{"wildfolk", [2]data.Race{data.RaceGnoll, data.RaceBeastmen}, 609, [2][2]int{{418, 832}, {418, 817}}},
}

func (p settlement) cell(row, col int, bounds image.Rectangle) image.Rectangle {
	x := [4]int{0, p.cuts[row][0], p.cuts[row][1], bounds.Dx()}
	y := [3]int{0, p.divide, bounds.Dy()}
	return image.Rect(x[col], y[row], x[col+1], y[row+1])
}

var communities = func() map[data.Race]func() [3]*ebiten.Image {
	out := map[data.Race]func() [3]*ebiten.Image{
		data.RaceDraconian: draconianCitizens,
		data.RaceHighMen:   func() [3]*ebiten.Image { src := Townsfolk(); return [3]*ebiten.Image(src[:3]) },
	}
	for _, page := range populationSheets {
		load := sync.OnceValue(func() *ebiten.Image { return ebiten.NewImageFromImage(Read(page.name)) })
		for row, race := range page.people {
			out[race] = sync.OnceValue(func() [3]*ebiten.Image {
				src := load()
				var roles [3]*ebiten.Image
				for i := range roles {
					roles[i] = src.SubImage(page.cell(row, i, src.Bounds())).(*ebiten.Image)
				}
				return roles
			})
		}
	}
	return out
}()
var Townsfolk = sync.OnceValue(func() [4]*ebiten.Image {
	var cells [4]*ebiten.Image
	sheet := Read("citizens")
	if sheet == nil {
		return cells
	}
	src := ebiten.NewImageFromImage(sheet)
	for i, r := range []image.Rectangle{
		image.Rect(173, 0, 500, 618), image.Rect(746, 0, 1122, 618),
		image.Rect(72, 625, 460, 1253), image.Rect(694, 645, 1197, 1222),
	} {
		cells[i] = src.SubImage(r).(*ebiten.Image)
	}
	return cells
})

// Most campaigns open on Arcanus. Load these three cells only when
// the player inspects a Draconian city.
var draconianCitizens = sync.OnceValue(func() [3]*ebiten.Image {
	var out [3]*ebiten.Image
	source := Read("draconians")
	if source == nil {
		return out
	}
	atlas := ebiten.NewImageFromImage(source)
	for i := range out {
		r := image.Rect(i*512, 0, (i+1)*512, 1024)
		if i == 1 {
			r.Min.X += 6
		} // exclude the outermost wheat tips
		if r.In(atlas.Bounds()) {
			out[i] = atlas.SubImage(r).(*ebiten.Image)
		}
	}
	return out
})

func Citizen(race data.Race, person int) *ebiten.Image {
	if person < 0 || person >= 3 {
		return nil
	}
	if people := communities[race]; people != nil {
		return people()[person]
	}
	return nil
}

// Picture maps a help entry to the exact illustration used by its screen.
// Its caller normalizes file names because the index mixes uppercase and lowercase.
func Picture(file string, index int) *ebiten.Image {
	switch file {
	case "cityscap.lbx":
		if p := Scene(index); p != nil {
			return p.Art
		}
	case "backgrnd.lbx":
		races := [...]data.Race{data.RaceBarbarian, data.RaceBeastmen, data.RaceDarkElf, data.RaceDraconian, data.RaceDwarf, data.RaceGnoll, data.RaceHalfling, data.RaceHighElf, data.RaceHighMen, data.RaceKlackon, data.RaceLizard, data.RaceNomad, data.RaceOrc, data.RaceTroll}
		switch {
		case index >= 34 && index <= 36:
			return Scene(25 + 5*(index-34)).Art
		case index == 41:
			return Townsfolk()[3]
		case index >= 45 && index <= 58:
			return Citizen(races[index-45], 1)
		case index >= 59 && index <= 72:
			return Citizen(races[index-59], 0)
		case index >= 74 && index <= 87:
			return Citizen(races[index-74], 2)
		}
	}
	return nil
}
