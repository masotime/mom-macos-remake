package studio

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

type townPreview struct {
	view  *ui.UI
	spell spellbook.Spell
}

var townNames = cityview.TownSpellNames()
var townLayouts = []string{"Walled city", "Village", "Enchanted port"}

func (s *Stage) townFields() []field {
	t := s.take
	spells := names("Town spell", townNames, slices.Index(townNames, t.TownSpell), func(t *Take, k int) { t.TownSpell = townNames[k] })
	const unknown = "An unknown wizard"
	caster := field{label: "Caster", set: func(t *Take, k int) {
		switch k {
		case -1:
			t.TownCaster = ""
		case -2:
			t.TownCaster = unknown
		default:
			for _, w := range s.wizards {
				if int(w.Base) == k {
					t.TownCaster = w.Name
					break
				}
			}
		}
	}}
	caster.add("You", "Own cast", -1, t.TownCaster == "")
	caster.add(unknown, "Detect Magic", -2, t.TownCaster == unknown)
	for _, w := range s.wizards {
		caster.add(w.Name, "Detect Magic", int(w.Base), t.TownCaster == w.Name)
	}
	layout := names("Town", townLayouts, t.TownLayout, func(t *Take, k int) { t.TownLayout = k })
	return []field{spells, caster, layout, townRace(t, "Race"), townPlane(t)}
}

// Only the shoreline and river enter the cityscape. No world or
// campaign is generated, and the building damage sample uses no dice.
type townWater struct {
	city.CatchmentProvider
	harbor bool
}

func (s townWater) OnShore(int, int) bool { return s.harbor }
func (s townWater) ByRiver(int, int) bool { return !s.harbor }

func (s *Stage) prepareTown(t Take) (*townPreview, error) {
	if !slices.Contains(townNames, t.TownSpell) || t.TownLayout < 0 || t.TownLayout >= len(townLayouts) {
		return nil, fmt.Errorf("unknown town cast %q or layout %d", t.TownSpell, t.TownLayout)
	}
	info, err := building.ReadBuildingInfo(s.cache)
	if err != nil {
		return nil, err
	}
	owner := &player.Player{Wizard: setup.WizardCustom{Banner: t.Banner, Race: t.Race}}
	c := city.MakeCity("Oakbridge", 23, 29, t.Race, info, townWater{harbor: t.TownLayout == 2}, nil, owner)
	c.Plane = t.Plane
	c.Population = 6500
	c.Buildings.InsertMany(building.BuildingShrine, building.BuildingSmithy, building.BuildingGranary)
	if t.TownLayout != 1 {
		c.Population = 15500
		c.Buildings.InsertMany(building.BuildingLibrary, building.BuildingSawmill, building.BuildingMarketplace, building.BuildingStables, building.BuildingBarracks)
		if t.TownSpell != "Wall of Stone" {
			c.AddBuilding(building.BuildingCityWalls)
		}
	}
	enchant := data.GetCityEnchantmentByName(t.TownSpell)
	if t.TownLayout == 2 {
		c.AddBuilding(building.BuildingShipYard)
		for _, e := range []data.CityEnchantment{data.CityEnchantmentWallOfFire, data.CityEnchantmentProsperity, data.CityEnchantmentLifeWard} {
			if e != enchant {
				c.AddEnchantment(e, t.Banner)
			}
		}
	}
	if enchant == data.CityEnchantmentConsecration {
		c.AddEnchantment(data.CityEnchantmentCursedLands, t.Other)
	}
	scene := cityview.TownSpell{Before: cityview.TownSnapshot(c), After: c, Name: t.TownSpell}
	name := t.TownSpell
	switch name {
	case "Earthquake":
		c.Buildings.RemoveMany(building.BuildingSmithy, building.BuildingStables, building.BuildingLibrary)
	case "Move Fortress":
		scene.Building = building.BuildingFortress
		c.AddBuilding(building.BuildingSummoningCircle)
	case "Wall of Stone":
		scene.Building = building.BuildingCityWalls
	case "Summoning Circle":
		scene.Building = building.BuildingSummoningCircle
	default:
		name = enchant.SpellName()
		c.AddEnchantment(enchant, t.Banner)
		if enchant == data.CityEnchantmentConsecration {
			c.RemoveEnchantments(data.CityEnchantmentCursedLands)
		}
		scene.Building = building.EnchantmentBuildings()[enchant]
	}
	if enchant == data.CityEnchantmentNone && scene.Building != building.BuildingNone {
		c.AddBuilding(scene.Building)
	}
	spell := s.spells.FindByName(name)
	if !spell.Valid() {
		return nil, fmt.Errorf("no spell table entry for %s", name)
	}
	caption := "You cast " + t.TownSpell
	if t.TownCaster != "" {
		caption = t.TownCaster + " casts " + t.TownSpell
	}
	view, _, err := scene.MakeView(s.cache, caption)
	if err != nil {
		return nil, err
	}
	return &townPreview{view, spell}, nil
}

func (p *townPreview) draw(dst *ebiten.Image, tick int) {
	paint(dst, skin.Leather(), dst.Bounds())
	p.view.Counter = uint64(tick)
	p.view.Draw(p.view, dst)
}
