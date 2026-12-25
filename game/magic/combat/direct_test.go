package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestDirectDamageReportsCasualties(t *testing.T) {
	m := planningField(spellbook.Spells{})
	u := m.DefendingArmy.units[1]
	if u.GetHealth() != 6 {
		t.Fatal("expected six full-health bowmen")
	}
	m.CreateDoomBoltProjectileEffect(&FakeDamageIndicators{})(u)
	if len(m.Log) != 2 || m.Log[0].Text != "High Men Bowmen take 6 damage. HP now 0" || m.Log[1].Text != "High Men Bowmen are killed" {
		t.Fatalf("missing damage or casualty in log: %v", m.Log)
	}
	if len(m.DefendingArmy.KilledUnits) != 1 || m.DefendingArmy.KilledUnits[0] != u {
		t.Fatal("dead archers must remain eligible for revival")
	}
	priests := &ArmyUnit{Unit: units.MakeOverworldUnit(units.HighMenPriest, 1, 1, data.PlaneArcanus)}
	if describeCast(nil, priests, "Healing") != "High Men Priests cast Healing" {
		t.Fatal("unexpected caster name")
	}
	hydra := &ArmyUnit{Unit: units.MakeOverworldUnit(units.Hydra, 1, 1, data.PlaneArcanus)}
	if hydra.action("attacks", "attack") != "Hydra attacks" {
		t.Fatal("a Hydra is a single creature")
	}
}

func TestHealingReportsOnlyRecoveredHits(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	u := m.DefendingArmy.units[1]
	heal := m.CreateHealingProjectileEffect()
	heal(u) // healthy targets of Mass Healing need no label
	u.TakeDamage(2, DamageIrreversable)
	u.TakeDamage(3, DamageNormal)
	heal(u)
	if u.GetHealth() != 4 || len(s.DamageIndicators) != 1 || s.DamageIndicators[0].Caption != "+3 HP" ||
		len(m.Log) != 1 || m.Log[0].Text != "High Men Bowmen recover 3 HP. HP now 4" {
		t.Fatal(u.GetHealth(), s.DamageIndicators, m.Log)
	}
	heal(u)
	if len(s.DamageIndicators) != 2 || s.DamageIndicators[1].Caption != "No healing" || u.GetHealth() != 4 {
		t.Fatal(s.DamageIndicators)
	}
	m.cues.visible = func(*ArmyUnit) bool { return false }
	u.TakeDamage(1, DamageNormal)
	heal(u)
	if len(s.DamageIndicators) != 2 || len(m.Log) != 2 || u.GetHealth() != 4 {
		t.Fatal("hidden unit should heal without disclosure")
	}
}

func TestDisintegrateOutcome(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	u := m.DefendingArmy.units[1]
	m.CreateDisintegrateProjectileEffect(-100)(u)
	if u.GetHealth() != 6 || len(m.Log) != 1 || m.Log[0].Text != "High Men Bowmen resist the spell" ||
		len(s.DamageIndicators) != 1 || s.DamageIndicators[0].Caption != "Resisted" {
		t.Fatalf("no visible save: %v %v", m.Log, s.DamageIndicators)
	}
	m.CreateDisintegrateProjectileEffect(100)(u)
	if len(m.Log) != 3 || m.Log[1].Text != "High Men Bowmen take 6 damage. HP now 0" ||
		m.Log[2].Text != "High Men Bowmen are destroyed" || len(m.DefendingArmy.KilledUnits) != 0 ||
		u.GetHealth() != 0 || u.IrreversableDamage != 200 {
		t.Fatalf("erased unit must leave a record but no corpse: %v", m.Log)
	}
}

func TestSavingThrowCasualties(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	u := m.DefendingArmy.units[2]
	u.TakeDamage(1, DamageNormal)
	left := u.GetHealth()
	m.CreateDispelEvilProjectileEffect(s, 100)(u)
	if len(s.DamageIndicators) != 1 || s.DamageIndicators[0].Damage != left ||
		len(m.Log) != 2 || u.IrreversableDamage != left+1 || len(m.DefendingArmy.KilledUnits) != 0 {
		t.Fatalf("expected %d HP lost and a full figure roll: %v %v", left, m.Log, s.DamageIndicators)
	}
}

