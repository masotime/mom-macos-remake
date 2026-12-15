package unitview

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The longest side-facing pose needs extra horizontal padding. Leave two
// fully transparent texels on each edge so filtering cannot sample a
// neighbour, even at high zoom.
func TestGuardSheets(t *testing.T) {
	seen := map[[32]byte]bool{}
	for pose := range guardPoses {
		img, err := readGuardSheet(pose, data.BannerBlue)
		if err != nil {
			t.Fatal(err)
		}
		for dir := units.FacingUp; dir <= units.FacingUpLeft; dir++ {
			bounds := guardCell(dir)
			inside := bounds.Inset(2)
			bluePixels := 0
			hash := sha256.New()
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				start := img.PixOffset(bounds.Min.X, y)
				hash.Write(img.Pix[start : start+guardWidth*4])
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					col := img.NRGBAAt(x, y)
					if col.A == 0 {
						continue
					}
					if !image.Pt(x, y).In(inside) {
						t.Fatalf("pose %d facing %d intersects sprite border at %d,%d", pose, dir, x, y)
					}
					if col.A > 150 && int(col.B) > int(col.R)+80 && int(col.B) > int(col.G)+45 {
						bluePixels++
					}
				}
			}
			if bluePixels < 40 {
				t.Fatalf("pose %d facing %d missing blue livery (%d pixels)", pose, dir, bluePixels)
			}
			digest := [32]byte(hash.Sum(nil))
			if seen[digest] {
				t.Fatalf("duplicate guard pose %d facing %d", pose, dir)
			}
			seen[digest] = true
		}
	}
}

func TestBannerMaterial(t *testing.T) {
	for _, b := range data.AllBanners() {
		src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
		cloth := color.NRGBA{0, 180, 0, 128}
		metal := color.NRGBA{200, 164, 45, 255}
		src.SetNRGBA(0, 0, cloth)
		src.SetNRGBA(1, 0, metal)
		dyeGuard(src, b)
		dye, ok := clothColors[b]
		if !ok || src.NRGBAAt(0, 0) != (color.NRGBA{dye.R, dye.G, dye.B, cloth.A}) || src.NRGBAAt(1, 0) != metal {
			t.Errorf("incorrect dye for %v", b)
		}
	}
}

func TestGuardFoot(t *testing.T) {
	var camera ebiten.GeoM
	camera.Scale(1.25, 1.25)
	camera.Translate(153, 92)
	x, y := camera.Apply(-4, 3)
	sprite := guardTransform(-4, 3, camera)
	sx, sy := sprite.Apply(guardWidth/2, guardFoot)
	if math.Abs(sx-scale.Scale(x)) > 1e-6 || math.Abs(sy-scale.Scale(y)) > 1e-6 {
		t.Fatalf("guard anchor changed the formation: %f %f", sx, sy)
	}
}

func TestInspectionFollowsCasualtiesAndHealing(t *testing.T) {
	company := units.MakeOverworldUnitFromUnit(units.Longbowmen, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})
	for _, n := range []int{6, 5, 1, 2, 6, 0} {
		company.Damage = company.GetMaxHealth() - n
		if got := survivors(company); got != fmt.Sprintf("%d/6 alive", n) || len(formationPoints(company.VisibleFigures())) != n {
			t.Fatalf("longbowmen, %d HP gave %s", n, got)
		}
	}
	beast := units.MakeOverworldUnitFromUnit(units.Hydra, 0, 0, data.PlaneArcanus, data.BannerBrown, &units.NoExperienceInfo{}, &units.NoEnchantments{})
	beast.Damage = 11
	if survivors(beast) != "8/9 heads" || beast.VisibleFigures() != 1 {
		t.Fatal(survivors(beast))
	}
}
