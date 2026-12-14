package cityview

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"testing"
)

type oreTown struct {
	recruitTown
	ore data.BonusType
}

func (o oreTown) GetCatchmentArea(int, int) map[image.Point]maplib.FullTile {
	return map[image.Point]maplib.FullTile{{}: {Extras: map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindBonus: &maplib.ExtraBonus{Bonus: o.ore}}}}
}

func TestRecruitRetorts(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.CatchmentProvider = oreTown{ore: data.BonusMithrilOre}
	first := previewRecruit(c, units.HighMenSwordsmen)
	p.Wizard.Retorts = []data.Retort{data.RetortAlchemy, data.RetortWarlord}
	second := previewRecruit(c, units.HighMenSwordsmen)
	if first.GetWeaponBonus() != data.WeaponNone || second.GetWeaponBonus() != data.WeaponMagic || second.GetToHitMelee() != first.GetToHitMelee()+10 {
		t.Fatalf("equipment %v/%v, to hit %d/%d", first.GetWeaponBonus(), second.GetWeaponBonus(), first.GetToHitMelee(), second.GetToHitMelee())
	}
	if first.GetExperienceLevel() != units.ExperienceRegular || second.GetExperienceLevel() != units.ExperienceRegular {
		t.Fatal("Warlord should apply to both units")
	}
	c.Buildings.Insert(building.BuildingAlchemistsGuild)
	if c.GetWeaponBonus() != data.WeaponMythril {
		t.Fatal("Alchemy must preserve ore equipment")
	}
	c.CatchmentProvider = oreTown{ore: data.BonusAdamantiumOre}
	if c.GetWeaponBonus() != data.WeaponAdamantium {
		t.Fatal("Adamantium")
	}
	p.AddEnchantment(data.EnchantmentCrusade)
	second.AddExperience(120)
	if second.GetExperienceLevel() != units.ExperienceChampionNormal {
		t.Fatal("Crusade plus Warlord")
	}
	second.SetUndead()
	if second.GetExperienceLevel() != units.ExperienceUltraElite {
		t.Fatal("undead do not benefit from Crusade")
	}
	first.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	first.AddExperience(10)
	if first.GetExperience() != 10 {
		t.Fatal("Chaos Channels should retain training")
	}
	bear := previewRecruit(c, units.WarBear)
	bear.AddExperience(100)
	if bear.GetExperienceLevel() != units.ExperienceRecruit || bear.GetExperience() != 0 || bear.GetWeaponBonus() != data.WeaponNone {
		t.Fatal("native fantastic troop was trained")
	}
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.AddExperience(66)
	if !p.AddHero(h, c.X, c.Y, c.Plane) || h.GetExperience() != 66 || h.GetHeroExperienceLevel() != units.ExperienceChampionHero {
		t.Fatalf("hero rank %v, XP %d", h.GetHeroExperienceLevel(), h.GetExperience())
	}
	h.AddExperience(1500)
	if h.GetExperience() != 1000 || h.GetHeroExperienceLevel() != units.ExperienceDemiGod {
		t.Fatal("demigod cap")
	}
}