func TestHiddenSpellOutcomes(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	m.cues.visible = func(*ArmyUnit) bool { return false }
	u := m.DefendingArmy.units[1]
	m.CreateDisintegrateProjectileEffect(-100)(u)
	m.CreateDeathSpellProjectileEffect(s, 100)(u)
	if len(s.DamageIndicators) != 0 || len(m.Log) != 0 || u.GetHealth() != 0 {
		t.Fatal("hidden impacts should resolve without revealing their targets")
	}
}

func TestBoltInfusion(t *testing.T) {
	for _, v := range []struct {
		name        string
		cost, boost int
	}{
		{"Ice Bolt", 10, 11}, {"Fire Bolt", 5, 11}, {"Lightning Bolt", 10, 11}, {"Fireball", 15, 3}, {"Psionic Blast", 10, 5},
	} {
		s := spellbook.Spell{Name: v.name, CastCost: v.cost, Summoned: 5}
		if boltPower(s) != 5 {
			t.Errorf("%s base %d", v.name, boltPower(s))
		}
		s.OverrideCost = v.cost + 11
		if boltPower(s) != 5+v.boost {
			t.Errorf("%s infused %d", v.name, boltPower(s))
		}
	}
}

func TestSpellPulses(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	u := m.DefendingArmy.units[0]
	// The first roll is the attack. Next shields block one per figure.
	rolls := 0
	roll := func(n, p int) int {
		rolls++
		if rolls == 1 {
			return n
		}
		return min(n, 1)
	}
	if n := fire(5, false).damage(u, roll); n != 2 {
		t.Errorf("expected two casualties, got %d", n)
	}
	rolls = 0
	psionic := impact{strength: 5, realm: data.SorceryMagic, kind: units.DamageRangedMagical, illusion: true}
	if n := psionic.damage(u, roll); n != 5 {
		t.Errorf("illusion hit shields, %d", n)
	}
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentTrueSight}
	rolls = 0
	if n := psionic.damage(u, roll); n != 2 {
		t.Errorf("true sight ignored, %d", n)
	}
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentInvulnerability}
	u.Curses = []data.UnitEnchantment{data.UnitCurseBlackSleep}
	never := func(n, p int) int { t.Fatal("rolled against sleeping unit"); return 0 }
	if n := fire(3, false).damage(u, never); n != 3 {
		t.Errorf("sleep %d", n)
	}
	if n := fire(3, true).damage(u, never); n != u.GetHealth() {
		t.Errorf("area pulse %d", n)
	}
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentRighteousness}
	if n := fire(3, true).damage(u, never); n != 0 {
		t.Errorf("righteousness %d", n)
	}
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentMagicImmunity}
	if n := psionic.damage(u, never); n != 0 {
		t.Errorf("immune %d", n)
	}
}

func TestWarpLightningDescends(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	i := lightning(10, data.ChaosMagic)
	i.warp = true
	calls := 0
	i.damage(m.DefendingArmy.units[0], func(n, chance int) int {
		if calls%2 == 0 && n != 10-calls/2 {
			t.Errorf("strength %d at roll %d", n, calls)
		}
		calls++
		return 0
	})
	if calls != 20 {
		t.Error(calls)
	}
}

func TestLifeDrainTrainsInsteadOfRefunding(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	u := m.DefendingArmy.units[0]
	p := m.AttackingArmy.Player.(*player.Player)
	p.CastingSkillPower = 21
	m.AttackingArmy.ManaPool = 1
	roll := GetResistanceFor(u, data.DeathMagic) + 2
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentBless}
	m.lifeDrain(u, p, nil, 0, roll, &FakeDamageIndicator{})
	if u.UndeadDamage != 0 || p.CastingSkillPower != 21 {
		t.Fatal("Bless should prevent drain")
	}
	u.Enchantments = nil
	for n := range 2 {
		m.lifeDrain(u, p, nil, 0, roll, &FakeDamageIndicator{})
		if p.CastingSkillPower != 27+n*6 || m.AttackingArmy.ManaPool != 1 || p.ComputeCombatCastingSkill() != 5 {
			t.Errorf("cast %d got %d / %d", n, p.CastingSkillPower, m.AttackingArmy.ManaPool)
		}
	}
	if p.SkillAfterTraining(0) != 6 {
		t.Error("forecast missed drain")
	}
	p.AdvanceCasting()
	if p.ComputeCombatCastingSkill() != 6 {
		t.Error("training not credited")
	}
}

