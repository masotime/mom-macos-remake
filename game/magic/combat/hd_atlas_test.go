package combat

import (
	"crypto/sha256"
	"fmt"
	"image"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRosterMetadata(t *testing.T) {
	roster := make(map[rigID]units.Unit, len(units.AllUnits))
	for _, u := range units.AllUnits {
		roster[rigID{u.LbxFile, u.Index}] = u
	}
	for n, line := range strings.Split(strings.TrimSpace(rigList), "\n")[1:] {
		col := strings.Split(line, "\t")
		i, err := strconv.Atoi(col[1])
		id := rigID{col[0], i}
		u, ok := roster[id]
		if err != nil || !ok || u.Name != col[3] || u.Race.String() != col[2] {
			t.Errorf("roster.tsv row %d disagrees with the game: %v", n+2, line)
			continue
		}
		delete(roster, id)
		want := "march"
		switch {
		case u.Sailing && !u.Equals(units.FloatingIsland):
			want = "sea"
		case u.Flying:
			want = "air"
		case u.Name == "Night Stalker" || u.Name == "Magic Spirit" || u.Name == "Guardian Spirit" || u.Name == "Fire Elemental" || u.Name == "Floating Island":
			// These models float in place even though they lack the flying flag.
			want = "hover"
		}
		if col[6] != want || col[5] == "" {
			t.Errorf("%s needs a %s cycle and a bake recipe, got %v", u.Name, want, col[5:])
		}
	}
	if len(roster) > 0 {
		t.Errorf("roster lacks %d units", len(roster))
	}
}

func TestRestingFlyers(t *testing.T) {
	c := CombatScreen{Counter: 15}
	for _, u := range units.AllUnits {
		if !u.Flying {
			continue
		}
		unit := ArmyUnit{Unit: units.MakeOverworldUnitFromUnit(u, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})}
		if c.guardPose(&unit) != 4 {
			t.Errorf("%s does not fly at rest", u.Name)
		}
		unit.WebHealth = 1
		if c.guardPose(&unit) != 0 {
			t.Errorf("%s still flies in a web", u.Name)
		}
		unit.WebHealth = 0
		unit.Curses = []data.UnitEnchantment{data.UnitCurseBlackSleep}
		if c.guardPose(&unit) != 0 {
			t.Errorf("%s still flies asleep", u.Name)
		}
	}
}

// Decode the same embedded files used at run time, including the directions
// rarely seen on the opening battlefield. Check margins, facing order and
// distinct key frames rather than treating a valid PNG as a complete pose.
func TestHDFormations(t *testing.T) {
	expected := map[string]bool{}
	if len(rigs) != len(units.AllUnits) {
		t.Fatalf("found %d models for %d units", len(rigs), len(units.AllUnits))
	}
	for _, u := range units.AllUnits {
		troop := units.MakeOverworldUnitFromUnit(u, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})
		role := formationFor(troop)
		if role == "" || expected[role] {
			t.Errorf("%v %s missing or shared model %q", u.Race, u.Name, role)
		}
		if len(formationPoints(u.GetVisibleCount())) != u.GetVisibleCount() {
			t.Errorf("%s should show %d figures", role, u.GetVisibleCount())
		}
		expected[role] = true
	}
	paths, err := fs.Glob(hdart.Formations, "*-00.png")
	if err != nil || len(paths) == 0 {
		t.Fatalf("reading embedded formations %v", err)
	}
	all, err := fs.Glob(hdart.Formations, "*-??.png")
	if err != nil || len(all) != len(expected)*guardPoses {
		t.Fatalf("expected %d sheets, found %d (%v)", len(expected)*guardPoses, len(all), err)
	}
	// Also catch an accidental copy between two separately named models.
	seen := map[[32]byte]string{}
	for _, name := range paths {
		role := strings.TrimSuffix(name, "-00.png")
		if !expected[role] {
			t.Errorf("unassigned formation %q", role)
		}
		delete(expected, role)
		t.Run(role, func(t *testing.T) {
			for i := range guardPoses {
				sheet, err := readFormation(role, i, data.BannerBlue)
				if err != nil {
					t.Fatal(err)
				}
				for d := units.FacingUp; d <= units.FacingUpLeft; d++ {
					r := guardCell(d)
					inner := r.Inset(2)
					label := fmt.Sprintf("%s pose %d facing %d", role, i, d)
					digest := sha256.New()
					visible := 0
					for y := r.Min.Y; y < r.Max.Y; y++ {
						idx := sheet.PixOffset(r.Min.X, y)
						row := sheet.Pix[idx : idx+4*r.Dx()]
						digest.Write(row)
						for x := r.Min.X; x < r.Max.X; x++ {
							a := row[4*(x-r.Min.X)+3]
							if a > 128 {
								visible++
							}
							if a != 0 && !image.Pt(x, y).In(inner) {
								t.Fatalf("%s touches margin at %d,%d", label, x-r.Min.X, y-r.Min.Y)
							}
						}
					}
					if visible < 100 {
						t.Fatalf("%s is empty", label)
					}
					sum := [32]byte(digest.Sum(nil))
					if earlier, ok := seen[sum]; ok {
						t.Fatalf("%s duplicates %s", label, earlier)
					}
					seen[sum] = label
				}
			}
		})
	}
	for role := range expected {
		t.Errorf("no pose atlas for %s", role)
	}
}

