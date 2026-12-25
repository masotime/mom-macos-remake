package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/optional"
)

func TestEntangleBeforeAttackerActs(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	u.Unit.AddEnchantment(data.UnitEnchantmentFlight)
	m.Events = make(chan CombatEvent, 4)
	m.NextTurn()
	m.Turn = TeamDefender
	m.NextUnit()
	defender := m.DefendingArmy.units[0]
	if m.SelectedUnit != defender || !m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("expected defender to go first and a three-step route before the cast")
	}
	remaining := defender.MovesLeft
	cast := false
	m.CastEnchantment(m.DefendingArmy, nil, data.CombatEnchantmentEntangle, func(ok bool) { cast = ok })
	if !cast || !defender.MovesLeft.Equals(remaining) {
		t.Fatal("cast failed or affected the caster's own troops")
	}
	m.DoneTurn()
	if m.CurrentTurn != 1 || m.SelectedUnit != u || !u.MovesLeft.Equals(fraction.FromInt(2)) ||
		m.CanMoveTo(u, 8, 5, false) || !m.CanMoveTo(u, 7, 5, false) {
		t.Fatalf("first enemy turn: round %d, %v moves, speed %v", m.CurrentTurn, u.MovesLeft, u.GetMovementSpeed())
	}
	m.NextTurn()
	if !u.MovesLeft.Equals(fraction.FromInt(2)) {
		t.Fatal("penalty should apply exactly once on subsequent rounds", u.MovesLeft)
	}
	m.DefendingArmy.RemoveEnchantment(data.CombatEnchantmentEntangle)
	m.NextTurn()
	if !u.MovesLeft.Equals(fraction.FromInt(3)) {
		t.Fatal("penalty survived dispel", u.MovesLeft)
	}
}

func TestEntangleStopsSlowUnitsAndNewSummons(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	m.NextTurn()
	m.AddEnchantment(m.DefendingArmy.Player, data.CombatEnchantmentEntangle)
	if !u.MovesLeft.IsZero() || m.ChooseNextUnit(TeamAttacker) != nil {
		t.Error("one-move enemy still eligible for orders")
	}
	newcomer := m.addNewUnit(m.AttackingArmy.Player, 7, 5, units.PhantomBeast, units.FacingDown, true)
	if newcomer == nil || !newcomer.MovesLeft.Equals(fraction.FromInt(1)) {
		t.Fatal("summon bypassed Entangle on arrival")
	}
	newcomer.MovesLeft = fraction.Make(1, 2)
	m.DefendingArmy.RemoveEnchantment(data.CombatEnchantmentEntangle)
	m.AddEnchantment(m.DefendingArmy.Player, data.CombatEnchantmentEntangle)
	if !newcomer.MovesLeft.Equals(fraction.Make(1, 2)) || !u.MovesLeft.IsZero() {
		t.Fatal("recasting changed movement already below the limit")
	}
}

func TestRemoteEntangleUsesCurrentController(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	m.AttackingArmy.Id, m.DefendingArmy.Id = 1, 2
	m.NextTurn()
	d := m.DefendingArmy.units[0]
	u.setConfusionAction(ConfusionActionEnemyControl)
	d.setConfusionAction(ConfusionActionEnemyControl)
	event := &RemoteAddArmyEnchantmentEvent{Type: RemoteAddArmyEnchantmentType, ArmyId: m.AttackingArmy.Id, Enchantment: data.CombatEnchantmentEntangle}
	m.HandleRemoteEvent(optional.Empty[SpellSystem](), optional.Empty[AddDamageIndicators](), event)
	if !u.MovesLeft.IsZero() || !d.MovesLeft.Equals(fraction.FromInt(1)) {
		t.Fatalf("movement after remote cast: enemy %v, ally %v", u.MovesLeft, d.MovesLeft)
	}
}

