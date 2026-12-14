package combat

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestMeadowAssets(t *testing.T) {
	_ = seaShader()
	sizes := map[string]image.Point{}
	for name := range boards {
		sizes[name+".jpg"] = image.Pt(3936, 2112)
		if name != "sea" {
			sizes[name+"-props.png"] = image.Pt(900, 360)
		}
	}
	for name, size := range sizes {
		src, err := readMeadow(name)
		if err != nil {
			t.Fatal(err)
		}
		if src.Bounds().Size() != size {
			t.Fatalf("%s dimensions %v, expected %v", name, src.Bounds(), size)
		}
		if size.X == 900 {
			for i := range 10 {
				r := image.Rect(0, 0, 180, 180).Add(image.Pt(i%5, i/5).Mul(180))
				count := 0
				for y := r.Min.Y; y < r.Max.Y; y++ {
					for x := r.Min.X; x < r.Max.X; x++ {
						_, _, _, alpha := src.At(x, y).RGBA()
						if alpha == 0 {
							continue
						}
						if !image.Pt(x, y).In(r.Inset(1)) {
							t.Fatalf("%s scenery %d touches neighbouring cell at %d,%d", name, i, x, y)
						}
						count++
					}
				}
				if count < 100 {
					t.Fatalf("empty scenery cell %d", i)
				}
			}
		}
	}
}

func TestMeadowProjection(t *testing.T) {
	// The board vertices must hit exactly the same half-tile boundaries
	// used for mouse targeting, through zoom and panning.
	board := image.Pt(30, 30)
	tileCorners := []image.Point{{0, 0}, {board.X, 0}, board, {0, board.Y}}
	for _, zoom := range []float64{.5, 1, 1.6, 2} {
		var camera ebiten.GeoM
		camera.Rotate(-math.Pi / 4)
		camera.Scale(20.5*zoom, 11*zoom)
		camera.Translate(-220, 80)
		c := CombatScreen{Coordinates: camera}
		for i, p := range meadowQuad(scale.ScaleGeom(camera), board, image.Pt(3936, 2112), data.PlaneArcanus) {
			tx, ty := c.ScreenToTile(float64(p.DstX), float64(p.DstY))
			pt := tileCorners[i]
			if math.Abs(tx+.5-float64(pt.X)) > 1e-4 || math.Abs(ty+.5-float64(pt.Y)) > 1e-4 {
				t.Fatalf("zoom %f, corner %d moved to %f %f", zoom, i, tx, ty)
			}
		}
	}
}