func TestHighFaceHitRolls(t *testing.T) {
	for _, chance := range []int{0, 10, 30, 50, 90, 100, 110} {
		i := 0
		got := combatRoll(512, chance, func(n int) int {
			if n != 10 {
				t.Fatal("expected d10")
			}
			i++
			return (i - 1) % n
		})
		want := 51*min(10, chance/10) + min(2, max(0, chance/10-8))
		if i != 512 || got != want {
			t.Fatalf("hit chance %d%%, %d of %d", chance, got, i)
		}
	}
}

func TestDefenseHintTracksActualSpellProtection(t *testing.T) {
	check := func(typ units.Unit, spell, want string, enchantment, curse []data.UnitEnchantment) {
		t.Helper()
		u := strategicFixture(true, units.HighMenSpearmen, typ).DefendingArmy.units[0]
		u.Enchantments = enchantment
		u.Curses = curse
		if got := spellDefenseHint(spell, u); got != want {
			t.Errorf("%s against %s: %q, want %q", spell, typ.Name, got, want)
		}
	}
	asleep := []data.UnitEnchantment{data.UnitCurseBlackSleep}
	check(units.Zombie, "Ice Bolt", "Cold · 50 defense dice", nil, nil)
	check(units.Zombie, "Ice Bolt", "", nil, asleep)
	check(units.Zombie, "Fire Bolt", "", nil, nil)
	check(units.Zombie, "Web", "", nil, nil)
	check(units.FireElemental, "Fire Bolt", "Fire · 50 defense dice", nil, nil)
	check(units.FireElemental, "Fireball", "Fire · 50 defense dice", nil, nil)
	check(units.Paladin, "Ice Bolt", "Immune · no damage", nil, asleep)
	check(units.HighMenSpearmen, "Doom Bolt", "Immune · no damage", []data.UnitEnchantment{data.UnitEnchantmentRighteousness}, nil)
	check(units.HighMenSpearmen, "Psionic Blast", "", nil, nil)
	check(units.HighMenSpearmen, "Psionic Blast", "Illusions · 2 defense dice", []data.UnitEnchantment{data.UnitEnchantmentTrueSight}, nil)
}

func TestHumanTargetingAndAutomaticTargeting(t *testing.T) {
	for _, tc := range []struct {
		name         string
		school       data.MagicType
		target       units.Unit
		manual, auto bool
	}{
		{"Life Drain", data.DeathMagic, units.Skeleton, true, false},
		{"Life Drain", data.DeathMagic, units.HighMenSpearmen, true, true},
		{"Dispel Evil", data.LifeMagic, units.HighMenSpearmen, true, false},
		{"Dispel Evil", data.LifeMagic, units.WarBear, true, false},
		{"Dispel Evil", data.LifeMagic, units.Skeleton, true, true},
		{"Star Fires", data.LifeMagic, units.WarBear, false, false},
	} {
		m := strategicFixture(true, units.HighMenSpearmen, tc.target)
		m.Events = make(chan CombatEvent, 3)
		u := m.DefendingArmy.units[0]
		if tc.name == "Star Fires" {
			// Open the picker with a legal target alongside the War Bears.
			other := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(units.Skeleton, 1, 1, data.PlaneArcanus))
			other.Team, other.Model = TeamDefender, m
		}
		s := spellbook.Spell{Name: tc.name, Magic: tc.school, CastCost: 10}
		m.InvokeSpell(&ProxySpellSystem{Model: m}, m.AttackingArmy, nil, s, func(bool) {})
		if len(m.Events) == 0 {
			t.Fatal("missing selection", s.Name)
		}
		e, ok := (<-m.Events).(*CombatEventSelectUnit)
		if !ok || e.SelectTeam != TeamDefender || e.CanTarget(u) != tc.manual {
			t.Fatalf("manual %s against %s", s.Name, tc.target.Name)
		}
		chosen := m.magicTarget(m.AttackingArmy, s, TeamDefender, e.CanTarget)
		if tc.name == "Star Fires" && chosen != m.DefendingArmy.units[1] {
			t.Fatal("automatic Star Fires should pick the Skeletons")
		}
		if (chosen == u) != tc.auto {
			t.Errorf("automatic %s against %s", s.Name, tc.target.Name)
		}
	}
}