func TestRoundWebAndSelection(t *testing.T) {
	m := strategicFixture(true, units.Pegasai, units.Pegasai)
	u := m.AttackingArmy.units[0]
	for _, side := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		m.ApplyCurse(side.units[0], data.UnitCurseWeb)
	}
	m.NextTurn()
	if u.IsFlying() || u.WebHealth != 7 {
		t.Fatal("Web should lose melee once", u.WebHealth)
	}
	for range 5 {
		m.ChooseNextUnit(TeamAttacker)
	}
	if u.WebHealth != 7 {
		t.Fatal("selection affected Web")
	}
	m.NextTurn()
	m.NextTurn()
	if u.IsWebbed() || u.IsFlying() || statusText(u) != "Grounded by Web" || !u.MovesLeft.Equals(fraction.Zero()) {
		t.Fatal("breakout", u.MovesLeft)
	}
	m.NextUnit()
	if m.CurrentTurn != 4 || m.SelectedUnit != m.DefendingArmy.units[0] {
		t.Fatal("next free round", m.CurrentTurn)
	}
	if u.MovesLeft.IsZero() || u.IsFlying() {
		t.Fatal("should be walking")
	}
	m.clearCurses(u)
	if u.HasCurse(data.UnitCurseWeb) || u.IsFlying() || statusText(u) != "Grounded by Web" || !u.Unit.IsFlying() {
		t.Fatal("Web clears innate flight for this battle even after the curse is gone")
	}
	for _, side := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		m.ApplyCurse(side.units[0], data.UnitCurseBlackSleep)
	}
	m.NextUnit()
	if m.CurrentTurn != MAX_TURNS+1 || m.SelectedUnit != nil {
		t.Fatal("both armies disabled", m.CurrentTurn)
	}
}

func TestMagicAmmunition(t *testing.T) {
	m := strategicFixture(true, units.Warlocks, units.Pegasai)
	for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		a.AddEnchantment(data.CombatEnchantmentManaLeak)
		a.units[0].RangedAttacks = 3
	}
	m.NextTurn()
	if m.AttackingArmy.units[0].RangedAttacks != 2 || m.DefendingArmy.units[0].RangedAttacks != 3 {
		t.Fatal("magic projectiles only")
	}
}

func TestLightningCommitsBeforeAnimation(t *testing.T) {
	m := strategicFixture(true, units.Pegasai, units.GreatDrake)
	m.Events = make(chan CombatEvent, 5)
	target := m.DefendingArmy.units[0]
	start := target.GetHealth()
	// The first slot belongs to the attacker. Draw the defender, then
	// pass the coin flip once per bolt.
	coin := false
	targetSecondSlot := func(n int) int {
		if n == 3 {
			return 0
		}
		coin = !coin
		if coin {
			return 1
		}
		return 0
	}
	m.callLightning(m.DefendingArmy, targetSecondSlot)
	if len(m.Events) != 3 {
		t.Fatal("bolts", len(m.Events))
	}
	for range 3 {
		e := (<-m.Events).(*CombatEventCreateLightningBolt)
		if e.Target != target {
			t.Fatal("wrong target")
		}
		start -= e.Damage
	}
	if target.GetHealth() != start {
		t.Fatal("model and animation disagree")
	}
	target.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentWraithForm}
	m.callLightning(m.DefendingArmy, targetSecondSlot)
	if len(m.Events) != 0 {
		t.Fatal("invalid lightning target")
	}
}

func TestNodeAuraOnArrival(t *testing.T) {
	for _, creature := range []units.Unit{units.FireElemental, units.PhantomWarrior, units.EarthElemental} {
		for _, node := range []data.MagicType{data.MagicNone, data.ChaosMagic, data.NatureMagic, data.SorceryMagic} {
			m, _ := movementField(units.HighMenBowmen)
			m.Influence = node
			u := m.addNewUnit(m.AttackingArmy.Player, 6, 5, creature, units.FacingDown, true)
			bonus := 0
			if creature.Realm == node {
				bonus = 2
			}
			for pass := range 2 {
				if u.UnderNodeInfluence() != (bonus != 0) || u.GetMeleeAttackPower() != creature.MeleeAttackPower+bonus ||
					u.GetDefense() != creature.Defense+bonus || u.GetResistance() != creature.Resistance+bonus {
					t.Fatalf("%s in %v on pass %d has melee %d armor %d resist %d", creature.Name, node, pass, u.GetMeleeAttackPower(), u.GetDefense(), u.GetResistance())
				}
				u.refreshBattleStats()
			}
		}
	}
}