func TestGuardEmergence(t *testing.T) {
	if guardDrop(-18) != guardFoot || guardDrop(-15) != guardFoot || guardDrop(0) != 0 || guardDrop(100) != 0 {
		t.Fatal("invalid summon endpoints")
	}
	for i := -15; i < 0; i++ {
		if guardDrop(i) <= guardDrop(i+1) {
			t.Fatalf("stalled emergence at step %d", i)
		}
	}
}

// The inspection card is narrower than a cell. Check the painted area of
// every survivor layout, including groups with a rear rank or a wide wing.
func TestInspectionFrame(t *testing.T) {
	cell := guardCell(units.FacingDownRight)
	checks, previous := 0, 0
	inset := image.Rect(-18*guardDensity, -23*guardDensity, 18*guardDensity, 13*guardDensity)
	for _, u := range units.AllUnits {
		troop := units.MakeOverworldUnitFromUnit(u, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})
		role := formationFor(troop)
		src, err := readFormation(role, 0, data.BannerBlue)
		if err != nil {
			t.Fatal(err)
		}
		box := inspectionOutline(src, cell)
		// Use the generic color accessor as a check on row offsets in the
		// one-time direct alpha scan. A transparent cell must not pass.
		var visible image.Rectangle
		for y := cell.Min.Y; y < cell.Max.Y; y++ {
			for x := cell.Min.X; x < cell.Max.X; x++ {
				if src.NRGBAAt(x, y).A != 0 {
					visible = visible.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		want := visible.Sub(cell.Min).Sub(image.Pt(guardWidth/2, guardFoot))
		if box.Empty() || box != want {
			t.Fatalf("%s inspection shape %v, want %v", role, box, want)
		}
		for n := 1; n <= u.GetVisibleCount(); n++ {
			checks++
			var group image.Rectangle
			for _, p := range formationPoints(n) {
				group = group.Union(want.Add(p.Mul(guardDensity)))
			}
			if !group.In(inset) {
				previous++
			}
			for _, aura := range []bool{false, true} {
				cam := inspectionTransform(box, n, aura)
				area := group
				if aura {
					for _, p := range formationPoints(n) {
						area = area.Union(image.Rect(-40, -88, 40, 21).Add(p.Mul(guardDensity)))
					}
				}
				// A half-texel of centering error is allowed at native scale.
				x0, y0 := cam.Apply(float64(area.Min.X)/guardDensity, float64(area.Min.Y)/guardDensity)
				x1, y1 := cam.Apply(float64(area.Max.X)/guardDensity, float64(area.Max.Y)/guardDensity)
				margins := [...]float64{(x0 + 18) * guardDensity, (y0 + 23) * guardDensity, (18 - x1) * guardDensity, (13 - y1) * guardDensity}
				if slices.Min(margins[:]) < 11.49 || math.Abs(margins[0]-margins[2]) > 1.01 || math.Abs(margins[1]-margins[3]) > 1.01 {
					t.Fatalf("%s ×%d with aura=%t, bad margins %v", role, n, aura, margins)
				}
				size := float64(max(area.Dx(), area.Dy()))
				if got := max(x1-x0, y1-y0) * guardDensity; math.Abs(got-min(228, size)) > .01 {
					t.Fatalf("%s ×%d width or height %.2f from %.2f", role, n, got, size)
				}
			}
		}
	}
	t.Logf("Checked %d survivor layouts with and without enchantments. The previous layout crossed the border in %d.", checks, previous)
}
