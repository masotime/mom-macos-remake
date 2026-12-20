package unitview

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestConditionalArmorAndResistance(t *testing.T) {
	u := units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
	base := u.GetDefense()
	for _, e := range []data.UnitEnchantment{data.UnitEnchantmentBless, data.UnitEnchantmentResistMagic,
		data.UnitEnchantmentResistElements, data.UnitEnchantmentElementalArmor} {
		u.AddEnchantment(e)
	}
	for row := range 5 {
		text := strings.Join(situationalProtection(u, row), " ")
		if row != int(units.Armor) && row != int(units.Resist) {
			if text != "" {
				t.Errorf("unexpected condition on row %d", row)
			}
			continue
		}
		if !strings.Contains(text, "Bless adds 3") || !strings.Contains(text, "Elemental Armor adds 10") ||
			strings.Contains(text, "Resist Elements") || strings.Contains(text, "Resist Magic") != (row == int(units.Resist)) {
			t.Errorf("row %d got %q", row, text)
		}
	}
	if readStat(u, int(units.Armor)).total != base {
		t.Error("conditional armor altered the displayed base defense")
	}
}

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
		_, mithril, _ := RecruitStat(u, row)
		u.SetWeaponBonus(data.WeaponAdamantium)
		_, adamantium, _ := RecruitStat(u, row)
		if adamantium == nil || mithril == nil || adamantium == mithril {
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

func TestEquipmentFinishes(t *testing.T) {
	metals := armaments()
	if blue := metals[data.WeaponMagic].ink; blue.B <= blue.G || blue.G <= blue.R {
		t.Errorf("expected a blue magic label, got %v", blue)
	}
	if white := metals[data.WeaponMythril].ink; white.R != 255 || white.G != 255 || white.B != 255 {
		t.Errorf("expected a white mithril label, got %v", white)
	}
	if pink := metals[data.WeaponAdamantium].ink; pink.R <= pink.B || pink.B <= pink.G {
		t.Errorf("expected a pink adamantium label, got %v", pink)
	}
	for _, w := range []data.WeaponBonus{data.WeaponMagic, data.WeaponMythril, data.WeaponAdamantium} {
		metal := metals[w]
		archers := units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
		archers.SetWeaponBonus(w)
		for row, want := range []*ebiten.Image{metal.blade, metal.bow, metal.armor} {
			if _, icon, _ := RecruitStat(archers, row); icon == nil || icon != want {
				t.Errorf("%s recruitment row %d missed its equipment finish", units.WeaponName(w), row)
			}
		}
		catapult := units.MakeOverworldUnit(units.Catapult, 0, 0, data.PlaneArcanus)
		catapult.SetWeaponBonus(w)
		mages := units.MakeOverworldUnit(units.HighMenMagician, 0, 0, data.PlaneArcanus)
		attack := readStat(mages, 1).image
		mages.SetWeaponBonus(w)
		if readStat(mages, 1).image != attack || readStat(catapult, 1).image != metal.rock || readStat(mages, 0).image != metal.blade || readStat(mages, 2).image != metal.armor {
			t.Errorf("%s changed spell art or missed a physical weapon or armor", units.WeaponName(w))
		}
	}
}
