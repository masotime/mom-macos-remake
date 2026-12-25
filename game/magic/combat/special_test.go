package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestAttackMovementOnce(t *testing.T) {
	for _, speed := range []int{1, 2, 3, 4} {
		troop := units.HighMenSpearmen
		troop.Count, troop.HitPoints, troop.MovementSpeed = 1, 90, speed
		m := strategicFixture(true, troop, troop)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		a.MovesLeft = a.GetMovementSpeed()
		m.meleeAttack(a, d)
		if !a.MovesLeft.Equals(fraction.Make(speed, 2)) {
			t.Fatal("first attack", speed, a.MovesLeft)
		}
		m.meleeAttack(a, d)
		if !a.MovesLeft.Equals(fraction.Zero()) || d.Attacked != 2 {
			t.Fatal("second attack", speed)
		}
	}
}

func TestFearUsesAttackerTwice(t *testing.T) {
	scary, ordinary := units.HighMenSpearmen, units.HighMenSpearmen
	scary.Abilities = []data.Ability{data.MakeAbility(data.AbilityCauseFear), data.MakeAbilityValue(data.AbilityToHit, 100)}
	ordinary.Resistance = -1
	scary.MeleeAttackPower = 5
	ordinary.Defense = 0
	ordinary.HitPoints = 30
	for _, attacking := range []bool{true, false} {
		m := strategicFixture(true, scary, ordinary)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		if attacking {
			m.meleeAttack(a, d)
			if a.GetDamage() != 0 || d.GetDamage() != 0 {
				t.Fatal("all figures should lose their blows")
			}
		} else {
			m.meleeAttack(d, a)
			if d.GetDamage() == 0 {
				t.Fatal("fear should not cancel defender's counter")
			}
		}
	}
}

func TestPoisonAndVampiric(t *testing.T) {
	troop := units.HighMenSpearmen
	troop.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityPoisonTouch, 2), data.MakeAbility(data.AbilityCreateUndead)}
	victim := units.HighMenSpearmen
	victim.Resistance = 4
	m := strategicFixture(true, troop, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	var hits wounds
	high := func(int) int { return 9 }
	hits.touches(a, d, artifact.Melee, 3, high)
	if hits[DamageUndead] != 6 {
		t.Fatal("poison rolls per figure", hits)
	}
	d.AddEnchantment(data.UnitEnchantmentMagicImmunity)
	hits.touches(a, d, artifact.Thrown, 2, high)
	if hits[DamageNormal] != 4 {
		t.Fatal("poison bypasses magical immunity but doesn't drain", hits)
	}
	d.RemoveEnchantment(data.UnitEnchantmentMagicImmunity)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityVampiric},
		{Type: artifact.PowerTypeAbility2, Ability: data.ItemAbilityDeath},
	}}
	b := m.AttackingArmy.AddUnit(h)
	b.Model, b.Team = m, TeamAttacker
	start := b.GetHealth()
	hits = wounds{}
	hits.touches(b, d, artifact.Missile, 1, high)
	if hits.total() != 0 {
		t.Fatal("sword powers leaked to missile")
	}
	hits.touches(b, d, artifact.Melee, 1, high)
	if hits[DamageUndead] != 6 || hits[DamageNormal] != 1 || b.GetHealth() != start+6 {
		t.Fatal("Vampiric and Death", hits, b.GetHealth(), start)
	}
}

func TestVolleyOneTouchPerFigure(t *testing.T) {
	troop := units.HighMenBowmen
	troop.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityPoisonTouch, 2)}
	troop.RangedAttackPower = 1
	victim := units.HighMenSpearmen
	victim.Resistance = -1
	victim.HitPoints = 80
	m := strategicFixture(true, troop, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	effect := m.CreateRangeAttackEffect(a, &FakeDamageIndicators{}, true)
	effect(d)
	n := d.GetDamage()
	for i := 1; i < a.Figures(); i++ {
		effect(d)
	}
	if n != d.GetDamage() || n < 2*a.Figures() || n > 3*a.Figures() {
		t.Fatal("volley", n, d.GetDamage())
	}
}

type volleyCounter int

func (v *volleyCounter) CreateRangeAttack(a *ArmyUnit, d RangeTarget, firstVolley bool) { *v++ }

