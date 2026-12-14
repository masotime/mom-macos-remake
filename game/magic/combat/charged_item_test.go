package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func TestStoredSpellPayment(t *testing.T) {
	p := makeTestCombatPlayer(true)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	m := &CombatModel{}
	u := &ArmyUnit{Unit: h}
	wall := spellbook.Spell{Name: "Wall of Fire", Eligibility: spellbook.EligibilityBothFriendlyCity}
	bolt := spellbook.Spell{Name: "Lightning Bolt", SpellType: 18, CastCost: 5}
	staff := &artifact.Artifact{Type: artifact.ArtifactTypeStaff, Powers: []artifact.Power{{Type: artifact.PowerTypeSpellCharges, Spell: wall, Amount: 1}}}
	h.Equipment[0] = staff
	u.InitializeSpells(spellbook.Spells{}, p, false)
	if u.CanCast() {
		t.Fatal("city-only charge outside defending town")
	}
	u.InitializeSpells(spellbook.Spells{}, p, true)
	if s, ok := u.singleCast(); !ok || s != wall {
		t.Fatal("missing single defensive charge")
	}
	staff.Powers[0].Spell = bolt
	p.KnownSpells.AddSpell(spellbook.Spell{Name: "Healing", CastCost: 5})
	u.InitializeSpells(spellbook.Spells{}, p, false)
	u.CastingSkill = 15
	if _, ok := u.singleCast(); ok {
		t.Fatal("sole known spell bypassed charges")
	}
	u.Spells = spellbook.Spells{}
	if _, ok := u.singleCast(); ok {
		t.Fatal("variable charge bypassed slider")
	}
	boosted := infuse(bolt, 15, func(int) int { return 0 })
	m.doUnitCast(u, boosted)
	if u.SpellCharges[bolt] != 0 || u.CastingSkill != 15 || boosted.OverrideCost != 15 {
		t.Fatal("boosted charge billed to skill")
	}
	u.Casted = false
	u.Spells.AddSpell(bolt)
	m.doUnitCast(u, boosted)
	if u.SpellCharges[bolt] != 0 || u.CastingSkill != 0 {
		t.Fatal("spent charge reused")
	}
	u.InitializeSpells(spellbook.Spells{}, p, false)
	if u.SpellCharges[bolt] != 1 {
		t.Fatal("next battle should restore charge")
	}
}
