package hero

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
	"testing"
)

func TestAttackEquipmentBySlot(t *testing.T) {
	h := MakeHeroSimple(HeroGunther)
	melee, thrown := h.GetMeleeAttackPower(), h.GetThrownValue()
	axe := &artifact.Artifact{Type: artifact.ArtifactTypeAxe, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAttack, Amount: 3},
		{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityFlaming},
	}}
	h.Equipment[0] = axe
	if thrown == 0 || h.GetMeleeAttackPower() != melee+6 || h.GetThrownValue() != thrown+6 {
		t.Fatalf("axe %d/%d -> %d/%d", melee, thrown, h.GetMeleeAttackPower(), h.GetThrownValue())
	}
	axe.AddPower(artifact.Power{Type: artifact.PowerTypeAbility2, Ability: data.ItemAbilityGiantStrength})
	if h.GetMeleeAttackPower() != melee+7 || h.GetThrownValue() != thrown+7 {
		t.Fatal("giant strength")
	}
	h = MakeHeroSimple(HeroZaldron)
	missile := h.GetRangedAttackPower()
	melee = h.GetMeleeAttackPower()
	h.Equipment[0] = axe
	axe.Type = artifact.ArtifactTypeStaff
	if h.GetRangedAttackPower() != missile+6 || h.GetMeleeAttackPower() != melee {
		t.Fatal("staff and melee")
	}
	axe.Type = artifact.ArtifactTypeBow
	if h.GetRangedAttackPower() != missile {
		t.Fatal("bow improving spells")
	}
	a := MakeHeroSimple(HeroBrax)
	if a.GetCastingSkill() != 0 {
		t.Fatal("fixture")
	}
	a.Equipment[2] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeSpellSkill, Amount: 10}}}
	if a.GetCastingSkill() != 0 {
		t.Fatal("item created a caster")
	}
}
func TestCatalogArmorTotals(t *testing.T) {
	a := &artifact.Artifact{Type: artifact.ArtifactTypePlate, Powers: []artifact.Power{{Type: artifact.PowerTypeDefense, Amount: 4}}}
	if a.DefenseBonus() != 6 {
		t.Fatal("crafting base")
	}
	a.TotalDefense = true
	save := artifact.SerializeArtifact(a)
	if got := artifact.ReconstructArtifact(&save, spellbook.Spells{}).DefenseBonus(); got != 4 {
		t.Fatal(got)
	}
}
func TestThrownStrength(t *testing.T) {
	u := units.MakeOverworldUnit(units.BarbarianSpearmen, 0, 0, data.PlaneArcanus)
	u.Experience = 120
	u.SetWeaponBonus(data.WeaponAdamantium)
	u.AddEnchantment(data.UnitEnchantmentFlameBlade)
	if v := u.GetAbilityValue(data.AbilityThrown); v != 1+2+2+2 {
		t.Fatal("throw", v)
	}
}

func TestHeroPickRules(t *testing.T) {
	h := MakeHeroSimple(HeroTorin)
	if h.applyPick(data.AbilityNoble) || h.applyPick(data.AbilityCharmed) {
		t.Fatal("Charmed or Noble Chosen")
	}
	if !h.applyPick(data.AbilityPrayermaster) || h.HasAbility(data.AbilityPrayermaster) || !h.HasAbility(data.AbilitySuperPrayermaster) {
		t.Fatal("replace base skill")
	}
	h.AddExperience(20)
	if h.GetAbilityResistance() != 3 {
		t.Fatal("super multiplier", h.GetAbilityResistance())
	}
	a := MakeHeroSimple(HeroYramrag)
	if !a.applyPick(data.AbilityArcanePower) || !a.applyPick(data.AbilityArcanePower) || a.HasAbility(data.AbilitySuperArcanePower) {
		t.Fatal("lightning redraw")
	}
	for _, ty := range AllHeroTypes() {
		for range 25 {
			r := MakeHeroSimple(ty)
			r.SetExtraAbilities()
			for ab := range r.Abilities {
				if sup := superVersion(ab); sup != data.AbilityNone && r.HasAbility(sup) {
					t.Fatal("duplicated skill", r.Name, ab)
				}
			}
		}
	}
}

func TestHeroCardValues(t *testing.T) {
	for _, kind := range AllHeroTypes() {
		h := MakeHeroSimple(kind)
		check := func(h *Hero) {
			t.Helper()
			for _, displayed := range h.GetAbilities() {
				if displayed.IsHeroAbility() {
					want := float32(h.GetAbilityBonus(displayed.Ability))
					if displayed.Value != want {
						t.Errorf("%s bonus %q got %v want %v", h.Name, displayed.Name(), displayed.Value, want)
					}
				} else if want := h.GetAbilityValue(displayed.Ability); want != displayed.Value {
					t.Errorf("%s displayed %q strength %v, applies %v", h.Name, displayed.Name(), displayed.Value, want)
				}
				if displayed.Ability == data.AbilityScouting && h.GetSightRange() != int(displayed.Value) {
					t.Errorf("%s sees %d tiles with %s", h.Name, h.GetSightRange(), displayed.Name())
				}
			}
		}
		check(h)
		h.Experience = 150
		serialized := SerializeHero(h)
		check(ReconstructHero(&serialized, spellbook.Spells{}, &units.NoEnchantments{}, &units.NoExperienceInfo{}))
	}
	for kind, want := range map[HeroType]string{HeroRakir: "Scouting III", HeroGreyfairer: "Scouting III", HeroMarcus: "Scouting II", HeroTumu: "Poison Touch 5"} {
		h := MakeHeroSimple(kind)
		found := false
		for _, a := range h.GetAbilities() {
			found = found || a.Name() == want
		}
		if !found {
			t.Errorf("%s missing %q", h.Name, want)
		}
	}
}

func TestEquippedCloakOfFear(t *testing.T) {
	h := MakeHeroSimple(HeroGunther)
	e := data.UnitEnchantmentCloakOfFear
	h.Equipment[1] = &artifact.Artifact{Type: artifact.ArtifactTypeChain, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAbility3, Ability: data.ItemAbilityCloakOfFear},
	}}
	if !h.HasAbility(data.AbilityCauseFear) || !h.HasEnchantment(e) || !slices.Contains(h.GetEnchantments(), e) {
		t.Fatal("armor should grant both the effect and the Cloak of Fear enchantment")
	}
	if slices.Contains(h.GetUpkeepEnchantments(), e) {
		t.Fatal("item effect charged as an overland spell")
	}
	h.AddEnchantment(e)
	h.RemoveEnchantment(e)
	if !h.HasEnchantment(e) || slices.Contains(h.GetUpkeepEnchantments(), e) {
		t.Fatal("removing the spell lost the armor effect")
	}
	h.Equipment[1] = nil
	if h.HasAbility(data.AbilityCauseFear) || h.HasEnchantment(e) || slices.Contains(h.GetEnchantments(), e) {
		t.Fatal("fear persisted after unequipping the armor")
	}
}