func TestHasteAmmunition(t *testing.T) {
	m := strategicFixture(true, units.Warlocks, units.HighMenSpearmen)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	a.AddEnchantment(data.UnitEnchantmentHaste)
	a.RangedAttacks = 4
	var count volleyCounter
	m.rangeAttack(a, d, &count)
	if count != 2 || a.RangedAttacks != 2 || d.Attacked != 1 {
		t.Fatal("double shot", count, a.RangedAttacks, d.Attacked)
	}
	m.fourthSlot = a
	m.rangeAttack(a, d, &count)
	if count != 3 || a.RangedAttacks != 1 {
		t.Fatal("fourth slot", count, a.RangedAttacks)
	}
}

func TestLightSuppressesGaze(t *testing.T) {
	victim := units.HighMenSpearmen
	victim.Resistance = 0
	m := strategicFixture(true, units.NightStalker, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	fire := func() int { var w wounds; w.gazeAt(a, d, a.Figures(), false); return w.total() }
	if fire() < d.GetHealth() {
		t.Fatal("death gaze absent")
	}
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentTrueLight)
	if n := fire(); n != 0 {
		t.Errorf("death gaze still dealt %d under True Light", n)
	}
	m.AttackingArmy.AddEnchantment(data.CombatEnchantmentDarkness)
	if fire() < d.GetHealth() {
		t.Fatal("Darkness did not restore Death Gaze")
	}
}

func TestResistedTouchReport(t *testing.T) {
	source, target := units.HighMenSpearmen, units.HighMenSwordsmen
	source.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityDeathTouch, -3)}
	target.Resistance = 9
	m := strategicFixture(true, source, target)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	screen := &CombatScreen{Model: m}
	screen.observeEffects()
	m.cues.visible = func(*ArmyUnit) bool { return true }
	var hits wounds
	rolls := 0
	save := func(int) int {
		rolls++
		return 5
	}
	for range 2 {
		hits.touches(a, d, artifact.Melee, 3, save)
		screen.UpdateDamageIndicators()
	}
	if rolls != 6 || hits.total() != 0 || len(m.Log) != 2 ||
		m.Log[0].Text != "High Men Swordsmen resist Death Touch (save 6 vs d10)" ||
		len(screen.DamageIndicators) != 1 || screen.DamageIndicators[0].Caption != "Death Touch resisted" ||
		screen.DamageIndicators[0].Life != 64 || len(m.cues.active) != 2 {
		t.Fatal(rolls, hits, m.Log, screen.DamageIndicators, m.cues.active)
	}
	for _, hidden := range []*ArmyUnit{a, d} {
		m.cues.visible = func(u *ArmyUnit) bool { return u != hidden }
		screen.DamageIndicators, m.Log = nil, nil
		hits.touches(a, d, artifact.Melee, 1, save)
		if len(screen.DamageIndicators) != 0 || len(m.Log) != 0 {
			t.Fatal("a hidden combatant was revealed by a save")
		}
	}
	m.cues.visible = func(*ArmyUnit) bool { return true }
	// Only one figure fails. A company-wide save caption would be misleading.
	draws := []int{5, 6}
	hits.touches(a, d, artifact.Melee, 2, func(int) int {
		value := draws[0]
		draws = draws[1:]
		return value
	})
	if len(draws) != 0 || hits[DamageNormal] != d.GetFullHitPoints() || len(screen.DamageIndicators) != 0 {
		t.Fatal(draws, hits, screen.DamageIndicators)
	}
}

func TestResistedGazeReport(t *testing.T) {
	m := strategicFixture(true, units.Basilisk, units.HalflingShamans)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	d.Unit.AddExperience(120)
	screen := &CombatScreen{Model: m}
	screen.observeEffects()
	m.cues.visible = func(*ArmyUnit) bool { return true }
	var w wounds
	w.gazeAt(a, d, 1, false)
	if len(m.Log) == 0 || m.Log[0].Text != "Halfling Shamans resist Stoning Gaze (save 11 vs d10)" ||
		len(screen.DamageIndicators) != 1 || screen.DamageIndicators[0].Caption != "Gaze resisted" ||
		w[DamageIrreversable] != 0 || len(m.cues.active) == 0 {
		t.Fatal(d.GetResistance(), m.Log, screen.DamageIndicators, w)
	}
	for _, hidden := range []*ArmyUnit{a, d} {
		m.cues.visible = func(u *ArmyUnit) bool { return u != hidden }
		m.Log = nil
		w.gazeAt(a, d, 1, true)
		if len(screen.DamageIndicators) != 1 || len(m.Log) != 0 {
			t.Fatal("a hidden combatant was revealed by the gaze", m.Log)
		}
	}
}

