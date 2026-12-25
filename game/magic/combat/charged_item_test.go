package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/optional"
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

func TestBattlefieldSpellCaster(t *testing.T) {
	s := spellbook.Spell{Name: "High Prayer", CastCost: 60, SpellType: 10, Magic: data.LifeMagic, Eligibility: spellbook.EligibilityCombatOnly}
	m := planningField(spellbook.Spells{Spells: []spellbook.Spell{s}})
	a := m.AttackingArmy
	defer a.Cleanup()
	a.Player.GetWizard().Name = "Merlin"
	h := hero.MakeHeroSimple(hero.HeroAlorra)
	h.Name = "Alorra"
	h.Equipment[0] = &artifact.Artifact{Powers: []artifact.Power{{Type: artifact.PowerTypeSpellCharges, Spell: s, Amount: 1}}}
	u := a.AddUnit(h)
	u.Team, u.Model, u.Id = TeamAttacker, m, m.NextUnitId()
	u.InitializeSpells(m.AllSpells, a.Player, false)
	check := func(want *ArmyUnit, text string) {
		t.Helper()
		for len(m.Events) > 0 {
			if e, ok := (<-m.Events).(*CombatEventGlobalSpell); ok {
				if e.Caster != a.Player || e.UnitCaster != want || describeCast(e.Caster, e.UnitCaster, e.Name) != text {
					t.Fatalf("wrong side or caster for %q: %+v", text, e)
				}
				return
			}
		}
		t.Fatalf("missing announcement for %q", text)
	}
	system := &ProxySpellSystem{Model: m}
	if !m.castUnitSpell(system, u) || u.previousTarget != u || m.aiImmobile != -1 || a.Casted || a.Player.GetMana() != 500 || u.SpellCharges[s] != 0 {
		t.Fatal("item cast must consume only the hero's charge")
	}
	const prayer = "Alorra casts High Prayer"
	check(u, prayer)
	if len(m.Log) != 1 || m.Log[0].Text != prayer {
		t.Fatalf("auto log %v", m.Log)
	}
	m.InvokeSpell(system, a, nil, spellbook.Spell{Name: "Prayer", Magic: data.LifeMagic, CastCost: 30}, func(bool) {})
	check(nil, "Merlin casts Prayer")
	m.InvokeSpell(system, a, u, spellbook.Spell{Name: "Disenchant Area", Magic: data.ArcaneMagic}, func(bool) {})
	check(u, "Alorra casts Disenchant Area")
	// Older peers only send an army. Unit ID zero is a valid ID.
	event := &RemoteGlobalSpellEvent{Type: RemoteGlobalSpellType, Army: a.Id, Name: s.Name, Magic: s.Magic, UnitId: &u.Id}
	m.HandleRemoteEvent(optional.Empty[SpellSystem](), optional.Empty[AddDamageIndicators](), event)
	check(u, prayer)
	event.UnitId = nil
	m.HandleRemoteEvent(optional.Empty[SpellSystem](), optional.Empty[AddDamageIndicators](), event)
	check(nil, "Merlin casts High Prayer")
}
