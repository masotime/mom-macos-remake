package cityview

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
	"github.com/kazzmir/master-of-magic/lib/set"
)

type recruitTown struct {
	city.CatchmentProvider
	city.ReignProvider
}

func (recruitTown) GetCatchmentArea(int, int) map[image.Point]maplib.FullTile { return nil }
func (recruitTown) HasAlchemy() bool                                          { return false }
func (recruitTown) GetBanner() data.BannerType                                { return data.BannerBlue }

func TestRecruitDetailTargets(t *testing.T) {
	build := &BuildScreen{
		City: &city.City{
			ReignProvider: recruitTown{}, CatchmentProvider: recruitTown{},
			Buildings: set.NewSet(building.Buildings()...),
		},
		fonts: &BuildScreenFonts{},
	}
	panel := image.Rect(87, 27, 233, 165)
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		build.City.Race = race
		for _, unit := range build.City.ComputePossibleUnits() {
			group := ui.MakeGroup()
			addBuildUnitHD(group, build, unit)
			stats, abilities := 0, 0
			var targets []image.Rectangle
			for _, e := range group.Elements[0] {
				if e.Tooltip == nil && e.RightClick == nil {
					continue
				}
				if e.Rect.Empty() || !e.Rect.In(panel) {
					t.Fatalf("%s %s target %v falls outside the panel", race, unit.Name, e.Rect)
				}
				for _, r := range targets {
					if r.Overlaps(e.Rect) {
						t.Fatalf("%s %s targets overlap at %v and %v", race, unit.Name, r, e.Rect)
					}
				}
				targets = append(targets, e.Rect)
				if e.LeftClick == nil || e.RightClick == nil {
					t.Fatal("missing primary or secondary help click")
				}
				if e.Tooltip == nil {
					abilities++
				}
				if e.Tooltip != nil {
					if tip, _ := e.Tooltip(e); tip != "" {
						stats++
					}
				}
			}
			if stats != 5 || abilities != len(unit.GetAbilities()) {
				t.Errorf("%s %s has %d stats and %d ability targets", race, unit.Name, stats, abilities)
			}
		}
	}
}

func TestRecruitAbilityHelp(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to test help topics against the local game files")
	}
	cache := lbx.MakeLbxCache(os.DirFS(path))
	book, err := cache.GetLbxFile("HELP.LBX")
	if err != nil {
		t.Fatal(err)
	}
	topics, err := help.ReadHelp(book, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, unit := range units.AllUnits {
		if unit.Race == data.RaceFantastic || unit.Race == data.RaceHero {
			continue
		}
		for _, ability := range unit.GetAbilities() {
			if entries := unitview.AbilityHelp(&topics, ability); len(entries) == 0 || entries[0].Text == "" {
				t.Errorf("missing help for %s on %s %s", ability.Name(), unit.Race, unit.Name)
			}
		}
	}

	// A unit with two differently spelled help topics exercises the actual
	// callbacks, including dismissal after the shared help panel's fade.
	oldHD := scale.HD
	scale.HD = true
	defer func() { scale.HD = oldHD }()
	images := util.MakeImageCache(cache)
	build := &BuildScreen{
		LbxCache: cache, ImageCache: &images, UI: &ui.UI{Cache: cache},
		help: topics, fonts: MakeBuildScreenFonts(cache),
		City: &city.City{
			ReignProvider: recruitTown{}, CatchmentProvider: recruitTown{},
			Buildings: set.NewSet[building.Building](),
		},
	}
	build.UI.SetElementsFromArray(nil)
	group := ui.MakeGroup()
	build.UI.AddGroup(group)
	addBuildUnitHD(group, build, units.HighMenMagician)
	opened := 0
	for _, e := range group.Elements[0] {
		if e.RightClick == nil {
			continue
		}
		e.LeftClick(e)
		modal := build.UI.GetHighestLayer()
		if len(modal) != 1 || modal[0].Layer != 1 || modal[0].LeftClick == nil {
			t.Fatal("ability help failed to capture input")
		}
		opened++
		modal[0].LeftClick(modal[0])
		for range 10 {
			build.UI.StandardUpdate()
		}
		if build.UI.GetHighestLayerValue() != 0 {
			t.Fatal("ability help failed to release input")
		}
	}
	if opened != 7 {
		t.Fatalf("opened %d of 5 stats and 2 abilities", opened)
	}
}

func TestPreviewRecruitBonuses(t *testing.T) {
	c := &city.City{ReignProvider: recruitTown{}, CatchmentProvider: recruitTown{}, Buildings: set.NewSet[building.Building](), Enchantments: set.NewSet[city.Enchantment]()}
	for i, want := range []int{0, 20, 60, 120} {
		switch i {
		case 1:
			c.Buildings.Insert(building.BuildingFightersGuild)
		case 2:
			c.Buildings.InsertMany(building.BuildingWarCollege, building.BuildingAlchemistsGuild)
		case 3:
			c.AddEnchantment(data.CityEnchantmentAltarOfBattle, data.BannerBlue)
		}
		preview := previewRecruit(c, units.HighMenSwordsmen)
		if preview.GetExperience() != want || preview.GetExperienceLevel() != units.GetNormalExperienceLevel(want, false, false) {
			t.Fatalf("training %d: %d %s", want, preview.GetExperience(), preview.GetExperienceLevel().Name())
		}
		if (preview.GetWeaponBonus() == data.WeaponMagic) != (i >= 2) {
			t.Fatalf("wrong equipment at step %d", i)
		}
		for n := range 5 {
			name, pic, _ := unitview.RecruitStat(preview, n)
			if name == "" || pic == nil {
				t.Errorf("missing preview stat %d", n)
			}
		}
	}
}
