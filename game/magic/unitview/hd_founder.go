package unitview

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"slices"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

//go:embed founders.png
var founderPNG []byte

// macos/art/stage/founders.py uses the order of the crew in companies.CLOTH.
var founders = []data.Race{
	data.RaceBarbarian, data.RaceBeastmen, data.RaceDarkElf, data.RaceDraconian,
	data.RaceDwarf, data.RaceGnoll, data.RaceHalfling, data.RaceHighElf,
	data.RaceHighMen, data.RaceKlackon, data.RaceLizard, data.RaceNomad,
	data.RaceOrc, data.RaceTroll,
}

const founderCell = 176
const founderPoses = 16

var founderAtlas = sync.OnceValue(func() image.Image {
	im, err := png.Decode(bytes.NewReader(founderPNG))
	if err != nil {
		panic(err)
	}
	return im
})

// Color and upload one crew member at a time, sharing the cache lifetime
// and banner palette of the wagon that brought them here.
func FounderFrame(cache *util.ImageCache, race data.Race, banner data.BannerType, pose int) *ebiten.Image {
	row := slices.Index(founders, race)
	if row < 0 || pose < 0 || pose >= founderPoses {
		return nil
	}
	key := fmt.Sprintf("hd/founder/%d/%d", row, banner)
	frames, ok := cache.Cache[key]
	if !ok {
		im := image.NewNRGBA(image.Rect(0, 0, founderCell*founderPoses, founderCell))
		draw.Draw(im, im.Bounds(), founderAtlas(), image.Pt(0, row*founderCell), draw.Src)
		dyeGuard(im, banner)
		atlas := ebiten.NewImageFromImage(im)
		for j := range founderPoses {
			frames = append(frames, atlas.SubImage(image.Rect(j*founderCell, 0, (j+1)*founderCell, founderCell)).(*ebiten.Image))
		}
		cache.Cache[key] = frames
	}
	return frames[pose]
}