func TestSummonFirstRoundStats(t *testing.T) {
	for _, refresh := range []string{"round", "target", "field", "dispel"} {
		t.Run(refresh, func(t *testing.T) {
			m, _ := movementField(units.HighMenBowmen)
			m.Influence = data.NatureMagic
			m.CurrentTurn = 2
			a := m.AttackingArmy
			a.AddEnchantment(data.CombatEnchantmentHighPrayer)
			a.AddEnchantment(data.CombatEnchantmentMassInvisibility)
			m.refreshBonuses()
			u := m.addNewUnit(a.Player, 6, 5, units.EarthElemental, units.FacingDown, true)
			if !u.MovesLeft.GreaterThan(fraction.Zero()) || u.LastTurn >= m.CurrentTurn {
				t.Fatal("fresh summon cannot act")
			}
			stats := func() [4]int {
				return [4]int{u.GetMeleeAttackPower(), u.GetDefense(), u.GetResistance(), u.ToDefend(DamageModifiers{})}
			}
			base := [4]int{u.Unit.GetMeleeAttackPower(), u.Unit.GetDefense(), u.Unit.GetResistance(), u.Unit.GetToDefend()}
			arrival := [4]int{base[0] + 2, base[1] + 2, base[2] + 2, base[3]}
			if stats() != arrival || u.IsInvisible() || !u.UnderNodeInfluence() {
				t.Fatalf("fresh %v want %v", stats(), arrival)
			}
			switch refresh {
			case "round":
				m.NextTurn()
			case "target":
				u.AddEnchantment(data.UnitEnchantmentFlight)
			case "field":
				m.AddEnchantment(a.Player, data.CombatEnchantmentBlur)
			case "dispel":
				m.disenchantArea(a.Player, battleDispel{roll: func(int) int { return 0 }})
			}
			want := [4]int{base[0] + 4, base[1] + 4, base[2] + 5, base[3] + 10}
			if stats() != want || !u.IsInvisible() || !u.UnderNodeInfluence() {
				t.Fatalf("refreshed %v want %v", stats(), want)
			}
		})
	}
}

func TestConfusionStatsBeforeRoll(t *testing.T) {
	m, _ := movementField(units.HighMenBowmen)
	m.AttackingArmy.AddEnchantment(data.CombatEnchantmentHighPrayer)
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentEntangle)
	u := fieldOpponent(m, units.ArchAngel, 7, 5)
	u.AddCurse(data.UnitCurseConfusion)
	u.rollConfusion(m, func(int) int { return 2 })
	if u.highPrayer() {
		t.Fatal("control roll retroactively applied prayer")
	}
	m.refreshBonuses()
	if m.bonuses[TeamDefender].holy != 0 || m.bonuses[TeamAttacker].holy == 0 {
		t.Fatal("aura on wrong side")
	}
	u.resetTurnStats()
	if !u.highPrayer() || !u.MovesLeft.Equals(u.Unit.CombatMovementSpeed(u.GetEnchantments()).Subtract(fraction.FromInt(1))) {
		t.Fatalf("next round prayer or entangle %v", u.MovesLeft)
	}
	u.rollConfusion(m, func(int) int { return 2 })
	if u.controller() != TeamDefender || !u.highPrayer() {
		t.Fatal("new roll undid the incoming controller's stats")
	}
	u.AddCurse(data.UnitCurseVertigo)
	if u.highPrayer() {
		t.Fatal("targeted refresh missed control change")
	}
}

func TestLightningOriginalSlots(t *testing.T) {
	m, _, foe, u := borrowBowmen(t)
	m.Events = make(chan CombatEvent, 5)
	m.KillUnit(foe)
	// New attacking unit occupies the last slot, after both original defenders.
	extra := m.addNewUnit(m.AttackingArmy.Player, 8, 5, units.AirElemental, units.FacingDown, true)
	slots := m.battleSlots()
	if len(slots) != 4 || slots[1] != foe || slots[2] != u || slots[3] != extra {
		t.Fatal("deployment order")
	}
	tries := 0
	m.callLightning(m.AttackingArmy, func(n int) int {
		switch n {
		case 4:
			tries++
			return 1
		case 2:
			t.Fatal("rolled for a dead defender")
		}
		return 0
	})
	if tries != 30 || len(m.Events) != 0 {
		t.Fatalf("missed bolts %d,%d", tries, len(m.Events))
	}
	m.callLightning(m.AttackingArmy, func(n int) int {
		if n == 4 {
			return 2
		}
		return 0
	})
	if len(m.Events) == 0 || (<-m.Events).(*CombatEventCreateLightningBolt).Target != u {
		t.Fatal("borrowed troops should be vulnerable to their original wizard")
	}
}