func TestSingleGazeAttackAndSavingThrows(t *testing.T) {
	for _, base := range []units.Unit{units.NightStalker, units.Basilisk, units.Gorgon} {
		// A guaranteed hit with no defense isolates the underlying strike.
		source := base
		source.Abilities = append([]data.Ability{data.MakeAbilityValue(data.AbilityToHit, 100)}, source.Abilities...)
		victim := units.HighMenSpearmen
		victim.HitPoints, victim.Defense, victim.Resistance = 20, 0, 30
		m := strategicFixture(true, source, victim)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		var direct wounds
		direct.gazeAt(a, d, a.Figures(), false)
		if direct.total() != a.Figures() || a.GetRangedAttackPower() != 0 || a.CanRangeAttack() {
			t.Errorf("%s direct %v, figures %d", source.Name, direct, a.Figures())
		}
		m.Influence = source.Realm
		var counter wounds
		counter.gazeAt(a, d, 1, true)
		if counter.total() != 3 {
			t.Errorf("%s counter across a matching node %v", source.Name, counter)
		}
		if source.HasAbility(data.AbilityStoningGaze) {
			share := m.assess(m.DefendingArmy).threats[data.NatureMagic]
			if want := 300 / (a.GetMeleeAttackPower() + 3); share != want {
				t.Errorf("%s threat %d, expected %d", source.Name, share, want)
			}
		}
		a.WebHealth = 100
		a.ProcessWeb()
		if a.WebHealth != 100-a.GetMeleeAttackPower()-3 {
			t.Error("gaze missing from breakout", source.Name, a.WebHealth)
		}
	}
	victim := units.HighMenSpearmen
	victim.Resistance = 0
	m := strategicFixture(true, units.Gorgon, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	var volley wounds
	volley.gazeAt(a, d, 4, false)
	if volley[DamageIrreversable] != d.GetHealth() {
		t.Error("each enemy figure should save once", volley)
	}
}

func TestCombinedGaze(t *testing.T) {
	victim := units.HighMenSpearmen
	victim.Resistance, victim.Defense, victim.HitPoints = 0, 60, 15
	victim.Abilities = []data.Ability{data.MakeAbility(data.AbilityPoisonImmunity)}
	for _, immune := range []bool{true, false} {
		if immune {
			victim.Abilities = append(victim.Abilities[:1], data.MakeAbility(data.AbilityMagicImmunity))
		} else {
			victim.Abilities = victim.Abilities[:1]
		}
		m := strategicFixture(true, units.ChaosSpawn, victim)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		a.AddEnchantment(data.UnitEnchantmentHaste)
		var volley wounds
		volley.opening(a, d)
		saveDamage := d.GetHealth()
		if immune {
			saveDamage = 0
		}
		if volley[DamageNormal] != saveDamage+4 || volley[DamageIrreversable] != saveDamage {
			t.Errorf("combined gaze (immune %t) %v", immune, volley)
		}
		a.AddCurse(data.UnitCurseMindStorm)
		var disabled wounds
		disabled.opening(a, d)
		if disabled.total() != 0 {
			t.Error("nonpositive short-range strength", disabled)
		}
	}
}

func TestGazeImmunityAndUnderlyingDamage(t *testing.T) {
	stalker, victim := units.NightStalker, units.HighMenSpearmen
	stalker.Abilities = append([]data.Ability{data.MakeAbilityValue(data.AbilityToHit, 100)}, stalker.Abilities...)
	victim.Abilities = []data.Ability{data.MakeAbility(data.AbilityDeathImmunity)}
	victim.Resistance, victim.Defense = 0, 0
	m := strategicFixture(true, stalker, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	var result wounds
	result.gazeAt(a, d, 1, false)
	if result.total() != 1 {
		t.Fatalf("Death Immunity should stop the special, leaving a single point, got %v", result)
	}
	mods := a.strikeModifiers(d, artifact.Gaze)
	if dice := defenseDice(d, units.DamageRangedMagical, a.GetDamageSource(), mods); dice != 0 {
		t.Fatal("underlying defense", dice)
	}
	d.AddEnchantment(data.UnitEnchantmentRighteousness)
	if dice := defenseDice(d, units.DamageRangedMagical, a.GetDamageSource(), mods); dice != 50 {
		t.Fatal("Righteousness defense", dice)
	}
}

func TestBlackChannelsOnRaisedGaze(t *testing.T) {
	for _, tc := range []struct {
		raw    units.Unit
		rating int
	}{
		{units.Basilisk, 620},
		{units.Gorgon, 1020},
	} {
		m := strategicFixture(true, tc.raw, units.HighMenSpearmen)
		a := m.AttackingArmy.units[0]
		a.Unit.SetUndead()
		kind, base := a.shortRange()
		save := touchPenalty(a, kind)
		a.Unit.AddEnchantment(data.UnitEnchantmentBlackChannels)
		if _, n := a.shortRange(); base != 1 || n != 2 || touchPenalty(a, kind) != save {
			t.Errorf("%s gaze power %d -> %d, save penalty %d -> %d", tc.raw.Name, base, n, save, touchPenalty(a, kind))
		}
		if got := a.strategicStrength(false); got != tc.rating {
			t.Errorf("%s rating %d, want %d", tc.raw.Name, got, tc.rating)
		}
		m.AttackingArmy.AddEnchantment(data.CombatEnchantmentDarkness)
		if _, n := a.shortRange(); n != 3 {
			t.Errorf("%s gaze in darkness %d, want 3", tc.raw.Name, n)
		}
		a.Curses = append(a.Curses, data.UnitCurseShatter)
		if _, n := a.shortRange(); n != 1 {
			t.Errorf("%s gaze after Shatter %d, want 1", tc.raw.Name, n)
		}
	}
}

func TestStrikeDefenseIntervals(t *testing.T) {
	// No defense dice. Invulnerability prevents two hits at each block.
	for _, tc := range []struct {
		name  string
		wound int
		hits  []int
		want  int
	}{
		{"one hit point left on first figure", 2, []int{4}, 2},
		{"separate attacking figures", 0, []int{4, 4}, 4},
		{"second block", 0, []int{6}, 3},
		{"spill through second block", 2, []int{8}, 4},
		{"lethal overkill", 2, []int{42}, 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			troop := units.HighMenSpearmen
			troop.Count, troop.HitPoints, troop.Defense = 8, 3, 0
			m := strategicFixture(true, units.HighMenSpearmen, troop)
			a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
			a.Unit.SetWeaponBonus(data.WeaponMagic) // bypass Weapon Immunity
			d.TakeDamage(tc.wound, DamageNormal)
			d.AddEnchantment(data.UnitEnchantmentInvulnerability)
			var w wounds
			w.strike(a, d, artifact.Melee, units.DamageMeleePhysical, tc.hits)
			if w[DamageNormal] != tc.want {
				t.Errorf("pending damage %d, want %d", w[DamageNormal], tc.want)
			}
			if got, want := w.commit(m, d), min(tc.want, 24-tc.wound); got != want || d.GetHealth() != 24-tc.wound-want {
				t.Errorf("applied %d, want %d, health %d", got, want, d.GetHealth())
			}
		})
	}
}

func TestStoningWeaponSave(t *testing.T) {
	victim := units.HighMenSpearmen
	victim.Resistance = 4
	m := strategicFixture(true, units.HighMenSpearmen, victim)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityStoning},
	}}
	a, d := m.AttackingArmy.AddUnit(h), m.DefendingArmy.units[0]
	a.Model, a.Team = m, TeamAttacker
	for _, tc := range []struct {
		attack artifact.Attack
		die    int
		damage int
	}{
		{artifact.Melee, 3, 0},
		{artifact.Melee, 4, d.GetFullHitPoints()},
		{artifact.Missile, 10, 0},
	} {
		var hits wounds
		hits.touches(a, d, tc.attack, 1, func(int) int { return tc.die - 1 })
		if hits[DamageIrreversable] != tc.damage || hits.total() != tc.damage {
			t.Fatalf("attack %v d10 %d got %v, want %d", tc.attack, tc.die, hits, tc.damage)
		}
	}
}
