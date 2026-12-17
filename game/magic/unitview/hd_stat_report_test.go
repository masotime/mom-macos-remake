package unitview

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRankAndMaterialReport(t *testing.T) {
	u := units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
	u.AddExperience(120)
	u.SetWeaponBonus(data.WeaponMythril)
	r := statSources(u, 1, readStat(u, 1))
	if !r.hasAim || r.aim != 60 || len(r.rows) != 4 {
		t.Fatalf("missing hit detail %+v", r)
	}
	got := map[string]statLine{}
	for _, line := range r.rows {
		got[line.source] = line
	}
	if got["Elite"].points != 2 || got["Mithril"].points != 1 || got["Mithril"].accuracy != 10 || got["Innate accuracy"].accuracy != 10 {
		t.Fatalf("wrong attribution %+v", r)
	}
	for row := range 3 {
		_, blue, _ := RecruitStat(u, row)
		u.SetWeaponBonus(data.WeaponAdamantium)
		_, violet, _ := RecruitStat(u, row)
		if violet == nil || blue == nil || violet == blue {
			t.Errorf("missing equipment finish on row %d", row)
		}
		u.SetWeaponBonus(data.WeaponMythril)
	}
}

func TestStatRowsReconcile(t *testing.T) {
	h := hero.MakeHeroSimple(hero.HeroMarcus)
	h.Equipment[0] = &artifact.Artifact{Name: "Copper Bow", Type: artifact.ArtifactTypeBow, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAttack, Amount: 3}, {Type: artifact.PowerTypeDefense, Amount: 1}, {Type: artifact.PowerTypeToHit, Amount: 2},
	}}
	for _, u := range []units.StackUnit{h, units.MakeOverworldUnit(units.Slingers, 0, 0, data.PlaneArcanus), units.MakeOverworldUnit(units.HighMenMagician, 0, 0, data.PlaneArcanus)} {
		u.AddExperience(320)
		u.AddEnchantment(data.UnitEnchantmentLionHeart)
		u.AddEnchantment(data.UnitEnchantmentHolyWeapon)
		u.SetWeaponBonus(data.WeaponMythril)
		for k := range 5 {
			s := readStat(u, k)
			r := statSources(u, k, s)
			points, accuracy := 0, 0
			for _, line := range r.rows {
				points += line.points
				accuracy += line.accuracy
			}
			if points != s.total || accuracy != r.aim {
				t.Errorf("%s %s totals %d/%d, got %+v", u.GetName(), s.name, s.total, r.aim, r)
			}
		}
	}
}