func TestDispelAndFlight(t *testing.T) {
	for _, e := range []data.UnitEnchantment{data.UnitEnchantmentFlight, data.UnitEnchantmentChaosChannelsDemonWings} {
		m := strategicFixture(true, units.HighMenSpearmen, units.Pegasai)
		u := m.AttackingArmy.units[0]
		u.Unit.AddEnchantment(e)
		m.ApplyCurse(u, data.UnitCurseWeb)
		if u.IsFlying() || u.WebHealth != 12 {
			t.Fatalf("Web missed %v", e)
		}
		m.clearCurses(u)
		if !u.IsFlying() || u.WebHealth != 0 || statusText(u) != "" {
			t.Fatalf("lost flight supplied by %v", e)
		}
	}
	m := strategicFixture(true, units.Pegasai, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	u.Unit.AddEnchantment(data.UnitEnchantmentFlight)
	u.dispelEnchantment(data.UnitEnchantmentFlight)
	if u.IsFlying() || statusText(u) != "Flight dispelled" || !u.Unit.IsFlying() {
		t.Fatal("dispel removes natural flight for this fight")
	}
	u.AddEnchantment(data.UnitEnchantmentFlight)
	if !u.IsFlying() || statusText(u) != "" {
		t.Fatal("recasting Flight should lift the company")
	}
	u.RaiseFromDead()
	if !u.IsFlying() || u.HasEnchantment(data.UnitEnchantmentFlight) {
		t.Fatal("revival retains the flag only")
	}
}

func TestWebAndItemFlight(t *testing.T) {
	m, _, _ := dispelFixture()
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Equipment[2] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeAbility3, Ability: data.ItemAbilityFlight}}}
	u := m.DefendingArmy.AddUnit(h)
	u.Team, u.Model = TeamDefender, m
	if !u.IsFlying() {
		t.Fatal("item flight was not applied")
	}
	m.ApplyCurse(u, data.UnitCurseWeb)
	if u.IsFlying() {
		t.Fatal("Web ignored the item")
	}
	m.clearCurses(u)
	if !u.IsFlying() {
		t.Fatal("the item's Flight should be reapplied with regular stats")
	}
}

func TestWebAfterLastArrow(t *testing.T) {
	for _, tc := range []struct {
		name        string
		empty, warp bool
		left        int
	}{
		{"one arrow left", false, false, 9},
		{"last arrow spent", true, false, 11},
		{"Warp Wood", false, true, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := strategicFixture(true, units.Longbowmen, units.HighMenSwordsmen)
			u := m.AttackingArmy.units[0]
			u.SetRangedAttacks(2)
			u.UseRangeAttack()
			if tc.empty {
				u.UseRangeAttack()
			}
			if tc.warp {
				m.CreateWarpWoodProjectileEffect()(u)
			}
			m.ApplyCurse(u, data.UnitCurseWeb)
			m.NextTurn()
			if u.WebHealth != tc.left {
				t.Fatalf("Web has %d points left, want %d", u.WebHealth, tc.left)
			}
		})
	}
}

func TestManaLeakLastMagicalShot(t *testing.T) {
	for _, skill := range []int{5, 7, 8, 9} {
		m := strategicFixture(true, units.Efreet, units.HighMenBowmen)
		a := m.AttackingArmy
		h := a.AddUnit(hero.MakeHeroSimple(hero.HeroMalleus))
		h.Team, h.Model = TeamAttacker, m
		for _, u := range a.units {
			u.CastingSkill = float32(skill)
			u.RangedAttacks = 0
		}
		m.leak(a)
		for _, u := range a.units {
			if u.CastingSkill != float32(skill-5) || u.CanRangeAttack() != (skill >= 8) {
				t.Errorf("%s started at %d, now skill %v and can shoot %v", u.Unit.GetName(), skill, u.CastingSkill, u.CanRangeAttack())
			}
			if u.CanRangeAttack() {
				u.UseRangeAttack()
				if u.CanRangeAttack() || u.CastingSkill != float32(skill-8) {
					t.Fatal("last shot did not consume three skill")
				}
			}
		}
	}
}

func TestCallLightningBothVolleysResolve(t *testing.T) {
	m, attacker := movementField(units.HighMenSpearmen)
	defender := m.DefendingArmy.units[0]
	m.Events = make(chan CombatEvent, 6)
	for _, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		if !m.AddEnchantment(army.Player, data.CombatEnchantmentCallLightning) {
			t.Fatal("each wizard can maintain Call Lightning")
		}
		// Black Sleep makes the first hit lethal without a damage roll.
		army.units[0].AddCurse(data.UnitCurseBlackSleep)
	}
	// Draw three bolts, the opposing slot and a successful coin flip.
	// With no targets left after that hit, the other wizard fires next.
	rolls := []int{0, 1, 0, 0, 0, 0}
	m.nextTurn(func(n int) int {
		if len(rolls) == 0 || rolls[0] >= n {
			t.Fatalf("unexpected die %d, rolls left %v", n, rolls)
		}
		v := rolls[0]
		rolls = rolls[1:]
		return v
	})
	if len(rolls) != 0 || attacker.GetHealth() != 0 || defender.GetHealth() != 0 {
		t.Fatalf("after both volleys: attacker %d, defender %d, rolls left %v", attacker.GetHealth(), defender.GetHealth(), rolls)
	}
}
