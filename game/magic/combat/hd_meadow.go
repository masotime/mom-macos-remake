package combat

import (
	"embed"
	"image"
	"image/color"
	_ "image/jpeg"
	"log"
	"math"
	"math/rand/v2"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// The Blender camera in macos/art/figure/meadow.py matches the tactical
// projection. The ground has no baked-in grid, roads, buildings or units.
//
//go:embed hdart/*.jpg hdart/*-props.png hdart/ramparts.png
var meadowAssets embed.FS

type meadowArt struct {
	field   *ebiten.Image
	scenery [10]*ebiten.Image
}

func readMeadow(name string) (image.Image, error) {
	f, err := meadowAssets.Open("hdart/" + name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// Lazily decode one landscape at a time. All five boards use the exact
// camera and tile positions used by combat pathfinding.
func battlefield(name string) func() *meadowArt {
	return sync.OnceValue(func() *meadowArt {
		ground, err := readMeadow(name + ".jpg")
		if err != nil {
			log.Printf("Unable to load battlefield %s: %v", name, err)
			return nil
		}
		art := &meadowArt{field: ebiten.NewImageFromImage(ground)}
		if name == "sea" {
			return art
		}
		props, err := readMeadow(name + "-props.png")
		if err != nil {
			log.Printf("Unavailable HD scenery for %s: %v", name, err)
			return art
		}
		atlas := ebiten.NewImageFromImage(props)
		for i := range art.scenery {
			x, y := (i%5)*180, (i/5)*180
			art.scenery[i] = atlas.SubImage(image.Rect(x, y, x+180, y+180)).(*ebiten.Image)
		}
		return art
	})

}

var boards = map[string]func() *meadowArt{
	"meadow": battlefield("meadow"), "desert": battlefield("desert"), "upland": battlefield("upland"),
	"tundra": battlefield("tundra"), "sea": battlefield("sea"),
}

func landscapeKey(path string) string {
	switch path {
	case "cmbgrass.lbx", "cmbgrasc.lbx":
		return "meadow"
	case "cmbdesrt.lbx", "cmbdesrc.lbx":
		return "desert"
	case "cmbmount.lbx", "cmbmounc.lbx":
		return "upland"
	case "cmbtundr.lbx", "cmbtundc.lbx":
		return "tundra"
	case "cmbtcity.lbx", "chriver.lbx":
		return "sea"
	}
	return ""
}

// An additional terrain set can use the HD grassland until its own board
// is available. Never re-enable a different renderer based on a decode error.
func (combat *CombatScreen) meadowArt() *meadowArt {
	if !scale.HD {
		return nil
	}
	if load := boards[landscapeKey(combat.Model.Tiles[0][0].Lbx)]; load != nil {
		if board := load(); board != nil {
			return board
		}
	}
	return boards["meadow"]()
}

// Project the board's four outside corners with the same transform as
// movement. Intersecting diamonds meet on half coordinates, exactly where
// ScreenToTile rounds to a neighbouring tile. The texture fills one quad.
func meadowQuad(camera ebiten.GeoM, board, tex image.Point, plane data.Plane) []ebiten.Vertex {
	red, green, blue := float32(1), float32(1), float32(1)
	if plane == data.PlaneMyrror {
		red, green, blue = .66, .86, 1.42
	}
	corner := func(x, y int, u, v float32) ebiten.Vertex {
		px, py := camera.Apply(float64(x)-.5, float64(y)-.5)
		return ebiten.Vertex{DstX: float32(px), DstY: float32(py), SrcX: u * float32(tex.X), SrcY: v * float32(tex.Y), ColorR: red, ColorG: green, ColorB: blue, ColorA: 1}
	}
	return []ebiten.Vertex{corner(0, 0, 0, .5), corner(board.X, 0, .5, 0), corner(board.X, board.Y, 1, .5), corner(0, board.Y, .5, 1)}
}

//go:embed hd_sea.kage
var seaSource []byte

var seaShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(seaSource)
	if err != nil {
		panic(err)
	}
	return s
})

func (art *meadowArt) drawGround(screen *ebiten.Image, camera ebiten.GeoM, model *CombatModel, tick uint64) {
	camera = scale.ScaleGeom(camera)
	size := image.Pt(len(model.Tiles[0]), len(model.Tiles))
	corners := meadowQuad(camera, size, art.field.Bounds().Size(), model.Plane)
	indices := []uint16{0, 1, 2, 2, 3, 0}
	if model.Landscape == CombatLandscapeWater {
		opts := ebiten.DrawTrianglesShaderOptions{
			Images:   [4]*ebiten.Image{art.field, maplib.OceanTexture()},
			Uniforms: map[string]any{"Time": float32(tick%3600) * (2 * math.Pi / 3600)},
		}
		screen.DrawTrianglesShader(corners, indices, seaShader(), &opts)
	} else {
		screen.DrawTriangles(corners, indices, art.field, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
	}

	if model.Zone.Site != nil {
		drawSite(screen, camera, model)
		return
	}

	var grid vector.Path
	xy := func(x, y int) (float32, float32) {
		px, py := camera.Apply(float64(x)-.5, float64(y)-.5)
		return float32(px), float32(py)
	}
	for x := 0; x <= size.X; x++ {
		grid.MoveTo(xy(x, 0))
		grid.LineTo(xy(x, size.Y))
	}
	for y := 0; y <= size.Y; y++ {
		grid.MoveTo(xy(0, y))
		grid.LineTo(xy(size.X, y))
	}
	opts := vector.DrawPathOptions{AntiAlias: true}
	opts.ColorScale.ScaleWithColor(color.NRGBA{R: 29, G: 44, B: 28, A: 48})
	vector.StrokePath(screen, &grid, &vector.StrokeOptions{Width: 1.7}, &opts)
}

func (art *meadowArt) drawScenery(screen *ebiten.Image, prop TileTop, tx, ty, zoom float64) bool {
	if prop.Index < 48 || prop.Index > 57 || art.scenery[prop.Index-48] == nil || prop.Lbx == "cmbtcity.lbx" {
		return false
	}
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-90, -138)
	op.GeoM.Scale(zoom/7, zoom/7)
	op.GeoM.Translate(tx, ty+zoom*4)
	scale.DrawScaled(screen, art.scenery[prop.Index-48], &op)
	return true
}

// Match the four-by-four cleared town square. Buildings, units and the
// selection diamond stay in the same coordinates at every camera zoom.
func (combat *CombatScreen) drawTownRoads(dst *ebiten.Image, cam ebiten.GeoM) {
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1.0/192, 1.0/192)
	op.GeoM.Translate(TownCenterX-3, TownCenterY-3)
	op.GeoM.Concat(cam)
	scale.DrawScaled(dst, townPaths(), &op)
}

