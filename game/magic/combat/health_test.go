package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestLivingFiguresAndTemporaryHealth(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	u.TakeDamage(2, DamageNormal)
	if u.GetHitPoints() != 1 || u.Figures() != 6 {
		t.Fatal("one lost figure cannot zero all hits")
	}
	u.AddEnchantment(data.UnitEnchantmentLionHeart)
	if u.Figures() != 6 || u.GetHealth() != 24 {
		t.Fatal("casting brought back dead figures", u.Figures(), u.GetHealth())
	}
	u.TakeDamage(7, DamageNormal)
	if u.GetHealth() != 17 || u.Figures() != 5 {
		t.Fatal("damage cap", u.GetHealth())
	}
	m.AttackingArmy.Cleanup()
	if u.Unit.GetHealth() != 5 {
		t.Fatal("lost surviving figures", u.Unit.GetHealth())
	}
	u.Unit.AdjustHealth(-1)
	u.Unit.AddEnchantment(data.UnitEnchantmentLionHeart)
	if u.Unit.GetHealth() != 28 {
		t.Fatal("overland casting should preserve total damage")
	}
	u.Unit.AdjustHealth(-27)
	u.Unit.RemoveEnchantment(data.UnitEnchantmentLionHeart)
	if u.Unit.GetHealth() != 1 {
		t.Fatal("ghost unit")
	}
}

func TestCrusadeAndCharm(t *testing.T) {
	p := makeTestCombatPlayer(true)
	unit := func(hits int) *units.OverworldUnit {
		template := units.HighMenSpearmen
		template.HitPoints = hits
		u := units.MakeOverworldUnitFromUnit(template, 0, 0, data.PlaneArcanus, data.BannerBlue, p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		p.AddUnit(u)
		return u
	}
	small, medium, big := unit(1), unit(7), unit(8)
	small.AdjustHealth(-2)
	p.AddEnchantment(data.EnchantmentCharmOfLife)
	if small.GetHealth() != 12 || medium.GetFullHitPoints() != 8 || big.GetFullHitPoints() != 10 {
		t.Fatal("Charm thresholds", small.GetHealth(), medium.GetFullHitPoints(), big.GetFullHitPoints())
	}
	p.ClearEnchantments()
	if small.GetHealth() != 6 {
		t.Fatal("dismissed global", small.GetHealth())
	}
	small.AddExperience(20)
	p.AddEnchantment(data.EnchantmentCrusade)
	if small.GetExperienceLevel() != units.ExperienceVeteran || small.GetFullHitPoints() != 1 {
		t.Fatal("veteran")
	}
	a := &Army{Player: p}
	u := a.AddUnit(small)
	if u.GetFullHitPoints() != 2 || u.GetHealth() != 12 {
		t.Fatal("Crusade in battle", u.GetHealth())
	}
	a.Cleanup()
	if small.GetHealth() != 6 {
		t.Fatal("incorrect cleanup")
	}
}
func TestHeroCombatHits(t *testing.T) {
	p := makeTestCombatPlayer(true)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.SetGlobalEnchantmentProvider(p.MakeUnitEnchantmentProvider())
	h.Abilities[data.AbilityConstitution] = data.MakeAbility(data.AbilityConstitution)
	h.AddExperience(120)
	base := h.GetBaseHitPoints() + h.GetAbilityHealth()
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeAbility3, Ability: data.ItemAbilityLionHeart}}}
	if h.GetMaxHealth() != base {
		t.Fatal("item bonus outside battle")
	}
	p.AddEnchantment(data.EnchantmentCharmOfLife)
	if h.GetMaxHealth() != base+max(1, base/4) {
		t.Fatal("hero charm", h.GetMaxHealth(), base)
	}
	a := &Army{Player: p}
	u := a.AddUnit(h)
	hits := base + 3 + max(1, (base+3)/4)
	if u.GetFullHitPoints() != hits {
		t.Fatal("hero item in battle", u.GetFullHitPoints(), hits)
	}
	u.TakeDamage(hits-1, DamageNormal)
	a.Cleanup()
	if h.GetHealth() != 1 || h.Status == hero.StatusDead {
		t.Fatal("living hero should survive at one hit")
	}
}

func TestDrainHealthAndHealingOrder(t *testing.T) {
	m := strategicFixture(true, units.GreatDrake, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	n := u.GetMaxHealth()
	u.TakeDamage(5, DamageUndead)
	u.TakeDamage(2, DamageNormal)
	u.TakeDamage(1, DamageIrreversable)
	u.Heal(3)
	if u.NormalDamage != 0 || u.UndeadDamage != 4 || u.GetDamage() != 5 {
		t.Fatal("normal then drained")
	}
	u.Heal(99)
	if u.GetDamage() != 1 || u.GetMaxHealth() != n {
		t.Fatal("ordinary healing")
	}
	m.drainHealing(u, 4)
	if u.GetMaxHealth() != n+3 || u.GetDamage() != 1 {
		t.Fatal("temporary drained life", u.GetHealth())
	}
	m.AttackingArmy.Cleanup()
	if u.Unit.GetMaxHealth() != n {
		t.Fatal("temporary health persisted")
	}
}

func TestHeroismRankOrder(t *testing.T) {
	for mask := 0; mask < 4; mask++ {
		p := makeTestCombatPlayer(true)
		if mask&1 != 0 {
			p.Wizard.Retorts = []data.Retort{data.RetortWarlord}
		}
		if mask&2 != 0 {
			p.AddEnchantment(data.EnchantmentCrusade)
		}
		bonus := mask&1 + mask>>1
		for _, xp := range []int{0, 19, 20, 59, 60, 119, 120, 200, 450, 1000} {
			for _, base := range []units.StackUnit{units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus), hero.MakeHeroSimple(hero.HeroBrax)} {
				base.SetExperienceInfo(p.MakeExperienceInfo())
				base.AddExperience(xp)
				army := &Army{Player: p}
				u := army.AddUnit(base)
				rank := func() int {
					if base.IsHero() {
						return int(u.GetHeroExperienceLevel())
					}
					return int(u.GetExperienceLevel())
				}
				start, earned := rank(), base.GetExperience()
				u.AddEnchantment(data.UnitEnchantmentHeroism)
				if rank() != max(3+bonus, start) || base.GetExperience() != earned {
					t.Errorf("tactical %s mask %d XP %d: %d from %d", base.GetName(), mask, xp, rank(), start)
				}
				u.dispelEnchantment(data.UnitEnchantmentHeroism)
				if rank() != start || base.GetExperience() != earned {
					t.Fatal("temporary promotion became permanent")
				}
				base.AddEnchantment(data.UnitEnchantmentHeroism)
				if rank() != max(3+bonus, start) || base.HasEnchantment(data.UnitEnchantmentHeroism) != (xp < 120) {
					t.Errorf("map %s mask %d XP %d: %d from %d", base.GetName(), mask, xp, rank(), start)
				}
				if xp < 120 {
					base.AddExperience(120 - xp)
					if rank() != 3+bonus || base.HasEnchantment(data.UnitEnchantmentHeroism) {
						t.Fatal("earned rank did not replace the spell")
					}
				}
				army.Cleanup()
			}
		}
	}
}