func TestLifeDrainAgainstSkeletons(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.Skeleton)
	u := m.DefendingArmy.units[0]
	if !u.HasAbility(data.AbilityDeathImmunity) || spellDefenseHint("Life Drain", u) != "" {
		t.Fatal("unrelated immunity")
	}
	m.lifeDrain(u, m.AttackingArmy.Player, nil, 0, u.GetResistance()+1, &FakeDamageIndicator{})
	if u.UndeadDamage != 1 {
		t.Fatal("death immunity blocked raw save", u.UndeadDamage)
	}
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentRighteousness, data.UnitEnchantmentSpellLock}
	m.lifeDrain(u, m.AttackingArmy.Player, nil, 5, 10, &FakeDamageIndicator{})
	if u.UndeadDamage != 1 || spellDefenseHint("Life Drain", u) == "" || spellDefenseHint("Dispel Evil", u) != "Blocked by Spell Lock" {
		t.Fatal("protections")
	}
}

func TestImmolationAndWallUseFireball(t *testing.T) {
	// Even perfect attack rolls couldn't inflict full damage through
	// Invulnerability if the automatic hits from Black Sleep were missed.
	for _, strength := range []int{4, 5} {
		troop := units.HighMenSpearmen
		troop.Count, troop.HitPoints = 4, 8
		m := strategicFixture(true, units.HighMenSpearmen, troop)
		u := m.DefendingArmy.units[0]
		u.AddEnchantment(data.UnitEnchantmentInvulnerability)
		u.AddCurse(data.UnitCurseBlackSleep)
		want := strength * u.Figures()
		if got := areaDamage(u, strength, units.DamageImmolation, 0); got != want {
			t.Errorf("strength %d vs Black Sleep got %d, want %d", strength, got, want)
		}
		u.AddEnchantment(data.UnitEnchantmentRighteousness)
		if got := areaDamage(u, strength, units.DamageImmolation, 0); got != 0 {
			t.Errorf("strength %d vs Righteousness got %d", strength, got)
		}
	}
}

func TestSpellDamageBeforeHealthCap(t *testing.T) {
	m := planningField(spellbook.Spells{})
	u := m.DefendingArmy.units[1]
	u.TakeDamage(4, DamageUndead)
	doom := spellbook.Spell{Name: "Doom Bolt", Magic: data.ChaosMagic, SpellType: 4}
	// The AI tries the spell at strength 25. Two HP remain on the bowmen.
	if got := u.targetRating(doom, false); got != 123 {
		t.Errorf("Doom Bolt rating %d, want 25 + 100 - 2", got)
	}
	m.CreateDoomBoltProjectileEffect(&FakeDamageIndicators{})(u)
	if u.NormalDamage != 10 || u.DeathReason() != DamageNormal {
		t.Errorf("ten normal damage should outweigh four drained HP, got %d normal", u.NormalDamage)
	}
	if len(m.Log) == 0 || m.Log[0].Text != "High Men Bowmen take 2 damage. HP now 0" {
		t.Errorf("show the actual HP loss, got %v", m.Log)
	}
}

func TestNoInjuryBonusForZeroSpellDamage(t *testing.T) {
	troop := units.HighMenSpearmen
	troop.Resistance = 14
	m := strategicFixture(true, units.HighMenSpearmen, troop)
	u := m.DefendingArmy.units[0]
	u.TakeDamage(3, DamageNormal)
	drain := spellbook.Spell{Name: "Life Drain", Magic: data.DeathMagic, SpellType: 22}
	if got := u.targetRating(drain, false); got != 0 {
		t.Errorf("a zero damage estimate should score zero, got %d", got)
	}
}