// Bake in board coordinates, so that ruts and broken edges recede with the
// same projection as the ground. Visual variation uses an isolated seed.
var townPaths = sync.OnceValue(func() *ebiten.Image {
	const density = 192
	road := image.NewNRGBA(image.Rect(0, 0, 4*density, 4*density))
	rng := rand.New(rand.NewPCG(1234, 19))
	for j := range road.Rect.Dy() {
		y := float64(j) / density
		for i := range road.Rect.Dx() {
			x := float64(i) / density
			d := min(math.Abs(math.Mod(x, 1)-.5+.017*math.Sin(y*8+x)), math.Abs(math.Mod(y, 1)-.5+.014*math.Cos(x*9-y)))
			if d > .20 {
				continue
			}
			d += max(0, .46-x, x-3.54, .46-y, y-3.54) * .63
			edge := math.Cos(x*35+y*21)*.012 + math.Sin(y*66-x*43)*.009 + (rng.Float64()-.5)*.036
			a := min(1, max(0, (.147-d+edge)*12))
			if a == 0 {
				continue
			}
			tone := int(23*rng.Float64() + 14*math.Cos(d*61) + 7*math.Sin((x+y)*45) + a*18)
			road.SetNRGBA(i, j, color.NRGBA{uint8(129 + tone), uint8(83 + tone), uint8(48 + tone), uint8(a * 190)})
		}
	}
	return ebiten.NewImageFromImage(road)
})
